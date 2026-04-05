# Go Payment — Implementation Plan

> Closed-loop offline NFC payment pilot → national rail. 4-person team. 34 weeks to pilot launch.

This plan breaks PLANNING.md into actionable sprints with explicit deliverables, acceptance criteria, dependencies, and team assignments. Every sprint produces a working, testable artifact.

---

## Team Roles (4 Engineers)

| Role | ID | Primary Domain | Secondary |
|------|----|---------------|-----------|
| **Backend Lead** | BE | Go server, float ledger, settlement, compliance | DB migrations, API design |
| **Card/Crypto Engineer** | CE | DESFire protocol, key hierarchy, provisioning tool, HSM | Go `pkg/desfire`, crypto helpers |
| **POS Engineer** | PE | Kotlin Android app, NFC, offline queue, sync engine | POS UX, device attestation |
| **Fullstack Engineer** | FS | Next.js admin dashboard, API integration, reporting | React Native companion app (Phase 3) |

All engineers share: code review, testing, deployment, documentation.

---

## Dependencies & Critical Path

```
                            ┌─────────────────────────┐
                            │  NRB Legal Consultation  │ ← START IMMEDIATELY (parallel to all tech)
                            └─────────────────────────┘

Week 1 ─────────────────────────────────────────────────────── Week 6: FOUNDATION
   │
   ├── Go skeleton + DB schema + Float ledger ──┐
   │                                             │
   ├── DESFire card protocol + Provisioning ─────┤─── All must complete before Phase 1
   │                                             │
   ├── POS scaffold + NFC communication ─────────┘
   │
   └── Admin dashboard scaffold (parallel, no blockers)

Week 7 ─────────────────────────────────────────────────────── Week 14: CORE TRANSACTIONS
   │
   ├── Card ↔ POS mutual auth ──→ Debit flow ──→ Transaction MAC
   │                                                    │
   ├── Sync engine (POS → Server) ─────────────────────┤─── Settlement depends on sync
   │                                                    │
   └── Agent top-up flow ──→ Settlement window ─────────┘

Week 15 ────────────────────────────────────────────────────── Week 20: CONCESSIONS
   │
   └── Card types ──→ Concession rules engine ──→ Admin management

Week 21 ────────────────────────────────────────────────────── Week 28: COMPANION APP + HARDENING
   │
   ├── React Native app (parallel)
   └── Monitoring + Offline accumulator + Redis

Week 29 ────────────────────────────────────────────────────── Week 34: SETTLEMENT & REPORTING
   │
   └── Bank integration ──→ NRB reports ──→ Fraud engine ──→ PILOT LAUNCH
```

**Critical path:** Float ledger → Card provisioning → POS ↔ Card auth → Debit flow → Sync → Settlement → Pilot.

Any delay on the critical path delays the pilot. Concessions, admin dashboard, and companion app are parallel tracks and do not block core transaction capability.

---

## Phase 0: Foundation (Weeks 1–6)

### Sprint 0.1 — Project Bootstrap & Legal (Weeks 1–2)

**Goal:** Repository structure, CI pipeline, development environment, and legal process started.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Initialize Go module, directory structure per PLANNING.md repo layout | BE | `go.mod`, `cmd/`, `internal/`, `pkg/`, `api/`, `migrations/` |
| Docker Compose: PostgreSQL 16 + SoftHSM2 + Nginx | BE | `deployments/docker-compose.yml` working locally |
| CI pipeline (GitHub Actions or Gitea + Drone): lint, test, build | BE | Green pipeline on first commit |
| PostgreSQL migration tooling (golang-migrate or goose) | BE | `migrations/` with up/down support |
| Admin dashboard scaffold (Next.js 15 + shadcn/ui + Tailwind) | FS | `web/admin/` with skeleton layout, auth stub |
| POS project scaffold (Kotlin + Jetpack Compose, Android 8+) | PE | `pos/` compiles and runs on emulator |
| Order DESFire EV2/EV3 sample cards + ACR122U NFC reader | CE | Hardware ordered, delivery tracked |
| SoftHSM2 setup + basic key generation script | CE | `scripts/hsm-init.sh`, PKCS#11 verified |
| **NRB license pre-consultation** — engage legal counsel | ALL | Meeting scheduled, initial brief prepared |

