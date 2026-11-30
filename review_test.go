package main

// Tests for the fixes of the 2026-11-30 review: Discogs' API terms, sync
// resilience, one address per record, caching and Apple Music upkeep.

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSyncIntervalWithinDiscogsTerms(t *testing.T) {
	t.Setenv("DISCOGS_USER", "owner")
	for in, want := range map[string]time.Duration{"": 5 * time.Hour, "24h": 5 * time.Hour, "2h": 2 * time.Hour} {
		t.Setenv("SYNC_INTERVAL", in)
		c, err := loadConfig()
		if err != nil || c.SyncEvery != want {
			t.Errorf("SYNC_INTERVAL=%q: %v %v, want %v", in, c.SyncEvery, err, want)
		}
	}
	t.Setenv("SYNC_INTERVAL", "30m")
	if _, err := loadConfig(); err == nil {
		t.Error("30m accepted")
	}
}

// Discogs requires "Data provided by Discogs" linked to the page with the
// data, and the not-affiliated notice.
func TestDiscogsAttribution(t *testing.T) {
	a, _ := testApp(t)
	h := a.routes()
	b := get(t, h, "/").Body.String()
	for _, want := range []string{
		`<a href="https://www.discogs.com/user/owner/collection" target="_blank" rel="noopener">Data provided by Discogs</a>`,
		"is not affiliated with, sponsored or endorsed by Discogs",
	} {
		if !strings.Contains(b, want) {
			t.Errorf("index lacks %s", want)
		}
	}
	b = get(t, h, "/release/10/the-beatles-abbey-road").Body.String()
	if !strings.Contains(b, `<a href="https://www.discogs.com/release/10" target="_blank" rel="noopener">Data provided by Discogs</a>`) {
		t.Error("release page footer does not link its Discogs page")
	}
	b = get(t, h, "/release/100?part=1").Body.String()
	if !strings.Contains(b, `class="data-credit"><a href="https://www.discogs.com/release/10"`) {
		t.Error("the card (overlay) has no linked credit next to its data")
	}
	if strings.Contains(b, "nofollow") {
		t.Error("the credit link must pass ranking credit (no nofollow)")
	}
}

// One address per record, by Discogs release id; old instance addresses
// and changed titles redirect there.
func TestReleaseAddresses(t *testing.T) {
	a, _ := testApp(t)
	h := a.routes()
	for _, old := range []string{"/release/100", "/release/100/the-beatles-abbey-road", "/release/10", "/release/10/old-title"} {
		w := get(t, h, old)
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != "/release/10/the-beatles-abbey-road" {
			t.Errorf("%s: %d → %q", old, w.Code, w.Header().Get("Location"))
		}
	}
	w := get(t, h, "/release/10/the-beatles-abbey-road")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `<link rel="canonical" href="http://example.com/release/10/the-beatles-abbey-road">`) {
		t.Errorf("canonical page: %d", w.Code)
	}
	if !strings.Contains(get(t, h, "/").Body.String(), `<link rel="canonical" href="http://example.com/">`) {
		t.Error("index has no canonical link")
	}
	// The overlay fragment: no redirect, not for indexing.
	w = get(t, h, "/release/101?part=1")
	if w.Code != 200 || w.Header().Get("X-Robots-Tag") != "noindex" || !strings.Contains(w.Body.String(), `data-path="/release/11/the-beatles-please-please-me"`) {
		t.Errorf("part=1: %d %q", w.Code, w.Header().Get("X-Robots-Tag"))
	}
}

// The Amsterdam copy's own hostname (any host but BASE_URL's) is not indexed.
func TestOtherHostsNotIndexed(t *testing.T) {
	a, err := newApp(Config{DataDir: t.TempDir(), DiscogsUser: "owner", BaseURL: "https://vinyl.example"})
	if err != nil {
		t.Fatal(err)
	}
	h := a.routes()
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "vinyl-amsterdam.example"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("other host: X-Robots-Tag %q", w.Header().Get("X-Robots-Tag"))
	}
	r.Host = "vinyl.example"
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Header().Get("X-Robots-Tag") != "" {
		t.Errorf("own host: X-Robots-Tag %q", w.Header().Get("X-Robots-Tag"))
	}
	if _, err := newApp(Config{DataDir: t.TempDir(), DiscogsUser: "owner", BaseURL: "vinyl.example"}); err == nil {
		t.Error("BASE_URL without a scheme accepted")
	}
}

