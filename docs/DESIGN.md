# Design

## Goal
Find the most relevant items from a short list of trusted sources, slowly and politely, and deliver them as a digest the owner can act on. The owner applies manually.

## Non-goals (for now)
- Automatic applications or messages to employers
- Crawling at scale or following links across many sites
- Bypassing blocks, CAPTCHAs, or logins
- A public web service

## Core concepts

**Domain.** A category of digging, such as jobs. Each domain implements the same interface:

```go
type Domain interface {
    Name() string                          // "jobs"
    Sources() []Source                     // configured collectors
    Categories() []Category                // scoring rules
    Score(item Item) (float64, []string)   // score and matched tags
    Template(item Item) (string, error)    // draft message for the digest
}
```

**Source.** One place to dig. Has a method (`api`, `feed`, `html`), a URL, a slot in the daily cycle, and a minimum interval. Collectors implement:

```go
type Collector interface {
    Fetch(ctx context.Context, src Source) ([]Item, error)
}
```

**Item.** The normalized record every domain produces: domain, source, title, link, pay, currency, posted, description, tags, and a content hash.

**Slot.** A position in the daily crawl order. The scheduler visits one source per slot and never runs two sources in parallel.

## Politeness rules
1. One source per slot, never in parallel.
2. Minimum 60 seconds between any two requests to the same host.
3. Respect `robots.txt`, cache it for 24 hours.
4. Back off on 429 and 5xx, doubling the wait up to 6 hours, then disable the source after repeated failures.
5. Identify with a User-Agent that includes a contact address.
6. Prefer API or feed, then HTML.

## Storage
SQLite with four tables:
- `items(id, domain, source, link_hash, content_hash, title, first_seen, last_seen, score, status)`
- `sources(name, domain, method, url, enabled, last_visit, last_status, failures)`
- `runs(id, source, started, finished, status, new_items, error)`
- `decisions(item_id, action, at)` for applied, ignored, and saved items

## Discovery
Weekly, the discovery job reads the seed list in each domain and links found on known sources. Candidates go to `sources.pending.yaml` with a reason and a score. The owner approves or rejects each one with `digman sources approve|reject`.

## Adding a new domain later
1. Create `internal/domain/<name>/` implementing the `Domain` interface.
2. Add `configs/domains/<name>/` with sources, categories, and templates.
3. Enable it in `config.yaml`.
No changes to the core are expected. If one is needed, record it in the changelog as a core change.

## Open questions
- Whether to store item descriptions in full or truncated (privacy and size).
- Whether an optional LLM ranking step is worth its cost.
- Bale message length limits for digests, which decide the batch size.
