#!/usr/bin/env bash
# SSL certificate initialization using Let's Encrypt + Certbot
# Run this ONCE on the production server before starting the full stack.
#
# Usage: DOMAIN=pay.example.np EMAIL=admin@example.np ./ssl-init.sh

set -euo pipefail

DOMAIN="${DOMAIN:?Set DOMAIN environment variable (e.g., pay.example.np)}"
EMAIL="${EMAIL:?Set EMAIL environment variable for Let's Encrypt notifications}"
COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

echo "=== SSL Certificate Initialization ==="
echo "Domain: ${DOMAIN}"
echo "Email:  ${EMAIL}"

# Start nginx with HTTP-only config for ACME challenge
echo "Starting nginx for ACME challenge..."
docker compose -f "${COMPOSE_FILE}" up -d nginx

# Request certificate
echo "Requesting certificate from Let's Encrypt..."
docker compose -f "${COMPOSE_FILE}" run --rm certbot \
  certbot certonly \
  --webroot \
  --webroot-path=/var/www/certbot \
  --email "${EMAIL}" \
  --agree-tos \
  --no-eff-email \
  -d "${DOMAIN}"

echo "Certificate obtained. Restarting nginx with SSL..."
docker compose -f "${COMPOSE_FILE}" restart nginx

echo "=== SSL initialization complete ==="
echo "Certificate will auto-renew via certbot container."
