// Package core holds the domain-agnostic types shared by every domain.
// Nothing in this package may refer to jobs, crypto, or any specific site.
package core

import (
	"context"
	"time"
)

// Item is the normalized record every domain produces.
type Item struct {
	Domain      string    // e.g. "jobs"
	Source      string    // source name from the domain's sources.yaml
	Title       string
	Link        string    // canonical URL, used for deduplication
	Pay         string    // raw pay text as published, may be empty
	Currency    string    // normalized: "BTC", "SATS", "USDT", "FIAT:USD", or empty
	Posted      time.Time // zero if unknown
	Description string
	Tags        []string
}

// Source describes one place to dig.
type Source struct {
	Name             string
	Domain           string
	Method           string // "api", "feed", or "html"
	URL              string
	Slot             int           // position in the daily cycle, lower first
	Interval         time.Duration // minimum time between visits
	Enabled          bool
	Verified         bool // URL and terms confirmed by the owner
}

// Collector fetches items from one source. Implementations must not
// send requests directly; they must go through the politeness limiter.
type Collector interface {
	Fetch(ctx context.Context, src Source) ([]Item, error)
}

// Category is one scoring rule inside a domain.
type Category struct {
	Name     string
	Weight   int // 1-10
	Keywords []string
}

// Domain is a category of digging, such as jobs.
type Domain interface {
	Name() string
	Sources() []Source
	Collectors() map[string]Collector // keyed by source name
	Categories() []Category
	Score(item Item) (score float64, matched []string)
	Template(item Item) (string, error)
}