**Acceptance Criteria:**
- [ ] `docker compose up` starts PostgreSQL + SoftHSM2
- [ ] Go binary compiles and starts HTTP server (health endpoint)
- [ ] POS app launches on Android emulator with NFC stub
- [ ] Admin dashboard loads in browser with login page
- [ ] CI pipeline runs: lint → test → build → pass
- [ ] NRB consultation meeting scheduled within 2 weeks

**Risks:**
- DESFire card delivery (Nepal customs): order from 2+ suppliers, keep 2-week buffer
- SoftHSM2 build issues on macOS: fallback to Docker container with SoftHSM2 pre-installed

---

### Sprint 0.2 — Float Ledger & Database (Weeks 3–4)

**Goal:** Double-entry float ledger is the accounting backbone. Build it first, test it exhaustively.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Create all DB migrations in dependency order: float_accounts → float_ledger_entries → cards → card_types → merchants → terminals → agents → transactions → concession_rules → blacklist → merchant_receivables → settlements → compliance_snapshots → nrb_reports → audit_log → jobs | BE | All migrations run cleanly up and down |
| Float ledger service (`internal/float/`) | BE | Create/read float accounts, post ledger entries |
| Double-entry posting with idempotency | BE | `PostEntry(debit, credit, amount, idempotency_key)` — atomic, deduplicated |
| Float invariant checker | BE | `CheckInvariant()` → asserts `SUM(card_balances) = system_reserve` |
| Clearing account flow (deposit → clearing → confirmed) | BE | Agent deposit lifecycle through clearing |
| Agent management API (`internal/agent/`) | BE | CRUD agents, link to float accounts |
| Merchant management API (`internal/merchant/`) | FS | CRUD merchants, link to settlement bank |
| Card types seed data | CE | Student, Senior, General card types with limits |
| PostgreSQL job queue (`internal/jobs/`) | BE | Enqueue/dequeue/retry with visibility timeout |

**Acceptance Criteria:**
- [ ] Ledger entry: debit agent, credit system_reserve → both balances update atomically
- [ ] Duplicate idempotency_key → rejected (no double-posting)
- [ ] Clearing flow: agent deposit → clearing → confirmed → agent balance increases
- [ ] Invariant check passes after 100 random top-up/purchase operations
- [ ] Invariant check **fails** when balance is manually tampered (negative test)
- [ ] Job queue: enqueue → pick up → complete/fail with retries
- [ ] All migrations roll back cleanly

**Tests (minimum):**
```
float/ledger_test.go:
  - TestPostEntry_DebitCredit_BalancesUpdate
  - TestPostEntry_DuplicateIdempotencyKey_Rejected
  - TestPostEntry_InsufficientBalance_Rejected
  - TestClearingFlow_DepositToConfirm
  - TestInvariantCheck_Balanced
  - TestInvariantCheck_Tampered_Fails
  - TestConcurrentPostEntry_NoRace (run with -race)
```

---

### Sprint 0.3 — Card Provisioning & NFC Protocol (Weeks 5–6)

**Goal:** Provision real DESFire cards with correct data structure, diversified keys, and hardware-enforced limits.

