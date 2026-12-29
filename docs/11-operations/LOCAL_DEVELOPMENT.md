# Local Development

> Trạng thái: Draft · Phiên bản: 0.6 · Owner: DevOps Engineer · Cập nhật: 2026-12-08 (`make db-roles`; `make migrate` chạy lại bootstrap role trước khi migrate) · 2026-12-07 (`worker --job=<tên> --once`; `EW_SIS_ID_HASH_KEYS`) · 2026-12-06 (ADR-0110: `sis-mock` sang profile `sis` — `make up-sis`, không còn trong `make up`; biến `EW_SIS_CONTRACT_ENABLED`, khóa portal `sisContractEnabled`) · 2026-12-06 (§3.1: `s3-init` tạo thêm `ew-chat-assets` — thiếu bucket này thì không tải lên/publish được sticker pack ở local, phát hiện khi chạy quickstart F146) · 2026-12-06 (§5: `seed-game` publish thêm 12 main quest `[DEV]` chương 1–6, từ chối seed có tham chiếu chéo hỏng) · 2026-12-06 (§5: chạy lại `seed-content`/`seed-media`/`seed-attempts` hội tụ theo file seed — mục khác file có version mới qua workflow, mục không đổi không ghi gì; bài giao quiz F063 `follow_latest`) · 2026-12-06 (§5: `seed-content` thêm nội dung trình phát activity F063 — câu có công thức, 2 cấp gợi ý, phản hồi theo phương án, bài tập 6 dạng câu, bài giao `result_release = manual`) · 2026-12-06 (§5: `seed-game-content` gán boss qua API System Admin, `make seed-game` không gán boss nữa — F145) · 2026-12-05 (§5: `seed-game-content` thêm `seed/console` — boss khối 3 hai hiệp, quest nhóm `interdependent`, lễ hội live theo giờ chạy; `make seed-game` gán boss; `make seed-social` — club "[DEV] CLB Toán" và `student_club_creation`) · 2026-12-05 (§6.7: test Godot `test_realtime_tls_rejection.gd` đã có và xanh) · 2026-12-04 (§5.3: `loadbot -scenario battle` vào room sau `matchmaking.match.assigned`, `-mode battle_1v1`) · 2026-12-03 (§5.3: kiểm thật nickname/hub/đặt lại mật khẩu, bot chịu giới nghiêm; §4: `EW_KC_PASSWORD_TIMEOUT`) · 2026-12-03 (§5.3: `localbots` đặt nickname cho bot chưa có qua `suggestNicknames`) · 2026-12-03 (§3.1: `cdn` trả CORS cho origin portal + bản Web, F058-HLS-1) · 2026-12-03 (§3.1, §6.6, §6.7, §7: Toxiproxy profile `chaos` cho test lỗi mạng local, fixture TLS TEST-ONLY + echo server cho F092 T030 — WP-10) · 2026-11-29 (§5.4: `make seed-republish-world` — phát lại vùng thế giới mà competition chưa chiếu vì `content.published` đã quá `event_stream_retention`; `devtool world-areas` của module competition) · 2026-11-29 (§5.3: `devtool open-channel`, bot tải chat `localbots` + loadbot `reset-local`; compose đặt `EW_REALTIME_PUBLIC_URL` — F115 T036/T038) · 2026-11-29 (§8: APISIX `502` sau khi tạo lại container app — restart hai APISIX) · 2026-11-28 (§3.1: `cdn` đọc `ew-media-public`/`ew-game-bundles` nhờ bucket policy của `s3-init`, `ew-media-private` qua origin ký SigV4; §5.2: media platform gán được, phát media thật ở local) · 2026-11-28 (§5.2: `make seed-media`, `make seed-attempts` — media qua pipeline thật, golden dataset) · 2026-11-28 (§5: seed-content thêm kho câu mini-game và gán `common`; seed-game-content đổi id môn/LO giữ chỗ theo mã; migration identity phát event của tenant `common`) · 2026-11-24 (ADR-0101: bỏ Windows, client chỉ Web/Android/iOS) · 2026-11-17 (ADR-0092: mã nguồn trong `src/`, lệnh Go `go -C src/backend`; floci local chỉ nhận credential `test`/`test`, `sis-mock` ghim prism 4, Atlas chạy bằng image ghim, `make tools` cài vào `./bin`) · 2026-11-17 (modular monolith theo ADR-0074: compose 3 binary, `make dev`, biến DB theo module, bỏ URL/token gọi giữa service; floci chỉ local/CI — ADR-0075; CI GitHub Actions; bảng biến môi trường duy nhất, cổng internal/admin, tài khoản demo bổ sung, tenant QA)
> Liên quan: [DEPLOYMENT](DEPLOYMENT.md) · [ADR-0074](../adr/ADR-0074-modular-monolith-co-ranh-gioi-cuong-che.md) · [ADR-0088](../adr/ADR-0088-ci-cd-bang-github-actions.md) · [ADR-0024, ADR-0037…0042, ADR-0089](../adr/README.md) · [CONTRIBUTING](../../CONTRIBUTING.md) · [KEYCLOAK_SSO](../09-identity/KEYCLOAK_SSO.md)

**Mục đích & phạm vi.** Nguồn duy nhất về môi trường local: Docker Compose, biến môi trường local, seed, Makefile, troubleshooting. Topology/sizing môi trường thật → [DEPLOYMENT](DEPLOYMENT.md).

Mục tiêu: developer mới chạy được toàn bộ stack (3 binary backend `core-api`, `realtime`, `worker` theo ADR-0074; Keycloak, APISIX, PostgreSQL, Valkey, NATS, Godot, web) trên máy cá nhân trong **≤ 30 phút** và đăng nhập bằng tài khoản học sinh giả. Khi làm một module domain, developer chạy hạ tầng bằng container và chạy binary chứa module đó native (thường là `core-api`, hoặc cả 3 bằng `make dev`).

> Nền tảng container: **Docker** (ADR-0024). Local/dev dùng Docker Compose; staging/production dùng Docker Swarm với stack file cùng cú pháp Compose (`deploy/swarm/<env>/`), nên service, biến môi trường, healthcheck và network được giữ giống nhau giữa các môi trường. Chưa dùng Kubernetes.

> Trạng thái hiện tại: Phase 0, repository mới có tài liệu. `deploy/compose/*`, `Makefile`, `.env.example`, `src/backend/go.mod` được tạo trong Phase 1 theo đặc tả dưới đây.

## 1. Yêu cầu công cụ

| Công cụ | Phiên bản | Ghi chú |
|---|---|---|
| Git | ≥ 2.40 | Bật `core.autocrlf=input` trên Windows |
| Docker Desktop / Docker Engine / Kiri + Compose v2 | Compose ≥ 2.24 | RAM cấp cho Docker ≥ **8 GB** (3 binary + hạ tầng; trước đây 12 GB cho 6 service). Kiri (engine tương thích Docker API) dùng được thay Docker Desktop — xem §1.1 |
| Go | Stable mới nhất (≥ 1.24) | Một `go.mod` duy nhất ở `src/backend/` (ADR-0074, [ADR-0092](../adr/ADR-0092-to-chuc-ma-nguon-trong-src.md)), gồm `src/backend/{cmd,modules,pkg,tools,test}`; không dùng `go.work`. Lệnh Go chạy trong `src/backend` (`go -C src/backend …`) hoặc qua `make` |
| ent CLI | ghim trong `tools/versions.mk`, `make tools` cài vào `./bin` | Sinh code ORM từ schema (ADR-0039) |
| Atlas CLI | image ghim `arigaio/atlas:0.38.0` (`tools/versions.mk`) | Versioned migrations từng module (ADR-0039). Không cần cài local: `make` chạy Atlas bằng container trên network compose `eduworld_default` (cần `make up` trước) |
| oapi-codegen | ghim trong `tools/versions.mk`, `make tools` cài vào `./bin` | Sinh server stub từ OpenAPI public và facade (interface + DTO trong `src/backend/modules/<module>/api/`) từ spec internal (ADR-0074 mục 3) |
| golangci-lint, depguard, go-arch-lint | ghim trong `tools/versions.mk`, `make tools` cài vào `./bin` | Lint + kiểm tra phụ thuộc tầng Clean Architecture (ADR-0038) và ranh giới module (`x-allowed-callers`, ADR-0074 mục 1) |
| Godot | 4.x (ghim trong `src/game/.godot-version`) | Bản "standard" (ADR-0014) |
| Node.js | LTS hiện hành + pnpm | Cho `src/cms/frontend/` và công cụ spec (Spectral, AsyncAPI, ajv) |
| make | GNU make | Bắt buộc. Windows: `winget install ezwinports.make` (hoặc Git Bash + make, WSL) |
| Postman CLI | mới nhất | Chạy API test collection (`specs/postman/`) |
| Tùy chọn | `k6`, `pgcli`, `valkey-cli`, `nats` CLI, Android SDK + JDK 17 | |

Hệ điều hành hỗ trợ: Windows 11 (khuyến nghị WSL2 cho backend), macOS, Linux.

### 1.1. Chạy trên Kiri thay Docker Desktop (Windows)

Kiri cung cấp `docker` CLI và named pipe tương thích (`//./pipe/docker_engine` và `//./pipe/kiri`); compose, testcontainers và Atlas (container) chạy không đổi, với các điểm khác dưới đây (đã kiểm trên stack local 2026-11-21/22):

| Việc | Trên Kiri |
|---|---|
| Kiểm tra | `(Get-Command docker).Source` trỏ tới `%LOCALAPPDATA%\Kiri\bin\docker.exe`; `docker context ls` có `kiri` và `default` (cả hai tới Kiri); `docker info --format '{{.MemTotal}}'` ≥ 7,5 GB (`scripts/dev/check-docker.sh`) |
| testcontainers-go | Đặt `TESTCONTAINERS_RYUK_DISABLED=true` (Ryuk không chạy được). Không có Ryuk thì container của test bị ngắt giữa chừng còn sót: dọn bằng `docker ps --filter label=org.testcontainers=true` rồi `docker rm -f …` khi không còn test chạy. Cổng mapped mở muộn hơn Docker Desktop — `pkg/testkit` đã chờ cổng sẵn sàng; mỗi bước chờ (log, cổng) có timeout riêng (Postgres 2 phút, Valkey/NATS 1 phút) vì mặc định 60 s của testcontainers không theo `WithStartupTimeoutDefault`. RAM của Kiri chỉ đủ **một** bộ testcontainers mỗi lúc: chạy integration tuần tự |
| Build image | `docker compose build` / `up --build` (bake) bị Kiri chặn với `additional privileges requested: pass "--allow=fs.read=…"` → build bằng `docker build -f deploy/docker/<binary>.Dockerfile -t eduworld/<binary>:local .` rồi `COMPOSE_BAKE=false docker compose … --profile app up -d --no-build --wait --force-recreate core-api realtime worker` |
| Image distroless | Kiri từ chối chuyển vào thư mục làm việc sau khi đổi user: image `core-api`, `realtime`, `migrate` đặt `WORKDIR /app` trước `USER 10001:10001` (đã có trong Dockerfile) |
| Build treo ở `booting buildkit` | Builder `kiri-build` (container `buildx_buildkit_kiri-build0`) có thể chạy mà không có `buildkitd` → build bằng builder đang chạy: `DOCKER_CONTEXT=default docker build --builder default --load -f deploy/docker/<binary>.Dockerfile …` (thiếu `--load` thì image chỉ nằm trong cache build, compose vẫn chạy image cũ) |
| Cổng host `5432`/`4222` đã bị dự án khác giữ | `docker start` container cũ báo `port is already allocated` → file override ngoài repo đặt `ports: !override ["15432:5432"]` cho `postgres` (và `14222:4222` cho `nats`), thêm `-f <override>` vào mọi lệnh compose (container được tạo lại, volume dữ liệu giữ nguyên; tạo lại `postgres` thì `docker restart eduworld-keycloak-1`) |
| Giải phóng RAM | `docker stats --no-stream`; builder nhàn rỗi `buildx_buildkit_*` (~900 MB) có thể `docker stop`, tự bật lại khi build |

## 2. Cấu trúc mã nguồn backend

Cây thư mục `src/backend/go.mod`, `src/backend/pkg/`, `src/backend/modules/<module>/`, `src/backend/cmd/{core-api,realtime,worker}` theo Clean Architecture: nguồn duy nhất ở [BACKEND_DESIGN](../07-backend/BACKEND_DESIGN.md) và [SYSTEM_ARCHITECTURE](../06-architecture/SYSTEM_ARCHITECTURE.md). Tài liệu này chỉ mô tả cách chạy chúng ở local.

## 3. Dịch vụ docker-compose

File: `deploy/compose/docker-compose.yml` (hạ tầng), `docker-compose.app.yml` (3 binary backend), `docker-compose.observability.yml`.

### 3.1. Hạ tầng

