#!/bin/bash
# notes-rollback — liệt kê hoặc quay về bản release trước của notes-api
# Dùng: notes-rollback            -> quay về bản ngay trước
#       notes-rollback list       -> liệt kê các bản
#       notes-rollback <ten-ban>  -> quay về bản chỉ định
set -euo pipefail
REL_DIR=/var/www/notes/releases
CUR=$(basename "$(readlink -f /var/www/notes/current)")
mapfile -t RELS < <(ls -1dt "$REL_DIR"/*/ | xargs -n1 basename)

if [ "${1:-list}" = "list" ] && [ $# -le 1 ]; then
  echo "Release hiện tại: $CUR"
  for r in "${RELS[@]}"; do
    if [ "$r" = "$CUR" ]; then echo "  * $r  (đang chạy)"; else echo "    $r"; fi
  done
  echo "Tổng: ${#RELS[@]} bản. Chạy 'notes-rollback' (không tham số) để quay về bản ngay trước."
  exit 0
fi

if [ $# -ge 1 ] && [ "$1" != "list" ]; then
  TARGET="$1"
  [ -d "$REL_DIR/$TARGET" ] || { echo "Không có release $TARGET"; exit 1; }
else
  TARGET=""
  for i in "${!RELS[@]}"; do
    if [ "${RELS[$i]}" = "$CUR" ]; then
      if [ $((i + 1)) -lt ${#RELS[@]} ]; then TARGET="${RELS[$((i + 1))]}"; fi
      break
    fi
  done
  [ -n "$TARGET" ] || { echo "Không còn bản cũ hơn để rollback (đang ở bản cũ nhất)."; exit 1; }
fi

echo "Rollback: $CUR -> $TARGET"
ln -sfn "releases/$TARGET" /var/www/notes/current
systemctl restart notes-api
for i in $(seq 1 10); do
  if curl -fsS --max-time 2 http://172.17.0.1:8081/api/health >/dev/null 2>&1; then
    echo "Rollback OK — đang chạy $TARGET"
    curl -s http://172.17.0.1:8081/api/health; echo
    exit 0
  fi
  sleep 1
done
echo "Rollback THẤT BẠI: health check không qua"; exit 1