| Task | Owner | Deliverable |
|------|-------|-------------|
| DESFire protocol library (`pkg/desfire/`) | CE | Go library: select app, authenticate, read/write value files, read counters |
| AN10922 key diversification implementation | CE | `DiversifyKey(master, card_uid) → per_card_key` |
| Card provisioning tool (`cmd/cardtool/`) | CE | CLI: create app 0x475059, write files 0–3, set hardware limits, diversify keys |
| Card data structure: File 0 (metadata), File 1 (balance value file), File 2 (cyclic txn log), File 3 (blacklist version) | CE | Matches PLANNING.md spec exactly |
| Hardware-enforced value file limits (upper balance, lower bound, max debit per txn) | CE | Limits verified: cannot exceed via direct APDU |
| Provisioning audit log (DB table + CLI logging) | CE | `card_provisioning_log` table populated on every provision |
| Batch provisioning with random sample read-back verification | CE | Provision 10 cards → verify 3 random → all pass |
| POS NFC communication with DESFire cards | PE | POS reads card metadata, balance, counter from real card |
| POS ↔ DESFire mutual authentication (AES-128) | PE | Kotlin implementation of DESFire auth using diversified key |

**Acceptance Criteria:**
- [ ] `cardtool provision --type=student --batch=TEST001` → card provisioned with correct files
- [ ] Card balance readable via NFC reader, matches provisioned value
- [ ] Hardware limits enforced: attempt to debit more than max → card rejects
- [ ] Key diversification: two cards get different keys from same master
- [ ] POS app reads real card: UID, type, balance, counter displayed
- [ ] POS mutual auth succeeds with provisioned card
- [ ] Provisioning log entry exists for every provisioned card

**Risks:**
- DESFire cards not delivered yet: use DESFire emulator (available on GitHub) for protocol development. Switch to real cards when hardware arrives.
- DESFire protocol edge cases: budget extra time for APDU debugging. Get the NXP AN10922 application note.

---

## Phase 1: Core Offline Transactions (Weeks 7–14)

### Sprint 1.1 — Offline Debit Transaction (Weeks 7–8)

**Goal:** A card can pay a merchant offline. The complete debit flow works end-to-end on real hardware.

| Task | Owner | Deliverable |
|------|-------|-------------|
| POS debit flow: authenticate → read counter → debit → verify counter+1 → store | PE | Full counter-aware debit protocol |
| Transaction MAC generation (AES-CMAC with MAC_MASTER_KEY hierarchy) | CE | MAC computed per txn, stored in card cyclic log and POS ledger |
| POS local transaction ledger (Room DB) | PE | Offline storage: card_uid, amount, counter, mac, timestamp |
| POS power-loss recovery protocol | PE | On startup: compare local last counter vs card counter → detect phantom/uncommitted txns |
| Transaction counter as first-class field | PE + BE | Counter stored, validated, and queryable everywhere |
| POS concession placeholder (fixed 0% discount, no rules engine yet) | PE | Discount field in txn record, always 0 for now |

**Acceptance Criteria:**
- [ ] Tap card on POS → balance decreases by exact amount
- [ ] Card counter increments by 1 per successful debit
- [ ] POS local ledger contains: card_uid, amount, counter=N+1, mac, timestamp
- [ ] MAC verifiable by server using MAC_MASTER_KEY + card_uid
- [ ] Power-loss test: kill POS during debit → restart → POS detects incomplete txn via counter mismatch
- [ ] 50 consecutive debits: all counters sequential, all MACs valid, all balances correct

---

### Sprint 1.2 — Device Binding & Sync Engine (Weeks 9–10)

**Goal:** POS terminals register securely, and transactions sync to the server with attestation.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Terminal registration API (`internal/terminal/`) | BE | Register terminal with device_id, attestation_cert, merchant link |
| POS device binding (hardware-backed keystore, StrongBox) | PE | Generate device key at registration, store in hardware keystore |
| Key attestation at registration | PE + BE | POS sends attestation cert → server validates certificate chain |
| Sync protocol: POS → Server batch upload (signed with device key) | PE + BE | Batch of txns signed, uploaded, verified, stored |
| Server-side attestation validation on sync | BE | Every sync request: validate attestation token, app version, device fingerprint |
| Transaction deduplication by card_uid + card_counter | BE | Duplicate counter for same card → rejected |
| Transaction status tracking (PENDING_SYNC → SYNCED) | BE | Status updated on successful sync |
| Merchant receivables update (only SYNCED txns count) | BE | `merchant_receivables.total_synced_amount` updated on sync |
| Sync status UI on POS | PE | Show: X unsynced txns, last sync time, sync-now button |

