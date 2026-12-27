  # Sổ tay ghi chú — Đồ án DevOps cuối khoá

Ứng dụng ghi chú full-stack (Go + PostgreSQL + React), được deploy thật lên VPS, tự động hoá CI/CD bằng GitHub Actions, thông báo Telegram và giám sát – cảnh báo bằng Prometheus / Alertmanager / Grafana / Loki.

| | |
|---|---|
| 🌐 Website (HTTPS) | https://notes.congsinhvieen.id.vn |
| 📊 Grafana (Viewer) | https://grafana.congsinhvieen.id.vn — tài khoản `giangvien` / `Viewer@Notes2026` · dashboard: https://grafana.congsinhvieen.id.vn/d/notes-overview (đăng nhập xong vào thẳng dashboard) |
| 💻 Source code | https://github.com/charrisay2/notes-devops |
| 🖥️ VPS | `103.57.222.117` — Ubuntu 24.04, 1 vCPU / 2 GB RAM, SSH port `24700` |
| 🎬 Video demo | `demo-capstone-notes.mp4` (7:33, thuyết minh tiếng Việt) |
| 📄 Báo cáo | [`docs/BaoCao-Capstone-So-tay-ghi-chu.pdf`](docs/BaoCao-Capstone-So-tay-ghi-chu.pdf) |

---

## 1. Tính năng ứng dụng

- **CRUD ghi chú**: tạo / xem / sửa / xoá (có hộp thoại xác nhận), hiển thị thời gian tương đối ("5 phút trước").
- **Ghim lên đầu**, **tìm kiếm** theo tiêu đề + nội dung (debounce 300 ms, không phân biệt hoa thường, escape ký tự đặc biệt của `ILIKE`), **lọc theo tag**.
- **Tag** được chuẩn hoá: bỏ `#`, chữ thường, bỏ trùng, giữ tiếng Việt có dấu (`học-tập`, `lập_trình`).
- **Thống kê nhanh**: tổng số ghi chú, đang ghim, số tag.
- **Kiểm tra dữ liệu**: tiêu đề 1–200 ký tự, nội dung ≤ 20 000, tối đa 10 tag (mỗi tag ≤ 30 ký tự, `^[\p{L}\p{N}_-]+$`).
- **API health check** `/api/health` (ping DB, trả 503 nếu DB chết) và `/metrics` (Prometheus).
- Giao diện React 19 + Vite, có skeleton loading, thông báo toast, ErrorBoundary, responsive.

## 2. Kiến trúc

```
                      HTTPS (443)  ── HTTP 80 → 301
 Người dùng ───────────────► Nginx (Let's Encrypt: notes., grafana., …)
                               │
                 ┌─────────────┴──────────────┐
                 ▼                            ▼
      /  → React dist (tĩnh)        /api → notes-api 172.17.0.1:8081
      /var/www/notes/current/dist          (systemd, user `notes`)
      /metrics → 404 (bị Nginx chặn)              │
                                                  ▼
                                     PostgreSQL 16 (chỉ 127.0.0.1:5432)
                                                  ▲
      ┌───────────────────────────────────────────┘
      │  Giám sát (Docker, /opt/monitoring, mạng 172.18.0.0/16)
      │  Prometheus :9090 ──► Alertmanager :9093 ──► Telegram
      │     ├─ job notes-api   (host.docker.internal:8081/metrics)
      │     ├─ job node-exporter (9100)
      │     └─ job demo-api (5001) + các job cũ
      │  Grafana :3001 (127.0.0.1, sau Nginx HTTPS) ──► datasource Prometheus + Loki
      │  Promtail (đọc /var/log/notes/*.log) ──► Loki :3100
      └────────────────────────────────────────────
```

Mọi cổng nội bộ chỉ nghe `127.0.0.1` hoặc địa chỉ mạng Docker; Internet chỉ vào được qua Nginx 80/443 và SSH 24700.

## 3. Công nghệ

