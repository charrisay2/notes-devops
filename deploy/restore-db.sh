#!/bin/bash
# notes-restore — khôi phục DB notes từ file backup .sql.gz
# Dùng: notes-restore /var/backups/notes/notes-20261228-023000.sql.gz
set -euo pipefail
FILE="${1:?Dùng: notes-restore <duong-dan-file.sql.gz>}"
[ -f "$FILE" ] || { echo "Không thấy file $FILE"; exit 1; }
ENV_FILE="${ENV_FILE:-/var/www/notes/.env}"
DB_URL="${DATABASE_URL:-$(grep -oP '^DATABASE_URL=\K.*' "$ENV_FILE" | head -1)}"
[ -n "$DB_URL" ] || { echo "Thiếu DATABASE_URL"; exit 1; }

echo "Dừng notes-api để restore an toàn..."
systemctl stop notes-api
trap 'systemctl start notes-api; echo "Đã bật lại notes-api"' EXIT

gunzip -c "$FILE" | psql "$DB_URL" -v ON_ERROR_STOP=1 -q
echo "Đã nạp lại dữ liệu từ $(basename "$FILE")"

systemctl start notes-api
trap - EXIT
for i in $(seq 1 10); do
  if curl -fsS --max-time 2 http://172.17.0.1:8081/api/health >/dev/null 2>&1; then break; fi
  sleep 1
done
curl -s http://172.17.0.1:8081/api/health; echo
curl -s http://172.17.0.1:8081/api/stats; echo