**Acceptance Criteria:**
- [ ] New POS registers: device key generated, attestation verified, terminal record created
- [ ] 100 offline txns → POS syncs → all 100 appear on server as SYNCED
- [ ] Re-sync same batch → duplicates rejected (idempotent)
- [ ] Tampered attestation → sync rejected, terminal flagged
- [ ] Merchant receivables reflect only SYNCED transaction amounts
- [ ] Sync works on 2G speed (test with network throttling)

---

### Sprint 1.3 — Agent Top-Up & Blacklist (Weeks 11–12)

**Goal:** Agents can load cards, and blacklisted cards are rejected at POS.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Agent top-up flow: agent authenticates → POS credits card → float ledger updated | CE + PE | Card balance increases, agent float decreases |
| Top-up via POS app (agent mode) | PE | POS app mode switch: merchant mode / agent mode |
| Float ledger integration: top-up creates debit(agent) + credit(system_reserve) | BE | Ledger entries created atomically on sync |
| Agent balance display on POS | PE | Agent sees current float balance before loading |
| Card blacklist API (`POST /blacklist`, `GET /blacklist/version`) | BE | Blacklist CRUD + versioned list for POS download |
| POS blacklist download and enforcement | PE | On sync: download latest blacklist. On tap: check card UID against local blacklist before auth. |
| Blacklist version tracking on card (File 3) | CE + PE | POS writes latest blacklist version to card after check |
| Admin dashboard: card management (list, view, blacklist) | FS | Cards table with search, status, blacklist action |
| Admin dashboard: agent management (list, view, balance) | FS | Agents table with float balance, top-up history |

**Acceptance Criteria:**
- [ ] Agent tops up card: card balance +X, agent float -X, ledger balanced
- [ ] Top-up with insufficient agent float → rejected
- [ ] Blacklisted card tapped on POS → transaction rejected, message displayed
- [ ] Blacklist synced: card blacklisted on server → next POS sync → POS has updated list → card rejected
- [ ] Admin can view all cards, filter by status, blacklist a card
- [ ] Admin can view agent balances, top-up history

---

### Sprint 1.4 — Settlement & End-to-End (Weeks 13–14)

**Goal:** Daily settlement runs. Full transaction lifecycle works: top-up → pay → sync → settle.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Daily settlement job (`internal/settlement/`) | BE | Batch job: calculate per-merchant settlement from SYNCED txns in period |
| Settlement window: configurable daily cutoff time | BE | Config: settlement runs at e.g., 23:59 for previous 24h |
| Settlement approval workflow (auto or manual) | BE | Settlement records created as PENDING → APPROVED (manual for pilot) |
| Merchant settlement API (view pending, history) | BE | Merchants can query their settlement status |
| Float invariant check as scheduled job (daily) | BE | Job runs after settlement, checks invariant, creates compliance_snapshot |
| Compliance snapshot table populated | BE | Daily row: total_card_balance, system_reserve, escrow_balance, difference, status |
| Admin dashboard: settlement management | FS | View pending settlements, approve, view history |
| Admin dashboard: compliance dashboard | FS | Float invariant status, alert history, compliance snapshots |
| **End-to-end integration test** | ALL | Full flow: provision card → top-up → purchase → sync → settle |
| Audit log for all state-changing operations | BE | audit_log entries for: card provision, top-up, blacklist, settlement approval |

**Acceptance Criteria:**
- [ ] E2E test passes: provision → top-up (agent float -X, card +X) → 5 purchases → POS sync → server has 5 SYNCED txns → settlement calculates correct merchant payout → invariant check passes
- [ ] Settlement only includes SYNCED transactions (unsynced excluded)
- [ ] No sync in 30 days → terminal flagged, admin notified
- [ ] Compliance snapshot: difference = 0 after clean settlement cycle
- [ ] Audit log has entries for every mutation
- [ ] Admin can view and approve settlements
- [ ] Admin sees compliance dashboard with invariant status

