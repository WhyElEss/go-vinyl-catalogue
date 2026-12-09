# go-vinyl-catalogue

A read-only showcase of one Discogs user's record collection. One Go binary built only on the standard library, all state in one JSON file plus a folder of covers, runs in Docker on a Raspberry Pi behind a Cloudflare Tunnel.

There is no admin panel, no accounts and nothing social: the collection is edited on Discogs, and the site reads it from the Discogs API on its own.

The site is in English only, with a day and a night theme.

## Features

- **Stacks.** The collection stands in piles on a horizontal rail, like crates in a record shop: by artist initial (default), genre, decade, or year of the original release. Each pile shows, behind its front, the tops of the other sleeves — the nearest one exactly as wide as the cover, the pile narrowing by at most 1% a side toward the back; a pile of one record has none.
- **Crate lids.** A closed pile wears a lid of smoked plexiglass over its first cover, with the pile's name (letter, decade, year, VARIOUS) cut through it in Jost Bold, a polished edge round every cut, the shadow of the plexiglass's thickness inside the letters and the finger slot, and a plain finger slot near the top. A real lid would lose the middles of letters such as O, A, R or B, so the page finds every such island and holds it with thin bridges up and down from its centre. Under a closed pile is only "15 releases". Entering the pile drops the lid forward; leaving it lifts it back.

  The lid is drawn in the browser straight onto a canvas, and the canvas itself stands in the lid: a finished bitmap, which the browser only copies while the row moves. The smoked plexiglass is the cover blurred by the page itself (Safari 27.2 accepts a canvas blur filter but ignores it): at an eighth of the size, by three box blurs in a background worker (`static/lidblur.js`, 12–20 ms a cover in Safari on a MacBook), then enlarged; it differs from a true Gaussian blur by 2 of 255 on average. Safari sometimes draws a cover it has only just decoded as nothing: opening the page in a new window, the first cover's copy for the blur came out fully transparent about once in 5–80 opens, and that lid showed the tint over a sharp cover. Covers are opaque, so a copy that is not is drawn again 0.1 s later (up to 20 times); in 80 opens on a test copy it failed once and the first redraw was complete. Drawing the lid itself then takes 0–3 ms on the page. Until November 2026 the lid was an SVG picture turned into a JPEG; in Chromium drawing that SVG took about 12 ms of the 16 ms per lid, PageSpeed counted 20 long tasks on a slowed-down phone, and each new picture became the page's Largest Contentful Paint. A canvas is no such candidate, so that stays the cover under the lid. The label's geometry (font size, bridges) is worked out once per label and kept in `localStorage`. The lids nearest the middle are made first; two seconds after the page has loaded, every other lid is made too, one at a time while the row stands still, so a pile never arrives as a black square; while the row moves only the lid about to be seen is made, at most every 150 ms. The two Jost files are preloaded on the collection page.