| Thành phần | Công nghệ |
|---|---|
| Backend | Go 1.23, Gin v1.10, pgx/v5, prometheus/client_golang |
| CSDL | PostgreSQL 16 (role `notes`, database `notes`) |
| Frontend | React 19, Vite 8, axios |
| Web server / TLS | Nginx 1.24, Let's Encrypt (certbot webroot), HTTP → 301 |
| Chạy nền | systemd (`notes-api.service`, user thường `notes`, `Restart=always`, hardening) |
| CI/CD | GitHub Actions: `ci.yml`, `deploy.yml`, `uptime.yml` |
| Giám sát | Prometheus v2.53, node-exporter v1.8.1, Alertmanager v0.27, Grafana 11.1, Loki 3.1, Promtail 3.1 |
| Thông báo | Telegram Bot API (Alertmanager + workflow deploy + backup + uptime) |

## 4. Cấu trúc thư mục

```
notes-devops/
├─ .github/workflows/
│  ├─ ci.yml                  # CI: go vet + go test + go build, npm ci + npm run build
│  ├─ deploy.yml              # CD: test → build → SCP → release → restart → health check → Telegram
│  └─ uptime.yml              # cron 5 phút: gọi /api/health từ ngoài VPS, fail → Telegram
├─ backend/
│  ├─ main.go                 # router, logging, graceful shutdown, /metrics
│  ├─ handlers.go             # health, stats, CRUD
│  ├─ notes.go                # validation, NormalizeTags, EscapeLike, BuildListQuery
│  ├─ notes_test.go           # unit test (bảng test cho validation, tag, SQL, escape LIKE)
│  ├─ metrics.go              # counter / histogram / gauge Prometheus
│  ├─ db.go, schema.sql, .env.example
├─ frontend/                  # React + Vite (src/App.jsx, App.css, …)
├─ monitoring/
│  ├─ docker-compose.yml      # prometheus, node-exporter, grafana, alertmanager, loki, promtail
│  ├─ prometheus/prometheus.yml, alert-rules.yml
│  ├─ alertmanager/alertmanager.yml.example   # token bot chỉ nằm trên VPS, KHÔNG commit
│  ├─ loki/local-config.yaml, promtail/promtail.yml
│  └─ grafana/dashboards/notes-overview.json  # dashboard 18 panel
├─ deploy/
│  ├─ nginx/{notes,grafana,acme,notes-shared}.conf
│  ├─ systemd/notes-api.service
│  ├─ backup-db.sh, restore-db.sh, notes-rollback.sh, logrotate/notes, env.example
└─ docs/                      # ảnh minh chứng, kết quả load test, báo cáo PDF
```

## 5. API

| Method | Đường dẫn | Mô tả |
|---|---|---|
| GET | `/api/health` | Ping DB; `200 {"status":"ok","db":"ok"}` hoặc `503` |
| GET | `/api/stats` | `{total, pinned, tags:[{tag,count}]}` |
| GET | `/api/notes?q=&tag=&pinned=` | Danh sách (ghim trước, mới cập nhật trước) |
| GET | `/api/notes/:id` | Chi tiết 1 ghi chú |
| POST | `/api/notes` | Tạo mới → `201` + `Location` |
| PUT | `/api/notes/:id` | Cập nhật |
| DELETE | `/api/notes/:id` | Xoá → `204` |
| GET | `/metrics` | Prometheus metrics — **Nginx trả 404** với request từ Internet |

Metrics chính (namespace `notes`): `notes_http_requests_total{method,route,status}`, `notes_http_request_duration_seconds_bucket{method,route}`, `notes_total`, `notes_created_total`, `notes_updated_total`, `notes_deleted_total`.

## 6. Chạy local

```bash
# 1) Database (PostgreSQL 16 đang chạy sẵn, tạo DB notes_dev)
createdb notes_dev

# 2) Backend
cd backend
cp .env.example .env        # sửa DATABASE_URL trỏ tới notes_dev
go run .                    # mặc định nghe 127.0.0.1:8081

# 3) Frontend (cửa sổ khác)
cd frontend
npm ci
npm run dev                 # http://localhost:5173, proxy /api → http://localhost:8081

# 4) Test
cd backend && go test -v ./...
```

## 7. Deploy lên VPS (tóm tắt)

