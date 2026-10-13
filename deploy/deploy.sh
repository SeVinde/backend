#!/usr/bin/env bash
# Deploy SeVinde pe server: rsync + docker compose build. Folosire: ./deploy/deploy.sh root@162.55.47.131
set -euo pipefail
HOST="${1:?ex: root@162.55.47.131}"
DIR="${2:-/opt/sevinde}"
cd "$(dirname "$0")/.."
rsync -az --delete --exclude '.git' --exclude 'node_modules' --exclude 'mobile/build' --exclude 'mobile/.dart_tool' \
  --exclude 'mobile/ios/Pods' --exclude 'backend/data' --exclude 'backend/.env' --exclude 'admin/dist' --exclude '.DS_Store' \
  ./ "$HOST:$DIR/"
ssh "$HOST" "cd $DIR && test -f .env.prod || { echo 'Lipsește $DIR/.env.prod (vezi deploy/env.prod.example)'; exit 1; } && \
  docker compose -f docker-compose.yml -f docker-compose.prod.yml --env-file .env.prod up -d --build --remove-orphans && \
  docker compose -f docker-compose.yml -f docker-compose.prod.yml --env-file .env.prod ps"
