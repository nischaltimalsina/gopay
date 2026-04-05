# Monitoring & Alerting Configuration

## Grafana Alert Rules

Configure in Grafana UI at `/grafana/alerting/list` or import via provisioning.

### Critical Alerts (P1 — Immediate notification)

#### Float Mismatch
- **Query:** Compliance endpoint returns `status: critical`
- **Condition:** `compliance_status != "ok"` for > 5 minutes
- **Channel:** SMS + Phone + Slack #incidents
- **Runbook:** See `incident-response-runbook.md` §1

#### Database Down
- **Query:** `/ready` endpoint returns non-200
- **Condition:** Failed for > 1 minute
- **Channel:** SMS + Phone + Slack #incidents
- **Runbook:** See `incident-response-runbook.md` §5

#### Disk Space Critical
- **Query:** `node_filesystem_avail_bytes{mountpoint="/"} / node_filesystem_size_bytes{mountpoint="/"} * 100`
- **Condition:** < 10%
- **Channel:** SMS + Slack #incidents

### High Alerts (P2 — Within 1 hour)

#### New Fraud Alerts
- **Query:** `fraud_alerts_open_count > 0` (custom metric from `/api/v1/fraud/alerts/counts`)
- **Condition:** Any new critical/high severity fraud alert
- **Channel:** Slack #fraud-alerts + Email

#### Settlement Failure
- **Query:** Settlement job fails or file stuck in `generated` for > 6 hours
- **Condition:** Daily settlement not completed by noon
- **Channel:** Slack #settlements + Email

#### Terminal Silent
- **Query:** Active terminal with `last_sync_at` > 14 days ago
- **Condition:** Detected by fraud detection engine
- **Channel:** Slack #fraud-alerts

### Medium Alerts (P3 — Within 4 hours)

#### Redis Down
- **Query:** Redis ping fails
- **Condition:** Failed for > 5 minutes (system continues without cache)
- **Channel:** Slack #ops

#### High API Latency
- **Query:** `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))`
- **Condition:** P95 > 2 seconds for > 10 minutes
- **Channel:** Slack #ops

#### Backup Failure
- **Query:** Backup script exit code != 0
- **Condition:** Morning backup not found
- **Channel:** Slack #ops + Email

## Prometheus Alert Rules

Add to `deployments/prometheus/alerts.yml`:

```yaml
groups:
  - name: gopay_alerts
    rules:
      - alert: APIDown
        expr: up{job="gopay-server"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Go Payment API is down"

      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.05
        for: 5m
        labels:
          severity: high
        annotations:
          summary: "Error rate above 5%"

      - alert: HighLatency
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 2
        for: 10m
        labels:
          severity: medium
        annotations:
          summary: "P95 latency above 2 seconds"

      - alert: DatabaseConnectionPoolExhausted
        expr: gopay_db_open_connections / gopay_db_max_connections > 0.9
        for: 5m
        labels:
          severity: high
        annotations:
          summary: "Database connection pool near capacity"
```

## Notification Channels

| Channel | Service | Config |
|---------|---------|--------|
| Slack #incidents | Slack Webhook | `SLACK_WEBHOOK_INCIDENTS` |
| Slack #fraud-alerts | Slack Webhook | `SLACK_WEBHOOK_FRAUD` |
| Slack #ops | Slack Webhook | `SLACK_WEBHOOK_OPS` |
| Slack #settlements | Slack Webhook | `SLACK_WEBHOOK_SETTLEMENTS` |
| SMS (on-call) | Twilio / NCell API | `SMS_API_KEY` |
| Email | SMTP | `SMTP_HOST`, `SMTP_FROM` |

Configure notification channels in Grafana: Settings → Notification channels