1. **DNS**: bản ghi `A` cho `notes` và `grafana` trỏ về `103.57.222.117` (TTL 3600).
2. **User & thư mục**: tạo user hệ thống `notes`, thư mục `/var/www/notes/{releases,}`; `.env` quyền `600` (mẫu: `deploy/env.example`).
3. **Database**: `CREATE ROLE notes LOGIN PASSWORD …; CREATE DATABASE notes OWNER notes;` — PostgreSQL chỉ nghe `127.0.0.1`/`::1`.
4. **systemd**: cài `deploy/systemd/notes-api.service` (`User=notes`, `EnvironmentFile=/var/www/notes/.env`, `Restart=always`, `NoNewPrivileges`, `ProtectSystem=full`, `LogsDirectory=notes`), `systemctl enable --now notes-api`.
5. **Nginx**: `deploy/nginx/notes.conf` (HTTPS, SPA fallback, `/assets/` cache, `/api/` rate limit + proxy tới `172.17.0.1:8081`, `/metrics` → 404, security headers, gzip) và `deploy/nginx/grafana.conf` (proxy `127.0.0.1:3001`). HTTP 80 chỉ phục vụ ACME + redirect 301.
6. **HTTPS**: `certbot certonly --webroot -w /var/www/certbot --cert-name congsinhvieen.id.vn --expand --deploy-hook "systemctl reload nginx" -d …` — một chứng chỉ dùng chung cho 5 tên miền (gia hạn tự động qua timer của certbot).
7. **ufw**: chỉ cho phép `80/443` (Nginx Full), `24700/tcp` (SSH); các port nội bộ (`8081`, `5001`) chỉ mở cho dải Docker `172.16.0.0/12` để Prometheus scrape; `27017` giữ nguyên rule cũ.
8. **Monitoring**: copy `monitoring/` lên `/opt/monitoring`, tạo `alertmanager.yml` từ file mẫu (điền bot token thật), `docker compose up -d`.
9. **Backup**: cài `deploy/backup-db.sh` → `/usr/local/bin/notes-backup`, `restore-db.sh` → `/usr/local/bin/notes-restore`, `notes-rollback.sh` → `/usr/local/bin/notes-rollback`, cron `/etc/cron.d/notes-backup` (02:30 hằng ngày), logrotate `/etc/logrotate.d/notes`.

## 8. CI/CD

### 8.1 Workflows

| Workflow | Kích hoạt | Nội dung |
|---|---|---|
| **CI** (`ci.yml`) | mọi push `main` + pull request | Backend: `go vet ./...`, `go test -v ./...`, `go build`; Frontend: `npm ci`, `npm run build` |
| **Deploy** (`deploy.yml`) | push `main` | 1 job: `Test backend` → `Build binary Linux` (`CGO_ENABLED=0`) → `Build frontend` → `SCP` binary + `dist` lên VPS → tạo `releases/<TS>`, đổi symlink `current`, `systemctl restart notes-api`, health check 10 lần (fail → tự rollback về bản trước + `exit 1`) → dọn release cũ (giữ 5) → Telegram |
| **Uptime check** (`uptime.yml`) | cron `*/5 * * * *` + thủ công | Gọi `https://notes.congsinhvieen.id.vn/api/health` từ ngoài VPS (3 lần), fail → Telegram 🚨 |

