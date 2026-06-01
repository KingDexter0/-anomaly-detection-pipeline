#!/usr/bin/env bash
set -euo pipefail

HOST="http://localhost:8080/ingest"
PAYLOAD='{"metric_name":"cpu_usage","value":45.5,"timestamp":"2026-06-01T10:00:00Z"}'
CONCURRENT=50

mkdir -p $(dirname "$0")/tmp

echo "Running $CONCURRENT concurrent POST /ingest requests..."

for i in $(seq 1 "$CONCURRENT"); do
  bash -c "curl -s -o \"$(dirname \"$0\")/tmp/resp_$i.json\" -w '%{http_code}' \
    -X POST \"$HOST\" \
    -H 'Content-Type: application/json' \
    -d '$PAYLOAD' > \"$(dirname \"$0\")/tmp/status_$i.txt\"" &
  echo "Request $i started"
  sleep 0.02
done

wait

success=0
failed=0
for i in $(seq 1 "$CONCURRENT"); do
  code=$(cat "$(dirname "$0")/tmp/status_$i.txt" 2>/dev/null || echo "000")
  if [ "$code" = "202" ]; then
    success=$((success + 1))
  else
    failed=$((failed + 1))
    echo "Request $i returned status $code"
  fi
done

echo "\nResults:"
echo "  succeeded: $success"
echo "  failed:    $failed"

echo "Load test complete. Check the Python engine logs to verify anomaly detection outputs."