---

## Phase 2: Concessions & Card Types (Weeks 15–20)

### Sprint 2.1 — Concession Rules Engine (Weeks 15–17)

**Goal:** Different card types get different discounts at different merchant categories.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Concession rules engine (`internal/concession/`) | BE | Evaluate: (card_type, merchant_category) → discount_type + discount_value |
| Concession rules API (CRUD) | BE | Admin can create/update/delete rules |
| POS concession application | PE | POS reads card type → queries local concession rules → applies discount → shows user original + discounted price |
| POS concession rules sync (download rules on sync) | PE | Rules cached locally, refreshed on sync |
| Admin dashboard: concession rules management | FS | Table of rules, create/edit/delete, preview by card type |
| Student card issuance workflow | FS + CE | Admin issues student card: verify student ID → provision card with type=student |
| Senior citizen card issuance workflow | FS + CE | Admin issues senior card: verify ID → provision card with type=senior |

**Acceptance Criteria:**
- [ ] Student card at transport merchant → 20% discount applied (configurable)
- [ ] Same card at retail merchant → 0% discount (no rule matches)
- [ ] Senior card at transport → 50% discount
- [ ] General card → no discount anywhere
- [ ] Admin changes discount from 20% to 25% → POS syncs → next txn uses 25%
- [ ] Card type visible on POS screen during transaction
- [ ] Discount amount logged in transaction record

---

### Sprint 2.2 — Reporting & NRB Compliance (Weeks 18–20)

**Goal:** First compliance reports generated. System is auditable.

| Task | Owner | Deliverable |
|------|-------|-------------|
| NRB compliance report generator (`internal/compliance/`) | BE | Generate: transaction volumes, float positions, card issuance stats |
| Report types: daily summary, monthly aggregate, float position | BE | `nrb_reports` table populated with structured JSON |
| NRB report export (CSV, PDF) | FS | Download reports from admin dashboard |
| Admin dashboard: reporting section | FS | Date picker, report type selector, generate + download |
| Reconciliation automation (daily invariant check with clearing) | BE | Scheduled job: check invariant including clearing account → alert on mismatch |
| Merchant dashboard (basic) | FS | Merchant login → see: total sales, synced vs unsynced, settlement history |
| Transaction analytics (volume, value, by merchant, by card type) | BE + FS | API endpoints + admin dashboard charts |
| Agent credit alerts (low balance, clearing delays > 48h) | BE | Job checks agent balances, clearing age → sends alerts (email/SMS stub) |

**Acceptance Criteria:**
- [ ] Daily NRB report generated with: total txn count, total value, active cards, active merchants, float position
- [ ] Monthly aggregate matches sum of dailies (consistency check)
- [ ] Report downloadable as CSV
- [ ] Admin sees real-time float position: system_reserve, escrow, clearing, difference
- [ ] Clearing items > 48h → alert visible in admin dashboard
- [ ] Merchant can log in and see their settlement history
- [ ] Agent low-balance alert fires when float < configurable threshold

---

## Phase 3: Companion App & Hardening (Weeks 21–28)

### Sprint 3.1 — React Native Companion App (Weeks 21–24)

**Goal:** Users with Android phones can check balance and history via NFC tap.

| Task | Owner | Deliverable |
|------|-------|-------------|
| React Native (Expo) project scaffold | FS | `app/` directory, compiles and runs on Android emulator |
| NFC card reading (Android only, read-only) | FS | Tap card → read: balance, card type, last 10 txns from cyclic log |
| Balance display screen | FS | Show card balance, card type, card UID (last 4 chars) |
| Transaction history from card | FS | Last 10 transactions read from card cyclic log (offline) |
| Transaction history from server (when online) | FS | Full history fetched from server API when connected |
| Nearest top-up agent map | FS | Map view with agent locations (from server) |
| App authentication (optional PIN/biometric) | FS | App-level auth, not card-level |

