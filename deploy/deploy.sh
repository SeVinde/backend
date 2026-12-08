#!/usr/bin/env bash
# Deploy SeVinde pe server: aduce ultimele commit-uri din GitHub (SeVinde/backend + SeVinde/admin) și reconstruiește
# containerele. Folosire: ./deploy/deploy.sh [root@2.31.67.153] [/opt/sevinde]
# Prima instalare pe un server nou: vezi secțiunea „Deploy” din README.
set -euo pipefail
HOST="${1:-root@2.31.67.153}"
DIR="${2:-/opt/sevinde}"
COMPOSE="docker compose -p sevinde -f docker-compose.yml -f docker-compose.prod.yml --env-file .env.prod"
ssh "$HOST" "set -e; cd $DIR && test -f .env.prod || { echo 'Lipsește $DIR/.env.prod (vezi deploy/env.prod.example)'; exit 1; }
  git pull --ff-only && git -C admin pull --ff-only
  echo \"backend: \$(git log --oneline -1)\"; echo \"admin:   \$(git -C admin log --oneline -1)\"
  $COMPOSE up -d --build --remove-orphans && $COMPOSE ps
  for i in \$(seq 1 30); do curl -sf 127.0.0.1:\${API_BIND_PORT:-8095}/healthz && exit 0; sleep 2; done; echo 'API-ul nu răspunde'; exit 1"
