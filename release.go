package main

import (
	"image/jpeg"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// releaseView is what the release templates show.
type releaseView struct {
	Instance     int64
	ID           int64
	Path         string
	Artist       string
	Title        string
	Cover        string
	OriginalYear int
	Year         int
	Released     string
	Country      string
	Tags         []string
	Formats      []string
	Labels       []string
	Catnos       []string
	Tracklist    []Track
	Notes        []string
	HasDetails   bool
	DiscogsURL   string
	AppleURL     string
	SpotifyURL   string
}

type releasePage struct {
	base
	R releaseView
}

var slugJunk = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func slug(s string) string {
	return strings.Trim(slugJunk.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// releasePath is a record's own address. It is keyed by the Discogs release
// id, which a record keeps when it is removed from the collection and added
// back; the collection instance (the old key, until 2026-11-30) changes then,
// and every shared link broke. Old instance addresses redirect here.
func releasePath(r *Release) string {
	p := "/release/" + strconv.FormatInt(r.ID, 10)
	if s := slug(r.artistLine() + " " + r.Title); s != "" {
		p += "/" + s
	}
	return p
}

// findRelease is the record at /release/{key}: key is a Discogs release id,
// or (old addresses, and the page script's overlay requests) a collection
// instance. A release owned twice shows its first copy.
func findRelease(d *Data, key int64) *Release {
	for i := range d.Releases {
		if d.Releases[i].ID == key {
			return &d.Releases[i]
		}
	}
	for i := range d.Releases {
		if d.Releases[i].Instance == key {
			return &d.Releases[i]
		}
	}
	return nil
}

// handleRelease shows one record. With ?part=1 it answers only the inner
// article, which the page script puts into its overlay. A full page under
// any other address than releasePath (an old instance address, a changed
// title) is redirected there, so each record has one address.
func (a *App) handleRelease(w http.ResponseWriter, r *http.Request) {
	key, err := strconv.ParseInt(r.PathValue("instance"), 10, 64)
	var v releaseView
	found := false
	if err == nil {
		a.store.view(func(d *Data) {
			if rel := findRelease(d, key); rel != nil {
				found = true
				v = a.makeReleaseView(d, rel, spotifyMobile(r.UserAgent()))
			}
		})
	}
	part := r.URL.Query().Get("part") == "1"
	if found && !part && r.URL.Path != v.Path {
		http.Redirect(w, r, (&url.URL{Path: v.Path}).EscapedPath(), http.StatusMovedPermanently)
		return
	}
	// The Spotify link depends on the visitor's User-Agent (spotifyMobile).
	w.Header().Add("Vary", "User-Agent")
	b := a.base(r)
	if !found {
		a.render(w, http.StatusNotFound, "message", "layout", messagePage{base: b, Text: t("not_found")})
		return
	}
	b.Title = v.Artist + " – " + v.Title
	b.OGTitle = b.Title
	b.OGURL = b.Origin + v.Path
	b.Canonical = b.OGURL
	b.DataURL = v.DiscogsURL
	// "1985 · 1 × Vinyl, LP, Album · From Yuri Stanislavski's record collection"
	var desc []string
	if y := v.OriginalYear; y > 0 {
		desc = append(desc, strconv.Itoa(y))
	} else if v.Year > 0 {
		desc = append(desc, strconv.Itoa(v.Year))
	}
	if len(v.Formats) > 0 {
		desc = append(desc, v.Formats[0])
	}
	desc = append(desc, "From "+b.SiteName)
	b.Description = strings.Join(desc, " · ")
	if v.Cover != "" {
		if w, h, ok := a.coverSize(v.ID); ok {
			b.OGImage = b.Origin + v.Cover
			b.OGImageType, b.OGImageW, b.OGImageH = "image/jpeg", w, h
			b.TwitterCard = "summary"
		}
	}
	p := releasePage{base: b, R: v}
	if part {
		// A fragment for the overlay, not a page to index.
		w.Header().Set("X-Robots-Tag", "noindex")
		a.render(w, http.StatusOK, "release", "release_body", p)
		return
	}
	a.render(w, http.StatusOK, "release", "layout", p)
}

func (a *App) makeReleaseView(d *Data, r *Release, mobile bool) releaseView {
	v := releaseView{
		Instance:     r.Instance,
		ID:           r.ID,
		Path:         releasePath(r),
		Artist:       r.artistLine(),
		Title:        r.Title,
		Cover:        a.coverURL(d, r),
		OriginalYear: originalYear(d, r),
		Year:         r.Year,
		Tags:         r.tags(),
		Formats:      r.formatLines(),
		DiscogsURL:   "https://www.discogs.com/release/" + strconv.FormatInt(r.ID, 10),
		SpotifyURL:   spotifySearchURL(r, mobile),
	}
	if m := d.Apple[r.ID]; m.linked() {
		v.AppleURL = appleAlbumURL(m.Album)
	}
	v.Labels, v.Catnos = labelsAndNumbers(r.Labels)
	if det, ok := d.Details[r.ID]; ok {
		v.HasDetails = true
		v.Country = det.Country
		v.Released = formatReleased(det.Released)
		v.Tracklist = det.Tracklist
		v.Notes = cleanNotes(det.Notes)
	}
	return v
}

type messagePage struct {
	base
	Text string
}

// labelsAndNumbers lists label names and catalogue numbers apart, each once:
// Discogs repeats a label for every way its number is printed.
func labelsAndNumbers(ls []Label) (names, numbers []string) {
	seenName, seenNo := map[string]bool{}, map[string]bool{}
	for _, l := range ls {
		if l.Name != "" && !seenName[l.Name] {
			seenName[l.Name] = true
			names = append(names, l.Name)
		}
		if c := strings.TrimSpace(l.Catno); c != "" && !strings.EqualFold(c, "none") && !seenNo[c] {
			seenNo[c] = true
			numbers = append(numbers, c)
		}
	}
	return names, numbers
}

// coverSize reads a stored cover's pixel size for the link preview.
func (a *App) coverSize(id int64) (w, h int, ok bool) {
	f, err := os.Open(a.coverPath(id))
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}