**Acceptance Criteria:**
- [ ] Tap card on Android phone → balance displayed within 2 seconds
- [ ] Transaction history shows last 10 txns (from card, offline)
- [ ] When online: full history loaded from server
- [ ] Agent map shows locations with distance
- [ ] App works fully offline for card reading (no server needed for balance check)

---

### Sprint 3.2 — Infrastructure Hardening (Weeks 25–28)

**Goal:** Production-ready monitoring, caching, and card-side cumulative limit.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Redis integration (blacklist hot-path cache, session cache) | BE | Blacklist lookup: Redis first → PostgreSQL fallback |
| Prometheus metrics (txn volume, sync latency, float position, job queue depth) | BE | `/metrics` endpoint with key gauges and counters |
| Grafana dashboards (operations, float, compliance) | BE | 3 dashboards: ops overview, float health, compliance status |
| Structured logging audit (ensure all services use consistent structured logs) | BE | JSON logs with correlation IDs, no PII in plain text |
| Offline debit accumulator (card File 4) | CE | Cumulative offline debit tracked on card, reset on sync-ack |
| POS accumulator read/write | PE | POS reads accumulator, blocks txn if over threshold, writes sync-ack |
| Load testing: 100 concurrent POS syncs | BE + PE | Sync 100 POS devices simultaneously, measure latency, find bottlenecks |
| Security audit (OWASP Top 10 review of all API endpoints) | ALL | Fix any findings before pilot |

**Acceptance Criteria:**
- [ ] Blacklist lookup < 5ms (Redis cache hit)
- [ ] Grafana shows real-time: txn/minute, sync success rate, float balance, clearing age
- [ ] Alert fires if float invariant difference > NPR 1,000
- [ ] Offline accumulator: card with NPR 15,000+ unsynced debit → next debit rejected until sync-ack
- [ ] 100 concurrent syncs complete within 60 seconds
- [ ] Zero OWASP Top 10 critical findings

---

## Phase 4: Settlement & Reporting (Weeks 29–34)

### Sprint 4.1 — Bank Integration & Fraud Detection (Weeks 29–31)

**Goal:** Automated settlement with bank. Fraud patterns detected.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Bank settlement integration (file-based or API, depends on bank partner) | BE | Settlement file generated → sent to bank (SFTP or API) → confirmation received |
| Settlement status tracking (PENDING → APPROVED → PAID) | BE | Full lifecycle tracked, admin visibility |
| Fraud detection rules engine (`internal/fraud/`) | BE | Rules: counter gaps, sync frequency anomalies, velocity checks |
| Counter gap detection | BE | Card counter jumps N → flag transactions in gap range |
| Sync frequency anomaly detection | BE | Terminal sync patterns: sudden change → alert |
| Fraud alerts on admin dashboard | FS | Fraud alerts table, severity, link to affected entities |
| Agent credit management and reconciliation | BE | Agent balance reconciliation with bank deposits (via clearing account) |

**Acceptance Criteria:**
- [ ] Settlement file generated for daily period, correct amounts
- [ ] Bank confirms payment → settlement status = PAID
- [ ] Counter gap of 5 on a card → fraud alert created
- [ ] Terminal that synced daily now silent for 14 days → anomaly alert
- [ ] Admin sees fraud alerts with severity and investigation links
- [ ] Agent deposit flows through clearing → confirmed → available in float

---

### Sprint 4.2 — Pilot Preparation (Weeks 32–34)

**Goal:** Everything works for 50–100 users, 5–10 merchants, 2–3 agents. Ready to launch.

