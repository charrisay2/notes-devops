# RUNBOOK — Sổ tay ghi chú (notes-api)

Hướng dẫn xử lý nhanh khi nhận cảnh báo Telegram. Mọi lệnh chạy trên VPS `103.57.222.117` (SSH port `24700`, user `root`).

## 0. Lệnh kiểm tra nhanh (dùng chung)

```bash
# Trạng thái dịch vụ
systemctl status notes-api --no-pager
systemctl status nginx postgresql --no-pager
docker ps --format '{{.Names}}\t{{.Status}}'

# Health & metrics
curl -s http://172.17.0.1:8081/api/health
curl -s https://notes.congsinhvieen.id.vn/api/health

# Log ứng dụng (file + journal)
tail -n 50 /var/log/notes/notes.log
journalctl -u notes-api -n 80 --no-pager

# Tài nguyên
uptime; free -m; df -h /; ss -lntp | grep -E ':(8081|80|443|5432|3001|9090|3100)\b'
```

## 1. `NotesAPIDown` (critical) — notes-api không phản hồi `/metrics` hơn 1 phút

**Ý nghĩa**: Prometheus không scrape được `notes-api` (`up == 0`) quá 1 phút → app chết, treo, hoặc cổng `172.17.0.1:8081` không còn lắng nghe.

**Kiểm tra & xử lý**:
```bash
systemctl status notes-api --no-pager
journalctl -u notes-api -n 50 --no-pager
systemctl restart notes-api
sleep 2; curl -s http://172.17.0.1:8081/api/health     # mong đợi {"db":"ok","status":"ok"}
```
Nếu restart vẫn chết:
```bash
# DB còn sống không?
systemctl status postgresql --no-pager
sudo -u postgres psql -c "SELECT 1" && sudo -u postgres psql -d notes -c "SELECT count(*) FROM notes"
# Cổng có bị chiếm / bind đúng chưa?
ss -lntp | grep 8081
# Bản release hiện tại có hỏng không? → rollback bản trước
notes-rollback list
notes-rollback            # quay về bản liền trước, tự restart + health check
```
**Xác nhận**: Telegram nhận tin `RESOLVED`; panel "Notes API" trên Grafana về `UP`.

## 2. `NotesHighErrorRate` (warning) — > 5% request trả 5xx trong 5 phút

**Ý nghĩa**: app trả lỗi máy chủ (thường do DB, hết kết nối, hoặc release lỗi).

```bash
journalctl -u notes-api -n 100 --no-pager | grep -E " 5[0-9]{2} "
systemctl status postgresql --no-pager
curl -s http://172.17.0.1:8081/api/health
df -h /
```
Nếu lỗi xuất hiện ngay sau một lần deploy → `notes-rollback` rồi kiểm tra lại commit vừa push.

## 3. `NotesHighLatency` (warning) — p95 > 1 giây trong 5 phút

**Ý nghĩa**: app chậm (CPU bão hoà, DB chậm, ổ đĩa đầy, hoặc bị load test / traffic bất thường).

```bash
top -o %CPU -b -n1 | head -15
journalctl -u notes-api -n 100 --no-pager
systemctl status postgresql --no-pager
sudo -u postgres psql -d notes -c "SELECT count(*), pg_size_pretty(pg_total_relation_size('notes')) FROM notes"
df -h /
```
Kiểm tra có tiến trình `hey`/lạ đang chạy không (`ps aux | grep -E 'hey|stress'`).

## 4. `HighCPU` (warning) — CPU > 80% trong 5 phút

```bash
top -o %CPU -b -n1 | head -15
ps aux --sort=-%cpu | head -5
```
Thường gặp khi load test hoặc tiến trình lạ. Dừng tiến trình gây tốn CPU (`kill <pid>`); nếu do container giám sát: `cd /opt/monitoring && docker compose restart grafana`.

## 5. `HighRAM` (warning) — RAM dùng > 85% trong 5 phút

```bash
free -m
ps aux --sort=-%mem | head -8
docker stats --no-stream
```
Giải phóng: `docker compose -f /opt/monitoring/docker-compose.yml restart grafana` (Grafana ngốn RAM nhiều nhất); kiểm tra rò rỉ bộ nhớ của `notes-api` (RSS bất thường → `systemctl restart notes-api`).

## 6. `DiskAlmostFull` (warning) — ổ `/` dùng > 85% trong 10 phút

```bash
df -h /
du -sh /var/log/* /var/www/* /opt/* /var/backups/* 2>/dev/null | sort -h | tail
journalctl --vacuum-size=200M
ls -1t /var/backups/notes/ | tail -n +6        # backup cũ (script đã tự giữ 7 bản)
docker system df                                # image / volume thừa của Docker
```
Dọn log cũ: logrotate `/etc/logrotate.d/notes` xoay vòng hằng ngày (giữ 7 bản). Có thể xoá bớt release cũ trong `/var/www/notes/releases` (deploy tự giữ 5 bản).

## 7. `APIDown` / `NodeExporterDown` (critical) — app demo cũ / node-exporter

```bash
pm2 status
pm2 logs demo-api --lines 50 --nostream     # app demo của bài trước
cd /opt/monitoring && docker compose ps
docker compose restart node-exporter
```

## 8. Backup & restore

```bash
# Backup thủ công
/usr/local/bin/notes-backup          # → /var/backups/notes/notes-<TS>.sql.gz + gửi Telegram
tail -n 5 /var/log/notes-backup.log

# Restore (dừng app → nạp dump → bật lại → health + stats)
notes-restore /var/backups/notes/notes-20261227-215147.sql.gz
curl -s https://notes.congsinhvieen.id.vn/api/stats
```

## 9. Rollback release

```bash
notes-rollback list          # danh sách release, dấu * là bản đang chạy
notes-rollback               # về bản liền trước
notes-rollback 20261227-221417   # về release cụ thể
```

## 10. Sự cố chứng chỉ HTTPS

```bash
certbot certificates
systemctl list-timers | grep certbot
certbot renew --dry-run
nginx -t && systemctl reload nginx
```

## 11. Khi nào escalate

- Đã `notes-rollback` + restart mà vẫn 5xx / chết → kiểm tra ổ đĩa, DB, nhà cung cấp VPS (console).
- Mất kết nối SSH → dùng console của nhà cung cấp, kiểm tra `ufw status`, `systemctl status ssh`.
- Sự cố chứng chỉ không tự gia hạn → chạy tay `certbot renew` rồi `systemctl reload nginx`.
