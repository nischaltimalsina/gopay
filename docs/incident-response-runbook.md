# Incident Response Runbook — Go Payment System

## Emergency Contacts

| Role | Contact | Escalation |
|------|---------|------------|
| On-call Engineer | TBD | Phone + SMS |
| System Admin | TBD | Phone |
| Security Lead | TBD | Phone (immediate for security incidents) |

---

## Severity Levels

| Level | Description | Response Time | Examples |
|-------|-------------|---------------|----------|
| P1 - Critical | System down, data integrity at risk | <15 min | Float mismatch, HSM failure, DB down |
| P2 - High | Major feature broken, fraud detected | <1 hour | Settlement failures, terminal compromise |
| P3 - Medium | Degraded performance, non-critical errors | <4 hours | Slow syncs, Redis down |
| P4 - Low | Minor issues, cosmetic | Next business day | Dashboard UI bugs, log noise |

---

## Incident Procedures

### 1. Float Mismatch (P1)

**Symptom:** Compliance check returns `status: critical`, `difference != 0`

**Detection:** `GET /api/v1/compliance/latest` returns `status: "critical"`

**Immediate Actions:**
1. **HALT all card provisioning** — Pause `cmd/cardtool/` operations
2. Check compliance snapshot: `GET /api/v1/compliance/latest`
3. Query recent compliance history: `GET /api/v1/compliance/history`
4. Check float accounts: `GET /api/v1/float/accounts?entity_type=system_reserve`

**Diagnosis:**
```sql
-- Check total card balances vs system reserve
SELECT
  (SELECT balance FROM float_accounts WHERE entity_type = 'system_reserve') AS system_reserve,
  (SELECT SUM(balance) FROM cards WHERE status = 'active') AS total_card_balance;

-- Find recent large transactions
SELECT * FROM transactions
WHERE created_at > NOW() - INTERVAL '24 hours'
ORDER BY amount DESC LIMIT 20;

-- Check for unsettled amounts
SELECT SUM(total_synced_amount - total_settled_amount) FROM merchant_receivables;
```

**Resolution:**
- If card_balance > system_reserve: Likely missed top-up float entry. Check recent card provisioning logs.
- If system_reserve > card_balance: Likely double-deducted or orphaned transactions. Check transaction duplicates.
- Contact Security Lead if intentional tampering suspected.

**Post-Incident:** Full audit of last 48 hours of float_ledger_entries.

---

### 2. Terminal Compromise (P2)

**Symptom:** Fraud alert `sync_anomaly` or `mac_mismatch` for a specific terminal

**Detection:** `GET /api/v1/fraud/alerts?type=sync_anomaly&status=open`

**Immediate Actions:**
1. **Suspend the terminal**: `POST /api/v1/terminals/{id}` with `{"status": "suspended"}`
2. Check terminal's last sync: `SELECT * FROM terminals WHERE id = ?`
3. Review recent transactions from this terminal:
```sql
SELECT * FROM transactions WHERE terminal_id = ? ORDER BY created_at DESC LIMIT 50;
```
4. Check for MAC mismatches in the sync log

**Diagnosis:**
- Terminal silent 14+ days but was active → Possible device theft or power failure
- MAC mismatches → Possible cloned device or key compromise
- Unusual transaction patterns → Run velocity check

**Resolution:**
- Legitimate (power outage, merchant closed): Reactivate terminal, mark alert as false_positive
- Suspected compromise: Revoke terminal, replace device, rotate terminal key
- Confirmed fraud: Revoke terminal, blacklist all cards used on it, file report

---

### 3. Card Compromise (P2)

**Symptom:** Fraud alert `counter_gap` or `velocity` for a specific card

**Detection:** `GET /api/v1/fraud/alerts?type=counter_gap&status=open`

