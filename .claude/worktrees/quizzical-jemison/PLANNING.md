# Go Payment — Offline-First NFC Payment System for Nepal

## Vision

An offline-first, NFC card-based payment system designed for Nepal — targeting places and people with limited or zero internet/smartphone access. Not another digital wallet. A physical-first payment infrastructure that works without connectivity, with an optional companion app for those who want it.

---

## Core Mental Model

```
Card   = Offline cash chip
POS    = Trusted but limited executor
Server = Auditor + Float ledger
HSM    = Root of trust
```

The server is **not** a payment processor. It is an auditor and float accountant. All payment authority lives on the card and POS. The server reconciles after the fact.

---

## Core Principles

1. **Offline First** — Every transaction must work without internet. Sync happens opportunistically.
2. **Card First, App Optional** — The NFC card is the primary interface. The app is a convenience layer.
3. **Zero Paid Third-Party Dependencies** — Every component self-hosted or open-source. Nepal context means cost sensitivity is paramount.
4. **Inclusive by Design** — Works for students, retirees, rural merchants, bus conductors — people who may never install an app.
5. **Tamper Resistant** — Offline systems are fraud targets. Cryptographic integrity is non-negotiable.
6. **Float Integrity** — Every paisa in the system is tracked with double-entry accounting. 1:1 backing provable at all times.

---

## System Overview

```
┌─────────────────────────────────────────────────────────┐
│                     CENTRAL SERVER                       │
│  (Runs when online — settlement, analytics, management) │
└────────────┬────────────────────────┬───────────────────┘
             │ Sync (when online)     │ Sync (when online)
             ▼                        ▼
   ┌──────────────────┐    ┌──────────────────┐
   │   MERCHANT POS    │    │   COMPANION APP   │
   │  (Android device  │    │  (Android/iOS)    │
   │   with NFC)       │    │  Optional wallet  │
   └────────┬─────────┘    └──────────────────┘
            │ NFC Tap
            ▼
   ┌──────────────────┐
   │    NFC CARD       │
   │  (User's money)   │
   │  Stored value     │
   └──────────────────┘
```

---

## Tier 0: Float Ledger & Money Accounting

> **The biggest risk to this system is not cryptography. It is float management, agent liquidity, and regulatory exposure.** Offline systems are operationally fragile, not technically fragile.

If agents run out of credit, merchant settlement delays, float accounting mismatches, or NRB flags custody risk — the system dies operationally. Float management is a Tier 0 architecture layer.

### Double-Entry Float Model

Every movement of money creates two ledger entries. No exceptions.

```
float_accounts
├── id
├── entity_type    (agent | merchant | system_reserve | escrow | clearing)
├── entity_id
├── balance        (in paisa, bigint)
├── last_reconciled_at
└── created_at
```

```
float_ledger_entries
├── id
├── debit_account_id
├── credit_account_id
├── amount          (in paisa, always positive)
├── txn_reference   (FK → transactions or top-up record)
├── entry_type      (topup | purchase | settlement | refund | adjustment | clearing)
├── created_at
└── idempotency_key (prevents double-posting on retry)
```

### Money Flow Invariants

**Top-up (agent loads card):**
```
Card balance ↑    → Agent float ↓    → System reserve ↑
Debit: agent_float_account
Credit: system_reserve_account
```

**Purchase (card pays merchant):**
```
Card balance ↓    → Merchant receivable ↑
Debit: system_reserve_account
Credit: merchant_receivable_account
```

**Settlement (merchant paid out):**
```
Merchant receivable ↓    → Bank payout
Debit: merchant_receivable_account
Credit: settlement_outflow_account
```

### Critical Invariant (must hold at all times)

```
SUM(all card balances) = system_reserve_account.balance
                       = escrow_bank_account.actual_balance
```

If this equation breaks → **immediate alert**. The system must track:

```
total_card_balance_snapshot     -- sum of all known card balances
system_reserve_account_balance  -- internal ledger
escrow_bank_actual_balance      -- reconciled with bank statement
difference_alert_threshold      -- e.g., NPR 1,000 discrepancy triggers alert
```

This is what NRB will audit. Build it from day one.

---

## How It Works

### Card Model: Stored Value (SVCs)

The NFC card **stores the balance directly on the card**. This is the only model that truly works offline.

- Card holds: balance, last N transactions, card type/perks metadata, cryptographic keys
- A tap at a POS terminal deducts from the card and logs the transaction locally on both card and terminal
- No server call needed at point of sale
- When the POS terminal comes online, it syncs transaction logs to the central server for settlement and reconciliation

### Transaction Flow (Offline)

```
1. User taps card on merchant POS
2. POS reads card → verifies card authenticity (mutual auth via card keys)
3. POS calculates amount (applies card-type concessions if applicable)
4. POS sends DEDUCT command to card
5. Card decrements balance, writes transaction record
6. POS stores transaction in local ledger
7. POS shows success — done. No internet needed.
```

### Sync Flow (When Online)

```
1. POS connects to central server (Wi-Fi, mobile data, or even USB batch upload)
2. Uploads all pending transaction logs (signed + sequenced)
3. Server reconciles, detects anomalies, updates merchant settlement
4. Server pushes card blacklist/greylist updates to POS
5. POS clears synced transactions from local queue
```

---

## Card Types & Perks

| Card Type | Color/Label | Perks |
|-----------|------------|-------|
| **General** | Blue | Standard stored-value card |
| **Student** | Green | Concessions on transport, canteens, libraries |
| **Senior Citizen** | Gold | Concessions on transport, healthcare kiosks |
| **Government Employee** | Silver | Specific vendor concessions |
| **Merchant** | Red | Can receive payments, higher limits |

Perks are encoded on the card as a **card type ID**. The POS terminal holds a **concession rules table** (synced from server) that maps: `(card_type, merchant_category) → discount_percentage or flat_discount`.

---

## NFC Card Technical Design

### Card Choice: MIFARE DESFire EV2/EV3

**Why DESFire over cheaper MIFARE Classic:**
- MIFARE Classic is cryptographically broken (Crypto-1 cracked in 2008). Anyone with a $30 Proxmark can clone cards.
- DESFire EV2/EV3 uses AES-128, supports mutual authentication, has hardware-enforced access controls.
- Proven in transit systems worldwide (London Oyster moved away from Classic for this reason).
- Cost: ~$0.50–$1.00 per card in bulk (10K+ orders). Classic is ~$0.15–$0.30. The $0.50 difference prevents billions in fraud.

