#!/bin/bash
# notes-backup — dump DB notes -> gzip -> giữ 7 bản -> gửi Telegram (offsite)
# Cài: /usr/local/bin/notes-backup (chmod 700), cron /etc/cron.d/notes-backup chạy 02:30 hằng ngày
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-/var/backups/notes}"
KEEP="${KEEP:-7}"
ENV_FILE="${ENV_FILE:-/var/www/notes/.env}"
AM_FILE="${AM_FILE:-/opt/monitoring/alertmanager/alertmanager.yml}"
CHAT_ID="${TELEGRAM_CHAT_ID:-7125906892}"

DB_URL="${DATABASE_URL:-$(grep -oP '^DATABASE_URL=\K.*' "$ENV_FILE" | head -1)}"
[ -n "$DB_URL" ] || { echo "Thiếu DATABASE_URL"; exit 1; }

mkdir -p "$BACKUP_DIR"; chmod 700 "$BACKUP_DIR"
TS=$(date +%Y%m%d-%H%M%S)
FILE="$BACKUP_DIR/notes-$TS.sql.gz"

# --clean --if-exists: file dump tự chứa DROP/CREATE → restore được vào DB đang có dữ liệu
pg_dump "$DB_URL" --clean --if-exists --no-owner --no-privileges | gzip -9 > "$FILE"
chmod 600 "$FILE"

# Giữ lại KEEP bản mới nhất
ls -1t "$BACKUP_DIR"/notes-*.sql.gz | tail -n +$((KEEP + 1)) | xargs -r rm -f

SIZE=$(du -h "$FILE" | cut -f1)
COUNT=$(ls -1 "$BACKUP_DIR"/notes-*.sql.gz | wc -l)
echo "$(date -Is) backup OK: $FILE ($SIZE), đang giữ $COUNT bản"

# Offsite: gửi file ra Telegram (lưu trên cloud Telegram, tách khỏi VPS)
BOT_TOKEN=$(grep -oP "bot_token: '\K[^']+" "$AM_FILE" 2>/dev/null | head -1 || true)
if [ -n "${BOT_TOKEN:-}" ]; then
  if curl -sS --max-time 90 -F "chat_id=$CHAT_ID" \
    -F "caption=Backup notes $(date '+%d/%m/%Y %H:%M') — $(basename "$FILE") ($SIZE)" \
    -F "document=@$FILE" \
    "https://api.telegram.org/bot$BOT_TOKEN/sendDocument" >/dev/null; then
    echo "$(date -Is) offsite OK: đã gửi Telegram"
  else
    echo "$(date -Is) WARN: gửi Telegram thất bại (file vẫn lưu local)"
  fi
else
  echo "$(date -Is) WARN: không đọc được bot_token, bỏ qua offsite"
fi