func TestOriginIgnoresOddHost(t *testing.T) {
	a, _ := testApp(t)
	r := httptest.NewRequest("GET", "/robots.txt", nil)
	r.Host = "evil.example/<script>"
	if got := a.origin(r); got != "http://localhost" {
		t.Errorf("origin = %q", got)
	}
}

func TestStaticCache(t *testing.T) {
	a, _ := testApp(t)
	h := a.routes()
	if c := get(t, h, "/static/app.js?v="+version).Header().Get("Cache-Control"); c != "public, max-age=31536000, immutable" {
		t.Errorf("versioned: %q", c)
	}
	for _, p := range []string{"/static/fonts/jost-700-latin.woff", "/static/app.js?v=old"} {
		if c := get(t, h, p).Header().Get("Cache-Control"); c != "public, max-age=86400" {
			t.Errorf("%s: %q", p, c)
		}
	}
}

// proxyDiscogs puts a server in front of the fake Discogs that can change
// answers; it returns the server and the function deciding them.
func proxyDiscogs(t *testing.T, a *App, inner string, f func(w http.ResponseWriter, r *http.Request) bool) {
	t.Helper()
	u, _ := url.Parse(inner)
	rp := httputil.NewSingleHostReverseProxy(u)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !f(w, r) {
			rp.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	a.discogs = newDiscogsAPI(srv.URL, "")
	a.discogs.gap = 0
}

func TestEmptyListKeepsCollection(t *testing.T) {
	a, _ := testApp(t)
	proxyDiscogs(t, a, a.discogs.base, func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, "/collection/folders/0/releases") {
			io.WriteString(w, `{"pagination":{"page":1,"pages":1,"items":0},"releases":[]}`)
			return true
		}
		return false
	})
	if err := a.syncOnce(context.Background(), false); err == nil {
		t.Error("an empty list was accepted")
	}
	a.store.view(func(d *Data) {
		if len(d.Releases) != 3 {
			t.Errorf("collection now has %d releases", len(d.Releases))
		}
	})
}

// One release that keeps failing does not stop the full refresh.
func TestFullSyncSurvivesFailingRelease(t *testing.T) {
	defer func(w []time.Duration) { retryWaits = w }(retryWaits)
	retryWaits = []time.Duration{0, 0, 0}
	a, _ := testApp(t)
	var tries int
	proxyDiscogs(t, a, a.discogs.base, func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/releases/10" {
			tries++
			http.Error(w, "boom", http.StatusBadGateway)
			return true
		}
		return false
	})
	var before *Details
	a.store.view(func(d *Data) { before = d.Details[10] })
	if err := a.syncOnce(context.Background(), true); err != nil {
		t.Fatalf("full sync failed: %v", err)
	}
	if tries != 4 {
		t.Errorf("release 10 asked %d times, want 4 (1 + 3 retries)", tries)
	}
	a.store.view(func(d *Data) {
		if time.Since(d.FullSyncAt) > time.Minute {
			t.Error("FullSyncAt not written")
		}
		if d.Details[10] != before {
			t.Error("the failing release lost its old details")
		}
	})
}

func TestFewFailuresDoNotEndSync(t *testing.T) {
	defer func(w []time.Duration) { retryWaits = w }(retryWaits)
	retryWaits = nil
	a, _ := testApp(t)
	proxyDiscogs(t, a, a.discogs.base, func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasPrefix(r.URL.Path, "/releases/") {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return true
		}
		return false
	})
	// Only three releases: fewer than maxFailsInRow, so the sync ends
	// normally; the details stay as they were.
	if err := a.syncOnce(context.Background(), true); err != nil {
		t.Errorf("3 failures ended the sync: %v", err)
	}
}

