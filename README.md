# digman

**digman** digs through trusted sources, one slowly and politely, scores what it finds against your categories, and sends you the best matches on Bale with a draft message. You review and apply yourself. digman never applies for you and never pushes sites.

It starts with **job digging**. The engine is built so other kinds of digging (grants, tenders, events, and more) can be added later as separate domains.

## Principles

- **Polite.** One source at a time, long gaps between visits, at least one minute between requests to the same host, `robots.txt` honored, a User-Agent that includes a contact address.
- **APIs and feeds first.** HTML parsing is a last resort and lives in its own module.
- **You decide.** digman suggests. Newly discovered sources wait for your approval.
- **Small and boring.** Go standard library where possible, SQLite for state, YAML for config, no secrets in the repo.

## Architecture

digman has a domain-agnostic core and pluggable domains.

```
core/         scheduler, run log, digest builder, dedup by domain
politeness/   per-host delay, robots.txt cache, backoff on 429 and 5xx
store/        SQLite: items, sources, runs, decisions
notify/       Bale bot client
discover/     weekly source review, writes sources.pending.yaml
domain/jobs/  first domain: job sources, normalization, scoring, templates
```

A **domain** supplies:
- its **sources** (collectors that fetch and normalize items),
- its **categories** (what to match and how to score),
- its **templates** (draft messages for the digest).

The core handles everything else, so adding a domain doesn't touch scheduling, politeness, storage, or notifications.

Each stored item carries a `domain` field, so one database can hold several domains without mixing their results.

## How a cycle works

1. **Crawl.** Sources are visited in a fixed order, one per slot, so a full pass takes most of a day.
2. **Fetch.** Only new content is requested (ETag or If-Modified-Since where supported).
3. **Normalize.** Each collector returns the same item shape: title, source, pay, currency, link, posted date, description, tags.
4. **Deduplicate.** Items are keyed by canonical link and content hash.
5. **Score.** The domain's categories assign a score. Items below `min_score` are dropped.
6. **Digest.** Top items go to your Bale bot with draft messages.
7. **Weekly review.** Discovery proposes new sources. You approve or reject them.

## Repository layout

```
cmd/digman/                  main binary: run, digest, sources, discover, domains
internal/core/               domain-agnostic engine
internal/politeness/         rate limiting, robots.txt, backoff
internal/store/              SQLite storage and migrations
internal/notify/             Bale client
internal/discover/           weekly source review
internal/domain/jobs/        job domain: collectors, scorer, templates
configs/                     *.example.yaml committed; real configs ignored
configs/domains/jobs/        job domain configuration templates
docs/                        design notes
```

## Configuration

Real files are ignored by git. Copy the `*.example.yaml` templates and edit them:

- `configs/config.yaml`: schedule, data paths, Bale token file path, enabled domains
- `configs/domains/jobs/sources.yaml`: job sources, intervals, enabled flags
- `configs/domains/jobs/categories.yaml`: job categories, keywords, weights
- `configs/domains/jobs/templates.yaml`: draft message templates

Secrets (Bale token, any API keys) live in a file readable only by the service user.

## Quick start (once implemented)

```
cp configs/config.example.yaml configs/config.yaml
cp configs/domains/jobs/sources.example.yaml configs/domains/jobs/sources.yaml
cp configs/domains/jobs/categories.example.yaml configs/domains/jobs/categories.yaml
cp configs/domains/jobs/templates.example.yaml configs/domains/jobs/templates.yaml
go build -o digman ./cmd/digman
./digman run               # start the scheduler
./digman digest            # send a digest now
./digman discover          # run the weekly source review now
./digman domains           # list domains and their status
```

## Status

Design phase. See [ROADMAP.md](ROADMAP.md), [CHANGELOG.md](CHANGELOG.md), and [docs/DESIGN.md](docs/DESIGN.md).

## Legal and ethics

Check each source's terms before enabling it. Don't enable sources that forbid automated access. Don't bypass rate limits, CAPTCHAs, or login walls. If a source asks you to stop, disable it.