| Task | Owner | Deliverable |
|------|-------|-------------|
| Pilot environment deployment (Hetzner VPS or Nepal DC) | BE | Production Docker Compose on VPS with HTTPS, backups |
| Nginx + Let's Encrypt SSL | BE | HTTPS for all endpoints |
| Database backups (automated daily, off-site) | BE | Backup script + cron, tested restore procedure |
| YubiHSM2 procurement and ROOT_MASTER_KEY ceremony | CE | HSM initialized, master key generated, key ceremony documented |
| Provision pilot card batch (100 cards: 40 student, 30 general, 20 senior, 10 test) | CE | Cards provisioned, verified, logged |
| Merchant onboarding kit (POS setup guide, merchant contract template) | PE + FS | PDF guide + contract template |
| Agent onboarding kit (agent registration, float management guide) | FS | PDF guide + registration checklist |
| End-to-end pilot test with real hardware | ALL | Full cycle: provision → distribute → top-up → pay → sync → settle |
| POS app production build + distribution (APK signing) | PE | Signed APK, installable on merchant devices |
| Admin training documentation | FS | Admin user guide for dashboard operations |
| Monitoring alert channels (Slack/SMS/email) | BE | Alerts routed to operations team |
| Incident response runbook | ALL | Runbook: float mismatch, terminal compromise, card compromise, HSM failure |

**Acceptance Criteria:**
- [ ] Production server accessible over HTTPS
- [ ] Daily backup runs and restore tested
- [ ] YubiHSM2 operational, ROOT_MASTER_KEY generated with ceremony log
- [ ] 100 cards provisioned and verified
- [ ] 5 merchant POS devices set up and syncing
- [ ] 2 agents registered with float loaded
- [ ] End-to-end test: real card → real POS → real server → real settlement
- [ ] Monitoring alerts fire correctly (test with synthetic anomaly)
- [ ] Incident response runbook reviewed by all team members

---

## Phase 5: Scale & Harden (Weeks 35+)

Phase 5 is ongoing. Order of tasks depends on pilot learnings.

| Task | Trigger | Owner |
|------|---------|-------|
| Load test: 10K concurrent POS syncs | Pilot grows beyond 500 terminals | BE |
| PostgreSQL read replicas | DB CPU > 70% sustained | BE |
| NATS integration (replace PG job queue) | >5K active POS, >100 syncs/min | BE |
| Kubernetes migration | Single server becomes bottleneck | BE |
| Card lifecycle management (renewal, expiry, balance transfer) | Cards approaching 2-year expiry | CE |
| iOS companion app (NFC read support) | User demand for iPhone support | FS |
| NPN (Nepal Payment Network) integration | Regulatory requirement or strategic decision | BE + CE |
| Multi-municipality expansion | Pilot success, regulatory approval | ALL |
| Disaster recovery deployment (secondary DC) | Going beyond pilot scale | BE |

---

## Sprint Gantt (Simplified)

```
Week:  1  2  3  4  5  6  7  8  9  10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34
       ├──────────────────┤
BE:    │ S0.1 │ S0.2     │ S0.3    │ S1.1    │ S1.2    │ S1.3    │ S1.4    │ S2.1         │ S2.2      │ S3.2         │ S4.1      │ S4.2      │
       ├──────────────────┤
CE:    │ S0.1 │          │ S0.3    │ S1.1    │         │ S1.3    │         │ S2.1         │           │ S3.2         │           │ S4.2      │
       ├──────────────────┤
PE:    │ S0.1 │          │ S0.3    │ S1.1    │ S1.2    │ S1.3    │ S1.4    │ S2.1         │           │ S3.2         │           │ S4.2      │
       ├──────────────────┤
FS:    │ S0.1 │ S0.2     │         │         │         │ S1.3    │ S1.4    │ S2.1         │ S2.2      │ S3.1              │ S4.1      │ S4.2      │
       ├──────────────────┤
LEGAL: │ NRB consultation ─────────────────────────────────────────────────────────────── ongoing ──────────────────────────────────────────────│
```

---

## Milestone Checkpoints