### Card Data Structure

```
Application ID: 0x475059 ("GPY" — Go Payment)
├── File 0: Card Metadata (read-only after issuance)
│   ├── Card UID (7 bytes, factory-set)
│   ├── Card Type (1 byte: 0x01=General, 0x02=Student, ...)
│   ├── Issue Date (4 bytes, Unix timestamp)
│   ├── Expiry Date (4 bytes, Unix timestamp)
│   └── Issuer Region Code (2 bytes)
│
├── File 1: Balance (value file, secured read/write)
│   ├── Balance in paisa (4 bytes, signed int32 — max ~21M NPR)
│   ├── Upper limit: hardware-enforced (e.g., NPR 25,000 = 2,500,000 paisa)
│   ├── Lower limit: 0 (cannot go negative)
│   └── Max debit per txn: hardware-enforced (e.g., NPR 10,000)
│   NOTE: DESFire value file supports upper/lower limits natively.
│         These are enforced by the card chip, NOT by POS software.
│         A compromised POS cannot override hardware limits.
│
├── File 2: Transaction Log (cyclic record file, last 10 txns)
│   Each record (32 bytes):
│   ├── Txn ID (4 bytes, sequential)
│   ├── Timestamp (4 bytes)
│   ├── Amount (4 bytes, signed — debit negative, credit positive)
│   ├── Terminal ID (4 bytes)
│   ├── Running Balance (4 bytes)
│   ├── Txn Type (1 byte: purchase, topup, refund)
│   └── MAC (8 bytes, AES-CMAC over above fields)
│
└── File 3: Blacklist Version (plain data file)
    └── Last synced blacklist version (4 bytes)
```

**Card log purpose (important clarification):**
- The on-card transaction log is for **user-facing reassurance** and **tamper detection** only
- It is NOT the legal source of truth (limited storage, cyclically overwritten)
- The **server ledger** is the authoritative record for disputes and settlement
- Card log + POS log cross-referenced on sync = fraud detection signal

### Card Security

- **Mutual Authentication**: POS and card authenticate each other using diversified AES keys (derived from master key + card UID). A cloned card can't authenticate.
- **Transaction MAC**: Every transaction is MACed. If someone tampers with the balance file directly, the MAC chain breaks and the card gets flagged on next sync.
- **Key Diversification**: Each card has unique keys derived from `CARD_MASTER_KEY + CARD_UID` using AES-CMAC (AN10922 method). Compromise of one card doesn't compromise others.
- **Anti-Teardown**: DESFire has atomic commit — if power is lost mid-write, the transaction rolls back. No half-written balances.
- **Hardware-Enforced Limits**: Balance upper/lower bounds and max debit per transaction set at card provisioning time. Enforced by card chip, not POS software. A rooted/compromised POS cannot override these.

### Key Hierarchy (Explicit — Non-Negotiable)

Keys are separated by purpose. Never reuse a key across domains.

```
ROOT_MASTER_KEY (HSM only — never leaves HSM)
│
├── CARD_MASTER_KEY (derived from ROOT)
│   └── Per-card key = AES-CMAC(CARD_MASTER_KEY, CARD_UID)
│       Used for: mutual authentication between card and POS
│
├── TERMINAL_MASTER_KEY (derived from ROOT)
│   └── Per-terminal key = AES-CMAC(TERMINAL_MASTER_KEY, DEVICE_ID)
│       Used for: POS device authentication with server, sync payload signing
│
└── MAC_MASTER_KEY (derived from ROOT)
    └── Per-card MAC key = AES-CMAC(MAC_MASTER_KEY, CARD_UID)
        Used for: transaction record MAC generation/verification
```

**Why separate keys:**
- If `CARD_MASTER_KEY` is somehow compromised → transaction MACs still hold (different key)
- If a terminal key leaks → card authentication is unaffected (different key)
- Key separation prevents catastrophic single-point-of-compromise

### HSM Scope (Minimal — Do Not Over-Apply)

HSM is used **only** for:
- `ROOT_MASTER_KEY` storage and derivation operations
- `CARD_MASTER_KEY` derivation during card provisioning

HSM is **not** used for:
- Transaction log signing (derived keys on POS are sufficient)
- API authentication / JWT signing (standard TLS + key files)
- General encryption (overkill, adds latency)

Keep HSM scope minimal. YubiHSM2 ($650 one-time) is sufficient for the single operation that matters: protecting the root key that derives all card keys.

---

## POS Terminal

### Hardware: Android Device with NFC

No custom hardware. Use commodity Android phones/tablets (Android 8+).

**Why:**
- Custom POS hardware = expensive manufacturing, maintenance, supply chain nightmare
- Android devices with NFC are available locally in Nepal (Rs 10K–15K for basic NFC-capable device)
- Google removed the Host Card Emulation restriction — full NFC access available
- Allows software updates via OTA

**Budget option:** Refurbished Android phones with NFC. Many models available under Rs 8,000.

### POS App Architecture

```
┌─────────────────────────────────────────┐
│            GO PAYMENT POS APP           │
├─────────────────────────────────────────┤
│  UI Layer (Jetpack Compose)             │
├─────────────────────────────────────────┤
│  Business Logic                         │
│  ├── Transaction Engine                 │
│  ├── Concession Calculator              │
│  ├── Offline Queue Manager              │
│  ├── Sync Engine                        │
│  └── Power-Loss Recovery Manager        │
├─────────────────────────────────────────┤
│  Security Layer                         │
│  ├── Hardware-Backed Keystore           │
│  ├── Device Attestation Module          │
│  └── Sync Payload Signer               │
├─────────────────────────────────────────┤
│  NFC Layer                              │
│  ├── DESFire Command Builder            │
│  ├── Key Diversification Module         │
│  ├── Mutual Authentication Handler      │
│  └── Transaction MAC Generator/Verifier │
├─────────────────────────────────────────┤
│  Local Storage (SQLite)                 │
│  ├── Transaction Ledger                 │
│  ├── Concession Rules Cache             │
│  ├── Card Blacklist Cache               │
│  └── Merchant Profile                   │
└─────────────────────────────────────────┘
```

