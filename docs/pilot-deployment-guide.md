# Pilot Deployment Guide

## Prerequisites

- Hetzner VPS (CX31 or higher: 4 vCPU, 8 GB RAM, 80 GB SSD)
- Ubuntu 24.04 LTS
- Domain name pointed to VPS IP (e.g., `pay.example.np`)
- SSH access configured with key-based auth

## Initial Server Setup

```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# Install Docker Compose
sudo apt install docker-compose-plugin -y

# Install AWS CLI (for S3 backups)
sudo apt install awscli -y

# Install PostgreSQL client (for manual backup/restore)
sudo apt install postgresql-client-16 -y

# Create app directory
sudo mkdir -p /opt/gopay
sudo chown $USER:$USER /opt/gopay
```

## Deploy Application

```bash
# Clone repository
cd /opt/gopay
git clone https://github.com/doqett/go-payment.git .

# Configure environment
cd deployments
cp .env.example .env
nano .env  # Fill in production values

# Initialize SSL certificate
cd ../scripts
chmod +x ssl-init.sh backup-db.sh restore-db.sh
DOMAIN=pay.example.np EMAIL=admin@example.np ./ssl-init.sh

# Start all services
cd ../deployments
docker compose -f docker-compose.prod.yml up -d

# Verify
curl -k https://pay.example.np/health
```

## Setup Automated Backups

```bash
# Create backup directories
sudo mkdir -p /var/backups/gopay /var/log/gopay

# Add cron job (daily at 2 AM)
crontab -e
# Add: 0 2 * * * cd /opt/gopay && source deployments/.env && scripts/backup-db.sh >> /var/log/gopay/backup.log 2>&1

# Test backup
cd /opt/gopay && source deployments/.env && scripts/backup-db.sh
```

## Pilot Card Provisioning

Batch of 100 cards for pilot:
- 40 Student cards (concession type: student)
- 30 General cards (no concession)
- 20 Senior cards (concession type: senior)
- 10 Test cards (for development/QA)

Cards are provisioned using `cmd/cardtool/` on an HSM-connected workstation only.
See `scripts/hsm-init.sh` for HSM setup.

## Merchant Onboarding

1. Register merchant via admin dashboard or API
2. Create float account for merchant
3. Register POS terminal (device ID from merchant's Android device)
4. Install signed POS APK on merchant device
5. Configure POS app with server URL and terminal credentials
6. Run test transaction

## Agent Onboarding

1. Register agent via admin dashboard
2. Create float account for agent
3. Agent deposits cash to bank escrow account
4. Admin confirms deposit → agent float credited
5. Agent can now top up cards at their location

## Monitoring Setup

- Grafana: `https://pay.example.np/grafana/` (admin login required)
- Health check: `https://pay.example.np/health`
- Readiness: `https://pay.example.np/ready`

## Important Commands

```bash
# View logs
docker compose -f docker-compose.prod.yml logs -f server

# Restart server
docker compose -f docker-compose.prod.yml restart server

# Manual settlement run
curl -X POST https://pay.example.np/api/v1/settlements/calculate -d '...'

# Manual fraud detection
curl -X POST https://pay.example.np/api/v1/fraud/detect

# Check compliance
curl https://pay.example.np/api/v1/compliance/latest

# Database shell
docker compose -f docker-compose.prod.yml exec postgres psql -U gopay
```