- **Secrets** (chỉ nằm trong GitHub Secrets, không có trong repo): `VPS_HOST`, `VPS_PORT`, `VPS_USER`, `VPS_PASSWORD`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`.
- **Thông báo Telegram đúng 1 tin mỗi lần push**: bước `if: success()` gửi ✅ (tên người push, commit message, link website); bước `if: failure()` gửi ❌ (kèm link log Actions). Nội dung được truyền qua biến môi trường + `--data-urlencode` nên commit message có dấu nháy kép / ký tự đặc biệt vẫn gửi an toàn.
- **Code hỏng không lên production**: test fail → các bước build/copy/restart bị bỏ qua; nếu health check sau deploy fail → tự rollback symlink.

### 8.2 Lịch sử chạy thật

| Thời điểm (UTC) | Commit | CI | Deploy | Ghi chú |
|---|---|---|---|---|
| 27/12 14:49 | `f4632e0` feat: Sổ tay ghi chú | ✅ 43 s | ✅ 1m38 | Deploy đầu tiên |
| 27/12 15:00 | `362f03d` fix: script backup/rollback | ✅ 23 s | ✅ 1m15 | |
| 27/12 15:05 | `0e9b195` feat: đổi tiêu đề "Sổ tay ghi chú v2" | ✅ 24 s | ✅ 1m11 | Scene (b): website đổi tiêu đề, Telegram ✅ |
| 27/12 15:09 | `83e4f8c` test: làm hỏng unit test | ❌ | ❌ (dừng ở `Test backend`) | Scene (c): production không đổi, Telegram ❌ kèm link log |
| 27/12 15:13 | `9738689` Revert commit lỗi | ✅ | ❌ ở bước gửi Telegram | **Lỗi thật**: commit message chứa dấu `"` làm `curl` bị cắt; deploy đã thành công |
| 27/12 15:15 | `90b37b7` fix: gửi Telegram an toàn | ✅ | ✅ | Chuyển sang `env` + `--data-urlencode`; Telegram ✅ đủ nội dung |

Ảnh minh chứng: `docs/04` → `docs/10`.

## 9. Monitoring & Alert

### 9.1 Alert rules (`monitoring/prometheus/alert-rules.yml` — 8 rule)

| Alert | Ngưỡng / biểu thức | For | Mức | Hành động trong mô tả |
|---|---|---|---|---|
| `NotesAPIDown` | `up{job="notes-api"} == 0` | 1m | critical | `systemctl status notes-api` → `journalctl -u notes-api -n 50` → `systemctl restart notes-api` → `curl /api/health` |
| `NotesHighErrorRate` | tỷ lệ 5xx / tổng request (5m) > 5% | 3m | warning | xem log app, trạng thái PostgreSQL, gọi `/api/health` |
| `NotesHighLatency` | p95 độ trễ (5m) > 1s | 3m | warning | `top`, log app, trạng thái PostgreSQL, `df -h` |
| `HighCPU` | CPU > 80% (5m) | 5m | warning | `top -o %CPU`, tìm tiến trình ngốn CPU |
| `HighRAM` | RAM dùng > 85% | 5m | warning | `free -m`, `ps aux --sort=-%mem`, `docker stats` |
| `DiskAlmostFull` | ổ `/` dùng > 85% | 10m | warning | `df -h`, dọn log `journalctl --vacuum-size=200M`, xoá backup cũ |
| `APIDown` | `up{job="demo-api"} == 0` | 1m | critical | `pm2 status`, `pm2 logs demo-api` (app của bài trước) |
| `NodeExporterDown` | `up{job="node-exporter"} == 0` | 1m | critical | `docker compose ps`, restart node-exporter |

- **Alertmanager**: `group_wait 15s`, `group_interval 1m`, `repeat_interval 3h`, `send_resolved: true`; gửi Telegram qua bot riêng (token chỉ lưu trên VPS, file mẫu trong repo dùng placeholder).
- **Diễn tập sự cố (đã chạy thật)**: `systemctl stop notes-api` lúc 22:18:05 → Telegram **FIRING** `NotesAPIDown` lúc 22:19:33 (~88 s) → `systemctl start notes-api` lúc 22:19:58 → Telegram **RESOLVED** lúc 22:20:33 (~35 s). Trong lúc app chết, website hiển thị banner lỗi và gọi `/api/health` trả về `000`. Ảnh: `docs/11`, `docs/12`.

### 9.2 Grafana