### Device Binding (Critical Security Layer)

A compromised (rooted) Android POS is a real threat vector. Mitigations:

1. **Hardware-Backed Keystore**: Each POS generates a device key in Android Keystore (StrongBox if available). This key **cannot be exported** — it is bound to the secure element.
2. **Key Attestation at Registration**: When a POS is registered with the server, it provides a key attestation certificate chain. Server verifies the key was generated in hardware, not software.
3. **Sync Payloads Signed with Device Key**: Every batch sync is signed with the hardware-backed key. A cloned terminal cannot produce valid signatures.
4. **Tamper Detection**: If SafetyNet/Play Integrity detects root or unlocked bootloader, POS app enters degraded mode (read-only, no transactions).

**Without device binding**: An attacker could extract a terminal's software key, create a virtual POS, and fabricate transaction logs.

### Power-Loss Recovery Protocol

In rural Nepal: battery dies mid-transaction, POS crashes, Android freezes. DESFire supports atomic transaction rollback, but the POS side can be left in an inconsistent state.

**On every POS app startup:**

```
1. Check last_transaction_state in local DB
2. If state = IN_PROGRESS:
   a. Read card's transaction counter (next NFC tap or explicit recovery tap)
   b. Compare with last known counter from local DB
   c. If card counter incremented → transaction went through on card
      → Mark local transaction as COMPLETED
   d. If card counter matches last known → card rolled back
      → Mark local transaction as ROLLED_BACK, discard
3. Log recovery event for audit
```

**The merchant must be trained**: If POS shows "Recovery needed — tap the last customer's card" on startup after a crash, the merchant knows to ask the customer to re-tap. This is a UX concern to design carefully.

### Offline Queue & Sync

- Every transaction stored in a local SQLite DB with status: `PENDING_SYNC`, `SYNCED`, `FAILED`
- Sync runs when connectivity detected (Wi-Fi, mobile data)
- Transactions are batched and sent as signed payloads
- Server returns: updated blacklist, updated concession rules, settlement confirmations
- **Conflict resolution**: Server is authoritative for settlement. Card balance is authoritative at point of sale.

---

## Central Server

### Responsibilities

- Float ledger & double-entry accounting (Tier 0)
- Merchant and card management (issuance, activation, deactivation, blacklisting)
- Transaction settlement and reconciliation
- Concession rules management
- Analytics and reporting
- Fraud detection (pattern analysis on synced transactions)
- Top-up management (at authorized agents)
- Admin dashboard
- NRB compliance reporting

### Settlement Model: Daily Settlement Window

Two possible approaches:
- **Model A**: Real-time merchant balance (merchant sees running receivable)
- **Model B**: Periodic settlement window (daily/weekly net settlement)

**Chosen: Model B — Daily settlement window.**

Rationale for Nepal context:
- Reduces accounting complexity
- Reduces dispute noise (one reconciliation point per day)
- Reduces float instability (predictable outflows)
- Aligns with Nepali banking hours (settlements processed during business hours)

```
Daily Settlement Flow:
1. Cutoff at 23:59:59 NPT
2. Server aggregates all synced transactions per merchant for the day
3. Calculates net receivable (total sales - concession discounts - fees if any)
4. Creates settlement record (status: PENDING)
5. Admin reviews / auto-approves
6. Bank transfer initiated (manual initially, automated later)
7. Settlement marked COMPLETED
```

### Architecture (Phase 1 — Minimal)

Phase 1 runs on a single Go binary. No microservices. No message queue. Add complexity only when traffic demands it.

```
┌──────────────────────────────────────────┐
│              Nginx (reverse proxy + TLS)  │
├──────────────────────────────────────────┤
│                                          │
│   Go Binary (single process)             │
│   ├── HTTP API (Gin/Echo)                │
│   │   ├── /api/auth/*                    │
│   │   ├── /api/cards/*                   │
│   │   ├── /api/merchants/*               │
│   │   ├── /api/agents/*                  │
│   │   ├── /api/sync/*                    │
│   │   ├── /api/concessions/*             │
│   │   └── /api/admin/*                   │
│   │                                      │
│   ├── Background Workers (goroutines)    │
│   │   ├── Settlement Calculator          │
│   │   ├── Fraud Pattern Detector         │
│   │   └── Float Reconciliation Checker   │
│   │                                      │
│   └── DB Job Queue (PostgreSQL-based)    │
│       └── Polls jobs table for async     │
│           work (no NATS/Redis needed)    │
│                                          │
├──────────────────────────────────────────┤
│  PostgreSQL (single instance)            │
│  └── All data: float ledger, cards,      │
│      transactions, jobs queue, sessions  │
└──────────────────────────────────────────┘
```

**Phase 2+ (add only when profiling forces it):**
- Add Redis for session cache + blacklist hot-path (when >1K concurrent POS)
- Add Prometheus + Grafana for monitoring (production hardening)
- Add NATS only if PostgreSQL job queue becomes bottleneck (>5K active POS, >100 syncs/min)
- Split into services only if single binary becomes bottleneck

---

## Tech Stack

### Selection Criteria
- **Free and open source** — no paid licenses, no SaaS dependencies
- **Battle-tested** — no experimental tech for a payment system
- **Deployable on cheap VPS** — must run on a $20–50/month server to start
- **Team availability in Nepal** — developers must be findable locally

### Chosen Stack

**Phase 1 (launch):**