**Immediate Actions:**
1. **Blacklist the card**: `POST /api/v1/blacklist` with card UID
2. Check card counter gaps:
```sql
SELECT card_uid, card_counter, terminal_id, created_at
FROM transactions WHERE card_uid = ?
ORDER BY card_counter;
```
3. Notify cardholder (if contact available)

**Diagnosis:**
- Counter gap of 5-10: Likely POS went offline and data lost → Check terminal sync status
- Counter gap of 20+: Likely cloned card or replay attack → Security investigation
- Velocity violation: Card used at unusual speed → Check terminal locations

**Resolution:**
- Lost POS data: Coordinate with merchant to recover offline transactions
- Cloned card: Blacklist permanently, issue replacement card, audit all transactions
- False positive: Unblacklist card, resolve alert

---

### 4. HSM Failure (P1)

**Symptom:** Card provisioning fails, key diversification errors

**Immediate Actions:**
1. **HALT all card provisioning immediately**
2. Check SoftHSM/YubiHSM status: `pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so -T`
3. Check container: `docker logs gopay-softhsm`

**Diagnosis:**
- Token not initialized → Re-run `scripts/hsm-init.sh`
- Device not found (YubiHSM) → Check USB connection, restart pcscd
- Corrupted token → Restore from HSM backup

**Resolution:**
- SoftHSM: Reinitialize token, restore master key from secure backup
- YubiHSM: Check physical device, restart, contact manufacturer if hardware failure
- **CRITICAL:** ROOT_MASTER_KEY cannot be recovered if lost — ensure key ceremony backup exists

---

### 5. Database Down (P1)

**Symptom:** `/ready` endpoint returns 503, application logs show connection errors

**Immediate Actions:**
1. Check PostgreSQL: `docker logs gopay-postgres`
2. Check disk space: `df -h`
3. Check connection count: `SELECT count(*) FROM pg_stat_activity;`

**Diagnosis:**
- Disk full → Clean old WAL files, expand volume
- Too many connections → Restart server to release pool, check for connection leaks
- OOM killed → Increase container memory limit
- Corrupt data → Restore from latest backup

**Resolution:**
```bash
# Restart PostgreSQL
docker compose restart postgres

# If corrupt, restore from backup
./scripts/restore-db.sh /var/backups/gopay/latest.sql.gz

# Verify
docker compose exec postgres psql -U gopay -c "SELECT COUNT(*) FROM float_accounts;"
```

---

### 6. Settlement Failure (P2)

**Symptom:** Daily settlement job fails, bank rejects payment file

**Detection:** Settlement files stuck in `generated` or `sent` status

**Immediate Actions:**
1. Check settlement file status: `GET /api/v1/settlement-files?status=generated`
2. Check recent settlements: `GET /api/v1/settlements?status=approved`
3. Review job scheduler logs

**Diagnosis:**
- No approved settlements → Check if daily calculation ran
- Bank rejection → Check error message, fix data, regenerate file
- File generation error → Check merchant bank details

**Resolution:**
```bash
# Manually trigger daily settlement
curl -X POST https://domain/api/v1/fraud/detect

# Regenerate bank file
curl -X POST https://domain/api/v1/settlement-files/generate

# Mark failed settlement
curl -X POST https://domain/api/v1/settlements/{id}/fail -d '{"reason":"bank rejected"}'
```

---

## Monitoring Checklist

### Daily
- [ ] Compliance check returns `status: ok`
- [ ] Daily settlement ran successfully
- [ ] No P1/P2 fraud alerts open
- [ ] Database backup completed
- [ ] All terminals synced within 24 hours

### Weekly
- [ ] Review all open fraud alerts
- [ ] Check settlement reconciliation
- [ ] Review Grafana dashboards for anomalies
- [ ] Test backup restore procedure
- [ ] Review nginx access logs for suspicious patterns

### Monthly
- [ ] Full float audit (manual reconciliation)
- [ ] HSM health check
- [ ] SSL certificate expiry check
- [ ] Review and rotate service passwords
- [ ] Update container images (security patches)