| Milestone | Week | Gate Criteria |
|-----------|------|---------------|
| **M0: Foundation Complete** | 6 | Go server running, float ledger tested, first card provisioned, POS reads card |
| **M1: First Offline Payment** | 8 | Card debited via POS, counter incremented, MAC valid, entirely offline |
| **M2: First Sync** | 10 | POS syncs 100 txns to server, all deduplicated, merchant receivables updated |
| **M3: First Settlement** | 14 | Full cycle: top-up → pay → sync → settle. Float invariant holds. |
| **M4: Concessions Working** | 17 | Student card gets discount at transport merchant via POS |
| **M5: NRB Report Generated** | 20 | First compliance report exported from admin dashboard |
| **M6: Companion App Live** | 24 | Android user taps card → sees balance and history |
| **M7: Production Hardened** | 28 | Monitoring live, load tested, security audited, accumulator working |
| **M8: Pilot Launch** | 34 | 100 cards in hands, 5 merchants live, 2 agents operating, settlement flowing |

---

## Risk Register

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| DESFire card delivery delays (Nepal customs) | High | High | Order from 2+ suppliers, keep 4-week buffer. Use emulator until hardware arrives. |
| NRB license process takes > 6 months | Medium | Critical | Start legal consultation Week 1. Pilot under regulatory sandbox if available. |
| DESFire protocol debugging (APDU edge cases) | High | Medium | Budget 2 extra weeks in Phase 0. Get NXP AN10922 app note. Join DESFire developer forums. |
| Bank partner unwilling at pilot scale | Medium | High | Start conversations early. Offer pilot as proof-of-concept with minimal bank involvement. |
| POS hardware variation (NFC chipset differences across Android devices) | Medium | Medium | Test on 5+ device models. Maintain compatibility matrix. Restrict to known-good models for pilot. |
| SoftHSM2 → YubiHSM2 migration issues | Low | Medium | Use PKCS#11 interface consistently. Test YubiHSM2 early (Week 20+). |
| Team member unavailable (illness, departure) | Low | High | Document everything. Pair program on critical sections. No single-person knowledge silos on float ledger or card provisioning. |
| Float accounting bug → regulatory exposure | Low | Critical | Extensive property-based testing on float ledger. Daily invariant checks from day one. External audit of accounting logic before pilot. |

---

## Definition of Done (All Sprints)

Every task must meet:

1. **Code reviewed** by at least one other team member
2. **Unit tests** for business logic (> 80% coverage on critical paths: float, crypto, sync)
3. **Integration test** for any flow spanning multiple services
4. **Migration tested** (up and down)
5. **No lint errors**, no compiler warnings
6. **API documented** (OpenAPI spec updated for new endpoints)
7. **Deployment tested** (`docker compose up` works with new changes)
8. **Audit log** entries created for all state-changing operations

---

## Development Workflow

```
main ← protected, deploy-on-merge
  └── feature/SPRINT-TASK ← short-lived branches
       └── PR → review → CI green → merge
```

- **Branch naming:** `feature/0.2-float-ledger`, `fix/1.1-counter-race`
- **Commit convention:** `feat(float): add clearing account flow` / `fix(pos): handle NFC timeout`
- **CI pipeline:** lint → test → build → (on main) deploy to staging
- **Staging environment:** Docker Compose on dev server, mirrors production
- **Release tagging:** `v0.1.0` (Phase 0 complete), `v0.2.0` (Phase 1), etc.

---

## What This Plan Does NOT Cover

These are explicitly deferred and will be planned separately:

- iOS companion app (Phase 5+)
- Multi-currency support
- International card interoperability
- Savings/lending features
- Third-party API marketplace
- White-label platform for other countries

---

## Next Actions (Start Today)

1. **Legal:** Contact NRB-experienced legal counsel. Schedule pre-consultation.
2. **Hardware:** Order DESFire EV2 sample cards (50 pcs) + ACR122U reader + 2 Android NFC phones for POS testing.
3. **Repo:** Initialize Go module, set up Docker Compose, write first migration (float_accounts).
4. **Admin:** Create Next.js project in `web/admin/`.
5. **POS:** Create Kotlin project in `pos/`, verify NFC works on test device.