| Layer | Technology | Why |
|-------|-----------|-----|
| **NFC Cards** | MIFARE DESFire EV2/EV3 | AES-128, mutual auth, atomic commits, hardware-enforced value limits, proven in transit globally |
| **POS App** | Kotlin + Jetpack Compose | Native Android for NFC hardware access + hardware-backed keystore. Flutter/RN NFC stacks can't handle DESFire APDUs reliably. |
| **Companion App** | React Native (Expo) | Cross-platform for the optional user app (balance check, find agents, transaction history). NFC not critical here — just read-only card reading. |
| **Backend** | Go (single binary) | Fast, low memory footprint (critical for cheap VPS), excellent concurrency for batch syncs, single binary deployment. |
| **API Framework** | Gin or Echo (Go) | Lightweight, fast, well-documented |
| **Database** | PostgreSQL 16 | ACID transactions for money. Also used as job queue (no separate MQ needed initially). |
| **API Gateway** | Nginx | Reverse proxy, TLS termination, rate limiting. Free. |
| **Admin Dashboard** | Next.js 15 + shadcn/ui + Tailwind | Fast to build, free, good DX |
| **Deployment** | Docker + Docker Compose | Start simple. Single server. |
| **VPS** | Hetzner / local Nepal DC | Hetzner: 4 vCPU, 8GB RAM, 80GB NVMe — €7/month. Or local Nepal datacenter for data sovereignty. |
| **CI/CD** | GitHub Actions (free tier) or Gitea + Drone | Fully free pipeline |
| **HSM** | SoftHSM2 (dev) → YubiHSM2 (prod) | ROOT_MASTER_KEY protection only. YubiHSM2 ~$650 one-time. |
| **OS** | Ubuntu Server 24.04 LTS | Free, stable, widest support |

**Added when scale demands (Phase 3+):**

| Component | When to Add |
|-----------|------------|
| Redis | When blacklist lookups need sub-ms latency or session cache needed (>1K concurrent POS) |
| NATS | When event-driven processing needed (>50 POS terminals syncing simultaneously) |
| Prometheus + Grafana | When operational monitoring becomes essential (production hardening phase) |
| Loki | When centralized log aggregation needed |
| Kubernetes | When >10 services or HA required. Not before. |

**You are building for Nepal scale initially, not Mumbai Metro.**

### What We Explicitly Avoid

| Avoided | Why |
|---------|-----|
| AWS/GCP/Azure managed services | Monthly costs add up fast. Pay-per-request models are unpredictable. |
| Firebase | Vendor lock-in, costs scale with usage |
| Stripe/Payment gateways | We ARE the payment system |
| MIFARE Classic | Cryptographically broken (Crypto-1 cracked 2008) |
| Electron for POS | Need native NFC + hardware keystore access |
| MongoDB | Money needs ACID. PostgreSQL. |
| Kafka | Overkill. NATS later if needed. PostgreSQL job queue first. |
| Kubernetes (initially) | Docker Compose to start. K8s when we have >10 services or need HA. |
| Redis (initially) | PostgreSQL handles everything in Phase 1. Add when latency demands it. |
| Microservices (initially) | Single Go binary. Split when complexity demands it, not before. |

---

## Top-Up Model

Cards need to be loaded with money. Options:

### Phase 1: Agent Network
- Authorized agents (shops, cooperatives) have a special merchant POS with top-up capability
- Agent deposits money into Go Payment's **safeguarded escrow account** (at partner bank)
- Agent uses POS to write balance to customer's card
- Agent's float account decreases (tracked in float ledger)
- System reserve account increases (tracked in float ledger)
- All top-ups logged and synced

### Phase 2: Bank Linkage (Later)
- Partner with a bank (NRB-regulated)
- Users can top up via bank transfer → agent network distributes
- Direct bank API integration for automated settlement

---

## Regulatory Compliance (Non-Negotiable)

### NRB Stored Value Instrument (SVI) Requirements

If cards hold stored value — **we are holding funds**. NRB will classify this as a Stored Value Instrument (SVI).

This means:
- **PSP or PSO license required** — Payment Service Provider or Payment Service Operator license from Nepal Rastra Bank
- **Safeguarded escrow account** — 100% of float must be held in a designated bank account
- **1:1 backing at all times** — total card balances outstanding must equal escrow account balance
- **Capital requirement** — minimum paid-up capital as per NRB directive
- **Periodic reporting** — transaction volumes, float balances, agent activity reports to NRB
- **Annual audit** — external auditor must verify float accounting

### Technical Support for Compliance (Built from Day 1)

The system must be able to produce at any time:

```sql
-- NRB Compliance Query: Float Backing Proof
SELECT
    (SELECT SUM(balance_snapshot) FROM cards WHERE status = 'ACTIVE') AS total_card_balances,
    (SELECT balance FROM float_accounts WHERE entity_type = 'system_reserve') AS system_reserve,
    (SELECT balance FROM float_accounts WHERE entity_type = 'escrow') AS escrow_bank_balance;

-- These three numbers must match. If they don't → immediate investigation.
```

Additional compliance tables:

```sql
compliance_snapshots (id, snapshot_date, total_card_balance, system_reserve, escrow_balance, difference, status)
nrb_reports (id, report_type, period_start, period_end, generated_at, submitted_at, data_json)
```

### Legal Consultation Required Early

- NRB license application before pilot launch
- Legal opinion on custody model
- Anti-money laundering (AML) compliance assessment
- Know Your Customer (KYC) requirements for card issuance (may vary by card type and balance limit)

---

## Cost Estimate (Year 1)

| Item | Cost (NPR) | Notes |
|------|-----------|-------|
| DESFire EV2 cards (10,000 units) | ~10,00,000 | ~$0.70–$0.90/card landed in Nepal (incl. customs + shipping) |
| NFC-capable Android POS devices (100 units) | ~12,00,000 | Rs 12,000/device |
| VPS (12 months) | ~15,000 | Hetzner or local DC |
| Domain + SSL | ~3,000 | Let's Encrypt is free, domain ~$12 |
| YubiHSM2 (production keys) | ~85,000 | ~$650, one-time |
| NFC dev reader (ACR122U or similar) | ~8,000 | For card provisioning/testing during development |
| Development team (4 devs, 12 months) | Variable | Biggest cost by far |
| NRB licensing fees | Variable | Depends on license category — budget ~5,00,000 |
| Legal consultation (NRB + AML) | ~2,00,000 | Critical. Don't skip. |
| **Total (excl. team)** | **~25,00,000** | ~$18,500 USD |

**Note:** Landed cost in Nepal with customs and shipping is realistically $0.70–$0.90 per DESFire EV2 card. Still acceptable — the security premium over Classic prevents far more in fraud losses.

---

## Database Schema (High-Level)

