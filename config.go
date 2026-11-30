package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type Config struct {
	Listen  string
	DataDir string
	// DiscogsUser is whose collection is shown.
	DiscogsUser string
	// DiscogsToken is the owner's optional personal access token. It raises
	// the API limit from 25 to 60 requests a minute and lets the site read the
	// owner's private "Sort as" and "Apple Music" collection fields.
	DiscogsToken string
	// SyncEvery is how often every release is read again (details and
	// cover); maxSyncEvery at most, see there.
	SyncEvery time.Duration
	// BaseURL is the public origin, used for absolute links in link previews.
	BaseURL string
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func loadConfig() (Config, error) {
	c := Config{
		Listen:       env("LISTEN_ADDR", ":8097"),
		DataDir:      env("DATA_DIR", "./data"),
		DiscogsUser:  env("DISCOGS_USER", ""),
		DiscogsToken: env("DISCOGS_TOKEN", ""),
		BaseURL:      strings.TrimRight(env("BASE_URL", ""), "/"),
	}
	if c.DiscogsUser == "" {
		return c, errors.New("DISCOGS_USER is not set")
	}
	d, err := time.ParseDuration(env("SYNC_INTERVAL", defaultSyncEvery.String()))
	if err != nil || d < time.Hour {
		return c, fmt.Errorf("SYNC_INTERVAL must be a duration of at least 1h, e.g. 5h")
	}
	if d > maxSyncEvery {
		log.Printf("SYNC_INTERVAL %s is longer than Discogs allows (data at most 6 h old); using %s", d, maxSyncEvery)
		d = maxSyncEvery
	}
	c.SyncEvery = d
	return c, nil
}

// Discogs' API Terms of Use (version of 2025-05-27): "You may not display in
// any format or to any audience the Content if it is more than six (6) hours
// older than the information on Our online properties". A full refresh takes
// about 6 minutes with the token and FullSyncAt is written at its end, so a
// 5 h interval keeps every page under 6 h old.
const (
	defaultSyncEvery = 5 * time.Hour
	maxSyncEvery     = 5 * time.Hour
)