- URL: https://grafana.congsinhvieen.id.vn (HTTPS qua Nginx, `GF_SERVER_ROOT_URL`, cookie `Secure`, tắt đăng ký tự do).
- Dashboard trực tiếp: **https://grafana.congsinhvieen.id.vn/d/notes-overview** — đã đặt làm dashboard trang chủ của tổ chức (`PUT /api/org/preferences` → `homeDashboardUID: notes-overview`), nên đăng nhập xong là vào thẳng dashboard. Hoặc menu **Dashboards → Sổ tay ghi chú — Vận hành (Notes DevOps)**.
- Datasource: Prometheus (`http://prometheus:9090`) và Loki (`http://loki:3100`).
- Dashboard **"Sổ tay ghi chú — Vận hành (Notes DevOps)"** (`uid: notes-overview`, 18 panel):
  - Hàng chỉ số: Notes API up (UP/DOWN), Tổng ghi chú, Request/giây, Độ trễ p95, Tỷ lệ lỗi 5xx, Uptime 24h.
  - Biểu đồ: request theo route, độ trễ p50/p95/p99, response theo status code, nghiệp vụ tạo/sửa/xoá mỗi phút, tổng ghi chú theo thời gian, CPU %, RAM %, dung lượng ổ đĩa %, load average, request theo method, uptime 7 ngày (SLO 99%).
  - Log: panel Loki `{job="notes-api"}` (log dòng `GET /api/notes -> 200 (12ms) ip=…`).
- Tài khoản cho giảng viên: **`giangvien` / `Viewer@Notes2026`** (role Viewer — chỉ xem, không sửa).
- Ảnh: `docs/02-grafana-dashboard.png`, `docs/03-grafana-loadtest.png`.

### 9.3 Log tập trung

`LOG_FILE=/var/log/notes/notes.log` → Promtail đọc `/var/log/notes/*.log` → Loki (retention 168 h) → xem trong Grafana (Explore hoặc panel Logs của dashboard). Logrotate `/etc/logrotate.d/notes`: xoay vòng hằng ngày, giữ 7 bản, `copytruncate`.

## 10. Vận hành

| Việc | Lệnh / cơ chế |
|---|---|
| Xem trạng thái | `systemctl status notes-api`, `journalctl -u notes-api -n 50 --no-pager`, `docker ps` |
| Deploy bản mới | `git push origin main` (pipeline tự làm) hoặc chạy lại workflow Deploy |
| **Rollback** | `notes-rollback` (về bản trước), `notes-rollback list`, `notes-rollback <tên-release>` |
| **Backup** | cron 02:30 hằng ngày → `/var/backups/notes/notes-<TS>.sql.gz` (giữ 7 bản, quyền 600) + gửi file qua Telegram (offsite) |
| **Restore** | `notes-restore /var/backups/notes/notes-<TS>.sql.gz` (dừng app → `psql -v ON_ERROR_STOP=1` → bật lại → health + stats) |
| Rate limit | Nginx `limit_req_zone zone=notes_api 10m rate=15r/s`, `burst=30 nodelay`, vượt → `429` |
| Reboot VPS | `notes-api`, Nginx, PostgreSQL `enabled`; 6 container `restart: unless-stopped` — đã thử `reboot` và kiểm tra lại toàn bộ |

### 10.1 Load test (hey)

| Kịch bản | Kết quả |
|---|---|
| Qua Internet: `hey -z 30s -c 40 https://notes.congsinhvieen.id.vn/api/notes` | 476 × `200`, 11 565 × `429` (rate limit hoạt động), p50 95 ms, p95 120 ms, p99 234 ms |
| Trực tiếp app (bỏ Nginx): `hey -z 30s -c 50 http://172.17.0.1:8081/api/notes` | 39 059 × `200`, **1 300,45 req/s**, trung bình 38,4 ms, p50 35,8 ms, p95 56,3 ms, p99 74,5 ms, 0 lỗi |

Chi tiết: [`docs/loadtest.txt`](docs/loadtest.txt).

### 10.2 SLO

- Mục tiêu: uptime 99% (panel "Uptime 7 ngày — SLO 99%"); đo qua `up{job="notes-api"}`.
- Sau khi diễn tập và reboot, uptime 24h tạm thời < 100% do các lần dừng chủ động — dashboard hiển thị trung thực.

## 11. Bảo mật