| Service | Image | Port host | Mục đích | Profile |
|---|---|---|---|---|
| `postgres` | `postgres:17` | 5432 | **Một container, nhiều database**: `eduworld_identity`, `eduworld_learning`, `eduworld_game`, `eduworld_competition`, `eduworld_chat`, `keycloak`. Script `deploy/postgres/init/*.sql` tạo database + role theo module `<module>_app/_platform/_readonly/_relay/_migrator/_partition_admin` (+ `chat_purger`, ADR-0089), mỗi role chỉ `CONNECT` database của module mình. Cùng topology với staging/production: một cụm, mỗi module một database (ADR-0074 mục 4) | default |
| `valkey` | `valkey/valkey:8` | 6379 | Cache, presence, queue matchmaking, rate limit, Pub/Sub realtime, seq chat. ACL user theo module (local có thể tắt) | default |
| `nats` | `nats:2.10-alpine` (`-js -sd /data -m 8222`) | 4222, 8222 | JetStream 1 node: stream `EVT_*`, `CHAT_MESSAGES`, `DLQ_*`; request/reply `ew.cmd.>` | default |
| `nats-box` | `natsio/nats-box` | — | CLI debug (`nats stream ls`, `nats consumer info ...`) | `tools` |
| `keycloak` | `quay.io/keycloak/keycloak:26.x` (`start-dev`) | 8180 | OIDC, import realm `eduworld` dev (gồm client `svc-identity` cho Keycloak Admin API) | default |
| `apisix` | `apache/apisix:3.13.0-debian` (standalone) | 9080, 9443 | Gateway **public** local: route render từ `deploy/apisix/routes/routes.yaml` vào `deploy/apisix/standalone/public/apisix.yaml` (`make apisix-render`), plugin Lua `ew-tenant-header`, `ew-login-key` mount từ `deploy/apisix/plugins` (F004) | default |
| `apisix-internal` | `apache/apisix:3.13.0-debian` (standalone) | 9180 | Gateway **internal** local: prefix nền tảng `/api/v1/admin`, `/sis`, `/game-admin`, `/game-media*` + route portal, `ip-restriction` theo `EW_ADMIN_CIDRS` (F004) | default |
| `mailpit` | `axllent/mailpit` | 8025, 1025 | Bắt email của Keycloak và email nghiệp vụ của module identity (`EW_SMTP_*`); xem tại `http://localhost:8025` | default |
| `floci` | `floci/floci:<release-tag>` (ghim tag release cụ thể; tra tag mới nhất trên GitHub Releases/Docker Hub, không commit `latest`) | 4566 | **S3 local giả lập bằng [floci](https://github.com/floci-io/floci)** (ADR-0044) — **chỉ local và CI**; staging/production dùng S3 managed tại Việt Nam hoặc Garage/SeaweedFS ([ADR-0075](../adr/ADR-0075-object-storage-production-khong-dung-floci.md)): `FLOCI_STORAGE_MODE=persistent`, `FLOCI_SERVICES_S3_ENFORCE_AUTH=true` (bắt buộc ký request như S3 thật; khi bật, floci chỉ chấp nhận credential tài khoản mặc định `test` / `test`, khóa khác bị `InvalidAccessKeyId`), volume `./data/floci:/app/data`. Cùng công cụ với staging/production (ADR-0071), khác cấu hình | default |
| `s3-init` | `floci/floci:<release-tag>-compat` (có AWS CLI; hoặc `amazon/aws-cli`) | — | Job một lần, credential `AWS_ACCESS_KEY_ID=test` / `AWS_SECRET_ACCESS_KEY=test` (chỉ local/CI): `aws --endpoint-url http://floci:4566 s3 mb s3://<bucket>` cho 7 bucket `ew-media-quarantine`, `ew-media-public`, `ew-media-private`, `ew-game-bundles`, `ew-exports`, `ew-sis-imports`, `ew-chat-assets` (tệp sticker/GIF của Game Studio, module chat — `EW_CHAT_ASSET_BUCKET`; riêng tư) (không có bucket bài nộp của học sinh: ngoài version này, ADR-0082); bật versioning cho public/private/bundles bằng `s3api put-bucket-versioning`. Bucket policy đọc công khai (`s3:GetObject`, `Principal: *`) **chỉ** cho `ew-media-public` và `ew-game-bundles` (bỏ `BlockPublicPolicy`/`RestrictPublicBuckets` của hai bucket này; các bucket còn lại giữ chặn công khai mặc định của floci — floci 2.5 không đánh giá `Condition` của policy); lifecycle 7 ngày của quarantine **không** giả lập ở local mà kiểm thử trên staging | default |
| `cdn` | `nginx:1.27-alpine` (+ njs) | 8090 | **CDN giả lập** (`deploy/cdn/`), chỉ GET/HEAD: reverse proxy tới floci (path-style `http://floci:4566/<bucket>/<key>`); `ew-media-public`/`ew-game-bundles` đọc ẩn danh nhờ bucket policy của `s3-init`, thêm `Cache-Control: immutable` cho đường dẫn có hash; `ew-media-private` chỉ nhận signed URL (`secure_link` md5 của `CdnSigner`, cùng khóa `EW_CDN_SIGNING_KEY` với `core-api`: thiếu/sai → `403`, hết hạn → `410`; HLS: token trong đường dẫn `/ew-media-private/t/<md5>/<expires>/media/<sha256>/hls_<n>/<file>` ký thư mục biến thể, nên segment tương đối của playlist dùng cùng token — [CONTENT_MODEL §7](../02-learning/CONTENT_MODEL.md)) rồi gửi request origin **ký SigV4** (`s3_origin.js`, credential `EW_S3_ACCESS_KEY`/`EW_S3_SECRET_KEY` local) — bucket vẫn private; CORS cho media: chỉ đúng origin trong `EW_CORS_ALLOWED_ORIGINS` (mặc định `http://localhost:5173`, đặt qua `EW_CDN_CORS_ALLOWED_ORIGINS`) và `EW_CORS_GAME_ORIGINS` (mặc định `http://localhost:8060`, qua `EW_CDN_CORS_GAME_ORIGINS`), không `*`, preflight `204` ([DEPLOYMENT §9](DEPLOYMENT.md#9-cdn-và-phân-phối-godot-client), `cors.js`/`cors.conf`); access log chỉ ghi method + path (không ghi `md5`/`expires`) | default |
| `clamav` | `clamav/clamav:stable` | 3310 | Quét virus cho media worker; tắt được bằng `EW_MEDIA_SCAN=disabled` để khởi động nhanh (CI và staging luôn bật) | `media` |
| `sis-mock` | `stoplight/prism:4` (mock `specs/sis/eduworld-sis-contract.v1.yaml`; không dùng prism 5: lỗi khởi động `Cannot read properties of undefined (reading 'isPrimary')`) | 4010 | SIS giả lập cho provider `contract_v1` — hoãn theo ADR-0110: chỉ chạy khi bật (`make up-sis`), app cần thêm `EW_SIS_CONTRACT_ENABLED=true` | `sis` |
| `api-mock` | `stoplight/prism:4` (`--dynamic=false`, mock `specs/openapi/eduworld-api.v1.yaml`, chỉ trả `examples`; khởi động ~1 phút do spec lớn) | 4011 | **MOCK** API cho game client khi backend chưa sẵn sàng (F060, R17): game dùng `res://config/env/mock.json` (`is_mock: true`) và hiện nhãn "MOCK" trên mọi màn; bản phát hành không chứa cấu hình này. `make up-mock` | `mock` |
| `toxiproxy` | `ghcr.io/shopify/toxiproxy:2.9.0` (cùng tag với `tests/chaos/run-chaos.sh`) | 127.0.0.1:19080, 127.0.0.1:19081, 127.0.0.1:8474 (admin) | Giả lập lỗi mạng giữa client test và APISIX (WP-10): proxy `ew-gateway` (`:19080` → `apisix:9080`, REST) và `ew-realtime` (`:19081` → `apisix:9080`, WebSocket) khai báo ở `deploy/toxiproxy/toxiproxy.json`; mọi cổng chỉ bind loopback vì admin API không xác thực. **Không** chạy trong `make up`; `make up-chaos` / `make down-chaos` ([§6.6](#66-giả-lập-lỗi-mạng-bằng-toxiproxy-profile-chaos)) | `chaos` |

### 3.2. Service ứng dụng (profile `app`)

| Service compose | Build | Port HTTP public | Port admin host (`EW_ADMIN_ADDR=:9090` trong container) | Module nạp | Database |
|---|---|---|---|---|---|
| `core-api` | `src/backend/cmd/core-api` | 8100 | 9100 | `identity`, `learning`, `game`, `competition`, `chat` | 5 database module (mỗi module một pool, role riêng) |
| `realtime` | `src/backend/cmd/realtime` | 8106 (WebSocket) | 9106 | `realtime` | — (Valkey, NATS) |
| `worker` | `src/backend/cmd/worker --profile=all` (local gộp `events` + `chat` + `jobs` trong một tiến trình; staging/production tách 3 Swarm service, [DEPLOYMENT §3.1](DEPLOYMENT.md#31-binary-và-swarm-service-backend-adr-0074)) | — | 9200 | 5 module domain | 5 database module |
| `web` | Vite dev server (native) | 5173 | — | — | — (chỉ dev: proxy `/__internal/*` → gateway nội bộ `:9180` khi đặt `EW_PORTAL_DEV_INTERNAL_GATEWAY=http://localhost:9180`, §6.4) |
| Bản Web của game | `make godot-web-preview` (native, `src/game/tools/web/serve_web.mjs` phục vụ `src/game/build/web`) | 8060 | — | — | — (origin `http://localhost:8060` được CORS các route game của gateway public và Origin WebSocket của `realtime` chấp nhận, F133 — §6.3) |

Không có cổng internal API: module gọi nhau trong tiến trình qua facade (ADR-0074 mục 3).

**Chạy một job một lần:** `go run ./cmd/worker --job=<tên> --once` (tên đầy đủ `<module>.<job>` hoặc tên job khi chỉ một module có; vd. `--job=org-membership-reconcile`) dựng registry profile `jobs`, chạy job đúng một lần với module của nó rồi thoát: mã `0` xong (in `count`), `1` sai tham số/không có job/lỗi dựng, `2` job lỗi. Thiếu `--once` → `1` (F010 T034).

### 3.3. Observability (profile `obs`)

`otel-collector` (4317/4318), `prometheus` (9095, rule `deploy/observability/prometheus/rules/`), `grafana` (3000, 14 dashboard của [MONITORING §4](MONITORING.md#4-dashboard-grafana) provision từ `deploy/observability/grafana/dashboards/`), `loki` (3100), `tempo` (3200). Local không chạy Alertmanager/GlitchTip/probe synthetic (chỉ staging/production, `obs.stack.yml`); kiểm cấu hình bằng `make obs-check` (promtool, amtool, `scripts/obs/*` trong container dùng một lần).

**Luồng mạng local:** Godot/web → `http://localhost:9080` (APISIX) → `/api/v1/*` tới `core-api`, `/realtime/v1` tới `realtime` (DEPLOYMENT §5). `realtime` gửi lệnh tới `core-api` qua NATS request/reply; event đi qua NATS JetStream. Keycloak truy cập trực tiếp `http://localhost:8180`.

**Chạy lai (hybrid):** `make up-app EXCEPT=core-api` chạy `realtime` và `worker` trong container, developer chạy `core-api` native với `make run-core-api` (tương tự `EXCEPT=worker` + `make run-worker PROFILE=chat`). `make dev` chạy cả 3 binary native trong một lệnh (worker `--profile=all`), chỉ hạ tầng chạy container. APISIX standalone local đọc upstream từ biến `EW_UPSTREAM_CORE_API`, `EW_UPSTREAM_REALTIME`, mặc định trỏ container, đổi sang `host.docker.internal` khi chạy native.

## 4. Biến môi trường

Mục này là **bảng biến môi trường duy nhất** của mọi binary; [BACKEND_DESIGN §12](../07-backend/BACKEND_DESIGN.md) và [DEPLOYMENT](DEPLOYMENT.md) chỉ link về đây. Biến chung đặt ở `.env.example` gốc; biến riêng của từng module ở `src/backend/modules/<module>/.env.example` (commit) và `.env` (không commit); binary nạp module nào thì đọc biến của module đó. Giá trị ví dụ chỉ dùng cho local.

Quy ước tên: tiền tố `EW_`; kết nối database theo module `EW_DB_<MODULE>_*` (vì `core-api`/`worker` nạp nhiều module cùng lúc); object storage `EW_S3_*`; OpenTelemetry dùng biến chuẩn `OTEL_*`. Ở local, secret và chuỗi kết nối truyền giá trị trực tiếp; ở staging/production cùng biến đó đọc từ Docker secret qua biến có hậu tố `_FILE` (bảng dưới).

| Biến local (giá trị trực tiếp) | Biến staging/production (Docker secret) | Dùng cho |
|---|---|---|
| `EW_HTTP_ADDR` | như local (`:8100` cho `core-api`, `:8106` cho `realtime`) | API public / WebSocket; `worker` không mở cổng HTTP public |
| `EW_WORKER_PROFILE` | như local (`events`, `chat`, `jobs`; local `all`) | Nhóm việc của binary `worker`, tương đương cờ `--profile` (ADR-0074 mục 2) |
| `EW_ERROR_TRACKING_DSN_FILE` | như local (Docker secret DSN GlitchTip) | Error tracking (F131, `src/backend/pkg/observability`): không đặt = tắt; gửi panic đã recover và 5xx không mong đợi, không PII |
| `EW_SWARM_EXPORTER_DOCKER_API`, `EW_SWARM_EXPORTER_INTERVAL` (15s), `EW_SWARM_EXPORTER_STACK` (`eduworld`) | như local | `swarm-exporter` (F131) — chỉ staging/production |
| `EW_GLITCHTIP_URL`, `EW_GITHUB_REPO`, `EW_GLITCHTIP_BRIDGE_ENVIRONMENTS` (`production`) | token qua `EW_GLITCHTIP_BRIDGE_TOKEN_FILE`, `EW_GLITCHTIP_API_TOKEN_FILE`, `EW_GITHUB_TOKEN_FILE` | `glitchtip-bridge` (F131) — chỉ staging/production |
| `EW_PROBE_BASE_URL`, `EW_PROBE_USERNAME`, `EW_PROBE_DEVICE_ID`, `EW_PROBE_CLIENT_VERSION`, `EW_PROBE_PLATFORM` | mật khẩu qua `EW_PROBE_PASSWORD_FILE` | Probe synthetic k6 (F131, tenant QA) — chỉ staging/production |
| `EW_DB_MONITOR_PASSWORD` | Docker secret `ops_pg_exporter_password` | Role `eduworld_monitor` (`pg_monitor`) của postgres_exporter (F131), tạo trong `deploy/postgres/init/02-roles.sh` |
| `EW_ADMIN_ADDR` | như local, cố định `:9090` trong container | Một cổng quản trị: `/livez`, `/readyz`, `/healthz`, `/metrics`, `/version`; không publish, không route qua APISIX. Chạy native dùng cổng host 9100/9106/9200 ở §3.2 để không trùng |
| `EW_DB_<MODULE>_DSN` | `EW_DB_<MODULE>_URL_FILE` | Role `<module>_app` của từng module (không BYPASSRLS, không DELETE); write context và read context khi chưa có replica |
| `EW_DB_<MODULE>_READ_DSN` | `EW_DB_<MODULE>_READ_URL_FILE` | Read context của CQRS (query handler, `port/read`, ADR-0087): kết nối chỉ đọc tới replica; để trống → dùng primary |
| `EW_DB_<MODULE>_PLATFORM_DSN` | `EW_DB_<MODULE>_PLATFORM_URL_FILE` | Chỉ worker/API liên tenant của System Admin (BYPASSRLS, có audit) |
| `EW_DB_<MODULE>_RELAY_DSN` | `EW_DB_<MODULE>_RELAY_URL_FILE` | Chỉ outbox relay (profile `events`, role `<module>_relay`, ADR-0089) |
| `EW_DB_<MODULE>_MIGRATOR_DSN` | `EW_DB_<MODULE>_MIGRATOR_URL_FILE` | Chỉ job `migrate --module=<module>` (Atlas) |
| `EW_DB_CHAT_PURGER_DSN` | `EW_DB_CHAT_PURGER_URL_FILE` | Chỉ job purge chat gameplay trong profile `chat` (ADR-0033) |
| `EW_DB_<MODULE>_PARTITION_ADMIN_DSN` | `EW_DB_<MODULE>_PARTITION_ADMIN_URL_FILE` | Chỉ job `infra-partition-maintenance` (profile `jobs`, role `<module>_partition_admin`: chỉ `EXECUTE` hàm partition, F003) |
| `EW_VALKEY_<MODULE>_USER` / `EW_VALKEY_<MODULE>_PASSWORD` | như local, mật khẩu qua `EW_VALKEY_<MODULE>_PASSWORD_FILE` | ACL user Valkey của từng module; binary mở một client cho mỗi module nạp |
| `EW_KC_ADMIN_CLIENT_ID` / `EW_KC_ADMIN_CLIENT_SECRET` | `EW_KC_ADMIN_CLIENT_ID` / `EW_KC_ADMIN_CLIENT_SECRET_FILE` | Client `svc-identity`, chỉ để module identity gọi Keycloak Admin API (ADR-0074 mục 5); không có token gọi giữa module |
| `EW_S3_ACCESS_KEY` / `EW_S3_SECRET_KEY` | `EW_S3_ACCESS_KEY_FILE` / `EW_S3_SECRET_KEY_FILE` | Object storage (local/CI: floci, giá trị cố định `test` / `test`; staging/prod: backend theo ADR-0075) |
| `EW_SMTP_HOST`, `EW_SMTP_PORT`, `EW_SMTP_FROM`, `EW_SMTP_USERNAME`, `EW_SMTP_PASSWORD` | như local, mật khẩu qua `EW_SMTP_PASSWORD_FILE` | Gửi email nghiệp vụ của module identity (thông báo vụ việc an toàn cho nhà trường, khóa tài khoản, yêu cầu break-glass); local gửi vào `mailpit` (`localhost:1025`, không auth) |
| `EW_NODE_ID` | như local | Mã node realtime (định tuyến, presence); mặc định hostname container |
| `EW_WS_MAX_CONNECTIONS`, `EW_WS_HEARTBEAT`, `EW_WS_TIMEOUT` | như local | Giới hạn kết nối WebSocket mỗi replica và nhịp heartbeat/timeout của realtime; giá trị theo `ws_*` trong [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md) |
| `EW_WS_PING`, `EW_WS_MAX_FRAME`, `EW_WS_RESUME_WINDOW`, `EW_WS_RESUME_MAX`, `EW_WS_ACCEPT_RATE`, `EW_WS_FRAME_RATE`, `EW_WS_FRAME_BURST`, `EW_WS_MOVE_RATE`, `EW_WS_RATE_VIOLATIONS`, `EW_WS_PROTOCOL_ERRORS`, `EW_WS_INFLIGHT_COMMANDS`, `EW_WS_SEND_QUEUE`, `EW_WS_SEND_STALL`, `EW_WS_WRITE_TIMEOUT`, `EW_WS_DRAIN_WINDOW`, `EW_WS_CHAT_AUTOJOIN_TTL`, `EW_PRESENCE_TTL` | như local | Tham số còn lại của gateway realtime (F090); mặc định = `ws_*`, `resume_window`, `presence_ttl` của CONFIG_DEFAULTS, chỉ đặt khi cần khác |
| `EW_CMD_TIMEOUT` | như local | Timeout request/reply NATS `ew.cmd.*` từ `realtime` tới handler trong `core-api` |
| `EW_CORS_ALLOWED_ORIGINS`, `EW_REALTIME_PUBLIC_URL` | như local | Allowlist Origin của WebSocket (portal và bản Web của game `play.<domain>`, so khớp tuyệt đối — [DEPLOYMENT §9](DEPLOYMENT.md#9-cdn-và-phân-phối-godot-client)) và URL WebSocket công khai trả trong `client-config` |
| `EW_APISIX_VALKEY_PASSWORD` | như local, từ Docker secret của gateway | Mật khẩu user ACL `apisix_ratelimit` cho plugin `ew-api-rate` (`api_rate_default`); local trống (Valkey không ACL) |
| `EW_APISIX_LOGIN_KEY_SECRET` | như local, từ Docker secret của gateway | Khóa HMAC của plugin `ew-login-key` (băm username chuẩn hóa làm khóa đếm giới hạn đăng nhập); biến môi trường của container APISIX, không nằm trong file route. Local mặc định `change-me-local` |
| Biến route gateway (`EW_UPSTREAM_CORE_API`, `EW_UPSTREAM_REALTIME`, `EW_OIDC_DISCOVERY`, `EW_PORTAL_HOST`, `EW_ADMIN_CIDRS`, `EW_RATE_*`, `EW_RATELIMIT_VALKEY_HOST`/`_PORT`/`_USERNAME` (user ACL Valkey của gateway: `apisix` ở staging/production, `default` local), `EW_REALTIME_CONN_PER_IP`, `EW_TLS`, `EW_OTEL_COLLECTOR`, `EW_CORS_ALLOWED_ORIGINS`, `EW_CORS_GAME_ORIGINS`) | `deploy/apisix/routes/env/<env>.env` của pipeline (mẫu `staging.env.example`) | Không phải biến runtime: `render.mjs` thay `${VAR}` trong `routes.yaml` khi render file standalone (local) hoặc ADC (staging/production, `--env-file` từ biến `APISIX_ROUTES_ENV` của GitHub Environment). CORS: `EW_CORS_ALLOWED_ORIGINS` (origin portal, mọi route public) và `EW_CORS_GAME_ORIGINS` (origin bản Web của game, chỉ route `cors: game`; local `http://localhost:8060`) — không `*`, không path (F133, [DEPLOYMENT §9](DEPLOYMENT.md#9-cdn-và-phân-phối-godot-client)). `EW_ADMIN_CIDRS` là allowlist của gateway internal; ngưỡng `EW_RATE_*` theo [SECURITY_ARCHITECTURE §14](../10-security/SECURITY_ARCHITECTURE.md) (đăng nhập: đếm theo từng node gateway; `EW_RATE_API_*`, `EW_RATE_SESSION_PER_MIN` và profile nhóm route `EW_RATE_AUTH_PER_MIN`, `EW_RATE_ANSWER_PER_MIN`, `EW_RATE_MEDIA_PRESIGN_PER_MIN`, `EW_RATE_TELEMETRY_PER_MIN`, `EW_RATE_SCHOOL_IMPORT_PER_HOUR` — [API_DESIGN §8](../07-backend/API_DESIGN.md#8-rate-limit): đếm chung trong Valkey; thiếu biến thì `render.mjs` dừng, nên `APISIX_ROUTES_ENV` của mỗi GitHub Environment phải có đủ) |

```dotenv
# ---- Chung (gốc) ----
EW_ENV=local
EW_LOG_LEVEL=debug
EW_LOG_FORMAT=text                          # json ở dev/staging/prod
EW_VALKEY_ADDR=localhost:6379
EW_NATS_URLS=nats://localhost:4222
EW_OIDC_ISSUERS=http://localhost:8180/realms/eduworld
EW_OIDC_AUDIENCE=eduworld-api
EW_OIDC_ALLOWED_AZP=eduworld-game-backend,eduworld-portal
EW_OIDC_ALLOWED_CLOCK_SKEW=30s
EW_OIDC_PLATFORM_MAX_AUTH_AGE=8h
EW_KC_PORTAL_CLIENT_ID=eduworld-portal            # azp của portal (guard portal_staff, F002)
EW_KC_GAME_CLIENT_ID=eduworld-game-backend        # azp của game (guard game_player, F002)
EW_GATEWAY_PUBLIC_BASE_URL=http://localhost:9080/api/v1   # tùy chọn: chỉ hiển thị ở màn Tích hợp (getIntegrationOverview, F059-2); trống = null
EW_GATEWAY_INTERNAL_BASE_URL=                     # tùy chọn: URL gateway nội bộ (không chứa user/password, query)
EW_SHUTDOWN_DRAIN_DELAY=0s                  # chờ LB thấy readyz 503 (mặc định 5s khi có HTTP public; local 0s)
EW_HTTP_SHUTDOWN_TIMEOUT=20s                # srv.Shutdown (BACKEND_DESIGN §13)
EW_WORKER_SHUTDOWN_TIMEOUT=60s              # chờ handler worker đang chạy
# ---- Object storage / CDN / media (ADR-0043, ADR-0044) ----
EW_S3_ENDPOINT=http://localhost:4566        # floci chỉ local/CI; staging/prod: endpoint S3 managed hoặc Garage/SeaweedFS (ADR-0075)
EW_S3_PUBLIC_ENDPOINT=                     # host ký URL presign PUT/GET cho trình duyệt (module learning, game, chat, identity — F053; staging/prod bắt buộc, DEPLOYMENT §9b); rỗng = EW_S3_ENDPOINT; compose: http://localhost:4566 (backend trong container gọi S3 qua http://floci:4566)
EW_S3_CORS_ALLOWED_ORIGINS=http://localhost:5173   # chỉ compose (s3-init): origin được CORS bucket ew-media-quarantine/ew-exports/ew-chat-assets/ew-sis-imports, phân tách bằng dấu phẩy, không "*"
EW_S3_REGION=us-east-1                     # floci chấp nhận region bất kỳ; dùng giá trị chuẩn để SDK ký đúng
EW_S3_FORCE_PATH_STYLE=true               # bắt buộc với floci; staging/prod theo backend được chọn
EW_S3_ACCESS_KEY=test                     # chỉ local/CI: floci (ENFORCE_AUTH=true) chỉ nhận tài khoản mặc định test/test; staging/prod lấy từ Docker secrets (ADR-0075)
EW_S3_SECRET_KEY=test
EW_CDN_BASE_URL=http://localhost:8090
EW_CDN_SIGNING_KEY=change-me-local        # ký signed URL cho ew-media-private
EW_MEDIA_SCAN=clamd://localhost:3310      # hoặc disabled
EW_CONTENT_SNAPSHOT_TTL=168h
# ---- Game Operations Console (F078; module game đọc chung EW_S3_*, EW_CDN_BASE_URL, EW_MEDIA_SCAN ở trên) ----
EW_GAME_SCHEDULED_PUBLISH_MIN_LEAD_MINUTES=5   # scheduled_publish_min_lead
EW_GAME_TEXT_REQUIRED_LANGUAGES=vi,en          # game_text_required_languages
EW_GAME_ASSETS_PER_VERSION_MAX=50              # assets_per_version_max
EW_GAME_PREVIEW_TOKEN_TTL_MINUTES=30           # preview_token_ttl
EW_GAME_RENDER_MAX_ATTEMPTS=5                  # game_render_max_attempts (rồi DLQ)
EW_GAME_RENDER_BACKOFF_SECONDS=60              # game_render_retry_backoff (lũy thừa 2, tối đa 1 giờ)
# Container game-renderer (deploy/compose/game-renderer.yml): EW_NATS_URL (hoặc EW_NATS_URLS), EW_S3_*, EW_RENDERER_GODOT
# (mặc định godot-render = xvfb-run + godot --rendering-driver opengl3), EW_RENDERER_PROJECT, EW_RENDERER_TIMEOUT=120s, EW_RENDERER_WORKDIR;
# cổng admin :9090 (health/metrics) chỉ trong network compose, không publish ra host (F001-AC-06): kiểm bằng `docker compose … exec game-renderer /app/game-renderer healthcheck`.
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318   # OTLP/HTTP (exporter otlptracehttp, F002)
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=1.0

# ---- Tích hợp bên ngoài (Keycloak Admin, SIS, object storage) — ADR-0074 mục 5 ----
# Không có URL/timeout/retry cho gọi giữa module: module gọi nhau trong tiến trình (src/backend/pkg/modcall)
EW_EXT_CLIENT_TIMEOUT=2s
EW_EXT_CLIENT_RETRY_MAX=2                   # chỉ thao tác idempotent
EW_EXT_CLIENT_CB_FAILURE_RATIO=0.5          # mở circuit breaker khi ≥ 50% lỗi trong cửa sổ
EW_KC_PASSWORD_TIMEOUT=10s                  # keycloak_password_write_timeout: mỗi lần gửi request Keycloak băm mật khẩu (≥ EW_EXT_CLIENT_TIMEOUT)
```

Ví dụ `src/backend/modules/chat/.env.example` (được `core-api` và `worker` đọc khi nạp module chat):

```dotenv
EW_DB_CHAT_DSN=postgres://chat_app:change-me-local@localhost:5432/eduworld_chat?sslmode=disable
EW_DB_CHAT_READ_DSN=                         # trống = đọc từ primary (local không có replica)
EW_DB_CHAT_PLATFORM_DSN=postgres://chat_platform:change-me-local@localhost:5432/eduworld_chat?sslmode=disable
EW_DB_CHAT_RELAY_DSN=postgres://chat_relay:change-me-local@localhost:5432/eduworld_chat?sslmode=disable
EW_DB_CHAT_MIGRATOR_DSN=postgres://chat_migrator:change-me-local@localhost:5432/eduworld_chat?sslmode=disable
EW_DB_CHAT_PURGER_DSN=postgres://chat_purger:change-me-local@localhost:5432/eduworld_chat?sslmode=disable   # chỉ job purge (ADR-0033)
EW_DB_CHAT_MAX_CONNS=20
EW_VALKEY_CHAT_USER=chat
EW_CHAT_STREAM=CHAT_MESSAGES
EW_CHAT_STREAM_REPLICAS=1                    # prod: 3
EW_CHAT_PUBLISH_TIMEOUT=2s
EW_CHAT_PERSIST_BATCH=500
EW_JOB_GAMEPLAY_CHAT_PURGE_CRON=*/15 * * * *
```

Ví dụ biến của binary (`src/backend/cmd/<binary>/.env.example`): `OTEL_SERVICE_NAME=core-api`, `EW_HTTP_ADDR=:8100`, `EW_ADMIN_ADDR=:9100` (chạy native; trong container luôn `:9090`), `EW_NATS_CREDS_FILE=` (local: không auth; staging/prod: creds của user NATS theo binary).

Biến riêng các module khác (rút gọn):

| Module | Biến đặc thù |
|---|---|
| identity | `EW_KC_ADMIN_BASE_URL=http://localhost:8180/admin/realms/eduworld` (Keycloak Admin API qua client `svc-identity`: `EW_KC_ADMIN_CLIENT_ID`/`EW_KC_ADMIN_CLIENT_SECRET` ở bảng trên; timeout/retry/circuit breaker theo `EW_EXT_CLIENT_*`), `EW_SIS_DEFAULT_PROVIDER=csv_import`, `EW_SIS_IMPORT_DIR=./deploy/seed/sis`, `EW_SIS_MOCK_BASE_URL=http://localhost:4010`, `EW_JOB_STUDENT_CLEANUP_CRON=*/10 * * * *`, `EW_JOB_STUDENT_CLEANUP_DRY_RUN=true`, `EW_GAME_MIN_CLIENT_VERSION=0.1.0` (dùng chung với module game, `min_client_version`), `EW_SMTP_HOST=localhost`, `EW_SMTP_PORT=1025`, `EW_SMTP_FROM=no-reply@eduworld.local`, `EW_PORTAL_BASE_URL=http://localhost:5173` (link đặt lại mật khẩu portal), `EW_KC_PORTAL_CLIENT_SECRET_FILE` (client confidential `eduworld-portal`, ADR-0091), `EW_KC_GAME_CLIENT_ID=eduworld-game-backend` + `EW_KC_GAME_CLIENT_SECRET_FILE` (client confidential đăng nhập game, ADR-0068), `EW_KC_TOKEN_TIMEOUT=3s` (`keycloak_token_call_timeout`, refresh/logout), `EW_KC_GRANT_TIMEOUT=10s` (`keycloak_password_grant_timeout`, password grant portal/game), `EW_GAME_LOGIN_TICKET_KEY_FILE` (base64 32 byte, AES-256-GCM của `login_ticket`), `EW_GAME_LOGIN_TICKET_TTL=2m` (`game_login_ticket_ttl`), `EW_LOGIN_IP_HASH_KEY_FILE` (HMAC `login_events.ip_hash`), `EW_PLATFORM_CURFEW=21:30-06:30` (`platform_curfew` tới khi F015 đọc platform settings), `EW_CURFEW_WARNING_MINUTES=10`, `EW_PORTAL_MENU_CATALOG` (đường dẫn `specs/portal/menu-catalog.yaml` cho `cmd/migrate`, mặc định theo repo), mặc định cài đặt khi chưa cấu hình: `EW_STUDENT_CLEANUP_DEFAULT_DAYS=180`, `EW_STUDENT_CLEANUP_NOTICE_DAYS=14`, `EW_STUDENT_CLEANUP_APPROVAL_PERCENT=10`, `EW_GAMEPLAY_CHAT_RETENTION_DAYS=7`, `EW_GAMEPLAY_CHAT_RETENTION_MIN_DAYS=3`, `EW_EPHEMERAL_CHAT_RETENTION_HOURS=24`, `EW_PLATFORM_TIMEZONE=Asia/Ho_Chi_Minh` (cũng là múi giờ hạn xác nhận trong email nhân sự), `EW_EMAIL_DELIVERY_MAX_ATTEMPTS=8` (`email_delivery_max_attempts`, F124: email thông báo vụ việc/nhắc lại/gọi trực/break-glass gửi qua job `email-sender` vào mailpit, link = `EW_PORTAL_BASE_URL` + route của danh mục portal) |
| chat (F124) | `EW_ONCALL_SHIFT_MAX_HOURS=168` (`oncall_shift_max_hours`), `EW_BREAK_GLASS_MAX_DURATION_HOURS=4` (`break_glass_max_duration_hours`, chỉ được siết 1–4), `EW_BREAK_GLASS_MAX_WINDOW_DAYS=30` (`break_glass_max_window_days`, chỉ được siết 1–30) — không đặt thì dùng mặc định CONFIG_DEFAULTS |
| learning | `EW_S3_ENDPOINT`, `EW_S3_BUCKET_MEDIA`, `EW_S3_ACCESS_KEY/SECRET_KEY`, `EW_MATH_MAX_LATEX_LENGTH=2000` (ADR-0041), `EW_MATH_MAX_SVG_BYTES=262144` (256 KB), `EW_MATH_MAX_DEPTH=20`, `EW_MATH_ALLOWED_EXTENSIONS=ams,mhchem,color` (ADR-0055), `EW_EFFICACY_PSEUDONYM_KEY_FILE` (chỉ dạng file, kể cả local: khóa HMAC-SHA256 của mã giả danh trong bộ dữ liệu nghiên cứu hiệu quả, F035-AC-33; `make dev-secrets` — tự chạy trong `make up-app` — sinh `deploy/compose/secrets/efficacy_pseudonym_key` (32 byte ngẫu nhiên base64, thư mục bị git bỏ qua), container đọc ở `/run/eduworld/secrets/efficacy_pseudonym_key`, chạy native `make run-*` trỏ thẳng file đó; thiếu file → job xuất `efficacy_dataset` `failed`, không xuất) |
| game | `EW_GAME_SESSION_HEARTBEAT_TIMEOUT=45s` (`game_session_heartbeat_timeout`), `EW_GAME_SESSION_TIMEOUT_SCAN=15s`, `EW_RT_TICKET_TTL=60s` (`realtime_ticket_ttl`), `EW_WS_TICKET_RATE=10` (`ws_ticket_rate`/phút/học sinh), `EW_REALTIME_PUBLIC_URL=ws://localhost:9080/realtime/v1` (`url` của `createRealtimeTicket`; trống → 503, F090), `EW_GAME_MIN_CLIENT_VERSION=0.1.0` (dùng chung module identity), `EW_GAME_LATEST_CLIENT_VERSION` (mặc định = tối thiểu), `EW_GAME_MAINTENANCE=false` + `EW_GAME_MAINTENANCE_MESSAGE`/`EW_GAME_MAINTENANCE_UNTIL` (RFC 3339), `EW_PLATFORM_CURFEW=21:30-06:30` (`platform_curfew`: chỉ là mặc định ban đầu; sau `platform_settings.changed` module game dùng projection `ref.platform_settings` — OQ F014-2), `EW_GAME_LOGIN_URL=http://localhost:9080/api/v1/auth/game/login` (`login.login_url` của client-config), `EW_GAME_REMEMBER_USERNAME_DEFAULT=true`, `EW_SUPPORTED_LOCALES=vi-VN,en-US`, `EW_GAME_IP_HASH_KEY_FILE` (HMAC `game.login_events.ip_hash`, ≥ 32 ký tự) — F014 |
| competition | `EW_MM_TICK=500ms` (matchmaker và `matchmaking-ticket-expiry` trong profile `jobs`, F104; mặc định 1 s), `EW_MM_LOCK_TTL=5s` (khóa matchmaker theo hàng đợi), `EW_MM_CONFIG_TTL=30s` (cache cấu hình matchmaking đã publish), `EW_BATTLE_ROOM_CHECKPOINT=5s`, `EW_HUB_TICK_HZ=10` (`hub_sync_rate`), `EW_HUB_INSTANCE_CAPACITY=40` (`hub_instance_capacity`), `EW_HUB_IDLE_CLOSE=5m` (`hub_instance_idle_close`), `EW_HUB_DISCONNECT_GRACE=30s` (`disconnect_grace` hub), `EW_INSTANCE_ID` (id owner trong lease room, mặc định hostname) — room host hub của module competition chạy trong `core-api` (F091); chỉ ghi đè cho môi trường/load test, giá trị gốc ở CONFIG_DEFAULTS |
| chat | `EW_SOCIAL_MAX_PENDING_REQUESTS=10`, `EW_SOCIAL_MAX_REQUESTS_PER_DAY=20`, `EW_SOCIAL_MAX_FRIENDS=100` (`friend_limits`), `EW_SOCIAL_FRIEND_REQUEST_TTL=168h` (`friend_request_ttl`), `EW_SOCIAL_FRIEND_CODE_TTL=10m` (`friend_code_ttl`), `EW_PRESENCE_TTL=90s` (`presence_ttl`, dùng chung gateway), `EW_SOCIAL_EXPIRY_INTERVAL=1m` (job `expire-friend-requests`), `EW_PLATFORM_TIMEZONE=Asia/Ho_Chi_Minh` (ngày của giới hạn lời mời/ngày) — F095; route `/social/*` và fan-out presence chạy trong `core-api`, consumer projection trong `worker --profile=events`, job trong `--profile=jobs`; chỉ ghi đè cho môi trường/test, giá trị gốc ở CONFIG_DEFAULTS |
| realtime | `EW_CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:8060` (portal + bản Web của game qua `make godot-web-preview`, F133; compose đặt sẵn trong `docker-compose.app.yml`) |


Biến của composition root `core-api`/`worker` (nối binary, OQ F010-2 — giá trị local trong `deploy/compose/docker-compose.app.yml`, anchor `x-module-env`; thiếu biến bắt buộc thì binary dừng và báo **tên** biến):

| Biến | Binary | Dùng cho |
|---|---|---|
| `EW_DB_<MODULE>_PLATFORM_DSN`, `EW_DB_<MODULE>_RELAY_DSN` (bắt buộc), `EW_DB_<MODULE>_READ_DSN` (tùy chọn) | `core-api`, `worker` | Pool theo role của `pkg/module.Registry.SQL` (bảng trên); relay chỉ mở ở profile `events`/`all` |
| `EW_DB_IDENTITY_PARTITION_ADMIN_DSN` | `worker` (`jobs`/`all`) | Job `partition-maintainer` của module identity (`audit.audit_logs`, `identity.login_events`) |
| `EW_OPENAPI_SPEC` | `core-api` | Đường dẫn `specs/openapi/eduworld-api.v1.yaml` để validate request (image: `/app/specs/openapi/…`) |
| `EW_PORTAL_MENU_CATALOG` | `core-api`, `worker`, `migrate` | Danh mục menu portal (workspace của `/me/permissions`, featuregate) — cũng dùng cho `cmd/migrate` (đồng bộ `platform.portal_menu_catalog` sau migration identity); image `eduworld/migrate` chứa file ở `/app/specs/portal/menu-catalog.yaml` và đặt sẵn biến này, nên job compose `migrate --all` và job Swarm `--module=identity` không cần cấu hình thêm |
| `EW_PAGE_CURSOR_KEY` / `_FILE` | `core-api`, `worker` | Khóa HMAC cursor phân trang (≥ 32 byte, `pkg/page`), giống nhau ở mọi replica |
| `EW_PRINCIPAL_CACHE_TTL` (60s), `EW_PRINCIPAL_CACHE_L1_TTL` (15s), `EW_PRINCIPAL_CACHE_L1_SIZE` (10000) | `core-api` | Cache Principal (`principal_cache`, CONFIG_DEFAULTS) |
| `EW_FEATURE_TOGGLE_CACHE_TTL` (60s) | `core-api` | Cache featuregate (`feature_toggle_cache_ttl`) |
| `EW_OIDC_JWKS_REFRESH` (10m), `EW_OIDC_JWKS_MIN_UNKNOWN_KID_INTERVAL` (1m) | `core-api` | Làm mới JWKS theo nền và khi gặp `kid` lạ [Confirmed] |
| `EW_NATS_STREAM_REPLICAS` (1) | `worker` | Số replica của `EVT_*`/`DLQ_*`/`IDENTITY_SIS_JOBS` khi worker tạo stream (prod: 3) |
| `EW_VALKEY_USERNAME`, `EW_VALKEY_PASSWORD` / `_FILE` | `core-api`, `worker` | Một client Valkey cho mỗi binary tới khi có ACL user theo module [Confirmed] |
| `EW_S3_TIMEOUT` | `core-api`, `worker` | Timeout mỗi request object storage (mặc định adapter) |
| `EW_SIS_IMPORT_BUCKET` (`ew-sis-imports`) | `core-api`, `worker` | Bucket file CSV SIS (F011) |
| `EW_SIS_SECRETS_DIR` | `core-api`, `worker` | Thư mục secret SIS `<dir>/<secret_ref>` (OQ F017-3; compose mount `deploy/compose/sis-secrets.example`, đổi bằng `EW_SIS_SECRETS_HOST_DIR`) |
| `EW_SIS_CONTRACT_ENABLED` (`false`) | `core-api`, `worker` | Bật phần SIS ngoài nhập CSV (job `sis-scheduler`, webhook SIS, tra cứu SIS khi đăng nhập) — hoãn theo ADR-0110, tham số `sis_contract_enabled` ([CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md)) |
| `EW_SIS_ALLOW_HTTP_BASE_URL`, `EW_SIS_EGRESS_PROXY_URL`, `EW_SIS_ID_HASH_KEYS`, `EW_SIS_ID_HASH_KEY` | `core-api`, `worker` | Client `contract_v1` (http chỉ cho `sis-mock`), proxy egress, khóa băm định danh khi khớp chuyển trường: `EW_SIS_ID_HASH_KEYS` = `kid:secret,…` (khóa hiện hành đầu tiên), `EW_SIS_ID_HASH_KEY` cũ = `kid default` ([SIS_INTEGRATION §9](../09-identity/SIS_INTEGRATION.md)) |
| `EW_CLAMAV_ADDR` | `worker` | clamd quét file CSV SIS (compose profile `media`); learning dùng `EW_MEDIA_SCAN` |
| `EW_MEDIA_WORK_DIR` | `worker` | Thư mục tạm của media worker (mặc định thư mục tạm của hệ điều hành) |

Issuer trong container là `http://keycloak:8180/realms/eduworld`: token chỉ được cấp qua backend (`/auth/game/login`, `/auth/portal/login`), nên mọi token mà `core-api` kiểm đều mang issuer đó; chạy `core-api` native thì đặt `EW_OIDC_ISSUERS=http://localhost:8180/realms/eduworld` và `EW_KC_ADMIN_BASE_URL=http://localhost:8180/admin/realms/eduworld`. `make up-app` sinh `EW_GAME_LOGIN_TICKET_KEY` ngẫu nhiên mỗi lần khởi động nếu shell chưa đặt.

Giá trị nghiệp vụ (cleanup_days, retention_days…) nằm trong bảng settings của module sở hữu, không nằm trong env; giá trị mặc định tra ở [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md).

Godot đọc cấu hình môi trường từ `res://config/env/<env>.json` (sinh lúc build theo `--env`; không chứa secret, không có khóa OIDC — ADR-0068); phần còn lại lấy từ `GET /game/client-config`. Ví dụ `res://config/env/local.json`:

```json
{
  "env": "local",
  "api_base_url": "http://localhost:9080/api/v1",
  "realtime_url": "ws://localhost:9080/realtime/v1",
  "cdn_base_url": "http://localhost:8090"
}
```

## 5. Dữ liệu seed

Toàn bộ dữ liệu seed là **giả**, không dùng thông tin học sinh thật.

| Seed | Vị trí | Nội dung |
|---|---|---|
| Realm Keycloak | `deploy/keycloak/realm-eduworld.dev.json` | Realm `eduworld`; client `eduworld-game-backend` (confidential, chỉ Direct Access Grants, secret local `change-me-local` chỉ dùng trong `core-api` cho module identity — ADR-0068), `eduworld-portal` (confidential, chỉ Direct Access Grants, flow `eduworld-portal-direct-grant` chỉ username + mật khẩu (không OTP — ADR-0094), secret local `change-me-local` chỉ dùng trong `core-api` cho module identity — ADR-0091; theme `eduworld-ops` chỉ cho trang action-token `UPDATE_PASSWORD` và email của Keycloak; tài khoản dev không có OTP; tài khoản dev platform có OTP seed sẵn), `eduworld-api`; client `svc-identity` (chỉ Keycloak Admin API, secret local `change-me-local` — ADR-0074 mục 5) và client provisioning của module identity; realm roles; mỗi tenant seed là một Keycloak Organization: `th-demo-a` (trường `DEMOA1`), `pgd-demo` (2 trường `DEMOB1`, `DEMOC1`), `common`, `qa-probe` (tenant QA `is_qa = true`, chỉ chứa tài khoản synthetic) |
| module identity | `src/backend/modules/identity/seed/` (`dev.yaml` + `sis/<mã trường>/students.csv`, cột = tên trường DTO của EduWorld SIS Contract 1.3.0 — không còn `classes.csv`/`enrollments.csv`, ADR-0095) | System Admin bootstrap `sa.admin` + nhân sự platform; tenant `th-demo-a` (trường `DEMOA1`), `pgd-demo` (trường `DEMOB1`, `DEMOC1`); 1 `sis_connection` `csv_import` mỗi tenant; năm học/học sinh (trường + khối) qua import CSV; nhân sự trường/đơn vị + `user_roles`; khóa `hs.locked`. Tenant chung `common` + trường ảo "EduWorld chung" có sẵn từ migration |
| module learning | `src/backend/modules/learning/seed/` (theo `specs/schemas`) | Curriculum `GDPT2018_SAMPLE` (GDPT 2018 Toán lớp 1–5 rút gọn, file `seed/curriculum/gdpt2018_math_g1_5.yaml`; publish được dù thiếu `yccd_ref`) qua `make seed-learning`; nội dung platform **đã publish** Toán khối 3 (4 câu hỏi, 1 bộ câu hỏi, 1 activity quiz, 1 bài học; thêm kho câu `pool_questions` 8 câu `true_false` + 4 câu `matching` tag `devseed-mg3-tf*`/`devseed-mg3-m*` không thuộc bộ câu hỏi/activity nào — nguồn câu của 2 mini-game DEV; file `seed/content/math_g3.dev.json`, tiêu đề có tiền tố `[DEV]`, miễn trừ audio g1_3 ghi rõ "dữ liệu dev") qua `make seed-content`, gán cùng curriculum cho `th-demo-a`, `pgd-demo`, `common` (ADR-0029, MULTITENANCY §8.3; không sao chép dữ liệu học sinh, R22); cùng lệnh nạp 2 assessment blueprint platform "[DEV] Đề Phép nhân (15 phút)" (5 câu rút từ câu hỏi của topic, 900 s) và "[DEV] Đề luyện bảng nhân" (4 câu, 600 s) rồi bài giao DEV `seed/assignments/demoa1_g3.dev.json` (1 bài activity + 1 bài question set + 2 bài đề — `graded` kết quả `after_close` và `practice` kết quả `immediate`, 5 lượt, khối 3 **trừ `hs.chi.3b`** → `EXAM_NOT_ASSIGNED`; publish thành exam session theo F042-AC-31, F064 T011/T032 — khối 3 trường `DEMOA1`, `ad.truong.a` tạo và publish qua API LMS, mở ngay, hạn 365 ngày; không có bài cho `pgd-demo`; cờ `-assignments=""` để bỏ qua); cùng lệnh nạp nội dung trình phát activity F063 `seed/content/player_g3.dev.json` (chỉ gán `th-demo-a`: quiz "[DEV] Quiz phép nhân có công thức và gợi ý" — 5 câu có công thức SVG, 2 cấp gợi ý, phản hồi theo từng phương án, câu 1 có ví dụ mẫu trong lesson "[DEV] Ví dụ mẫu: 7 × 8 từ 7 × 7" — và bài tập "[DEV] Bài tập phép nhân đủ dạng câu" 7 dạng câu, gồm câu `interactive` cân thăng bằng `balance_scale@1.0` — và quiz "[DEV] Quiz công thức trong câu chữ" 1 câu `devseed-pl-i1` có công thức viết ngay trong văn bản (`\( … \)` giữa câu ở đề, phương án, phản hồi phương án, 2 gợi ý, lời giải, một `\[ … \]` trong lời giải; SVG render sẵn, ADR-0111: học sinh nhận chỗ giữ chỗ `[[math:<sha256>]]`/`[[math-block:<sha256>]]` + bảng `math_assets`, không LaTeX)) rồi 6 bài giao `seed/assignments/demoa1_g3_player.dev.json` (5 bài `practice` — quiz và bài tập mỗi loại một bài ghim version lúc giao, một bài `follow_latest`; quiz công thức trong câu chữ một bài "[DEV] Công thức trong câu chữ (bản mới nhất)" `follow_latest` —, 1 bài `graded` với `result_release = manual`; khối 3, 10 lượt; cờ `-player=""`/`-player-assignments=""` để bỏ qua); bài học media (video/audio/mô phỏng qua pipeline media thật) bằng `make seed-media` và golden dataset (attempt học sinh qua API, câu hỏi có version lỗi để chấm lại) bằng `make seed-attempts` — [§5.2](#52-seed-mở-rộng-media-golden-dataset-make-seed-media-make-seed-attempts). Chưa seed [Proposed]: ~200 câu hỏi, học sinh tenant `common` |
| module game | `src/backend/modules/game/seed/` | 3 quest, 2 mini-game config, item cosmetic, reward rule |
| module competition | `src/backend/modules/competition/seed/` | Cấu hình matchmaking/ranking mặc định, 1 season, tournament template |
| module chat | `src/backend/modules/chat/seed/` | Chat policy mặc định platform, quick messages, danh mục từ nhạy cảm placeholder, 1 sticker pack mẫu |

Projection `ref_*` (tenant, trường, học sinh) ở các module được nạp **qua event** sau khi module identity sync SIS. Không seed trực tiếp vào bảng `ref_*`, để kiểm thử luôn đường event thật.

Tài khoản demo (mật khẩu chung `Demo@12345`, **chỉ local**):

| Username | Vai trò | Tenant / trường / lớp |
|---|---|---|
| `hs.an.3a`, `hs.binh.3a` | student | `th-demo-a` / TH Demo A / 3A |
| `hs.chi.3b` | student | `th-demo-a` / 3B |
| `hs.mai.1`, `hs.nam.2`, `hs.phuc.5` | student | `th-demo-a` / TH Demo A / khối 1, 2, 5 (username không còn chữ lớp, ADR-0095); dùng cho ma trận khối 1–9 ([TEST_STRATEGY §6.10](../12-project/TEST_STRATEGY.md#610-ma-trận-khối-19-backend)) |
| `hs.oanh.1`, `hs.son.5` | student | `pgd-demo` / TH Demo C / khối 1, 5; cùng khối với `hs.mai.1`, `hs.phuc.5` nhưng khác tenant (thử cô lập tenant theo khối) |
| `hs.dung.7a` | student | `pgd-demo` / THCS Demo B / 7A |
| `hs.giang.6a`, `hs.hoa.6a` | student | `pgd-demo` / THCS Demo B / 6A; trận đội, party `competition_team` lớp 6–7, ghép ±1 khối với `hs.dung.7a` |
| `hs.khanh.8a`, `hs.lan.9a` | student | `pgd-demo` / THCS Demo B / 8A, 9A; leaderboard `g6_9` (top 50 + ±3 quanh mình), bonus tốc độ từ lớp 6 |
| `hs.trung.a1`, `hs.trung.a2` | student | `th-demo-a` / 3A; hai tài khoản trùng một học sinh để thử gộp tài khoản |
| `hs.qa.probe` | student synthetic | `qa-probe` (tenant QA `is_qa = true`); probe đăng nhập định kỳ, smoke; bị loại khỏi mọi analytics và dashboard |
| `hs.em.4a` | student | `pgd-demo` / TH Demo C / 4A, thử chuyển trường trong cùng tenant `unit` |
| `hs.tudo` | student tenant chung (do platform tạo, khối 4) | Vào thẳng `common`, lớp ảo `common-g4` (ADR-0063) |
| `hs.locked` | student bị khóa | `th-demo-a` |
| `hs.nosis` | Keycloak user không thuộc tenant chung lẫn tenant SIS nào | `ACCOUNT_NOT_PROVISIONED`, phiên Keycloak bị thu hồi (ADR-0063) |
| `hs.lau.khongvao` / `hs.sapbidon` | student | Ứng viên dọn / "sắp bị dọn" (ADR-0032) |
| `ad.truong.a` | school_admin + role tùy chỉnh dev `dev_curriculum_approver` (`curriculum.read`, `curriculum.publish`; từ 2026-12-10, F053) | `th-demo-a` / TH Demo A; giao bài, thử thách lớp, School Learning Dashboard, nhận thông báo vụ việc an toàn; người duyệt thứ hai (khác tác giả `qlcm.truong.a`) của curriculum riêng — quy tắc bốn mắt |
| `ad.truong.b` | school_admin (trường thứ hai) | `pgd-demo` / THCS Demo B; dùng cho test cô lập: không thấy dữ liệu TH Demo A (khác tenant) và TH Demo C (cùng tenant `unit`, khác trường) |
| `qlcm.truong.a` | academic_manager (2 tenant) | `th-demo-a` (scope môn Toán) và `pgd-demo`; thử chọn tenant sau đăng nhập portal, scope `subject`, `GAME_ACCESS_STUDENT_ONLY` |
| `ad.donvi` | tenant_admin | `pgd-demo` |
| `bt.noidung.dv`, `bt.duyet.dv` | tenant_content_editor, tenant_content_reviewer | `pgd-demo`; lane duyệt `tenant`: soạn và duyệt nội dung riêng tenant, reviewer khác tác giả, không thấy task lane platform hay tenant khác |
| `cm.noidung`, `cm.duyet` | content_admin, content_reviewer | Platform (không có tenant gốc); `cm.duyet` cũng duyệt nội dung game (`game.content.review`) |
| `gd.thietke` | game_designer | Platform; Game Operations Console: soạn quest, reward rule, sticker/GIF, bản dịch game; không publish, không điều chỉnh kinh tế |
| `lo.vanhanh` | liveops | Platform; publish/rollback nội dung game, Event Builder, season track, báo cáo game analytics |
| `tc.thidau` | competition_admin | Platform; cấu hình matchmaking, ranking, season, phần thưởng thi đấu (`competition.config.*`) |
| `sa.admin` | system_admin | Platform (không có tenant gốc), liên tenant; đăng nhập chỉ bằng mật khẩu demo (không OTP — ADR-0094); System Admin bootstrap của seed identity |
| `sa.admin2` | system_admin thứ hai, kiêm `game.economy.adjust` | Platform; người duyệt thứ hai cho điều chỉnh kinh tế (tạo bởi `sa.admin` — four-eyes F075-AC-25, F075 T040; test `devseed.TestSeedHasTwoEconomyAdjustAccounts`) và yêu cầu break-glass (người duyệt khác người tạo) |
| `sm.antoan` | safety_moderator | Platform (không có tenant gốc); hàng đợi moderation mọi tenant, đọc tin nhắn chỉ trong case (`tenancy.Bypass(ctx, "moderation_case")`); đăng nhập chỉ bằng mật khẩu như mọi role platform (ADR-0094) — ADR-0072 |
| `sm.truongca` | safety_lead (= safety_moderator + `moderation.case.lead`, F012 T060) | Platform; trưởng ca Safety Team (phân case, lịch trực, đọc mọi case, sanction nặng) |

Mọi tài khoản không phải học sinh có `user_type = staff` (ADR-0081): tài khoản trường/đơn vị có `primary_tenant_id` và chỉ có role tenant; tài khoản platform (`cm.*`, `gd.*`, `lo.*`, `tc.*`, `sa.*`, `sm.*`) có `primary_tenant_id = NULL` và chỉ có role platform. Seed vi phạm bất biến này bị trigger `user_roles_scope_chk` chặn. Không có tài khoản giáo viên: Release 1.0 không có vai trò giáo viên (ADR-0072).

Kịch bản tenant ở local (đăng nhập username/password, không chọn trường — ADR-0063): `hs.an.3a` → vào thẳng `th-demo-a`; `qlcm.truong.a` đăng nhập portal → hộp chọn 2 tenant sau đăng nhập, mở game → `GAME_ACCESS_STUDENT_ONLY`; `ad.truong.b` gọi dữ liệu của `th-demo-a` → 404; `hs.tudo` → tenant chung; `hs.nosis` → `ACCOUNT_NOT_PROVISIONED`; thoát rồi mở lại game trên máy dev (thiết bị cá nhân) → tự vào lại bằng refresh token, không hiện form (ADR-0086); chạy với `device.cfg` `shared_device: true` hoặc bản Web → phải nhập lại mật khẩu; bấm Đăng xuất → token bị xóa, mở lại phải đăng nhập; `sa.admin` thấy cả 4 tenant với dropdown lọc (`qa-probe` gắn nhãn "QA"). Thử một thiết bị: chạy hai instance Godot với `--device-id` khác nhau cùng tài khoản.

Lệnh seed: `make seed` = import realm (`make keycloak-import`) → `make migrate` (mọi module) → seed từng module: `make seed-identity` (`go -C src/backend run ./modules/identity/cmd/seed`: tạo System Admin đầu tiên `sa.admin` qua use case bootstrap, rồi thay mặt `sa.admin` gọi các use case `createTenant`, `createAdminTenantSchool`, `createSisConnection`, import CSV của SIS bằng đúng pipeline `SisRun` của job import, `ProvisionStudentAccount`, tạo role tùy chỉnh của tenant (`tenant_roles` — chỉ dữ liệu dev, F053), `createTenantUser`, `grantTenantUserRole`, `lockTenantUser`; tài khoản Keycloak **không** được tạo mới mà gắn với user cùng username của realm import — `keycloak.DevAdopter`, chỉ khi `EW_ENV=local`; chạy lại không thay đổi gì) → `make seed-learning` → `make seed-game` (`go -C src/backend run ./modules/game/cmd/seed`: danh mục tạo nhân vật v1 và item mặc định qua use case publish dưới PlatformScope, F070; cùng lệnh publish thế giới F071, quest F072 và 12 main quest `[DEV]` của chương 1–6 (`seed/story`) sau khi kiểm tham chiếu chéo của seed — quest/mini-game mà NPC, chương, vùng nhắc tới phải có, đủ khối, đã gán ([README seed game](../../src/backend/modules/game/seed/README.md)); chạy lại không tạo version mới) → sau `make up-app`, `make seed-check` chờ worker phát event và projection `ref.students` của learning, game có đủ học sinh đã seed (không cần `make sis-sync`: import CSV chạy đồng bộ trong seed) → `EW_SEED_PASSWORD=<mật khẩu demo> make seed-content` (`go -C src/backend run ./modules/learning/cmd/seed-content`: đăng nhập portal bằng `cm.noidung` (tác giả), `cm.duyet` (người duyệt, khác tác giả), `sa.admin` (duyệt activity — `content_reviewer` không có `learning_content.activity.review` — và gán); tạo câu hỏi, bộ câu hỏi, activity, bài học qua API CMS công khai rồi `submit_review` → `approve` (xác nhận miễn trừ audio) → `publish`; gán curriculum và nội dung cho tenant demo qua `assignToTenants` của gateway nội bộ; URL qua `EW_SEED_API_URL`, `EW_SEED_INTERNAL_API_URL` (mặc định của Makefile: `http://localhost:9080/api/v1`, `http://localhost:9180/api/v1`); chạy lại hội tụ theo file seed — tìm lại theo tag/tiêu đề, mục không đổi không ghi gì, mục khác file có version mới qua cùng workflow (xem đoạn **Chạy lại** dưới đây); sau đó `ad.truong.a` tạo và publish bài giao DEV của `seed/assignments/demoa1_g3.dev.json` — tìm lại theo trường, khối, tiêu đề; cuối cùng nội dung trình phát F063 và bài giao của nó theo cùng cách, mỗi tài khoản chỉ đăng nhập lại khi token quá 4 phút). Tiếp theo (tùy chọn, §5.2): `EW_SEED_PASSWORD=… make seed-media` rồi `EW_SEED_PASSWORD=… make seed-attempts [VERIFY=1]`.

**Chạy lại seed nội dung learning** (`make seed-content`, `make seed-media`, `make seed-attempts`; từ 2026-12-06): không cần xóa database. Mục nội dung khác file seed (so bằng SHA-256 thân request ghi trong `change_note` `dev seed sha256:<hex>` của version do seed tạo; version không có dấu — version 1, dữ liệu nạp trước 2026-12-06 — so theo trường) được tạo version mới từ version hiện hành → cập nhật nháp → `submit_review` → `approve` → `publish` bằng đúng các tài khoản của lần chạy đầu; cha ghim version của con (quiz → câu hỏi, bộ câu hỏi → câu hỏi) có version mới trỏ sang con mới trong cùng lần chạy. Version cũ giữ `published` (R11); lượt đã bắt đầu giữ version đã ghim, lượt mới nhận version mới (CONTENT_MODEL §5.2); bài giao ghim version giữ nguyên, bài `follow_latest` nhận bản mới. Mục không đổi: không ghi gì. Chi tiết và giới hạn: [seed README — Chạy lại](../../src/backend/modules/learning/seed/README.md#chạy-lại-hội-tụ-theo-file-seed). Chưa seed [Confirmed]: `qa-probe`/`hs.qa.probe` (`createTenant` chưa đặt được `is_qa`), `hs.tudo` (`createCommonStudents` sinh mật khẩu mới), `sa.moi`; `hs.nosis` cố ý không có tài khoản; `qlcm.truong.a` giữ `academic_manager` toàn tenant (chưa có scope môn vì môn học thuộc module learning).

### 5.1. Chuyển đổi một lần ADR-0095: DROP lớp, enrollment, course, learning path, lịch, nhóm học tập (WP-R)

Migration contract của [ADR-0095 mục 8](../adr/ADR-0095-bo-khai-niem-lop-hoc-sinh-theo-khoi.md) xóa cấu trúc (bảng/cột/view/CHECK) của các khái niệm đã bỏ — ngoại lệ một lần của ADR-0070 mục 2, **chỉ hợp lệ trước lần triển khai staging/production đầu tiên** (F130 chưa triển khai; nếu đã triển khai thì không chạy, quay về phương án `retired` của ADR). Danh sách đóng ở [CODE_PLAN §4.2](../12-project/CODE_PLAN_CMS_LMS_FIRST.md#42-kế-hoạch-bỏ-khái-niệm-lớp-adr-0095).

| Module | Migration contract | Đối tượng |
|---|---|---|
| identity | `20261201000001_adr0095_drop_class_enrollment.sql` | DROP `org.classes`, `org.enrollments` (+ `_live`, RLS, FK, GRANT, 9 lớp ảo); CHECK `sis_links_type_chk`, `staging_records_entity_kind_check` bỏ `class`/`enrollment` nếu 0 dòng |
| learning | `20261230000001_adr0095_drop_class_course.sql` | DROP `ref.classes`, `ref.enrollments`, bảng F040 (`lms.courses`, `learning_paths`, `path_nodes`, `path_node_unlocks`, `schedule_items`, `study_groups`, `study_group_members`), `rollup_class_*`, `rollup_class_objective_weekly`, `rm_class_*`, `efficacy_study_classes`, `efficacy_wave_sessions`; cột `class_id`/`course_id`/`learning_path_id`/`class_id_at_assign`/`target_ref_id`/`active_classes`; dựng lại `_live` của bảng mất cột; 10 CHECK bỏ giá trị cũ nếu 0 dòng |
| competition | `20261231000004_adr0095_drop_enrollments.sql` | DROP `ref.enrollments`; CHECK `parties_type_chk` (`study_group`), `parties_visibility_chk` (`class`), `party_policies_scope_chk` (`class`) nếu 0 dòng |
| chat | `20261231000003_adr0095_check_values.sql` | Không xóa gì; CHECK `channels_type_chk` (`class`, `study_group`), `chat_policies_scope_chk` (`class`) nếu 0 dòng |

CHECK chỉ được thu hẹp khi **không còn dòng nào** (kể cả đã soft-delete) mang giá trị cũ; ngược lại migration giữ CHECK và in `NOTICE: ADR-0095: <constraint> keeps …` — domain và OpenAPI đã chặn giá trị đó, không cần làm gì thêm.

Chạy trên stack local dùng chung (container `postgres`, `EW_ENV=local`), **tuần tự từng module identity → learning → competition → chat**; mỗi module:

```bash
# 0. Dừng ghi: không chạy core-api/worker/realtime trong lúc chuyển đổi
docker compose -f deploy/compose/docker-compose.yml -f deploy/compose/docker-compose.app.yml --profile app stop core-api worker realtime

# 0b. Đưa database tới ngay trước migration DROP: áp mọi migration đang chờ TRỪ migration ADR-0095 (luôn là file cuối
#     của module). Bỏ bước này thì --verify-rollback lỗi (vd. view cũ của identity còn phụ thuộc org.enrollments).
R=$(pwd -W 2>/dev/null || pwd); DSN="postgres://identity_migrator:change-me-local@localhost:5432/eduworld_identity?sslmode=disable"
n=$(bash scripts/dev/atlas.sh migrate status --dir "file://$R/src/backend/modules/identity/migrations" --url "$DSN" --format '{{ len .Pending }}' 2>/dev/null | tail -1)
[ "$n" -gt 1 ] && bash scripts/dev/atlas.sh migrate apply --dir "file://$R/src/backend/modules/identity/migrations" --url "$DSN" $((n-1))

# 1–3. Backup (R12): pg_dump -Fc + SHA-256, thử pg_restore vào eduworld_<module>_restore_check, đếm dòng trước
bash scripts/db/adr-0095-backup.sh identity
#    → data/backups/pre-adr0095-eduworld_identity-<YYYYMMDD>.dump (+ .sha256, .counts-before.txt)

# 4. Thử rollback trên bản sao tạm (migration → script rollback → dữ liệu từ dump; số dòng phải bằng trước)
bash scripts/db/adr-0095-backup.sh identity --verify-rollback data/backups/pre-adr0095-eduworld_identity-<YYYYMMDD>.dump

# 5. Áp migration (Atlas, role identity_migrator), rồi đếm dòng sau
make migrate-identity
bash scripts/db/adr-0095-backup.sh identity --after data/backups/pre-adr0095-eduworld_identity-<YYYYMMDD>.dump
#    → <dump>.counts-after.txt; cột trái = trước, cột phải = sau ("dropped" = bảng/cột không còn) → dán vào báo cáo
```

Lặp lại với `learning`, `competition`, `chat`. Sau module learning, xóa hai durable consumer JetStream của F040 không còn code (`nats-box`, profile `tools`):

```bash
docker compose -f deploy/compose/docker-compose.yml --profile tools run --rm nats-box nats consumer rm EVT_IDENTITY learning_lms_courses -f
docker compose -f deploy/compose/docker-compose.yml --profile tools run --rm nats-box nats consumer rm EVT_LEARNING learning_lms_schedule -f
```

(Bỏ qua lỗi "consumer not found" nếu stack chưa từng chạy F040.) Cuối cùng `make up-app` và `make seed-check`. Bản dump, `.sha256` và các file đếm dòng nằm trong `data/backups/` (không commit); giữ tới khi Release 1.0 ổn định.

**Rollback (chỉ khi cần, không tự động):** khôi phục cấu trúc rỗng rồi dữ liệu từ bản dump, ví dụ module learning:

```bash
docker compose -f deploy/compose/docker-compose.yml exec -T postgres psql -U postgres -v ON_ERROR_STOP=1 --single-transaction \
  -d eduworld_learning -c 'SET ROLE learning_migrator' -f - < scripts/db/rollback/adr-0095-learning.sql
bash scripts/db/adr-0095-backup.sh learning --restore-data data/backups/pre-adr0095-eduworld_learning-<YYYYMMDD>.dump
```

Script rollback (`scripts/db/rollback/adr-0095-<module>.sql`) tạo lại bảng/cột/view/policy/GRANT theo DDL của migration gốc; `--restore-data` nạp dữ liệu bảng bằng `pg_restore --data-only` và giá trị cột theo khóa chính từ `eduworld_<module>_restore_check`. Round trip rollback → migration được kiểm bằng integration test `TestADR0095RollbackRoundTrip` của từng module. Code hiện tại không đọc các đối tượng này: rollback chỉ để giữ dữ liệu cho tra cứu/phân tích.

### 5.2. Seed mở rộng: media, golden dataset (`make seed-media`, `make seed-attempts`)

Hai bước tách riêng, chạy **sau** `make seed-content` (cần curriculum + nội dung khối 3 đã gán `th-demo-a`), cùng quy ước §5: dữ liệu giả, tiêu đề `[DEV]`, chỉ qua use case/API thật, chạy lại không đổi gì. File seed và cách nạp: [seed README của module learning](../../src/backend/modules/learning/seed/README.md).

| Lệnh | Nạp | Phục vụ |
|---|---|---|
| `EW_SEED_PASSWORD=… make seed-media` | Clip **tổng hợp** (video 3:20 640×360 testsrc2 + sine, audio 0:45 sine) sinh bằng ffmpeg trong container dùng một lần của `SEED_MEDIA_IMAGE` (mặc định `eduworld/worker:local`, `--network none`; chỉ trong bộ nhớ, không ghi file, không commit) + 3 file WebVTT nhỏ của `seed/media/` → upload qua pipeline thật (presign → PUT → `complete-upload` → worker transcode `ogv_480`/`ogv_720`/`mp4_720`/`hls_360`/`hls_720`, `ogg`/`mp3`, `vtt`) → `video_lesson`, `audio_lesson`, `simulation` (`physics.lever` v1) publish qua workflow CMS → 3 bài giao `DEMOA1` khối 3 **trừ `hs.chi.3b`** | F065 T030/T041, F066 T040/T051, F055 T015 |
| `EW_SEED_PASSWORD=… make seed-attempts` (`VERIFY=1` so giá trị golden) | Quiz golden (4 câu `MATH.G3.NUM.DIV_REMAINDER`) + quiz chấm lại (1 câu `MATH.G3.GEO.PERIMETER`, **version 1 sai đáp án**, version 2 sửa) — nội dung platform gán `th-demo-a`; 2 bài giao khối 3 (1 lượt); `hs.an.3a`, `hs.binh.3a`, `hs.chi.3b` làm bài qua API attempt thật | F056 T021 + golden dataset F043, F058 T047 |

Quy tắc của hai bước:

- **Media là nội dung tenant `th-demo-a`** (dữ liệu đã có trên stack, không đổi): tác giả `qlcm.truong.a`, người duyệt `sa.admin` (khác tác giả), `sa.admin` upload. Từ 2026-11-28 ([F065 Clarifications](../../specs/065-video-lesson/spec.md) "owner chốt"): media platform **gán được** cho tenant (`assignToTenants` `resource_type = media`, [CONTENT_MODEL §7](../02-learning/CONTENT_MODEL.md#7-media-asset-pipeline-adr-0044); activity platform chưa gán media → `VIDEO_NOT_READY` cho học sinh) và `tenant_admin`, `school_admin`, `academic_manager`, `content_admin` có `media.upload`. Muốn bản platform: trong `seed/content/media_g3.dev.json` thay `owner_tenant_code` bằng `tenant_codes: ["th-demo-a"]` — `RunLessons` đã gán `media`, `question`, `activity` qua `assignToTenants` (tác giả `cm.noidung`, duyệt `cm.duyet`, activity duyệt bởi `sa.admin`) — rồi trỏ bài giao `seed/assignments/demoa1_g3_media.dev.json` vào activity mới; chưa đổi để không tạo bản trùng trên stack hiện có.
- Upload: URL presigned chỉ host `floci:4566` (tên trong mạng compose); seed gửi PUT tới `EW_SEED_S3_ADDR` (Makefile: `localhost:4566`) và giữ Host đã ký. Chờ worker tối đa `-wait` (15 phút; video 3:20 mất ~6 phút trên máy dev); token portal hết hạn trong lúc chờ thì seed đăng nhập lại (chỉ nhân sự).
- **Đăng nhập học sinh:** mỗi học sinh của `seed/attempts/demoa1_g3_golden.dev.json` đăng nhập game **tối đa một lần mỗi lần chạy** (`gameLogin`, mật khẩu chỉ từ `EW_SEED_PASSWORD`, không log), và **chỉ khi** `listAssignmentSubmissions` (đọc bằng `ad.truong.a`) cho thấy còn bài chưa `submitted`/`graded`; xong thì `gameLogout`. Chạy lại: không học sinh nào đăng nhập. Câu không đánh dấu `rapid` được trả lời sau `answer_wait_ms` (4 s > `min_response_ms` 2000 × 1,5 của g1_3); câu `rapid` trả lời ngay (server gắn `rapid_guess`).
- **Phát media thật ở local** (từ 2026-11-28): `cdn` phục vụ `ew-media-public` ẩn danh (bucket policy của `s3-init`) và `ew-media-private` chỉ với signed URL của `CdnSigner` (origin ký SigV4, §3.1). Kiểm nhanh: URL ký từ `GET /cms/media/{asset_id}` (`variants[].url`) → `200` đúng `Content-Type`, bỏ `md5`/`expires` → `403`, quá `expires` → `410`. HLS: tải playlist `hls_<n>/index.m3u8` (URL có `/t/<md5>/<expires>/`) → mọi `seg_*.ts` phân giải tương đối → `200`; sửa token → `403`. Khóa ký mặc định của `cdn` và `core-api` là cùng `change-me-local`.
- Từ 2026-12-04 seed thêm `video_lesson` "[DEV] Video rẽ nhánh (3:20)" (điểm rẽ ở 00:10, hai đoạn kết dùng lại clip tổng hợp — F065 quickstart kịch bản 13) và `audio_lesson` "[DEV] Bài nghe chép số và tên (0:45)" (câu `ordering` + `fill_in_blank` "Đà Nẵng" chấp nhận thiếu dấu — F066 kịch bản 4); hai bài này không có bài giao (học sinh mở bằng `practice`/`free_play`). Seed đăng nhập mỗi tài khoản **một lần** khi token còn trẻ hơn 4 phút (`devseed.Logins`; `sa.admin` vừa upload vừa duyệt), chỉ đăng nhập lại sau khi chờ worker; `go run ./modules/learning/cmd/seed-media -assignments=` bỏ bước bài giao (không đăng nhập `ad.truong.a`).
- Không seed: dữ liệu 2 năm của F056 T047 (TC-DASH-010 thuộc đường datagen perf/staging — `make datagen`, F132 — không có biến thể local nhỏ được đặc tả).

Giá trị golden (dashboard `DEMOA1` khối 3, `getSchoolDashboard?grade_level=3` + heatmap `getGradeDashboard`), **đúng khi chưa có học sinh nào khác của khối làm bài** (chạy Godot T030/T040 hoặc E2E làm bài sẽ đổi các số tổng quan; hai hàng heatmap chỉ đổi khi chấm lại):

| Chỉ số | Nguồn (ngày ICT, `from` = hôm nay − 6, `to` = hôm nay — mặc định portal) | Giá trị golden |
|---|---|---|
| Học sinh hoạt động | `getSchoolDashboard` `widgets.active_students` | 3 |
| Độ chính xác | `widgets.accuracy` | 0.643 (9/14 — câu `rapid_guess` bị loại) |
| Tỉ lệ làm quá nhanh | `widgets.rapid_guess_ratio` | 0.067 (1/15) |
| "[DEV] Phép chia có dư (golden)" | `widgets.assignments[]` | `submitted` 3 / `total` 8 |
| "[DEV] Chu vi hình vuông (chấm lại)" | `widgets.assignments[]` | 3 / 8 |
| Heatmap `MATH.G3.NUM.DIV_REMAINDER` | `getGradeDashboard` `objective_distribution` (read model, làm mới mỗi 15 phút) | 3 có evidence: `beginning` 1 (`hs.chi.3b`), `developing` 1 (`hs.binh.3a`), `proficient` 1 (`hs.an.3a`), `not_started` 5 |
| Heatmap `MATH.G3.GEO.PERIMETER` | như trên | 3 có evidence: `beginning` 2 (`hs.an.3a`, `hs.binh.3a` — v1 chấm sai), `developing` 1 (`hs.chi.3b`), `not_started` 5 — **đổi** sau khi E2E F058 chấm lại v1 → v2 |

Lệnh cho agent E2E (stack compose đang chạy, sau toàn bộ chuỗi seed):

```bash
export EW_SEED_PASSWORD=<mật khẩu demo>       # = EDUWORLD_IT_STUDENT_PASSWORD = EW_E2E_PASSWORD ở local
make seed-media && make seed-attempts VERIFY=1  # idempotent; in id activity ở log "seeded activity"
# Godot (F065 T030, F066 T040): id lấy bằng Content Studio hoặc log của make seed-media
EDUWORLD_IT_API_BASE_URL=http://localhost:9080/api/v1 EDUWORLD_IT_STUDENT_PASSWORD=$EW_SEED_PASSWORD \
  EDUWORLD_IT_VIDEO_ACTIVITY_ID=<video> EDUWORLD_IT_AUDIO_ACTIVITY_ID=<audio> EDUWORLD_IT_SIMULATION_ACTIVITY_ID=<simulation> make godot-test
```

Học sinh của hai flow media lấy từ `EDUWORLD_IT_STUDENT_USERNAME` (mặc định `hs.binh.3a`, để không dồn đăng nhập vào `hs.an.3a`; mỗi suite một lần đăng nhập); chỉ chạy đúng hai suite đó (`-a res://tests/integration/video/test_video_flow.gd`, `-a res://tests/integration/audio_simulation/test_audio_simulation_flow.gd`) thay vì cả `make godot-test` nếu muốn giới hạn số lần đăng nhập; `EDUWORLD_IT_CLIENT_VERSION=0.1.0` khi config của test mang `0.0.0-dev`. Giữ ngân sách đăng nhập của tài khoản seed: đặt `EDUWORLD_IT_SESSION_DIR=<thư mục ngoài repo>` — các suite dùng `LiveBackend.sign_in` (hai client party/chat/arena F102/F119/F109, `tests/integration/character/test_nickname_reset_live.gd` F136) đăng nhập bằng mật khẩu một lần mỗi tài khoản rồi lưu phiên (`<username>.json`: device id, refresh token, tenant) và các lượt sau vào lại bằng `refreshGameToken mode=resume`, kết thúc bằng `endGameSession` như máy cá nhân; thư mục chứa token thật — xóa sau khi chạy (R4). Hai client party/chat cần `hs.an.3a` và `hs.binh.3a` là bạn bè (seed không tạo; lập một lần bằng `sendFriendRequest` + `acceptFriendRequest`); suite chat gỡ chặn và kết bạn lại ở cuối. Id phụ thuộc stack: lấy từ log của lệnh seed (`seeded activity key=video|audio|simulation activity_id=…`, `golden activity key=golden|regrade …`, `golden question key=devseed-rg-q1 … version_ids=<v1>,<v2>`) hoặc Content Studio. Kịch bản E2E: F056 T021 — `ad.truong.a` mở Tổng quan (khối 3, 7 ngày) và trang khối 3, khẳng định bảng trên; F058 T047 — `qlcm.truong.a` (tenant `th-demo-a`) mở câu "[DEV] Chu vi hình vuông cạnh 4 cm là?" version 1 → "Chấm lại hệ thống" → `use_new_key` + version 2 → `affected_attempts` 3 → `completed`, `re_evaluated_attempts` 3; `ad.truong.a` không thấy nút; F055 T015 — `listMyAssignments` của `hs.an.3a` có "[DEV] Xem video bảng nhân", của `hs.chi.3b` không (hoặc tự giao bài khối 3 trừ `hs.chi.3b` qua wizard).

**Client Godot thật nối stack (quickstart "cần client Godot", từ 2026-12-06):** `src/game/tools/live_world.gd` (TEST-ONLY, cần renderer) chạy Boot → Splash → resume/đăng nhập → WorldRoot với autoload thật rồi các bước kiểm tra (`--steps=hub,f141_hidden,f141_common,f071,f071_api,f137,f138,f138_creation,f140`; thêm `f071_etag` — ETag/`304` của `getWorldManifest`, `balance` — câu `balance_scale` của bài "(bản mới nhất)", `f149`, `f149_other_tenant` — `getLesson` của tenant khác `404`, `f063` (kịch bản 3–5 trên bài "(bản mới nhất)" — bài "(luyện tập)" ghim quiz v1 không có `worked_example_ref`), `f063_math`, `f063_manual`, `f063_worked_summary` (bấm "Tiếp" tới bước 3/3 rồi tìm "49 + 7 = 56"), `inline_math` — bài "[DEV] Công thức trong câu chữ (bản mới nhất)": render payload có chỗ giữ chỗ, không LaTeX; công thức vẽ giữa câu ở đề, ô đáp án, gợi ý 1, phản hồi phương án sai và lời giải (không còn chữ dự phòng của công thức), nộp bài; ảnh `inline_math-01…03`; `--opt.window=844x390` cho khung điện thoại), in một dòng `LIVE_CHECK ok|FAIL` mỗi kiểm tra, lưu ảnh JPEG 1280×720 vào `--out` (ngoài repo); exit 0/1/2. Phiên lấy từ `EDUWORLD_IT_SESSION_DIR` (cùng bản ghi `<username>.json` với LiveBackend, resume không cần mật khẩu, chứa token thật — xóa sau lượt chạy); chỉ khi không có phiên hợp lệ mới đăng nhập bằng `EDUWORLD_IT_STUDENT_PASSWORD` (không in). `--device-id` phải đặt sau `--`:

```bash
EDUWORLD_IT_SESSION_DIR=<thư mục ngoài repo> EDUWORLD_IT_STUDENT_PASSWORD=$EW_SEED_PASSWORD \n  godot --path src/game --rendering-method gl_compatibility --rendering-driver opengl3 --audio-driver Dummy --resolution 1280x720 \n  -s res://tools/live_world.gd -- --device-id=<uuid của phiên> --env=local --user=hs.an.3a --out=<thư mục ngoài repo> --steps=hub,f071,f137
```

**Thứ tự chạy E2E portal trên golden dataset** (từ 2026-11-28, file trong `src/cms/frontend/apps/portal/tests/e2e/`): `dashboard/overview.spec.ts` (F056 T021) và `dashboard/quickstart.spec.ts` (F056 T049) **trước** `content-studio/regrade.spec.ts` (F058 T047) — chấm lại v1 → v2 đổi hàng `MATH.G3.GEO.PERIMETER` của heatmap (read model làm mới tối đa 15 phút sau đó); chạy lại T047 khi đã có yêu cầu `completed` thì chỉ kiểm lịch sử, không chấm lại lần hai. Muốn chạy lại T021 sau T047 phải dựng lại golden dataset (DB mới + chuỗi seed). `lms/assign.spec.ts` (F055 T015) đăng nhập game **một lần** mỗi học sinh `hs.an.3a`, `hs.chi.3b` mỗi lượt chạy và hủy bài E2E nó tạo ở cuối (dashboard không đổi); `content-studio/activity-video.spec.ts` (T040) và `content-studio/quickstart.spec.ts` (T059) mỗi lượt thêm một activity "[E2E] …" đã xuất bản (nội dung published không xóa, ADR-0015). Các suite bật/tắt flag (`content-studio/*feature-toggle.spec.ts`, `dashboard/quickstart.spec.ts` kịch bản 22, `platform/research-feature-toggle.spec.ts`) ghi đè rồi khôi phục flag của th-demo-a/platform; chạy chúng **sau cùng** hoặc chờ ~60 s (`feature_toggle_cache_ttl`) trước suite khác cùng menu.

### 5.3. Channel chat thử và bot tải chat (F115 T036, T038)

Chỉ chạy được với `EW_ENV=local` (exit 3 ở mọi môi trường khác). Không dùng tài khoản demo cho bot: học sinh tổng hợp tenant `common` (username tiền tố `lb.`) do System Admin tạo qua `createCommonTenantStudents`; mỗi lượt chạy loadbot đặt lại mật khẩu của từng bot qua `resetStudentPassword` và giữ trong bộ nhớ (`bots.json` không bao giờ có mật khẩu). Quyết định: [F115 Clarifications 2026-11-29](../../specs/115-chat-core/spec.md).

Từ 2026-12-03 `localbots` còn đặt **nickname** cho bot chưa có (mặc định `-nickname=true`): System Admin đọc nickname hiện tại (`listTenantStudentNicknames`), bot đã có thì bỏ qua (chạy lại không đăng nhập ai); bot chưa có được đặt lại mật khẩu, đăng nhập game một lần như client (`gameLogin` → `createGameSession`, thiết bị của `bots.json`) và chọn gợi ý đầu của `suggestNicknames` qua `updateGameProfile` (`nickname_option_id`, gợi ý bị người khác lấy trước → gợi ý mới, tối đa 3 lần). Thiếu bước này thì `hub.instance.join` của bot trả `CONFLICT` (học sinh chưa có nickname). Chỉ username có tiền tố bot (`IsBot`) mới được đặt.

Bot là học sinh nên chịu `platform_curfew` (21:30–06:30 ICT): trong giờ giới nghiêm `gameLogin` trả `403 CURFEW_ACTIVE` và `localbots`/`loadbot` dừng ở bước đăng nhập — chạy ngoài giờ đó, không đổi cài đặt giới nghiêm của stack dùng chung. Kiểm thật 2026-12-03 (image `f77ef015`, `-count 2 -prefix lb.chat2.`): lượt đặt nickname `nicknamed=2`, lượt sau `nicknamed=0` và không có `gameLogin`/`resetStudentPassword` nào; `-scenario hub -bots-max 2 -ramp 10s -duration 60s`: `hub.instance.join` 2/2 acked, 0 `CONFLICT`; `hub.player.corrected` 279/576 move vì `hub.Walk` không snap về `p` của server (sửa: snap + quay đầu → 3/603, 0 `RecordHubViolation`). Lần đặt lại mật khẩu đầu tiên sau đêm nhàn rỗi trả `503` (Keycloak nguội băm > timeout 2 s mỗi lần gửi, lần gửi lại chồng lần cũ) → timeout riêng `EW_KC_PASSWORD_TIMEOUT` ([ACCOUNT_PROVISIONING §6d](../09-identity/ACCOUNT_PROVISIONING.md#6d-đặt-lại-mật-khẩu-học-sinh)); 18 lần đặt lại song song một bot (6 × 3 lượt) khi Keycloak đã ấm: 18/18 `200`, 0 lỗi row count.

Kịch bản `-scenario battle` của `loadbot` (sửa 2026-12-04, F142 T047): `-mode` mặc định `battle_1v1` (enum `MatchMode` của `createMatchmakingTicket`; ranked = `matchmaking_type: skill` — giá trị cũ `ranked_1v1` không thuộc enum); sau `matchmaking.match.assigned` bot gửi `battle.state.request {match_id}` để vào room như client (hỏi lại 0 / 0,25 / 0,5 / 1 s theo `battle_join_retry` khi gặp `MATCH_NOT_ACTIVE`, metric WS `battle_join`) — thiếu bước này server hủy trận `all_left` và không có câu hỏi nào. Ghép cặp theo dải khối H1 (g1–g5 từng khối, `b6_7`, `b8_9` — [MATCHMAKING](../03-social-multiplayer/MATCHMAKING.md)), nên các bot của một lượt phải cùng dải.

```bash
export EW_ENV=local EW_SEED_PASSWORD=<mật khẩu demo> EW_SEED_API_URL=http://localhost:9080/api/v1 EW_SEED_INTERNAL_API_URL=http://localhost:9180/api/v1
export EW_DB_CHAT_DSN='postgres://chat_app:change-me-local@localhost:5432/eduworld_chat?sslmode=disable' \
  EW_DB_CHAT_PLATFORM_DSN='postgres://chat_platform:change-me-local@localhost:5432/eduworld_chat?sslmode=disable' EW_VALKEY_ADDR=localhost:6379
go -C src/backend run ./tools/loadbot/cmd/localbots -count 40 -prefix lb.chat. -out $PWD/tmp/bots.json   # tạo hoặc tra lại + nickname (idempotent)
# party thử qua use case F117 (ApplyParty): theo username, hoặc mỗi 4 bot của bots.json một party
go -C src/backend run ./modules/chat/cmd/devtool open-channel --type=party --tenant=common --members=lb.qs.001,lb.qs.002
go -C src/backend run ./modules/chat/cmd/devtool open-channel --tenant=common --members-file=$PWD/tmp/bots.json --party-size=4 > tmp/parties.json
# TC-PERF-010 cỡ nhỏ (số thật chỉ đo ở staging — TEST_STRATEGY §8)
GOMAXPROCS=6 go -C src/backend run ./tools/loadbot/cmd/loadbot -base-url $EW_SEED_API_URL -bots $PWD/tmp/bots.json -scenario chat \
  -ramp 30s -duration 3m -read-every 0 -password-source reset-local -password-env EW_SEED_PASSWORD -admin-internal-url $EW_SEED_INTERNAL_API_URL \
  -server-metrics http://localhost:9100/metrics,http://localhost:9200/metrics -nats-monitor http://localhost:8222 -admin 127.0.0.1:0 -summary tmp/perf010.json
go -C src/backend run ./modules/chat/cmd/devtool close-channel --tenant=common --opened-file=$PWD/tmp/parties.json   # party.disbanded, purge theo retention
```

`createRealtimeTicket` cần `EW_REALTIME_PUBLIC_URL`: compose (`docker-compose.app.yml`) và `make run-core-api` đặt sẵn `ws://localhost:9080/realtime/v1` từ 2026-11-29; thiếu → `503`, không có WebSocket cho game/bot.

### 5.4. Phát lại vùng thế giới chưa được chiếu (`make seed-republish-world`)

Consumer `competition.projection_world` (F091 T035) chỉ nhận các `content.published` (`item_type = world_area`) **còn trong stream** `EVT_GAME` (`event_stream_retention` = 7 ngày, [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md)). Stack local seed trước đó hơn 7 ngày thì `ref.world_areas` của competition thiếu vùng → `hub.instance.join` trả `NOT_FOUND`. Sửa **chỉ ở local** (`EW_ENV=local`, không có cờ ở môi trường khác): `EW_SEED_PASSWORD=<mật khẩu demo> make seed-republish-world` =

1. `go -C src/backend run ./modules/competition/cmd/devtool world-areas` — đọc `ref.world_areas` bằng role `competition_app` (`EW_DB_COMPETITION_DSN`, chỉ SELECT), in JSON `{"areas":[{area_id, status, source_version}]}`;
2. `go -C src/backend run ./modules/game/cmd/seed-content -republish-world -projected=-` — đọc danh sách vùng đang publish qua Game Operations Console (`gd.thietke`), và **chỉ** với vùng chưa được chiếu (vắng, `inactive`, hoặc `source_version` < `published_at` của bản hiện hành) **và** đã publish lâu hơn `event_stream_retention` (sự kiện đã rời stream; vùng mới publish thì consumer vẫn nhận, không tạo version): `createGameConfigVersion` từ version hiện hành (`gd.thietke`, payload giống hệt — so khớp trước khi duyệt, khác thì dừng) → `submit_review` → `approve` (`cm.duyet`) → `publish` (`lo.vanhanh`), mỗi lệnh ghi một `Idempotency-Key` UUIDv7, `change_note` cố định để lần chạy bị ngắt giữa chừng tiếp tục đúng version của nó (không bao giờ nhận version người khác đang sửa). `content.published` mới tới competition qua outbox như mọi lần publish.

Chạy lại khi mọi vùng đã được chiếu: chỉ đăng nhập `gd.thietke` để đọc, không ghi gì (`world republish done … republished_now=0`). Thiếu `-projected` thì lệnh từ chối (không bao giờ phát lại khi không biết competition đã có gì). Lần chạy 2026-11-29 trên stack local: 10 vùng (`practice_zone`, `social_zone`, `learning_zone.english|history|science|vietnamese`, `quest_zone.discovery_ocean`, `exam_zone`, `challenge_mountain`, `arena`) lên version 2, `ref.world_areas` đủ 12 vùng `active`; lần chạy thứ hai `projected=12 republished_now=0`.

## 6. Chạy từng phần

### 6.1. Hạ tầng và toàn bộ backend
```bash
cp .env.example .env && make env           # sao chép .env.example gốc, của từng module và từng binary
make up                                     # hạ tầng: postgres valkey nats keycloak apisix apisix-internal mailpit floci s3-init (sis-mock: make up-sis, ADR-0110)
make migrate                                # make db-roles (bootstrap role idempotent) rồi atlas migrate apply cho 5 database module
make seed
make up-app                                 # 3 binary core-api, realtime, worker (--profile=all) trong container
```

### 6.2. Phát triển một module (native)
```bash
make up-app EXCEPT=core-api                 # realtime + worker chạy container
make gen MOD=learning                       # ent + oapi-codegen (server stub public + facade api/ từ spec internal)
make run-core-api                           # go -C src/backend run ./cmd/core-api (nạp cả 5 module domain)
make run-worker PROFILE=events              # khi sửa consumer/job: go -C src/backend run ./cmd/worker --profile=events
# hoặc: make dev                            # cả 3 binary native, worker --profile=all
```
Kiểm tra: `curl http://localhost:9100/readyz` (trạng thái từng module trong body); qua gateway: `curl http://localhost:9080/api/v1/game/client-config`.

### 6.3. Godot
1. Mở `src/game/project.godot` bằng Godot 4.x đúng phiên bản ghim (`src/game/.godot-version`); lần đầu chạy `make godot-import`. Mọi target Godot đọc binary từ biến `GODOT` (mặc định `godot`), ví dụ `make godot-test GODOT="/c/.../Godot_v4.7.2-stable_win64_console.exe"`.
2. Chọn profile môi trường `local` (`-- --env=local`; chỉ build debug đọc `--env`). Chưa có backend: `make up-mock` (Prism profile `mock`, cổng 4011) rồi chạy với `-- --env=mock` — mọi màn có nhãn "MOCK" (R17).
3. Chạy `res://scenes/bootstrap/Boot.tscn` (scene chính) → Splash; từ F061: form đăng nhập trong game (S01) → nhập `hs.an.3a` + mật khẩu seed (game gọi `/api/v1/auth/game/login`, ADR-0068). `res://scenes/ui/debug/UiGallery.tscn` (chỉ build debug) xem component ở 4 density, vi/en/`xx-PS`, tương phản cao.
4. Kiểm tra: `make godot-lint` (gdtoolkit `gdlint`, typed check, lint theme/lớp/signal, khóa dịch, fixture, không Admin UI), `make godot-test` (GdUnit4 headless + quét artifact), `make godot-smoke`, `make godot-screenshots` (cần renderer), `make godot-export-check` (PCK phát hành theo preset "Android", không cần export template). Đổi chuỗi UI hoặc spec: `make godot-fixtures`.
5. `SecureStorage` (ADR-0086): adapter Android Keystore cần plugin native build bởi CI (`godot.yml` job `platform-android`); checkout chưa build plugin, chạy từ editor trên máy dev (Windows/macOS/Linux — không phải nền tảng phát hành, ADR-0101) hoặc bản Web thì game dùng `MemoryOnly` (phải đăng nhập lại mỗi lần mở).
6. Bản Web (F133; cần export template 4.7.2, gồm `web_nothreads_release.zip`): `make godot-export-web` (preset "Web": Compatibility, đơn luồng, shell `src/game/web/shell.html` + `shell_tokens.css` sinh từ token game; kiểm `check_web_export.sh` và quét artifact) → `make godot-web-preview` → mở `http://localhost:8060` bằng Chrome/Edge, bấm "Chơi". `make godot-web-test` chạy test shell: jsdom luôn chạy; phần Chromium/WebKit chạy khi `src/cms/frontend` đã `pnpm install` và có trình duyệt Playwright (thiếu thì bỏ qua có lý do). Bản export dùng `config/env/production.json` (preset phát hành chỉ đóng gói file này): chạy bản Web với stack local cần `config` sinh bởi `gen-config.mjs` (F133 T003, chưa làm) — **không** sửa `local.json`/preset rồi commit. iOS: `make godot-export-ios` chỉ sinh project Xcode (cần team id và icon ứng dụng; build/ký IPA trên runner macOS, F133 T019); Windows không build được IPA.

### 6.4. Web CMS/LMS
```bash
cd src/cms/frontend && pnpm install
pnpm gen:api      # sinh type TS (schema.gen.d.ts) + metadata operation (operation-meta.gen.ts) từ specs/openapi/eduworld-api.v1.yaml và danh mục menu (src/generated/menu-catalog.ts, = make portal-catalog / pnpm gen:catalog) từ specs/portal/menu-catalog.yaml, bản sao JSON Schema nội dung (pnpm gen:schemas) và validator ajv biên dịch sẵn của editor nội dung (pnpm gen:validators, SECURITY_ARCHITECTURE §13.3); pnpm gen:check báo lệch
EW_PORTAL_DEV_INTERNAL_GATEWAY=http://localhost:9180 pnpm dev   # http://localhost:5173 — Admin Portal (src/cms/frontend/apps/portal), mọi workspace; gateway public :9080 (CORS), gateway nội bộ qua proxy dev /__internal (không CORS)
                  # MathJax 4 (mathjax@4.x) + MathLive (mathlive) ghim phiên bản cố định trong src/cms/frontend/apps/portal/package.json (ADR-0055)
pnpm storybook    # http://localhost:6006 — ops-ui + component khung portal (F051) + theme Ant Design (sáng/tối/compact)
pnpm lint && pnpm test   # ESLint + stylelint (chặn hardcode màu/font/khoảng cách, import game, URL môi trường, chuỗi UI literal) · Vitest 1 worker
```
Cấu hình runtime của portal: `/config.json` (`apiBaseUrl`, `apiInternalBaseUrl`, `env`, `principalCacheTtlSeconds` = `principal_cache_ttl`, `sessionIdleTimeoutSeconds` = idle của `portal_session_sso` — CONFIG_DEFAULTS); khóa tùy chọn `gamePreviewUrl` = URL bản Godot Web export dùng cho Preview của Game Operations Console (F079; vắng → nút Preview hiện thông báo chưa cấu hình; dev: `VITE_GAME_PREVIEW_URL`); khóa tùy chọn `sisContractEnabled` (boolean, vắng = `false`; dev: `VITE_SIS_CONTRACT_ENABLED`) hiện lại màn SIS connection/sync run đang hoãn theo ADR-0110 sinh lúc deploy; không có khóa OIDC vì portal đăng nhập bằng form riêng qua `/api/v1/auth/portal/*` (ADR-0091, F051). Khi dev, Vite phục vụ `apps/portal/public/config.json` nếu có (gitignore), nếu không thì `public/config.example.json` (gateway public `:9080`; gateway nội bộ qua đường cùng origin `http://localhost:5173/__internal/api/v1`). Gateway nội bộ `:9180` **không** bật CORS (F004-AC-21, giữ nguyên ở mọi môi trường), nên trình duyệt ở `:5173` không gọi thẳng được: **chỉ dev server** Vite proxy tiền tố `/__internal` sang địa chỉ trong biến `EW_PORTAL_DEV_INTERNAL_GATEWAY` (giá trị local `http://localhost:9180`, đặt trong shell hoặc `apps/portal/.env.local`; chỉ nhận origin http(s), không path/query). Thiếu biến thì không có proxy, request tới `/__internal` bị ngắt như gateway không tới được và workspace nội bộ hiện thông báo VPN như trước. Build production không có proxy; `config.json` deploy vẫn trỏ `apiInternalBaseUrl` vào gateway nội bộ thật; khi `/config.json` không đọc được (chỉ ở dev) thì dùng biến `VITE_API_BASE_URL`, `VITE_API_INTERNAL_BASE_URL`, `VITE_APP_ENV`, `VITE_PRINCIPAL_CACHE_TTL_SECONDS`, `VITE_SESSION_IDLE_TIMEOUT_SECONDS`. Cookie refresh/CSRF của phiên portal là first-party khi API phục vụ cùng origin với portal (APISIX, [Confirmed] — F004). Trình duyệt Playwright cho axe/visual: `pnpm exec playwright install --only-shell chromium`. E2E Playwright của portal trên stack local (`src/cms/frontend/apps/portal/tests/e2e`, OQ F051-9 — chưa có job CI): chạy `pnpm dev` như trên rồi `EW_E2E_PORTAL_URL=http://localhost:5173 EW_E2E_PASSWORD=<mật khẩu demo> pnpm exec playwright test -c apps/portal/tests/e2e/playwright.config.ts <file hoặc --grep @F055>` trong `src/cms/frontend` (mật khẩu chỉ qua biến môi trường, không trace/video/ảnh lỗi); mỗi tài khoản đăng nhập tối đa một lần mỗi lượt chạy — cookie phiên lưu ở `src/cms/frontend/test-results/e2e-auth/` (gitignore, `EW_E2E_STATE_DIR` để đổi), tránh giới hạn `EW_RATE_PORTAL_*`/`EW_RATE_SESSION_PER_MIN`; ảnh baseline visual (`@visual`) ở `tests/e2e/__screenshots__/<platform>/`, cập nhật bằng `--update-snapshots` sau khi review.

### 6.5. API test bằng Postman CLI

Collection nằm trong `specs/postman/<bộ>/`, mỗi bộ **sinh từ contract** bằng `generate.mjs` (`--check` báo lệch) và có
`README.md` + environment mẫu không chứa secret:

| Bộ | Nguồn | Hướng dẫn |
|---|---|---|
| `sis-conformance` | `specs/sis/eduworld-sis-contract.v1.yaml` | [README](../../specs/postman/sis-conformance/README.md) |
| `video-lesson` (F065: start/progress/responses/submit) | `specs/openapi/eduworld-api.v1.yaml` | [README](../../specs/postman/video-lesson/README.md) |

```bash
postman collection run specs/postman/video-lesson/video-lesson.postman_collection.json \
  -e specs/postman/video-lesson/env.template.postman_environment.json \
  --env-var "access_token=<token học sinh>" --env-var "tenant_id=<tenant>" --env-var "activity_id=<activity>"
```

### 6.6. Giả lập lỗi mạng bằng Toxiproxy (profile `chaos`)

Dùng cho test client cần mạng xấu thật trên stack compose (F064 T019 mất mạng/resume bài thi, F092 kịch bản 3 chặn WebSocket 10 s, F061 kịch bản 17/30, F090 kịch bản 8). Chaos trên staging là việc khác: `make chaos` của F132 ([TEST_STRATEGY §3](../12-project/TEST_STRATEGY.md#3-tooling)).

| Proxy | Cổng host | Upstream (trong network compose) | Đường đi qua |
|---|---|---|---|
| `ew-gateway` | `127.0.0.1:19080` | `apisix:9080` | REST `/api/v1/*` |
| `ew-realtime` | `127.0.0.1:19081` | `apisix:9080` | WebSocket `/realtime/v1` |
| admin API | `127.0.0.1:8474` | — | thêm/gỡ toxic (không xác thực, chỉ loopback) |

```bash
make up && make up-app                       # stack như §6.1 (Toxiproxy không bật theo)
make up-chaos                                # chỉ container toxiproxy (--no-deps, không tạo lại container khác)
node scripts/dev/toxiproxy.mjs list          # proxy, trạng thái, toxic đang gắn
node scripts/dev/toxiproxy.mjs down all --for=120            # cắt mạng 2 phút rồi tự nối lại (F064 T019)
node scripts/dev/toxiproxy.mjs down ew-realtime --for=10     # chỉ chặn WebSocket 10 s (F092 kịch bản 3)
node scripts/dev/toxiproxy.mjs latency all <ms> [jitter_ms]  # trễ chiều về client; bandwidth all <KB/s>; timeout all 0 (hố đen)
node scripts/dev/toxiproxy.mjs remove all ew_latency         # gỡ một toxic (ew_latency, ew_bandwidth, ew_timeout)
node scripts/dev/toxiproxy.mjs reset                         # bật lại mọi proxy, gỡ mọi toxic — chạy sau mỗi test
make down-chaos                              # gỡ riêng toxiproxy; make down cũng dừng nó
```

- Con số trễ/băng thông của mạng tối thiểu lấy từ [PERFORMANCE_BUDGET §10](../08-game-client/PERFORMANCE_BUDGET.md#10-ngân-sách-mạng), không đặt số riêng trong test. Toxiproxy không giả lập mất gói theo tỷ lệ; `down` đóng mọi kết nối đang mở và từ chối kết nối mới, `timeout 0` giữ kết nối nhưng không chuyển dữ liệu.
- **Godot integration qua proxy:** `EDUWORLD_IT_API_BASE_URL=http://127.0.0.1:19080/api/v1` (dùng `127.0.0.1`, cổng chỉ bind IPv4 loopback), `EDUWORLD_IT_TOXIPROXY_URL=http://127.0.0.1:8474`; test gọi thẳng admin API (`POST /proxies/ew-gateway` body `{"enabled":false}`, `POST /proxies/<proxy>/toxics`, `POST /reset` ở teardown) hoặc chạy `node scripts/dev/toxiproxy.mjs …` (script đọc `EW_TOXIPROXY_URL`, rồi `EDUWORLD_IT_TOXIPROXY_URL`, mặc định `http://127.0.0.1:8474`). Test tự skip khi thiếu `EDUWORLD_IT_TOXIPROXY_URL`, như các biến `EDUWORLD_IT_*` khác.
- **WebSocket qua proxy:** URL WebSocket do server trả kèm ticket (`EW_REALTIME_PUBLIC_URL`), không do client chọn. Muốn WebSocket đi qua `ew-realtime` thì tạo lại `core-api` với `EW_REALTIME_PUBLIC_URL=ws://127.0.0.1:19081/realtime/v1 make up-app`; trong thời gian đó **mọi** client của stack đi qua proxy (client không qua proxy vẫn kết nối được vì upstream là cùng APISIX). Xong thì `make up-app` không có biến để trả về `ws://localhost:9080/realtime/v1`, rồi restart hai APISIX nếu gặp `502` (§8).
- Đi qua proxy không đổi giới hạn đăng nhập/rate limit: APISIX thấy IP của container toxiproxy thay vì gateway Docker; vẫn giữ ngân sách đăng nhập của tài khoản seed (`EDUWORLD_IT_SESSION_DIR`, §5.2).
- Test: `node --test scripts/dev/tests/` (CI: job `compose` của `deploy-config.yml`).

### 6.7. Fixture TLS TEST-ONLY cho test từ chối chứng chỉ (F092 T030)

`RealtimeClient` dùng `TLSOptions.client(<CA bundle>)` ([spec F092](../../specs/092-realtime-client-hub-multiplayer/spec.md) Clarifications 2026-11-20); test "chứng chỉ ngoài bundle bị từ chối" cần một server TLS thật. Chứng chỉ **sinh lúc chạy test, ngoài repository**, sống 1 ngày; không commit, không chép vào `src/game/config/tls/` hay bất kỳ bundle phát hành nào (F133).

```bash
node scripts/dev/tls-fixture.mjs [--out=<dir>]     # mặc định <thư mục tạm của OS>/eduworld-tls-fixture; từ chối ghi vào trong repo
node scripts/dev/tls-echo-server.mjs [--dir=<dir>] [--port=18443] [--generate]
# → {"ready":true,"test_only":true,"bundle":"<dir>/ca-bundle.pem","urls":{"trusted":"wss://localhost:18443/","rogue":"wss://localhost:18444/","selfsigned":"wss://localhost:18445/"}}
```

| File (trong `<dir>`) | Nội dung | Client có `ca-bundle.pem` phải |
|---|---|---|
| `ca-bundle.pem` | CA "EduWorld TEST-ONLY trusted CA" — bundle client tin | — |
| `server-trusted.pem` | leaf `localhost` / `127.0.0.1` ký bởi CA trên (cổng `--port`) | kết nối được, WebSocket mở, nhận lại frame đã gửi |
| `server-rogue.pem` | cùng tên, ký bởi "EduWorld TEST-ONLY rogue CA" (cổng `--port`+1) | handshake TLS thất bại, không bao giờ `STATE_OPEN` |
| `server-selfsigned.pem` | cùng tên, tự ký (cổng `--port`+2) | như trên |
| `server.key`, `ca-*.key`, `fixture.json` | khóa test và mô tả bộ fixture | — |

- Server chỉ nghe loopback (`127.0.0.1` và `::1` nếu có), trả `ok` cho GET, echo frame WebSocket và nhận sub-protocol đầu tiên client đề nghị; cần `openssl` trong PATH (Git Bash có sẵn; biến `OPENSSL` để chỉ binary khác).
- **Godot test** `src/game/tests/unit/networking/test_realtime_tls_rejection.gd` (xanh 2026-12-05): `EDUWORLD_IT_TLS_CA_BUNDLE=<dir>/ca-bundle.pem`, `EDUWORLD_IT_TLS_TRUSTED_URL`, `EDUWORLD_IT_TLS_ROGUE_URL`, `EDUWORLD_IT_TLS_SELFSIGNED_URL` (= `urls` ở dòng `ready`); test dựng `GameRealtimeClient.load_tls_options(<bundle>)` rồi `WsPeer.connect_to_url(<url>, …, tls)`, skip khi thiếu biến. Host phải là `localhost` (SAN của leaf).
- Xóa `<dir>` sau khi chạy. Test của script (`node --test scripts/dev/tests/`) sinh fixture vào thư mục tạm và tự xóa.

## 7. Makefile targets đề xuất

| Target | Mô tả |
|---|---|
| `make tools` | Cài công cụ Go ghim version trong `tools/versions.mk` (ent, oapi-codegen, golangci-lint, go-arch-lint, govulncheck) vào `./bin` và kéo image Atlas `arigaio/atlas:0.38.0` |
| `make up` / `make down` / `make reset` | Khởi động / dừng / xóa volume hạ tầng (`down`/`reset` gồm cả profile `mock`, `chaos`) |
| `make keycloak-import` / `make keycloak-check` / `make keycloak-test` | Áp realm `eduworld` bằng `keycloak-config-cli` + post-apply (local thêm user/organization dev) / kiểm tĩnh realm as code / kiểm hành vi realm trên Keycloak đang chạy (F004) |
| `make apisix-render [ENV=local]` / `make apisix-check` / `make apisix-lua-test` / `make apisix-smoke` | Render file standalone hai gateway từ `routes.yaml` / kiểm file render mới, route ↔ spec gộp, không log body, không hardcode / unit test plugin Lua (`deploy/apisix/tests/lua`, `resty` trong image APISIX, không mạng — chạy một container) / smoke trên stack đang chạy (F004) |
| `make up-app [EXCEPT=<binary>]` | Chạy 3 binary `core-api`, `realtime`, `worker` trong container (trừ binary chỉ định) |
| `make up-obs` | Bật stack observability |
| `make obs-check` / `make obs-rules` / `make obs-runbooks` / `make obs-dashboards` / `make obs-label-policy` / `make obs-alertmanager` / `make obs-redaction` / `make test-obs` | Kiểm cấu hình quan sát (F131): promtool check/test rules, MONITORING §5 ↔ rule ↔ runbook ↔ test, dashboard as code, nhãn cấm, định tuyến/inhibit Alertmanager (amtool + Alertmanager dùng một lần), redaction của collector (otelcol-contrib dùng một lần), unit test `scripts/obs` + probe |
| `make obs-metric-catalog [STATIC=1]` | Metric bắt buộc của MONITORING §3 trên Prometheus (`EW_PROMETHEUS_URL`) hoặc tên có trong mã Go |
| `make alert-drill ENV=staging [ALERT=<tên>]` | Diễn tập alert critical, ghi `docs/11-operations/alert-drills/<YYYY-MM>.md` |
| `make run-core-api` / `make run-realtime` / `make run-worker [PROFILE=events\|chat\|jobs\|all]` | Chạy native một binary (`go -C src/backend run ./cmd/<binary>`) |
| `make dev` | Chạy native cả 3 binary trong một lệnh (worker `--profile=all`), hạ tầng chạy container |
| `make seed-identity` / `make seed-learning` / `make seed-game` | Chạy riêng seed của một module (idempotent) |
| `make gen [MOD=<module>]` | `go generate` ent + oapi-codegen (server stub public, facade `src/backend/modules/<module>/api/` từ spec internal) cho một hoặc mọi module |
| `make gen-check` | Báo lỗi nếu code sinh lệch với schema/spec (dùng trong CI GitHub Actions — workflow theo path filter ở [DEPLOYMENT §10](DEPLOYMENT.md#10-cicd-github-actions); mọi target `make` ở bảng này là lệnh CI gọi, chạy được y hệt trên máy dev) |
| `make db-roles` | Chạy lại bootstrap role cụm `deploy/postgres/init/02-roles.sh` (idempotent, superuser `postgres` trong container) trên PostgreSQL local — PostgreSQL chỉ tự chạy script này khi volume mới khởi tạo, nên role do release mới thêm (vd. `learning_search_reader`) chỉ có sau lệnh này; quy tắc release ở [DEPLOYMENT §12 bước 2](DEPLOYMENT.md#12-migration-trong-deploy-adr-0039), danh sách role ở [DATABASE_DESIGN §1.1](../07-backend/DATABASE_DESIGN.md#11-db-roles-mỗi-database-một-bộ) |
| `make migrate-<module>` / `make migrate` | `make db-roles` rồi `cmd/migrate` (`atlas migrate apply`) cho một / mọi module; `cmd/migrate` từ chối áp khi thiếu role cụm |
| `make migrate-diff MOD=<module> name=<x>` | Atlas sinh migration mới từ ent schema |
| `make migrate-lint [MOD=<module>]` | `scripts/dev/migrate-lint.sh` cho một / mọi module (CI job `migrate-lint` gọi y hệt): `atlas migrate validate` kiểm toàn vẹn `atlas.sum`, rồi `atlas migrate apply` toàn bộ thư mục migration vào database tạm `atlas_lint_<module>_<pid>` trên server PostgreSQL của `ATLAS_DEV_URL` (role cụm từ `deploy/postgres/init/02-roles.sh`; tạo rồi xóa, không đụng `atlas_dev`). Không dùng `migrate validate --dev-url`: baseline GRANT trên `atlas_schema_revisions`, schema chỉ có sau `migrate apply`, mà Atlas không nhận dev DB có schema ngoài `public` rỗng. Server khác: `ATLAS_NETWORK=<network> ATLAS_DEV_URL=<dsn superuser>` |
| `make seed` / `make seed-check` | Nạp dữ liệu giả / kiểm tra projection đã đồng bộ |
| `EW_SEED_PASSWORD=… make seed-content` | Sau `make up-app` + `make seed-check`: nội dung dev Toán khối 3 đã publish (kể cả kho câu mini-game `pool_questions`) và gán (cùng `GDPT2018_SAMPLE`) cho `th-demo-a`, `pgd-demo`, `common` qua API (chạy lại hội tụ theo file: tìm lại theo tag/tiêu đề, mục không đổi không ghi gì, mục khác file có version mới qua workflow — không sửa version đã publish, R11; chỉ gán tenant chưa có tài nguyên theo `listTenantAssignments`, nên chạy lại không phát thêm `tenant_data.assigned`); thêm nội dung trình phát F063 (công thức, gợi ý 2 cấp, phản hồi theo phương án, bài giao `manual`) cho `th-demo-a` và 4 bài giao khối 3 DEMOA1 (một bài quiz `follow_latest`) |
| `EW_SEED_PASSWORD=… make seed-game-content` | Sau `make seed-content`: 2 cấu hình mini-game + quest "Phiên chợ của bác Gấu Nâu" (`modules/game/seed/minigames`) qua Game Operations Console — id môn/LO giữ chỗ trong file được đổi theo mã qua API CMS (`seed/minigames/learning_refs.json`: `GDPT2018_SAMPLE`, `math`, `MATH.G3.NUM.MUL_TABLE.2`) (đọc bằng `cm.noidung`) trước khi tạo; tạo (`gd.thietke`) → gửi duyệt → duyệt (`cm.duyet`) → publish (`lo.vanhanh`, nguồn câu kiểm bằng `validateMinigameQuestionSource`) → gán `th-demo-a`, `pgd-demo`, `common` (`sa.admin`, `/admin/tenant-assignments`); chạy lại không publish thêm (F078). Cùng lệnh nạp `modules/game/seed/console` (F110, F111): boss khối 3 "[DEV] Hộ Vệ Đèn Lồng", quest nhóm `interdependent` (thẻ dữ kiện `learning_material` của `make seed-content` tìm theo tiêu đề), lễ hội "[DEV] Lễ hội Trăng Rằm" của `th-demo-a` với lịch `now-10m` → `now+14d` đổi theo giờ chạy (không đổi đồng hồ; cửa sổ còn ≤ 48 giờ thì lần chạy sau tạo version mới); boss gán `th-demo-a` qua `/admin/tenant-assignments` (`resource_type = boss`, `sa.admin`) như quest, chỉ tenant chưa được gán (F145); `make seed-game` không gán boss |
| `EW_SEED_PASSWORD=… make seed-social` | Sau `make seed-content`: dữ liệu club F111 (`modules/chat/seed/social/clubs.dev.json`) qua API công khai — `student_club_creation` của DEMOB1 = `requires_approval` (`ad.truong.b`), club "[DEV] CLB Toán" (`interest_group` DEMOA1, chủ `hs.phuc.5`, thành viên `hs.chi.3b`, `hs.binh.3a`; DEMOA1 chỉ tạm mở chính sách lúc tạo rồi trả về `disabled`), duyệt `ad.truong.a`, mời/chấp nhận; mỗi tài khoản đăng nhập một lần; chạy lại không đổi gì |
| `EW_SEED_PASSWORD=… make seed-republish-world` | Chỉ local: vùng thế giới đã publish mà competition chưa chiếu vì `content.published` đã rời stream → version mới giống hệt qua Game Operations Console (`gd.thietke` → `cm.duyet` → `lo.vanhanh`); mọi vùng đã chiếu thì không đổi gì ([§5.4](#54-phát-lại-vùng-thế-giới-chưa-được-chiếu-make-seed-republish-world)) |
| `EW_SEED_PASSWORD=… make seed-media` | Sau `make seed-content`: video/audio tổng hợp (ffmpeg trong container `SEED_MEDIA_IMAGE`, không commit) qua pipeline media thật + `video_lesson`/`audio_lesson`/`simulation` của `th-demo-a` và 3 bài giao khối 3 trừ `hs.chi.3b` ([§5.2](#52-seed-mở-rộng-media-golden-dataset-make-seed-media-make-seed-attempts)) |
| `EW_SEED_PASSWORD=… make seed-attempts [VERIFY=1]` | Sau `make seed-content`: golden dataset (quiz golden + quiz câu lỗi version 1, attempt của `hs.an.3a`/`hs.binh.3a`/`hs.chi.3b` qua API, mỗi học sinh tối đa 1 lần đăng nhập, không đăng nhập khi đã nộp); `VERIFY=1` so dashboard với giá trị golden ([§5.2](#52-seed-mở-rộng-media-golden-dataset-make-seed-media-make-seed-attempts)) |
| `make lint [MOD=<module>]` | gofmt, `go vet -tags integration,e2e`, golangci-lint (cấu hình chính chạy với `--build-tags integration,e2e` nên lint cả file integration/E2E test), go-arch-lint (tầng Clean Architecture, cũng với `--build-tags integration,e2e`), gdlint, eslint, spectral |
| `make arch-check` | Ranh giới module trên toàn repository: không import `internal/` của module khác, chỉ import `src/backend/modules/<khác>/api` khi có trong `x-allowed-callers`, mỗi `modcall.Op` có operation hằng khớp `x-allowed-callers` của đúng operation đó (`tools/archgen`, F001 T055), `src/backend/cmd/` chỉ nối module qua `Register` (ADR-0074 mục 1) |
| `make test [MOD=<module>]` | Unit test |
| `make test-latency [MOD=<module>]` | Test ngân sách độ trễ `Test*LatencyBudget` không `-race` (CI job `test (chat)`), xem [TEST_STRATEGY §3](../12-project/TEST_STRATEGY.md#3-tooling) |
| `make test-integration [MOD=<module>]` | Integration (testcontainers: PostgreSQL, NATS, Valkey) |
| `make test-contract` | Facade test: module đích hiện thực đúng interface sinh từ spec internal (lỗi ánh xạ sang `problem`, `maxLength`, ngữ cảnh `src/backend/pkg/modcall`), kèm test của mọi module trong `x-allowed-callers` dùng facade đó; chạy trong tiến trình, không HTTP |
| `make test-e2e` | E2E backend trên binary thật (`src/backend/test/e2e`, build tag `e2e`, cần Docker + bash): build `core-api`, `realtime`, `worker`, `migrate` từ working tree; hạ tầng (PostgreSQL, Valkey, NATS, object storage floci; APISIX public cho test gateway) là compose project riêng `eduworld-e2e` (`deploy/compose/docker-compose.e2e.yml`: network, volume riêng, port ngẫu nhiên trên `127.0.0.1`) — không đụng stack của `make up`, tự gỡ khi xong; chạy một `core-api`, hai node `realtime`, một `worker --profile=all`. Keycloak và nơi ký token là **test double** có nhãn (`pkg/testkit/keycloaktest`, `httpxtest.IDP`), không đọc credential nào (R17). Log binary ở `EW_E2E_LOG_DIR` (mặc định `<temp>/eduworld-e2e-logs`). Chạy một phần: `go -C src/backend test -count=1 -v -tags e2e ./test/e2e -run <Test>`. Phạm vi: [TEST_STRATEGY §3](../12-project/TEST_STRATEGY.md#3-tooling) |
| `make api-test` | Postman CLI collection môi trường local |
| `make godot-lint` / `make godot-test` / `make godot-smoke` / `make godot-screenshots` / `make godot-export-check` / `make godot-export-android` (biến `GODOT=<binary>`; không có target Windows — ADR-0101) | Godot headless: lint, GdUnit4, smoke boot, ảnh UiGallery so baseline, export + quét artifact (F060) |
| `make godot-export-web` / `make godot-web-preview` / `make godot-web-test` / `make godot-export-ios` | Bản Web (export + kiểm + quét, phục vụ ở `:8060`, test shell jsdom/Playwright) và project Xcode iOS (F133, §6.3) |
| `make up-mock` | Prism MOCK API cho game (profile `mock`, cổng 4011) |
| `make up-chaos` / `make down-chaos` | Toxiproxy (profile `chaos`, `127.0.0.1:19080`/`19081` → APISIX, admin `:8474`) bật/gỡ riêng, không đụng container khác; toxic bằng `node scripts/dev/toxiproxy.mjs` ([§6.6](#66-giả-lập-lỗi-mạng-bằng-toxiproxy-profile-chaos)) |
| `make design-tokens` / `make design-tokens-check` | Style Dictionary sinh Theme Godot, `UiTokens.gd`, resource 3D, theme Ant Design + CSS variables từ `design/`; bản `-check` báo lỗi nếu file sinh lệch nguồn (ADR-0047) |
| `make storybook` | Chạy Storybook của `src/cms/frontend/packages/ops-ui` |
| `make web-lint` / `make web-test` / `make web-build` | `src/cms/frontend`: ESLint + stylelint + typecheck + `gen:check` / Vitest 1 worker / build portal + kiểm 5 chunk workspace (F050) + bundle không có `new Function(`/`eval(` (`check-no-eval.mjs`, CSP không `'unsafe-eval'` — SECURITY_ARCHITECTURE §13.3) |
| `make web-storybook-check` / `make web-visual` | Build Storybook + axe mọi story (lỗi serious/critical fail) / Playwright visual regression 100% và 200% zoom (F050) |
| `make docs-check` | `npm ci --prefix scripts` rồi chạy `node scripts/docs/check-mermaid.mjs` (cú pháp mọi sơ đồ Mermaid trong `docs/` + README) và `node scripts/docs/check-links.mjs` (link tương đối + anchor kiểu GitHub), `node scripts/docs/build-rtm.mjs --check` (ma trận truy vết khớp nguồn). Exit ≠ 0 khi có lỗi; cùng lệnh với job CI `docs:check`. Sinh lại RTM: `node scripts/docs/build-rtm.mjs` |
| `make render-thumbnails INPUT=<model.glb> [OUT=build/renders]` | Godot render `thumbnail.png` 512×512 + `turntable.png` (24 khung, sprite sheet 3072×2048) của một asset 3D (script `src/game/tools/thumbnail_renderer/render_thumbnails.gd`; cần renderer thật — `--headless` cho ảnh rỗng). Trên stack: container `game-renderer` (`docker compose -f deploy/compose/docker-compose.yml -f deploy/compose/game-renderer.yml up game-renderer`) nhận job từ `GAME_RENDER_JOBS` (F078) |
| `make specs-lint` | Spectral (+ rule `maxLength`), AsyncAPI, ajv JSON Schema, oasdiff, `check-enums`, `check-problem-codes`, `check-portal-catalog` (danh mục menu/action portal ↔ `x-portal-action`, ADR-0090) |
| `make portal-catalog` | Sinh `src/cms/frontend/apps/portal/src/generated/menu-catalog.ts` (`menuRegistry`/`workspaceRegistry`) từ `specs/portal/menu-catalog.yaml`; `make gen` sinh bảng route → action cho `featuregate` từ `x-portal-action` (ADR-0090) |
| `make docs-lint` | markdownlint + kiểm tra link |
| `make swarm-validate [ENV=staging\|production]` / `make test-ops` / `make test-ops-integration` | Stack Swarm staging/production: `docker stack config` + chính sách `deploy/swarm/policy.yaml` + secret + `scale-schedule` (không cần swarm) / unit test script deploy, backup, runbook (CLI giả lập; cần `jq`) / backup, PITR, restore test, RB-01, RB-05, Docker API proxy trên container dùng một lần (Docker; máy dùng chung chạy qua khóa testcontainers) — F130, [DEPLOYMENT §4.5](DEPLOYMENT.md#45-stack-file-mẫu), [BACKUP_RECOVERY §10](BACKUP_RECOVERY.md#10-script-backup-và-khôi-phục) |
| `make apisix-adc [ROUTES_ENV=…]` / `make apisix-adc-validate` / `make acl-check` / `make acl-validate` | F130 T052/T053: render ADC hai gateway vào `tmp/apisix-adc` (mặc định mẫu staging) / ADC ghim (`deploy/apisix/adc.env`) lint + sync trên etcd + 2 APISIX traditional dùng một lần / mẫu ACL Valkey + quyền NATS đối chiếu mã Go (least privilege) / ACL render nạp vào `valkey:8` (`ACL DRYRUN`) + creds NATS (`nats-server -t`, probe nats-box) — cần Docker, giá trị thử |
| `make apisix-sync ENV=<env> SYNC=diff|sync` / `make nats-accounts STORE=… OUT=… [INIT=1]` | `apisix:sync` trên runner `deploy` (biến `EW_APISIX_*`, [DEPLOYMENT §5](DEPLOYMENT.md#5-apisix)) / **offline** trên máy giữ kho nsc: ký creds NATS theo `deploy/nats/permissions.yaml` + `nats_accounts` ([DEPLOYMENT §8b](DEPLOYMENT.md#8b-nats-jetstream-adr-0035-adr-0042)) |
| `make swarm-up ENV=<env>` / `make deploy-service ENV=<env> VERSION=vX.Y.Z [SERVICE=…]` / `make deploy-rollback SERVICE=… ENV=<env>` / `make secrets-sync ENV=<env>` / `make restore-test ENV=<env> MODE=full\|module` / `make ops-job …` | Chỉ trên runner `deploy` (`DOCKER_HOST` = manager qua TLS), không chạy trên máy dev (F130) |

## 8. Troubleshooting

| Triệu chứng | Nguyên nhân thường gặp | Cách xử lý |
|---|---|---|
| 401 `invalid issuer` | `iss` là `http://keycloak:8080/...` khác `EW_OIDC_ISSUERS` | Đặt `KC_HOSTNAME=http://localhost:8180`; client luôn gọi Keycloak qua `localhost:8180` |
| Build hoặc `make arch-check` báo `use of internal package` / import không được phép | Module import `internal/` của module khác, hoặc gọi facade mà module chưa có trong `x-allowed-callers` | Gọi qua `src/backend/modules/<khác>/api`; nếu lời gọi hợp lệ, thêm module vào `x-allowed-callers` của operation trong spec internal rồi `make gen` |
| `core-api` không lên, log `missing DSN for module <x>` | Thiếu `EW_DB_<MODULE>_DSN` của một module | `make env`; kiểm tra `.env` của module đó |
| Dữ liệu tenant/học sinh thiếu ở learning/game/chat | Projection `ref_*` chưa nhận event (NATS chưa chạy, `worker` chưa chạy hoặc consumer lỗi) | `make seed-check`; `nats consumer info EVT_IDENTITY <module>-ref`; xem bảng `processed_events` |
| Godot đăng nhập báo lỗi `503`/`UNAVAILABLE` | module identity không gọi được Keycloak (sai `EW_KC_GAME_CLIENT_SECRET_FILE` hoặc Keycloak chưa sẵn sàng) | Kiểm tra secret `kc_game_backend` và log module identity (log không có body đăng nhập) |
| `POST /auth/portal/login` (hoặc `/auth/game/login`) trả `503 UNAVAILABLE` sau đúng ~`keycloak_password_grant_timeout` (10 s; trước 2026-12-04 là 3 s) | Keycloak `start-dev` trên Kiri thiếu CPU khi máy bận (build, test, agent khác): mỗi lời gọi token endpoint mất 1,5–2,7 s lúc máy vừa phải, > 10 s khi CPU máy 76–90 %; log Keycloak có `vert.x-eventloop-thread-* has been blocked` và `ClosedChannelException` ở `FormBodyHandler` (Keycloak đọc request sau khi `core-api` đã bỏ). Không phải PostgreSQL | Xem `eduworld_keycloak_token_call_duration_seconds` và `eduworld_external_client_requests_total{integration="keycloak_token"}` ở `:9100/metrics`; giảm tải máy rồi thử lại **một** lần — mỗi lần bị cắt vẫn được Keycloak xử lý xong, thử dồn dập có thể làm tài khoản bị khóa tạm (`user_temporarily_disabled`, chờ 1–15 phút) |
| Mọi request game trả `400 TENANT_HEADER_REQUIRED` | Client chưa gắn `X-Tenant-Id` sau bootstrap (ADR-0065) | Kiểm tra `AuthService.tenant_id` được gán từ response `/auth/game/login` |
| `TENANT_NOT_SELECTED` / `TENANT_MISMATCH` | Thuộc nhiều tenant chưa chọn, chọn sai mã, hoặc membership chưa sync | Chọn tenant; kiểm tra tenant `th-demo-a`/`pgd-demo` (trường `DEMOA1`/`DEMOB1`); chạy lại `make seed-identity` |
| `atlas migrate apply` lỗi `permission denied` | Dùng DSN app thay vì migrator, hoặc sai database | Dùng `EW_DB_<MODULE>_MIGRATOR_DSN` của đúng module |
| Query trả rỗng dù có dữ liệu | Thiếu tenant trong context → global filter ent + RLS không trả dòng nào (đúng thiết kế) | Kiểm tra middleware tenant; test phải tạo context có `TenantScope` |
| Testcontainers lỗi trên Windows | Docker Desktop chưa bật WSL integration, hoặc container Ryuk không khởi động được trên Docker Desktop for Windows | Chạy test trong WSL2, hoặc đặt `TESTCONTAINERS_RYUK_DISABLED=true` (chỉ máy dev; tự dọn container còn sót bằng `docker ps`) |
| `make: command not found` trên Windows | Chưa cài GNU make | `winget install ezwinports.make` hoặc dùng Git Bash có make / WSL |
| `sis-mock` thoát ngay, log `Cannot read properties of undefined (reading 'isPrimary')` | Dùng image prism 5 | Ghim `stoplight/prism:4` |
| Upload/`s3-init` lỗi `InvalidAccessKeyId` | floci bật `FLOCI_SERVICES_S3_ENFORCE_AUTH=true` chỉ nhận credential mặc định | Đặt `EW_S3_ACCESS_KEY=test`, `EW_S3_SECRET_KEY=test` (và `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` của `s3-init`), chỉ local/CI |
| `migrate: <module>: role preflight failed, nothing applied: missing cluster roles: …` (hoặc `missing role memberships`) | Volume PostgreSQL tạo trước khi release thêm role; `02-roles.sh` chỉ tự chạy lần khởi tạo đầu | `make db-roles` (idempotent) rồi migrate lại; [DEPLOYMENT §12 bước 2](DEPLOYMENT.md#12-migration-trong-deploy-adr-0039) |
| `make migrate`/`migrate-lint` không kết nối được PostgreSQL | Atlas chạy trong container trên network `eduworld_default`, hạ tầng chưa chạy | `make up` trước; kiểm tra `docker network ls` có `eduworld_default` |
| APISIX 404 `Route Not Found` | File standalone cũ hoặc chưa reload; prefix nội bộ gọi vào gateway public (đúng thiết kế) | `make apisix-render` rồi `docker compose restart apisix apisix-internal`; prefix `/api/v1/admin`, `/sis`, `/game-admin`, `/game-media*` gọi qua `:9180` |
| Portal dev: mọi màn `/platform-admin/*`, `/game-ops/*`, `/live-ops/*` báo "Cần kết nối mạng quản trị (VPN)" | Dev server chưa có `EW_PORTAL_DEV_INTERNAL_GATEWAY` (gateway nội bộ không CORS, F004-AC-21) | `EW_PORTAL_DEV_INTERNAL_GATEWAY=http://localhost:9180 pnpm dev` (§6.4); nếu dùng `public/config.json` riêng, đặt `apiInternalBaseUrl` = `http://localhost:5173/__internal/api/v1` |
| APISIX `502` sau khi tạo lại container app (`compose up` với image mới); log APISIX `connect() failed (111: Connection refused) while connecting to upstream` tới IP cũ | APISIX phân giải `core-api:8100` (`EW_UPSTREAM_CORE_API`) một lần và giữ IP container cũ; container mới nhận IP khác | `docker restart eduworld-apisix-1 eduworld-apisix-internal-1` sau mỗi lần tạo lại `core-api`/`realtime`/`worker`. Cách sửa lâu dài (chưa làm): cấu hình resolver/TTL DNS cho upstream của APISIX |
| APISIX 400 `TENANT_HEADER_REQUIRED` | Route cần `X-Tenant-Id` (plugin `ew-tenant-header`) | Gửi header UUID tenant đang chọn; `/me/tenants`, `/auth/game/login`, `/auth/game/tenant:select`, `/auth/portal/*` không cần |
| WebSocket đóng ngay với mã 4401 | Ticket hết hạn (60 s) hoặc đã dùng | Xin ticket mới mỗi lần kết nối |
| Lệnh WS timeout | `core-api` chưa chạy nên không có handler subscribe `ew.cmd.<module>.>` | Chạy `core-api`; `nats sub 'ew.cmd.>'` trong `nats-box` để xem |
| Gửi chat báo `CHAT_TEMPORARILY_UNAVAILABLE` | `nats` chưa chạy hoặc stream chưa tạo | `docker compose up -d nats`; chạy `core-api` một lần để tạo stream |
| Tin gửi được nhưng lịch sử thiếu | `chat-persister` (profile `chat` của `worker`) không chạy | `nats consumer info CHAT_MESSAGES persister`; chạy `make run-worker PROFILE=chat` |
| Ký tự tiếng Việt lỗi trong CSV seed | Encoding không phải UTF-8 | Lưu UTF-8 không BOM |
