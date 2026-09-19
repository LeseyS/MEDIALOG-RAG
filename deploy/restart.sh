#!/usr/bin/env bash
set -euo pipefail

cd /opt/medialog

docker compose pull
docker compose up -d --remove-orphans

for attempt in $(seq 30); do
	if docker compose exec -T api wget -q -O - http://127.0.0.1:8080/api/v1/health; then
		echo
		echo "deployed after ${attempt} attempts"
		exit 0
	fi
	sleep 2
done

echo "api did not answer on /api/v1/health"
docker compose ps
docker compose logs --tail 50 api
exit 1