- **Crate digging.** The pile in the middle is entered explicitly (↓, Enter or a click; its lid drops in 0.42 s, none with "reduce motion" on) and then dug through in place: the front record tilts forward and falls toward you, uncovering the next one. The records already flipped lie flat in front of the pile, below the front record and never over its cover, drawn as plain edges (a face-down cover would not show) — so the fallen pile grows as the pile behind shrinks; before the first flip there is none. Every pile has the same height and a fixed label box, so the row never moves. The label under the pile shows the artist and the title on one line each (a longer name ends in "…"; the record's card shows it whole) and "3 of 15". Measured over all 320 records, one line each fits 273–296 of them depending on the screen, and only 1–2 would need two lines of both, so the label keeps no room for that; the height it no longer takes went to the piles. The piles on either side stay piles, all of one size, and → or ← closes the open pile and moves to its neighbour without opening it.

  | | Keyboard | Mouse, trackpad | Touch |
  |---|---|---|---|
  | Next / previous pile | → / ← | arrow buttons, a click on a side pile, the index under the rail, a sideways swipe on a trackpad (fingers left = →) | swipe left for the next pile (→), right for the previous one (←); one pile per swipe |
  | Start digging the middle pile | ↓ or Enter | a click on it; wheel or two fingers down | tap; finger down |
  | Next / previous record (while digging) | ↓ / ↑ | the ⌄ / ⌃ buttons under the pile; wheel or two fingers down / up | finger down / up |
  | Open the front record (while digging) | Enter | a click on it | tap |
  | Close the record, then stop digging | Esc, Esc (↑ on the first record also stops digging) | ✕ or a click outside; wheel or two fingers up on the first record | finger up on the first record |

  Every gesture is a key press, on every system, and one swipe is one press — the same function the keys call, with the same animations. Down and up: a wheel, two fingers on a trackpad or one finger on a screen moving **down** is ↓, moving **up** is ↑ (on Apple devices, where scrolling is "natural" by default, the browser reports a downward swipe as scrolling up, so the direction is turned there; a Mac with natural scrolling switched off gets it reversed — the browser cannot see that setting). Sideways, on a trackpad and on a touch screen alike, it works like turning a page: fingers moving **left** bring the next pile (→), **right** the previous one (←). On a touch screen the key is pressed while the finger is still moving, as soon as it has gone 30 px one way (and half as much again as the other way), not when it lifts: on an iPhone that came 50–83 ms after the touch and 16–71 ms (median 42 ms) before the finger left the glass, so the row starts moving that much sooner. The row never scrolls by itself. A trackpad does not tell the page where a swipe begins: it sends one stream of small moves about 8 ms apart, the swipe followed by its inertia. Recorded on a MacBook in Safari, a new swipe always begins after a break of at least 27 ms in that stream, even when it lands on the previous swipe's inertia, while a swipe and its inertia never break for 20 ms. So a 22 ms break starts a new swipe, and the swipe presses its key as soon as it has moved 30 px — no waiting. Right after a press Safari holds the trackpad events back for 30–60 ms while the page starts its animation and then hands them over at once, which looks like such a break; so no new swipe starts within 150 ms of a press (measured: those false second presses came 18–79 ms after the first, real swipes at least 440 ms apart). The row is moved by the page's own frame-by-frame animation (0.38 s, with a short soft start — cubic-bezier(.2, 0, .2, 1), timed from its first frame), not by the browser's smooth scrolling, which Safari cancels whenever trackpad events arrive; it has no scroll snapping either, since nothing but this animation moves it. Quick presses or swipes count from the pile the row is already heading for, so none gets lost while the row is still moving.

  The address keeps the place (`?s=J&r=2` is the third record of pile J), so a reload or a shared link opens the same record at the front.
- **First-visit hint.** On the first visit a see-through finger shows the swipes on a phone (left and right between crates, down into one), and on a computer a strip under the row lights the arrow keys in turn beside two trackpad fingers; meanwhile the row nudges toward the next crate and the middle lid tips up. It goes at the first key press, swipe or tap, or after two rounds (about 9 s), and does not come back in that browser. Only the browser remembers this (a `localStorage` flag, like the theme); the site sets no cookies and the server keeps nothing about visitors, so a private window, cleared site data or another device shows the hint again. With "reduce motion" on it stands still.
- **Phones.** Order and Random are icons only, so all the controls take one row under the search. The sleeve edges and the fallen pile are drawn at 0.6 scale, and the cover you dig through is sized from the screen height, so the record's artist, title and buttons stay above the browser bar that Safari on iOS floats over the bottom of the page.
- **Wall.** Every cover in a grid, under the same grouping.
- **Normal or reverse order** for any grouping, in stacks and on the wall: the button reverses both the order of the stacks and the records in each one (Z…A, newest first), keeps the same stack in the middle, and is kept in the address (`?o=desc`).
- **Order.** Artists are filed the way record shops do it: case and accents are ignored, and a leading "The" is dropped (The Beatles stand under B). Records of one artist go by the year of the original release (the Discogs master), then by title. Latin initials come first, then Cyrillic, then everything else under "#". Compilations (the Discogs artist "Various") stand apart, in a stack of their own after "#" when stacked by artist, and go by title, then year; in the other groupings they come after the rest of their stack. Numbers in titles count as numbers ("Vol. 2" before "Vol. 10").
- **Sort as.** Where the rules put a record in the wrong place (two parts of one release with different titles, say), the owner can add a text field named **Sort as** to their Discogs collection fields and fill it in for that record: its value takes the place of the title in sorting. It is read with the owner's token (`DISCOGS_TOKEN`), as Discogs shows private collection fields only to the owner, and picked up at the next sync. Only this field is read; the owner's other collection fields (condition, notes and so on) are neither stored nor shown, and the page itself gets only each record's place in the order, not the text.
- **Search** over artist, title, genres and styles, labels, catalogue numbers, format and years; every word must match.
- **Random** opens a random record (from the search results, if there is a search).
- **Release card** (an overlay on the collection page, and a page of its own at `/release/<Discogs release id>/<slug>` for direct links; older addresses by collection instance and addresses with an outdated slug redirect there, and each page names its address as canonical): cover, artist, title, original year, genres and styles, labels and catalogue numbers, format as Discogs writes it ("1 × Vinyl, LP, Album, Reissue, Orange"), this pressing's release date and country, the tracklist with headings and durations, the Discogs release notes (folded), and links: the release on Discogs, the album on Apple Music (when it was found) and a search for the album on Spotify. The overlay grows out of the cover that was chosen (the front record of a pile, a card on the wall): its own cover starts exactly over the small one and the rest of the card fades in around it; closing (×, Esc, a click outside) shrinks it back into that cover. Without a cover on screen (Random, Forward) it rises in and sinks out; none with "reduce motion" on.
- **Listen.** Next to the Discogs link the card links the album on Apple Music, where anyone can play part of every track without an account, and a Spotify search for the album. Nothing is embedded: the links open the services themselves. Each link has its service's icon in the link colour (from [Simple Icons](https://simpleicons.org), CC0). The Apple Music link goes to `geo.music.apple.com/album/<id>`, which sends each visitor to their own country's store (from Canada it went to `/ca/`; `music.apple.com/album/<id>` without a country always went to `/us/`). Spotify's Web API only serves apps whose owner pays for Premium (since February 2026), so the Spotify link is a search that opens without signing in, not a checked album. open.spotify.com gives phones and computers different players that read search addresses differently, so the card picks the address by the visitor's browser: computers get `open.spotify.com/search/<artist title>/albums` (an album grid), phones (a User-Agent with "Mobile", not an iPad) get `open.spotify.com/search/results/<artist title>` — the phone player took the last part of the computer address as the query and searched for the word "albums" on every record. How the Apple Music album is found is described below.
- **Nothing personal.** The site keeps and shows only what Discogs says about the releases: no date added, no rating, no condition, no notes, no profile.
- **Themes.** The theme follows the system until the visitor picks one with the button in the header (system → day → night); the choice is kept in the browser.
- **Link previews**: the collection page shares a 1200×630 card (`static/og.png`: "My record collection — Dig through the crates", the domain, a record sliding out of its sleeve) with the owner's name and the number of releases in the text; a record's page shares its own cover, title, original year and format. Full Open Graph and Twitter tags, plus `favicon.ico`, `favicon-32.png`, `icon.svg` and a 180×180 `apple-touch-icon.png` for Safari Favorites and the iOS home screen.
- **Light first load.** Only the covers of the piles within three steps of the middle are fetched (one more pile's covers as the row moves); the plain list of all records for browsers without JavaScript sits in `<noscript>`, so other browsers never fetch its covers. Covers are kept at most 600 px on a side (Discogs' API serves no more) and re-encoded as JPEG quality 75 with Go's own encoder, keeping the original when that is not smaller: the 319 covers went from 34.6 MB to 16.9 MB. Covers downloaded before this are re-encoded once at start (marker file `covers/.optimized-1`); a cover's URL includes its file size, so browsers fetch the new file.
- Open to search engines: `robots.txt` allows everything and points to `/sitemap.xml`, which lists the collection page and every record's own page; link-preview crawlers read the pages too.

## How the collection is read

There are two kinds of sync:

- **At start** (every container start): the collection list, and whatever is still missing — covers, release details, original years. New records appear this way after a restart.
- **Every 5 hours** (`SYNC_INTERVAL`, counted from the end of the last one; at start too when the last one is older): the list and **every** release again. Discogs' [API Terms of Use](https://support.discogs.com/hc/en-us/articles/360009334593) forbid showing data more than 6 hours older than on Discogs, so a longer `SYNC_INTERVAL` is cut to 5 hours. New records appear this way too. A release Discogs fails to answer for (after three retries of a network error or 5xx) keeps its old details until the next sync; five failures in a row end the sync, Discogs being down, and it is tried again in an hour. An empty collection list, when the site knows records, is taken for a fault and changes nothing. Edited tracklists and notes arrive this way, and so do covers: when someone uploads a better scan to Discogs and it becomes the release's primary image, the release names a different image URL (the URL carries the stored file's name, e.g. `R-31012123-1718895704-8819.jpeg`, with the upload time in it), the new file is downloaded and replaces ours, and the page asks browsers for it under a new `?v=`.

| What | Discogs API | When |
|---|---|---|
| Owner's name | `GET /users/{user}` | Every sync |
| Collection list (folder 0, "All") | `GET /users/{user}/collection/folders/0/releases`, 100 per page | Every sync |
| Tracklist, notes, country, release date, primary image | `GET /releases/{id}` | Missing ones at start; all of them every 5 hours |
| Cover | the release's primary image (Discogs serves up to 600 px), from `i.discogs.com`; the list's `cover_image` until the release is read | When missing or when the image URL changed |
| Original year | `GET /masters/{id}` (`year`) | Once per master |
| Barcodes (for Apple Music) | `GET /releases/{id}` (`identifiers`) | With the details |

### Apple Music

After the Discogs part of a sync, the site looks for each record on Apple Music with Apple's free [iTunes Search API](https://performance-partners.apple.com/search-api) (no key; about 20 requests a minute, so requests go out 3.1 s apart and a 403 or 429 waits a minute). Following its advice, ID lookups come first and text searches are narrowed with `attribute`:

1. the release's barcodes from Discogs: `lookup?upc=`, in the Canadian store, then the US one;
2. every credited artist: `search?entity=musicArtist&attribute=artistTerm`, then all of that artist's albums, `lookup?id=<artist>&entity=album`. Several artists can share a name (Apple has five called Zodiac), so the first two are taken, and up to five when nothing sure was found;
3. only when still nothing sure: `search?entity=album&attribute=albumTerm` by title, then the US store for artists and titles;
4. the track durations of the best candidates (`lookup?id=a,b,c&entity=song`) against the Discogs tracklist: matching durations confirm an album whose title is in another alphabet ("Музыка во Вселенной" for "Music In The Universe") and are required when Apple files the album under someone not credited on the record (a recording listed under its composer, a compilation under one performer).

Titles and artists are compared after dropping case, accents, punctuation, a leading "The" and edition words (Remastered, Deluxe Edition, Original Motion Picture Soundtrack…); a live, instrumental or karaoke version, another volume number, a single in place of an LP or a compilation with another number of tracks counts against a candidate. Each record ends up as one of: **barcode**, **found** (sure), **unsure**, **none**, or **manual** (an album given by hand, which the search never changes: the owner's Discogs collection field **Apple Music** holding the album's address, e.g. `https://music.apple.com/ca/album/…/882658777`, read with the token like Sort as; or, for the one album set before that field existed, the map in `applemusic.go`; the field wins). Only barcode, found and manual get a link. These rules were tuned on the owner's 319 releases and checked against three rounds of the owner's own review: none of the answers the owner rejected gets a link.

The search runs once per record: new records get it at the next sync, and records without a link are tried again after 30 days. Linked albums are looked up again every 30 days too (`lookup?id=`, Canadian then US store): an album Apple no longer has is searched for anew instead of keeping a dead link. The first run after this feature arrived read every release's details again (for the barcodes) and then searched every record, about half an hour at Apple's pace. The results are kept in `catalogue.json` (`apple_music`, by Discogs release id).

The collection must be public on Discogs; the site reads it without signing in. Discogs allows 25 requests a minute without a token and 60 with one, counted over a moving minute; the app spaces its requests so it stays under the limit, pauses 10 s whenever Discogs reports 5 or fewer requests left (another program or copy using the same token), and waits a minute on a 429; the full-refresh log line counts those waits. Measured on the Pi with the 320 records of the first deployment and no token: the list takes about 10 seconds; reading 249 releases with their masters took 22 min 48 s, so the very first sync (every release and master) takes about half an hour; a full refresh of all 319 releases took 13 min 28 s without the token and 5 min 41 s with it. The list and covers appear within the first minute; tracklists and original years fill in as they are read, newest records first, and the data file is saved every 10 releases.

Custom collection fields (media and sleeve condition, your own notes) are not part of the public API answer and are not shown; with the owner's token only the two fields named **Sort as** and **Apple Music** are read.

As Discogs' API Terms of Use require, every page says "Data provided by Discogs", linked to the Discogs page with that data (the owner's collection on the collection page, the release on a record's page and card).

Covers and data are served from the app itself, so the pages load nothing from other sites (the Content Security Policy allows only the site's own origin).

## Architecture

```
 visitors ──https──▶ Cloudflare ──tunnel──▶ cloudflared ──http://go-vinyl-catalogue:8097──▶ go-vinyl-catalogue (Go)
                                                                                   │
                                        api.discogs.com, i.discogs.com ◀───────────┤
                                                                                   ▼
                                                          /data/catalogue.json, /data/covers/
```

| File | What it does |
|---|---|
| `main.go`, `config.go` | Start-up, configuration from the environment |
| `discogs.go` | Discogs API client: request spacing, retry on 429, response shapes |
| `sync.go` | The sync loop (at start and every 5 hours): collection list, covers, release details, master years |
| `applemusic.go` | Apple Music: iTunes Search API client, the matching rules, manual albums, the sync step |
| `store.go` | Data model and the JSON store: one lock, atomic file replace |
| `catalogue.go` | Artist names and sort keys, format lines, dates, notes markup, the JSON for the page script |
| `release.go` | Release page and the overlay fragment (`?part=1`) |
| `app.go` | Routes, security headers, rendering, covers |
| `i18n.go` | Interface texts (English) |
| `templates/` | Page layout, collection page, release card |
| `static/app.js` | Stacks and crate digging, wall, search, grouping, overlay, keyboard, wheel and touch |
| `static/lidblur.js` | Web worker that blurs the covers for the crate lids |
| `static/fonts/` | Jost Bold (latin and cyrillic), SIL Open Font License (`Jost-OFL.txt`), used by the lids |
| `static/theme.js` | Theme choice, loaded in `<head>` so the page never flashes the other theme |

`catalogue.json` holds the owner, the collection list (one entry per copy, so a record owned twice appears twice), release details keyed by Discogs release id, and original years keyed by master id. Details and years outlive the records that needed them, so a record removed and added back costs no new requests.

## Running on a server

The host keeps only `docker-compose.yml` and `.env`; CI publishes the image as `ghcr.io/whyeless/go-vinyl-catalogue:<7-character commit>` for linux/arm64 and linux/amd64.

```bash
mkdir ~/go-vinyl-catalogue && cd ~/go-vinyl-catalogue
# put docker-compose.yml from this repository here, then:
cp .env.example .env   # or write it by hand; see Configuration
chmod 600 .env
docker compose pull && docker compose up -d
```

The site is at `http://<host>:8097`.

Update: set `VINYL_TAG` in `.env` to the new commit, then `docker compose pull && docker compose up -d`.

### Public hostname (Cloudflare Tunnel)

The tunnel runs as a separate Compose project, `~/cloudflared-<name>`, with `TUNNEL_TOKEN` in its own `.env` (mode 600). It joins `go-vinyl-catalogue_net` and reaches the app as `http://go-vinyl-catalogue:8097`, so the host port is not needed for it:

```yaml
services:
  cloudflared:
    image: cloudflare/cloudflared:latest
    container_name: cloudflared-<name>
    restart: always
    command: tunnel --no-autoupdate run
    environment:
      TUNNEL_TOKEN: ${TUNNEL_TOKEN}
    networks:
      - go-vinyl-catalogue_net

networks:
  go-vinyl-catalogue_net:
    external: true
```

In Cloudflare: **Networking → Tunnels → Create a tunnel**, copy the token, then **Routes → Add route → Published application** with the service URL `http://go-vinyl-catalogue:8097`. Set `BASE_URL` in the app's `.env` to the public origin.

### Moving from the `vinyl` names

Until December 2026 the compose project, container, volume and network were all called `vinyl`. They are `go-vinyl-catalogue` now, and the data volume is `go-vinyl-catalogue_data`. The new file does not use the old `vinyl_data`; copy it once so the covers are not fetched again, with the old files still in place:

```bash
docker compose down                       # the old project, still named vinyl
docker volume create go-vinyl-catalogue_data
docker run --rm -v vinyl_data:/from:ro -v go-vinyl-catalogue_data:/to alpine cp -a /from/. /to/
# put the new docker-compose.yml here, then:
docker compose pull && docker compose up -d
```

A tunnel container joined to `vinyl_net` has to join `go-vinyl-catalogue_net` instead, and its route's service URL becomes `http://go-vinyl-catalogue:8097`.

### A second copy elsewhere

A second box can run the same image as a standby. It needs no data from the first one: it reads Discogs itself on the same schedule and serves the same pages. With the same token the two copies share one Discogs limit (60 a minute per token, measured: requests from one box show up in the other's `X-Discogs-Ratelimit-Used`), so each slows down when Discogs reports fewer than 5 requests left in the minute, rather than running into 429 answers that cost a minute's wait each. Give it its **own** tunnel and hostname, keep `BASE_URL` at the main public origin (the second hostname is then not indexed, and a failover is only a change of which tunnel the main hostname points to), and on a box with a public address set `HOST_PORT=127.0.0.1:8097`. Seeding it once with a copy of the first box's data volume keeps the Apple Music matches the owner reviewed (`docker cp vinyl:/data -` on one side, `docker cp -a - vinyl:/` into the created but not yet started container on the other).

## Configuration

See [.env.example](.env.example).

| Variable | Meaning |
|---|---|
| `DISCOGS_USER` | Required. Whose collection is shown |
| `DISCOGS_TOKEN` | Optional personal access token of the collection owner: raises the API limit from 25 to 60 requests a minute and lets the site read the private **Sort as** collection field |
| `SYNC_INTERVAL` | How often every release is read again (Go duration, `1h` to `5h`, default `5h`; longer values are cut to `5h`, see above) |
| `BASE_URL` | Public origin: link previews, canonical links, sitemap. A request under any other host name (a second copy's own hostname, the LAN address) gets `X-Robots-Tag: noindex` |
| `HOST_PORT` | Host port for the LAN (default 8097); `127.0.0.1:8097` publishes it on the host's loopback only, for a box with a public address |
| `TZ` | Time zone for dates and logs |
| `VINYL_TAG` | Image tag Compose runs |

## Development

There are no dependencies beyond the Go standard library. CI runs `gofmt`, `go vet`, `go test -race`, a syntax check of the page scripts (`node --check`) and a `linux/arm64` build on every push, and publishes the image on every push to `main` (cross-compiled, not emulated, with the build cache kept between runs).

Static files are cached for a year only when asked for under the running build's `?v=`, which is how the pages link them; any other request (the fonts the stylesheet names) is cached for a day.

```bash
go test ./...
DATA_DIR=./data DISCOGS_USER=<user> go run .
```

### Debugging input

`/?debug=wheel` shows a panel in the top right corner listing every wheel event (time since the previous one, deltaX, deltaY) and every key press with its source; **Copy log** and **Save log** take the whole log. On a test copy started with `DEBUG_LOG=1` the page also posts the log every 2 s to `POST /debug/wheel-log`, which keeps it as `debug-wheel-log.json` in the data directory. Without `DEBUG_LOG` that route does not exist.

## License

No license has been chosen yet for the code. The Jost font in `static/fonts/` (copyright 2020 The Jost Project Authors) is under the SIL Open Font License 1.1 (`static/fonts/Jost-OFL.txt`).