```sql
-- ═══════════════════════════════════════
-- FLOAT LEDGER (Tier 0 — build first)
-- ═══════════════════════════════════════
float_accounts (
    id, entity_type, entity_id,
    -- entity_type: agent | merchant | system_reserve | escrow | clearing
    balance,                       -- in paisa (bigint)
    last_reconciled_at, created_at
)
-- CLEARING account handles timing differences:
-- e.g., agent deposits cash in bank → bank confirms next day
-- money sits in clearing between real bank credit and system ledger credit
-- Never assume atomicity between real bank and system ledger.

float_ledger_entries (
    id, debit_account_id, credit_account_id,
    amount,                        -- always positive (bigint, paisa)
    txn_reference, entry_type,     -- topup | purchase | settlement | refund | adjustment | clearing
    idempotency_key,               -- prevents double-posting
    created_at
)

-- ═══════════════════════════════════════
-- CORE ENTITIES
-- ═══════════════════════════════════════
cards (id, uid, type, status, balance_snapshot, issued_at, expires_at, region, agent_id)
card_types (id, name, label, color, max_balance, max_debit_per_txn, offline_spend_limit)
merchants (id, name, category, location, status, settlement_bank)
terminals (
    id, merchant_id, device_id,
    attestation_cert,              -- hardware key attestation from registration
    attestation_expires_at,        -- must be refreshed periodically
    last_attestation_check,        -- server-side freshness tracking
    status,                        -- ACTIVE | SUSPENDED | REVOKED
    registered_at, last_sync_at
)
agents (id, name, location, status, float_account_id)

-- ═══════════════════════════════════════
-- TRANSACTIONS
-- ═══════════════════════════════════════
transactions (
    id, card_uid, terminal_id, amount, type,
    mac, sequence_no,
    card_counter,                  -- FIRST-CLASS FIELD: monotonic counter from card value file
                                   -- single global counter per card (not per-txn-type)
                                   -- used for: replay detection, sync dedup, dispute reference
    status,                        -- PENDING_SYNC | SYNCED | DISPUTED
    created_at, synced_at
)
concession_rules (id, card_type_id, merchant_category, discount_type, discount_value, active)
blacklist (card_uid, reason, blacklisted_at, blacklisted_by)

-- ═══════════════════════════════════════
-- MERCHANT SETTLEMENT (sync-gated)
-- ═══════════════════════════════════════
merchant_receivables (
    merchant_id,
    total_synced_amount,           -- only SYNCED transactions count
    total_settled_amount,          -- already paid out
    pending_sync_estimate,         -- last known unsynced amount (from POS heartbeat, if available)
    last_updated_at
)
-- RULE: No sync → no settlement. Merchant must sync to become eligible.
-- This must be in merchant contract AND visible in merchant dashboard.

settlements (
    id, merchant_id, period_start, period_end,
    total_amount, fee_amount, net_amount,
    status,                        -- PENDING | APPROVED | PAID | FAILED
    settled_at
)

-- ═══════════════════════════════════════
-- COMPLIANCE & AUDIT
-- ═══════════════════════════════════════
compliance_snapshots (
    id, snapshot_date,
    total_card_balance, system_reserve, escrow_balance, clearing_balance,
    difference, status             -- OK | ALERT | CRITICAL
)
nrb_reports (id, report_type, period_start, period_end, generated_at, submitted_at, data_json)
audit_log (id, actor, action, entity_type, entity_id, details, created_at)

-- ═══════════════════════════════════════
-- JOB QUEUE (PostgreSQL-based, no NATS/Redis needed)
-- ═══════════════════════════════════════
jobs (
    id, job_type, payload,
    status,                        -- PENDING | RUNNING | COMPLETED | FAILED
    attempts, max_attempts,
    run_at, started_at, completed_at,
    created_at
)
```

---

## Card Transaction Counter (First-Class Design Element)

The card transaction counter is not a nice-to-have. It is a **primary system primitive**.

### Specification

- **Single monotonic counter** per card, global across all transaction types (debit, credit, refund)
- Stored in the DESFire value file transaction context (auto-incremented by card hardware on every committed value operation)
- **Cannot be decremented or reset** — monotonic by hardware design

### How it is used

| Use Case | How Counter Is Used |
|----------|-------------------|
| **Replay detection** | POS reads counter before txn, expects counter+1 after debit. If counter didn't increment → txn failed, discard. |
| **Sync deduplication** | Server receives txn with `card_counter=N`. If it already has a txn for that card with counter N → duplicate, reject. |
| **Dispute reference** | "Show me transaction #4,271 on card UID xyz" — unambiguous reference point. |
| **Power-loss recovery** | POS compares last known counter with current card counter to determine if interrupted txn committed. |
| **Fraud detection** | Counter gaps (e.g., server sees counter jump from 100 to 105) → 4 transactions happened at an unsynced/unknown terminal. |

### POS Transaction Protocol (Counter-Aware)

```
1. Authenticate with card
2. Read current card counter (N)
3. Execute debit (amount X)
4. Read new card counter (must be N+1)
5. Store in local ledger: {card_uid, amount, counter: N+1, mac, timestamp}
6. If counter ≠ N+1 → transaction anomaly, flag for investigation
```

---

## Merchant Sync & Settlement Eligibility

### The Core Problem

> What happens if a POS never comes online?

Merchant collects 3 lakh NPR over 2 months. Never syncs. Device lost. Merchant demands settlement. Server never saw the transactions. Card balances are already deducted. No ledger entries exist.

This is not a cryptographic failure. It is **operational risk**.

### The Rule

**No sync → no settlement.** Period.

Merchant receivables are only recognized when `transaction.status = SYNCED`.

This must be:
1. **In the merchant contract** — explicit clause: "Settlement is calculated from synced transactions only. Unsynced sales are the merchant's responsibility to sync."
2. **In the merchant dashboard** — prominently displayed: "Unsynced sales: ₹X — not eligible for settlement. Last sync: Y days ago."
3. **In POS app UX** — persistent reminder if unsynced transactions exceed threshold (e.g., > NPR 10,000 or > 3 days)

### Sync Incentive Design

| Trigger | Action |
|---------|--------|
| Unsynced amount > NPR 50,000 | POS shows warning: "Sync required for settlement eligibility" |
| No sync for > 7 days | POS shows urgent alert |
| No sync for > 30 days | Server flags terminal for review, admin notified |
| No sync for > 90 days | Terminal auto-suspended, requires re-registration |

### Lost/Destroyed POS Recovery