- HTTPS bắt buộc, HTTP → 301; HSTS; `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`.
- `/metrics` và file ẩn (`.env`, `.git`) bị Nginx trả `404`.
- `notes-api` nghe `172.17.0.1:8081`; PostgreSQL chỉ `127.0.0.1`/`::1`; Prometheus/Alertmanager/Grafana/Loki chỉ `127.0.0.1`.
- systemd hardening: `NoNewPrivileges`, `ProtectSystem=full`, `ProtectHome`, `PrivateTmp`, `ReadOnlyPaths` (chỉ ghi được `/var/log/notes`).
- ufw chỉ mở 80/443 + SSH 24700; các port scrape chỉ mở cho dải Docker.
- Không commit `.env`, token bot, mật khẩu DB, binary — đã kiểm tra bằng `git ls-files` và `.gitignore`.
- Ứng dụng: tham số hoá truy vấn (pgx), escape `%`/`_`/`\` khi `ILIKE`, giới hạn độ dài input, `http.Server` có timeout, graceful shutdown.

## 12. Sự cố thực tế đã gặp & cách xử lý

1. **Commit message có dấu `"` làm bước gửi Telegram lỗi** (run `9738689`): `curl --data-urlencode text="… ${{ github.event.head_commit.message }}"` bị shell cắt tại dấu nháy kép → tin nhắn cụt, workflow đỏ dù deploy đã thành công. **Sửa**: đưa nội dung vào `env:` (`ACTOR`, `COMMIT_MSG`, `RUN_URL`) và `printf` + `--data-urlencode`, bỏ `parse_mode=Markdown` để tránh lỗi ký tự đặc biệt.
2. **`backup-db.sh` lỗi `date: extra operand`**: định dạng `date` có dấu cách không được quote trong `$( )` → đã quote `date '+%d/%m/%Y %H:%M'`.
3. **`notes-rollback` in danh sách thay vì rollback** khi gọi không tham số → viết lại logic tham số (`list`, `prev`, `<tên>`), đã thử cả hai chiều.
4. **Grafana**: panel stat hiển thị biểu thức thay vì giá trị → bật `textMode: value`; tỷ lệ 5xx "No data" khi chưa có lỗi → thêm `or vector(0)`.
5. **Load test qua Internet toàn 429** → đúng thiết kế rate limit; để đo năng lực thật của app, chạy hey trực tiếp vào `172.17.0.1:8081` (kết quả ở mục 10.1).

## 13. Ảnh minh chứng (`docs/`)

| File | Nội dung |
|---|---|
| `01-website.png` | Website HTTPS với 5 ghi chú |
| `02-grafana-dashboard.png` | Dashboard 18 panel |
| `03-grafana-loadtest.png` | Dashboard trong lúc load test |
| `04-github-actions-running.png` | Hai workflow đang chạy khi vừa push |
| `05-deploy-success.png` | Deploy xanh (1m11s) |
| `06-telegram-success.png` | Telegram ✅ kèm tên người push + commit message |
| `07-deploy-failed-log.png` | Log đỏ ở `Test backend`, bước Telegram thất bại đã chạy |
| `08-telegram-failed.png` | Telegram ❌ kèm link log Actions |
| `09-github-actions-history.png` | Lịch sử xanh → đỏ → xanh |
| `10-telegram-success-v2.png` | Telegram ✅ sau khi sửa workflow |
| `11-telegram-firing.png` | Cảnh báo FIRING `NotesAPIDown` |
| `12-telegram-resolved.png` | Cảnh báo RESOLVED |
| `evidence-vps.txt` | `systemctl`, `ss -lntp`, `ufw status`, releases, cron, docker ps |
| `loadtest.txt` | Kết quả load test hey |

## 14. Video demo (7:33, thuyết minh tiếng Việt)

1. Giới thiệu & kiến trúc, VPS gọn và an toàn.
2. **(a)** CRUD ghi chú qua HTTPS.
3. **(b)** Sửa tiêu đề → `git push` → CI + Deploy xanh → website đổi → Telegram ✅.
4. **(c)** Làm hỏng unit test → `git push` → CI đỏ, Deploy đỏ → website không đổi → Telegram ❌ kèm link log → `git revert` → xanh trở lại.
5. **(d)** Diễn tập sự cố: `systemctl stop notes-api` → website báo lỗi → Telegram FIRING → `systemctl start notes-api` → Telegram RESOLVED.
6. Grafana dashboard.

## 15. Runbook xử lý cảnh báo

Xem [`RUNBOOK.md`](RUNBOOK.md).