func TestOrphanCoversRemoved(t *testing.T) {
	a, _ := testApp(t)
	stray := filepath.Join(a.coversDir, "999.jpg")
	os.WriteFile(stray, []byte{0xFF, 0xD8}, 0o644)
	os.WriteFile(stray+".src", []byte("x"), 0o644)
	var releases []Release
	a.store.view(func(d *Data) { releases = append(releases, d.Releases...) })
	a.removeOrphanCovers(releases)
	if _, err := os.Stat(stray); err == nil {
		t.Error("cover of a release no longer in the collection kept")
	}
	if _, err := os.Stat(a.coverPath(10)); err != nil {
		t.Error("a current cover was removed")
	}
	a.removeOrphanCovers(nil) // an empty list never empties the folder
	if _, err := os.Stat(a.coverPath(10)); err != nil {
		t.Error("empty list removed covers")
	}
}

// The cover's ?v= is cached and changes when the file is replaced.
func TestCoverVersionFollowsFile(t *testing.T) {
	a, _ := testApp(t)
	var r Release
	a.store.view(func(d *Data) { r = d.Releases[0] })
	v1 := a.coverURL(nil, &r)
	os.WriteFile(a.coverPath(r.ID), []byte{0xFF, 0xD8, 1, 2, 3, 4, 5, 6, 7}, 0o644)
	if a.coverURL(nil, &r) != v1 {
		t.Error("version not cached")
	}
	a.covers.forget(r.ID)
	if v2 := a.coverURL(nil, &r); v2 == v1 || v2 == "" {
		t.Errorf("version did not change after forget: %s → %s", v1, v2)
	}
}

func TestParseAppleAlbum(t *testing.T) {
	for in, want := range map[string]int64{
		"https://music.apple.com/ca/album/kikis-delivery-service/882658777": 882658777,
		"https://music.apple.com/us/album/x/1440833098?i=1440833342":        1440833098,
		" 882658777 ": 882658777,
		"https://geo.music.apple.com/album/id882658777": 882658777,
		"":          0,
		"see notes": 0,
	} {
		if got := parseAppleAlbum(in); got != want {
			t.Errorf("parseAppleAlbum(%q) = %d, want %d", in, got, want)
		}
	}
	appleManual[5] = 555
	defer delete(appleManual, 5)
	if manualAlbum(&Release{ID: 5}) != 555 || manualAlbum(&Release{ID: 5, AppleAlbum: 66666}) != 66666 {
		t.Error("manualAlbum: the collection field must win over the map")
	}
}

// Linked albums are looked up again after appleRecheck; one Apple no longer
// has is searched for anew, one it still has keeps its link.
func TestAppleLinksRechecked(t *testing.T) {
	a, _ := testApp(t)
	var calls []string
	a.apple = newAppleAPI(fakeApple(t, &calls).URL)
	a.apple.gap = 0
	old := time.Now().Add(-40 * 24 * time.Hour)
	a.store.update(func(d *Data) {
		d.Details[12] = &Details{IDsRead: true}
		d.Apple[10] = &AppleMatch{Album: 999, Status: "found", CheckedAt: old} // gone from Apple
		d.Apple[12] = &AppleMatch{Album: 601, Status: "found", CheckedAt: old} // still there
	})
	var releases []Release
	a.store.view(func(d *Data) { releases = append(releases, d.Releases...) })
	if err := a.matchApple(context.Background(), releases); err != nil {
		t.Fatal(err)
	}
	a.store.view(func(d *Data) {
		if m := d.Apple[12]; m.Album != 601 || time.Since(m.VerifiedAt) > time.Minute {
			t.Errorf("kept album = %+v", m)
		}
		if m := d.Apple[10]; m == nil || m.Album == 999 || time.Since(m.CheckedAt) > time.Minute {
			t.Errorf("vanished album not searched again: %+v", m)
		}
	})
}

// Discogs' limit belongs to the token: when it reports few requests left
// (another copy is syncing), the next request waits lowWait.
func TestPaceByRemaining(t *testing.T) {
	d := newDiscogsAPI("http://x", "tok")
	h := http.Header{}
	h.Set("X-Discogs-Ratelimit-Remaining", "30")
	d.pace(h)
	if !d.next.IsZero() {
		t.Errorf("plenty left, yet next = %v", d.next)
	}
	h.Set("X-Discogs-Ratelimit-Remaining", "2")
	d.pace(h)
	if w := time.Until(d.next); w < lowWait-time.Second || w > lowWait {
		t.Errorf("2 left: next request in %v, want about %v", w, lowWait)
	}
	d.limited = 3
	if d.takeLimited() != 3 || d.takeLimited() != 0 {
		t.Error("takeLimited")
	}
}