If the POS device is lost after collecting unsynced transactions:
- Card-side transaction logs (from cards that transact elsewhere and eventually sync) can partially reconstruct the merchant's activity
- But this is best-effort, not guaranteed
- The merchant contract must acknowledge this risk
- Insurance/loss cap can be set per merchant tier

---

## Card Provisioning Environment Security

### The Risk

The card provisioning tool derives per-card keys from `CARD_MASTER_KEY`. If the provisioning environment is compromised — or worse, if `CARD_MASTER_KEY` is exposed outside the HSM — the entire card ecosystem is dead. Every card can be cloned.

### Provisioning Rules (Non-Negotiable)

1. **Provisioning happens in a controlled environment only**
   - Dedicated machine in a physically secure room
   - Not on field agents' devices. Not on merchant POS. Not on developer laptops.
   - Access logged: who provisioned which cards, when, which batch

2. **HSM-connected provisioning station**
   - CARD_MASTER_KEY never leaves the HSM
   - Provisioning tool sends card UID to HSM → HSM returns diversified key → tool writes to card
   - Key material is never in application memory on the provisioning machine

3. **Provisioning audit trail**
   ```sql
   card_provisioning_log (
       id, card_uid, card_type, batch_id,
       provisioned_by,            -- operator ID
       provisioned_at,
       hsm_session_id,            -- HSM audit correlation
       station_id                 -- which provisioning machine
   )
   ```

4. **Batch provisioning with verification**
   - Cards provisioned in batches (e.g., 500 at a time)
   - After provisioning: random sample verification (read back and validate keys)
   - Batch signed off by supervisor before distribution

5. **Provisioning tool is NOT the card management API**
   - Separate binary (`cmd/cardtool/`)
   - Runs only on provisioning stations
   - Cannot be invoked remotely
   - Has no network API — CLI only, requires local HSM connection

---

## Device Attestation — Server-Side Enforcement

### Why Client-Side Root Detection Is Insufficient

Merchants will:
- Disable Play Integrity on rooted devices
- Use patched APKs that bypass SafetyNet
- Block OTA updates to avoid security patches

Client-side root detection is a **speed bump**, not a wall.

### Server-Side Device Health Validation

Every sync request includes device attestation data. Server validates:

```
Sync Request:
├── transaction_batch (signed with device key)
├── device_attestation {
│   ├── attestation_token          -- fresh Play Integrity / key attestation
│   ├── attestation_timestamp      -- when it was generated
│   ├── app_version                -- must be above minimum
│   └── device_fingerprint         -- hardware identity
│ }
```

**Server-side checks during sync:**

| Check | Pass | Fail Action |
|-------|------|------------|
| Attestation token valid | Continue | Reject sync, flag terminal |
| Attestation < 24 hours old | Continue | Require fresh attestation before accepting sync |
| App version ≥ minimum | Continue | Reject sync, push update notification |
| Device fingerprint matches registration | Continue | Reject sync, flag as potential clone |
| Terminal status = ACTIVE | Continue | Reject sync |

**Critical distinction:**
- **Transactions still happen offline** — we don't block card taps
- **Settlement is blocked** — if device health fails at sync time, synced transactions are quarantined, not settled
- This preserves offline-first while making fraud unprofitable

---

## Offline Debit Accumulator (Phase 3+ Enhancement)

### The Problem

A rogue POS that never syncs could drain many cards before the blacklist propagates. Each individual card has hardware-enforced per-transaction and balance limits, but there's no limit on *how many cards* a rogue terminal can drain offline.

### The Enhancement

Track cumulative offline debit on the card itself:

```
File 4: Offline Accumulator (standard data file, 8 bytes)
├── Cumulative offline debit since last sync ack (4 bytes, paisa)
└── Last sync acknowledgement counter (4 bytes)
```

**How it works:**
- Every debit transaction increments the accumulator
- When a card is tapped at a POS that has recently synced, the POS writes a "sync acknowledgement" to the card, resetting the accumulator
- If accumulator exceeds threshold (e.g., NPR 15,000 since last sync ack) → card requires an online-verified transaction before further debits

**Why Phase 3+:**
- Requires additional card file space (must be planned at provisioning)
- Requires POS logic to read/write accumulator
- The per-transaction and per-balance hardware limits provide sufficient protection for pilot scale

---

## Clearing / Suspense Account

### Why This Exists

Real banking systems have timing differences. The float ledger cannot assume atomicity between real bank operations and internal ledger operations.

**Example:**
1. Agent deposits NPR 50,000 cash at bank (Tuesday 3:00 PM)
2. Bank confirms deposit (Wednesday 10:00 AM)
3. Agent has already loaded 20 cards with that credit (Tuesday 3:15 PM — offline)

Between steps 1 and 2, where does the money sit in the ledger?

### The Clearing Account

```
float_accounts.entity_type = 'clearing'
```

**Agent deposit flow (with clearing):**
```
Step 1: Agent initiates deposit
  Debit: agent_cash_in_transit (off-ledger, real world)
  Credit: clearing_account               ← money is "in flight"

Step 2: Bank confirms deposit
  Debit: clearing_account                ← money arrived
  Credit: agent_float_account            ← agent can now load cards

Step 3: Agent loads card (may happen before Step 2 if agent has existing credit)
  Debit: agent_float_account
  Credit: system_reserve_account
```

**Invariant check now includes clearing:**
```
SUM(card balances) = system_reserve + clearing_balance_expected_to_clear
escrow_bank_actual ≥ system_reserve  (always, regardless of clearing)
```

The clearing account should be monitored:
- Items in clearing > 48 hours → alert
- Clearing balance > NPR 5,00,000 → alert
- Negative clearing balance → critical (indicates ledger error)

---

## Fraud Prevention (Offline Challenges)

Offline stored-value cards are inherently vulnerable. Mitigations:

| Attack | Mitigation |
|--------|-----------|
| **Card cloning** | DESFire mutual authentication + diversified keys. Cloning requires extracting AES keys from secure element — not feasible without chip decapping. |
| **Balance tampering** | Transaction MAC chain (using dedicated MAC_MASTER_KEY). Any direct balance modification without valid MAC = card blacklisted on next online sync. |
| **Replay attacks** | Monotonic transaction counter on card (first-class, hardware-enforced). POS rejects txn if counter hasn't incremented. Server deduplicates by card_uid + counter. |
| **Rogue POS / Terminal cloning** | Hardware-backed keystore (Android StrongBox). Device key cannot be exported. Key attestation verified at registration **and re-validated server-side on every sync**. |
| **Rooted Android POS** | Client-side: SafetyNet/Play Integrity (speed bump). **Server-side: attestation validation on sync. Failed attestation = transactions quarantined, settlement blocked.** Do not rely on client-side enforcement alone. |
| **Merchant fraud (fake transactions)** | Cross-reference: card transaction log vs terminal transaction log on sync. Counter gaps flagged. Unsynced terminals auto-suspended after 90 days. |
| **Offline spending limit** | Hardware-enforced via DESFire value file limits (not software). Max balance cap + max single debit enforced by card chip. Phase 3+: cumulative offline debit accumulator. |
| **Lost/stolen cards** | Blacklist pushed to all POS terminals on sync. Hardware-enforced balance cap (e.g., NPR 25,000) limits exposure. |
| **Power-loss exploitation** | POS startup recovery protocol compares local state with card transaction counter. Phantom transactions detected and logged. |
| **Float manipulation** | Double-entry float ledger with clearing account. `SUM(card balances) = escrow balance` invariant checked on every reconciliation cycle. |
| **Provisioning compromise** | Card provisioning restricted to HSM-connected stations in controlled environment. Provisioning tool is CLI-only, no network API. Full audit trail. |
| **Unsynced merchant settlement fraud** | No sync → no settlement. Merchant receivables only count SYNCED transactions. Contractual + technical enforcement. |

---

## Project Phases

### Phase 0: Foundation (Weeks 1–6)
- [ ] NRB license consultation (legal — start immediately, do not wait for tech)
- [ ] Decide strategic scope: closed-loop pilot vs national rail (see Strategic Scope section)
- [ ] Set up Go backend skeleton (single binary, API, DB, auth)
- [ ] PostgreSQL schema design (float ledger with clearing account first, then cards, merchants, transactions, compliance)
- [ ] Float ledger implementation (double-entry accounting, clearing account, invariant checks)
- [ ] Admin dashboard scaffold (Next.js)
- [ ] Procure DESFire EV2 sample cards + NFC reader for development
- [ ] Set up provisioning station (dedicated machine + SoftHSM2 for dev)
- [ ] Build card provisioning tool (writes card data structure, diversifies keys, sets hardware limits, audit log)
- [ ] Basic POS app scaffold (Kotlin, NFC communication with DESFire, hardware-backed keystore)

### Phase 1: Core Offline Transactions (Weeks 7–14)
- [ ] POS ↔ Card mutual authentication (using CARD_MASTER_KEY hierarchy)
- [ ] POS device binding (hardware keystore + key attestation at registration)
- [ ] Card transaction counter as first-class field (read/write/verify in every txn)
- [ ] Debit transaction flow (offline, with hardware-enforced limits, counter-aware)
- [ ] Transaction MAC generation and verification (using MAC_MASTER_KEY hierarchy)
- [ ] Local transaction ledger on POS (with card_counter stored per txn)
- [ ] Power-loss recovery protocol implementation (counter-based reconciliation)
- [ ] Sync engine (POS → Server, signed with device key, server-side attestation check)
- [ ] Merchant receivables tracking (sync-gated: only SYNCED txns count)
- [ ] Card blacklist distribution
- [ ] Agent top-up flow (with float ledger + clearing account integration)
- [ ] Daily settlement window (batch calculation from synced amounts only)

### Phase 2: Concessions & Card Types (Weeks 15–20)
- [ ] Card type encoding and reading
- [ ] Concession rules engine on POS
- [ ] Concession rules management on admin dashboard
- [ ] Student card issuance workflow
- [ ] Senior citizen card issuance workflow
- [ ] NRB compliance reporting (first reports)

### Phase 3: Companion App + Infra Hardening (Weeks 21–28)
- [ ] React Native app — balance check (NFC read on Android)
- [ ] Transaction history (synced from server when online)
- [ ] Find nearest top-up agent (map)
- [ ] Offline debit accumulator (card-side cumulative limit)
- [ ] Add Redis (blacklist hot-path, session cache)
- [ ] Add Prometheus + Grafana monitoring
- [ ] Controlled pilot: 50–100 users, 5–10 merchants, 2–3 agents, single municipality, tight exposure caps

### Phase 4: Settlement & Reporting (Weeks 29–34)
- [ ] Automated merchant settlement with bank integration
- [ ] Agent credit management and alerts (low balance, clearing delays)
- [ ] Full NRB compliance report suite
- [ ] Fraud detection rules engine (counter gap analysis, sync frequency anomalies)
- [ ] Analytics dashboard
- [ ] Float reconciliation automation (daily invariant check including clearing account)
- [ ] Merchant dashboard (synced vs unsynced visibility, settlement history)

### Phase 5: Scale & Harden (Weeks 35+)
- [ ] Load testing (simulate 10K concurrent POS syncs)
- [ ] Add NATS only if PostgreSQL job queue becomes bottleneck (>5K active POS, >100 syncs/min)
- [ ] Migrate to Kubernetes if single server becomes bottleneck
- [ ] YubiHSM2 integration for production ROOT_MASTER_KEY
- [ ] Card lifecycle management (renewal, replacement, expiry, balance transfer)
- [ ] NPN (Nepal Payment Network) integration assessment

---

## Strategic Scope Decision

This decision shapes everything: team size, regulatory burden, timeline, funding.

### Option A: Closed-Loop Pilot

**Scope:** Single university campus, bus network, or municipality.

- 500–2,000 cards
- 10–30 merchants/terminals
- 2–5 agents
- One geography
- Simplified NRB engagement (may qualify for regulatory sandbox)

**Pros:** Lower risk, faster launch, cheaper, proves the model before scaling.

**Cons:** Limited impact, may be hard to attract banking partner at this scale.

**Timeline to pilot:** ~6 months from development start.

### Option B: National Alternative Rail

**Scope:** Multi-municipality, multi-sector (transport + retail + government).

- 10,000+ cards in Year 1
- 100+ merchants
- 20+ agents across multiple districts
- Full PSP license required
- Banking partnership mandatory

**Pros:** Bigger impact, stronger competitive moat, more attractive to partners.

**Cons:** Higher regulatory burden, more capital required, longer timeline, more risk.

