# Roadmap

Pace: unhurried. Each phase should be finished and used before the next starts.

## Phase 0: Setup (days 1–2)
- [ ] Create GitHub repo `digman` (choose license, match netvault)
- [ ] Set Go module path to `github.com/YOUR_USER/digman`
- [ ] Commit this skeleton
- [ ] Create Bale bot `digmanbot`, store token in a service-user-only file
- [ ] Reserve domain `digman.ir` (confirm registration eligibility first)
- [ ] Choose the service user and data directory on the server

## Phase 1: Core engine (days 3–6)
- [ ] `Domain`, `Source`, `Collector`, and `Item` types in `internal/core`
- [ ] SQLite store with migrations for `items`, `sources`, `runs`, `decisions`
- [ ] Politeness package: per-host delay, robots.txt cache, backoff
- [ ] Scheduler: one source per slot, each visit logged in `runs`
- [ ] `digman sources` command: state, last visit, last error, next slot
- [ ] Tests: dedup, politeness timing, slot ordering

## Phase 2: Jobs domain, first source (days 7–9)
- [ ] Jobs `Domain` implementation and scorer driven by `categories.yaml`
- [ ] Stacker News jobs collector (look for structured data first)
- [ ] Draft templates per category in `templates.yaml`
- [ ] Bale notifier: one digest per run, at most 10 items
- [ ] Run for one week, record false positives and misses

## Phase 3: More job sources and discovery (days 10–16)
- [ ] GitHub bounty and "help wanted" collector via the GitHub API
- [ ] Geyser collector (verify a data source first)
- [ ] Nostr collector: read-only, rate-limited, few relays
- [ ] Weekly `digman discover`, writing `sources.pending.yaml`
- [ ] `digman sources approve|reject <name>`
- [ ] Source health: disable after repeated failures and notify the owner

## Phase 4: Quality (weeks 3–4)
- [ ] Tune categories from real false positives and misses
- [ ] Digest deduplication across sources
- [ ] Run report: sources visited, new items, errors
- [ ] Optional LLM ranking for the top items, off by default, cost-capped

## Phase 5: Platform (after v0.1 is stable)
- [ ] Mark items applied, ignored, or saved from Bale (`decisions` table)
- [ ] Second domain, chosen after jobs works well (candidates: grants, tenders, events)
- [ ] Domain plugin documentation and an example domain

## Done criteria for v0.1
- Runs unattended for 7 days without manual intervention
- Never exceeds one request per host per minute
- Sends at most one digest per scheduled slot
- Every source visit is logged with status and duration
- Only the jobs domain is enabled, and the core has no job-specific code