**Timeline to pilot:** ~12 months from development start.

### Recommendation

**Start with A. Build toward B.**

Launch a closed-loop pilot (university or bus network) to:
1. Prove the offline transaction model works in Nepal conditions
2. Validate agent network economics
3. Generate real transaction data for NRB pre-consultation
4. Iterate on POS UX with real merchants
5. Build credibility before seeking banking partnership

The architecture already supports B. Don't let strategy lag behind tech.

---

## Key Decisions Log

| Decision | Chosen | Rationale |
|----------|--------|-----------|
| Card technology | DESFire EV2/EV3 | Security. Classic is broken. Cost difference is worth it. |
| Balance storage | On-card (stored value) | Only model that works truly offline. |
| Card limits | Hardware-enforced (DESFire value file limits) | Don't trust POS software for limit enforcement. Card chip enforces. |
| Card counter | First-class, single monotonic per card | Replay protection, sync dedup, dispute reference, power-loss recovery. |
| Key hierarchy | Separated: CARD / TERMINAL / MAC keys | Prevents single-point-of-compromise. Key separation is standard practice. |
| POS platform | Native Android (Kotlin) | NFC hardware access + hardware-backed keystore. Flutter/RN can't do either reliably. |
| POS security | Hardware-backed keystore + server-side attestation | Client-side root detection is a speed bump. Server-side enforcement is the wall. |
| Backend language | Go | Performance per dollar. Single binary. Easy deployment. |
| Architecture (Phase 1) | Single Go binary + PostgreSQL | No microservices, no MQ, no Redis. Add when traffic demands. |
| Database | PostgreSQL | ACID for money. Also job queue. No debate. |
| Float accounting | Double-entry ledger with clearing account | Every paisa tracked. Timing differences handled. NRB audit-ready from day one. |
| Settlement model | Daily settlement window, sync-gated | No sync → no settlement. Reduces complexity, dispute noise, and float instability. |
| HSM scope | ROOT_MASTER_KEY only | Don't over-apply. YubiHSM2 for the one key that matters. |
| Provisioning security | Controlled environment, HSM-connected, CLI-only | Provisioning tool compromise = system compromise. Treat accordingly. |
| Message queue | PostgreSQL job table → NATS only if >5K POS | No separate MQ until profiling forces it. |
| Companion app | React Native | Cross-platform for the optional app. NFC not critical here. |
| Cloud | Self-hosted VPS | Cost. Data sovereignty. NRB may require Nepal-based hosting. |
| Initial deployment | Docker Compose | Simple. K8s later. |
| Device health enforcement | Server-side (sync-time attestation validation) | Do not rely on client-side alone. Merchants will root devices. |
| Strategic scope | Closed-loop pilot first → national rail | Prove the model before scaling. Architecture supports both. |

---

## Open Questions

1. **NRB License Category** — PSP vs PSO? Legal consultation scheduled. Stored-value cards likely require PSP license. Budget for minimum capital requirement.
2. **Pilot Target** — University campus or bus network? Both have clear card-type use cases. Need to assess: which has simpler agent/merchant onboarding?
3. **Card Personalization** — In-house card printing/encoding or outsource to card vendor? In-house gives control but needs equipment (~$5K for a desktop card printer + encoder).
4. **Escrow Bank Partner** — Which bank will hold the safeguarded escrow account for 1:1 float backing? Must be NRB-regulated Class A bank.
5. **Card Expiry & Replacement** — Policy for expired cards? Auto-transfer balance on replacement? Need to define card lifecycle policy.
6. **Dispute Resolution** — Offline transactions have no real-time reversal. Process: customer files dispute → server checks card log vs POS log on next sync → resolution within N days. Policy TBD.
7. **KYC Tiers** — Low-value cards (< NPR 5,000) may qualify for simplified KYC. High-value cards may require full KYC. Await NRB guidance.
8. **Merchant Loss Cap** — What is the maximum unsynced amount a merchant bears risk for? Should this be insured? Tiered by merchant category?
9. **Clearing SLA** — Maximum time an agent deposit can sit in clearing before escalation? 24h? 48h?

---

## Repository Structure (Planned)

```
go-payment/
├── cmd/
│   ├── server/          # Main API server entry point (single binary)
│   └── cardtool/        # CLI for card provisioning (runs ONLY on provisioning stations)
├── internal/
│   ├── auth/            # Authentication & authorization
│   ├── card/            # Card management service
│   ├── float/           # Float ledger, double-entry accounting, clearing, invariant checks
│   ├── transaction/     # Transaction processing & sync
│   ├── merchant/        # Merchant management + receivables tracking
│   ├── terminal/        # Terminal registration, device attestation, server-side health checks
│   ├── agent/           # Agent & top-up management
│   ├── concession/      # Concession rules engine
│   ├── settlement/      # Daily settlement calculations (sync-gated)
│   ├── fraud/           # Fraud detection (counter gaps, sync anomalies)
│   ├── compliance/      # NRB reporting, compliance snapshots, float invariant checks
│   ├── sync/            # POS sync protocol + attestation validation
│   ├── jobs/            # PostgreSQL-based job queue
│   └── common/          # Shared utilities, crypto helpers
├── pkg/
│   └── desfire/         # DESFire protocol library (Go, for card provisioning tool)
├── api/
│   └── openapi/         # OpenAPI 3.0 spec
├── migrations/          # PostgreSQL migrations (float ledger tables first)
├── deployments/
│   ├── docker-compose.yml
│   └── nginx/
├── web/
│   └── admin/           # Next.js admin dashboard
├── pos/                 # Android POS app (Kotlin)
├── app/                 # React Native companion app (Phase 3)
├── docs/
│   └── PLANNING.md      # This document
├── scripts/             # Utility scripts
├── go.mod
├── go.sum
└── README.md
```

---

## Strategic Positioning

If executed correctly, this system becomes:
- **Transport card** — buses, microbuses, cable cars
- **Welfare distribution system** — government subsidies, social security
- **Municipality subsidy tool** — targeted benefits for citizens
- **University ID/payment hybrid** — campus card for canteen, library, transport
- **Disaster response disbursement rail** — rapid aid distribution without internet
- **Cooperative payment network** — rural cooperatives as agent network

**This is not a wallet. This is public infrastructure.**
