# Feature Specification: F003 — Platform kit dữ liệu: entx + UnitOfWork, CQRS read/write, idempotency, outbox, modcall, testkit

**Feature Branch**: `003-platform-kit-data` · **Created**: 2026-11-16 · **Status**: Ready · **Module**: `src/backend/pkg/` · **Mốc**: M-C0 · **Phụ thuộc**: F002
**Input**: Các gói dùng chung cho tầng dữ liệu và giao tiếp: ent mixin + global filter tenant/soft-delete, `UnitOfWork` (transaction + outbox) và phiên đọc, khuôn CQRS tách write/read context không mediator (ADR-0087), helper span use case, idempotency, transactional outbox → NATS JetStream, consumer idempotent, helper gọi facade giữa module trong tiến trình (`src/backend/pkg/modcall`, ADR-0074), graceful shutdown và testkit — FR-ORG-011, NFR-MAINT-002, NFR-MAINT-004, NFR-MAINT-005, NFR-MAINT-006, NFR-SEC-004, NFR-AVAIL-004, NFR-AVAIL-005.

## Clarifications

### Session 2026-11-16

- Q: Bảng `idempotency_records` ở schema `platform` (API_DESIGN §6) hay `infra` (DATABASE_DESIGN §3.10)? → A: `infra.idempotency_records` trong database của **mỗi** module (D6, DATABASE_DESIGN là nguồn bảng).
- Q: Hook/interceptor ent ở `src/backend/pkg/tenancy` hay `src/backend/pkg/entx`? → A: `src/backend/pkg/entx` (D5); `src/backend/pkg/entx` dùng `TenantScope`, `Bypass` của `src/backend/pkg/tenancy` (F002).
- Q: Xung đột optimistic concurrency trả mã nào (BACKEND_DESIGN §5.5 dùng `CONCURRENT_MODIFICATION`, không có trong catalog)? → A: `409 CONFLICT` từ repository; `412 VERSION_MISMATCH` khi request có `If-Match` lệch ETag (API_DESIGN §7). Không thêm mã mới.
- Q: Tên metric lời gọi giữa module? → A: Theo [API_DESIGN §12.3](../../docs/07-backend/API_DESIGN.md) (tài liệu sở hữu quy ước facade): `eduworld_internal_client_requests_total{caller_module,callee_module,operation,outcome}`, `eduworld_internal_client_duration_seconds` (`caller`/`callee` là tên module); không có metric circuit cho lời gọi facade (ADR-0074). Metric `eduworld_external_client_*` thuộc adapter tích hợp ngoài.
- Q: Adapter `resolvePrincipal` dùng chung đặt ở đâu? → A: (sửa 2026-11-17 theo ADR-0074) `src/backend/pkg/` không được import `src/backend/modules/`, nên `src/backend/pkg/authz` chỉ có port `PrincipalResolver`; adapter bọc facade `identity` (`src/backend/modules/identity/api`, operation `resolvePrincipal`) qua `src/backend/pkg/modcall` nằm ở composition root `src/backend/cmd/internal/wiring/principal_resolver.go` [Confirmed] ([BACKEND_DESIGN §6](../../docs/07-backend/BACKEND_DESIGN.md)).
- Q: `src/backend/pkg/modcall` còn token, header, retry, circuit breaker? → A: Không (ADR-0074 mục 3). `modcall.Call` chạy trong tiến trình: span, deadline theo `module_call_deadline`, kiểm `x-context-required` và `x-allowed-callers`, giữ Principal gốc/`TenantScope`/`Idempotency-Key` trong `context`, ánh xạ lỗi sang `problem` ([BACKEND_DESIGN §7.2](../../docs/07-backend/BACKEND_DESIGN.md)). Resilience (`external_api_resilience`) chỉ ở adapter tích hợp ngoài của module sở hữu.

### Session 2026-11-16 (ADR-0087)

- Q: Còn `src/backend/pkg/mediator` và pipeline behavior không? → A: Không. CQRS tách write context (`application/command`, `port/write`, `persistence/write`, `UnitOfWork` + outbox) và read context (`application/query`, `port/read`, `persistence/read`, `ReadSession`); presentation gọi handler qua interface có kiểu. F003 cung cấp `entx.UnitOfWork`, `entx.ReadSession`, `observability.UseCase`, rule linter read/write và service mẫu minh họa khuôn.
- Q: Logging/tracing/validation/authorization/idempotency/transaction của behavior cũ đi đâu? → A: Xác thực, Principal, tenant, idempotency, Problem Details, recover, log, trace HTTP ở middleware `src/backend/pkg/httpx` (F002; middleware idempotency do F003 thêm); `authz.Require` gọi tường minh đầu use case (hàm thuộc F002, F003 chỉ dùng); `Validate()` DTO trong handler; transaction bằng `UnitOfWork.Do` (= `InTenantTx` với scope trong context); span use case bằng `observability.UseCase` (F003 thêm vào `src/backend/pkg/observability`).
- Q: Cache Valkey cho query (behavior Cache cũ)? → A: Không có kit chung trong F003; adapter `persistence/read` của từng module tự cache theo [VALKEY_DESIGN](../../docs/07-backend/VALKEY_DESIGN.md) khi feature sở hữu màn hình cần.

### Session 2026-11-17 (ADR-0089)

- Q: Bộ mixin `src/backend/pkg/entx` gồm những gì? → A: `Base` (T), `TenantAppendOnly` (TA), `TenantOptional` (T\*), `TenantOptionalAppendOnly` (TA\*), `HybridContent` (H, đổi tên từ `PlatformBase`), `GlobalBase` (G), `AppendOnly` (GA); dòng `tenant_id IS NULL` của T\*/TA\*/H chỉ ghi bằng `<module>_platform` dưới `PlatformScope`; mỗi entity đúng một mixin; điều kiện interceptor theo [MULTITENANCY §4.4](../../docs/06-architecture/MULTITENANCY.md#44-quy-tắc-interceptor-theo-mixin-ba-loại-scope-và-cổng-bypass-adr-0089); `GlobalBase`/`AppendOnly` không cần scope.
- Q: RLS có lọc `deleted_at` không? → A: Không, RLS chỉ lọc tenant; `deleted_at IS NULL` do interceptor bảo đảm, nên soft-delete chạy được dưới RLS (ADR-0089 §1).
- Q: Ai ghi/publish outbox và dọn bảng `infra` thế nào? → A: Bảng `infra` không bật RLS; `<module>_app` `INSERT` outbox trong `UnitOfWork`, `INSERT`/`SELECT` processed/idempotency, `INSERT` dead letters; relay dùng `<module>_relay` (`SELECT, UPDATE (published_at, attempts)`); `<module>_platform` `SELECT`/`UPDATE` cột xử lý dead letters; bốn bảng outbox/processed/idempotency/dead letters partition theo ngày, job `infra-partition-maintenance` (role `<module>_partition_admin`) tạo partition trước tối thiểu 7 ngày và gỡ partition hết hạn (`outbox_retention`, `idempotency_record_ttl`, retention dead letter của EVENT_DESIGN), từ chối gỡ partition còn outbox chưa publish hoặc dead letter chưa xử lý; DDL partition viết tay trong `migrations/partitions/` (ADR-0089 §4–6).
- Q: Chống trùng xuyên ngày khi partition theo ngày? → A: Khóa partition ổn định: `processed_events` partition theo `event_occurred_at` của envelope, PK `(consumer, event_id, event_occurred_at)`; `idempotency_records` partition theo `key_issued_on` lấy từ timestamp của `Idempotency-Key` (bắt buộc UUIDv7), PK `(user_id, route_template, idem_key, key_issued_on)`; key không phải UUIDv7 hoặc lệch quá `idempotency_record_ttl` → `400` (ADR-0089 §4).
- Q: Ghi idempotency thế nào? → A: `INSERT` một lần trong cùng transaction `UnitOfWork` với thay đổi nghiệp vụ, kèm response đã tuần tự hóa; request trùng đồng thời chờ ở unique index tới khi transaction đầu commit rồi replay; không có trạng thái `in_progress`, không khóa Valkey (ADR-0089 §4).

### Session 2026-11-18 (quyết định khi triển khai, [Confirmed])

- Q: Bảng `infra` sinh bằng ent? → A: Không. Bốn bảng partition theo ngày (ent/Atlas không biểu diễn `PARTITION BY`) nên DDL viết tay, sinh từ một template bằng `tools/infragen` cho 5 module; `outbox`/`idempotency`/consumer truy cập bằng SQL tường minh trong tx của `UnitOfWork`. Partition tạo/gỡ qua hàm `SECURITY DEFINER` (owner `<m>_migrator`), `<m>_partition_admin` chỉ có `EXECUTE`; có partition `DEFAULT` để ghi không lỗi khi thiếu partition ngày.
- Q: Hook/interceptor gắn thế nào khi `entx` không được import code sinh? → A: Mixin mang `Interceptors()` (truy vấn) và `Hooks()` (create/update/delete, soft-delete); `Where`/`Client().Mutate` gọi qua reflection. Bảng H khai báo `HybridContent{ResourceType}`.
- Q: Ghi bản ghi idempotency trong tx bằng cách nào? → A: Command gọi `idempotency.SetResult(ctx, result)` trong `UnitOfWork.Do` (đăng ký `entx.BeforeCommit`); middleware replay kết quả đã commit khi request trùng đồng thời lỗi ở unique index.
- Q: Consumer dựng scope thế nào khi scope chỉ được tạo trong `authz`? → A: Thêm `authz.EventScope(tenantID)` (bổ sung API, không đổi chữ ký cũ).
- Q: Invalidate cache Principal trên mọi replica? → A: Consumer ordered (tạm thời, `DeliverNew`) mỗi tiến trình; thêm `InvalidateTenant` (`tenant.updated`) và `InvalidateAll` (`role.updated`).
- Q: Facade sinh thế nào? → A: `tools/facadegen` (oapi-codegen v2.8.2, models + strict-server; tuple 3.1 chuẩn hóa chỉ cho bước sinh kiểu) + `api.Fake` cho test bên gọi; phần HTTP server sinh kèm bị analyzer `nointernalhttp` cấm dùng. `cmd/internal/wiring` được import `modules/<m>/api`.
- Q: `resolvePrincipal` trả permission gộp, áp phạm vi trường/môn thế nào? → A: Delta hợp đồng `Principal.grants[]` (`PrincipalGrant`) trong `identity.internal.v1.yaml`; adapter từ chối Principal thiếu `grants` (503, fail-closed). Phần cài đặt thuộc F012.
- Q: Linter read/write, entlint, tenancyguard chạy ở đâu? → A: Luật read/write trong `tools/archgen`, cùng `tools/entlint`, `tools/tenancyguard` trong `make arch-check`; không dùng `go-arch-lint`.

### Session 2026-11-20 (owner chốt — việc nhận từ OQ của feature khác)

- OQ F010-3 (job nền ghi `cross_tenant.accessed` mỗi lần chạy kể cả khi không xử lý dòng nào) → **Chốt:** với reason `platform_job`, `tenancy.Bypass` chỉ ghi audit khi lần chạy có đọc/ghi ít nhất một dòng nghiệp vụ (job báo số dòng trước khi kết thúc; audit ghi một lần mỗi lần chạy kèm số dòng); metric `eduworld_tenant_filter_bypass_total{module,reason}` vẫn tăng mỗi lần. Reason khác giữ audit mỗi lần dùng. Làm rõ ADR-0089 §3 (tài liệu do agent docs cập nhật).
- OQ F020-4 (`UpdateOne`/`UpdateOneID` của ent tự mở transaction và panic với `entx.Driver`) → **Chốt:** không hỗ trợ trong `entx`; lint `forbidigo` cấm `UpdateOne`/`UpdateOneID` trong `src/backend/modules/**`, repository dùng `Update().Where(ID(...))`.
- OQ F014-6 (tên metric projection lệch giữa module) → **Chốt:** một helper chung trong `pkg/` đăng ký `eduworld_projection_lag_seconds{module, projection}` theo MONITORING (tài liệu sở hữu); learning và game chuyển sang, gỡ `eduworld_game_projection_lag_seconds` và nhãn `{table}` cũ (dashboard/alert F131 dùng tên chung).

### Session 2026-11-28 (registry rebuild projection — [Confirmed — owner "chốt hết"])

- Q: `worker projection rebuild` có registry rỗng (`listProjectionSnapshot` của identity có nhưng không ai đọc); đăng ký bảng nào và áp dòng snapshot thế nào? → A: [Confirmed — owner "chốt hết"] Đăng ký `ref.tenants`, `ref.schools`, `ref.students` của learning, game, competition, chat — đúng ba loại thực thể `listProjectionSnapshot` phục vụ (`tenant`, `school`, `student`); `ref.provinces` và projection từ module khác chưa có facade snapshot nên không đăng ký (khôi phục bằng reset consumer, không mở rộng phạm vi). Registry dựng ở composition root (`cmd/internal/wiring.RegisterIdentityProjections`, cùng mẫu adapter facade của `worker reconcile`) trong profile một lần `projection` (`module.Registry.Reconciles`): đọc trang facade qua `pkg/modcall` (bên gọi = module nhận, `x-allowed-callers`; không `tenant_id` → identity tự lấy `tenancy.Bypass(platform_job)` có audit — không thêm reason mới), rồi áp mỗi dòng **như event projection nó đại diện** qua chính handler của consumer `<module>.projection_identity` (`outbox.Replay`: một transaction mỗi tenant của trang dưới `EventScope` của tenant, không ghi `processed_events`, không DLQ, lỗi đầu tiên rollback và dừng lệnh) — cùng kiểm tra payload, chặn dòng của tenant khác (`ref.projection_tenant`) và quy tắc `source_version` của đường event, không viết lại SQL upsert ở nơi thứ hai. Loại event chọn theo subject consumer đăng ký: `tenant.updated`, `school.updated`, `student.placement_changed` (learning, competition) hoặc `student.synced` (game, chat: `action = update`, trạng thái `deactivated` khi placement `inactive`, placement `active` giữ trạng thái đang lưu — không bao giờ mở khóa tài khoản đã khóa). Soft-delete: tenant/trường đã xóa ở nguồn chiếu `status = disabled`; học sinh đã xóa → `student.cleaned_up` tại `deleted_at` của nguồn (trường mới `deleted_at` của `ProjectionSnapshotItem`, bổ sung không phá vỡ — F010), học sinh còn sống → `student.restored` tại thời điểm đọc trang (chỉ gỡ xóa cũ hơn) — chạy lại không đổi `deleted_at`. Thứ tự bảng theo thứ tự đăng ký (`ref.tenants` trước, FK) thay cho sắp theo tên. Test: `TestProjectionRebuildFromIdentity` (`cmd/worker`, database thật của 5 module), `TestSnapshotEnvelopes`, `TestConsumerOptions`. Quy tắc vận hành: [BACKUP_RECOVERY §3.5](../../docs/11-operations/BACKUP_RECOVERY.md).

### Session 2026-11-29 (replay dead letter — [Confirmed — owner "chốt hết"]: phương án an toàn nhất)

- Q: `worker replay` (EVENT_DESIGN §7) chưa có; 938 entry audit có tenant nằm trong `infra.dead_letters` của identity (lỗi `permission denied` của `identity.audit_sink` từ 2026-11-21, sửa 2026-11-29). Replay từ đâu, tới ai? → A: [Confirmed — owner "chốt hết"] Từ **dead letter** của module nhận (payload là envelope đầy đủ), giao lại **chỉ cho đúng consumer đã lỗi**, chạy handler của consumer khai báo trong tiến trình (`module.Registry.ConsumerOptions`, profile một lần `replay`, như `worker projection rebuild`): không publish lại lên stream `EVT_*`, nên consumer khác không nhận lại event. Không có lệnh republish hàng loạt từ `infra.outbox_events` của module phát (vế "xa hơn" cũ của §7): nó giao lại cho mọi consumer của subject; event **không** vào DLQ dùng consumer tạm `DeliverByStartTime` trong 7 ngày, xa hơn thì đối soát `worker reconcile` rồi bù trừ bằng API nghiệp vụ có audit. [Confirmed — owner "chốt hết"]
- Q: Lọc và mặc định? → A: `--module` (module nhận) + `--consumer=<module>.<handler>` bắt buộc; `--from` bắt buộc, `--to` mặc định bây giờ, cửa sổ trên `created_at` của dead letter và `--from` không cũ hơn `outbox_retention` (30 ngày); tùy chọn `--event-type=a,b`, `--error=<chuỗi con, phân biệt hoa thường>` (lớp lỗi, ví dụ `permission denied`); **mặc định là dry run** (chỉ đọc, không gọi handler, không ghi gì, không audit); chỉ `--execute` mới áp. Lô đọc `dead_letter_replay_batch` (200, tầng `code`). [Confirmed — owner "chốt hết"]
- Q: Idempotent và an toàn thế nào? → A: Mỗi event chạy như một lần giao của durable consumer: một transaction `UnitOfWork` theo scope của envelope (EventScope; PlatformScope cho event platform hoặc `PlatformTx`), `INSERT infra.processed_events ... ON CONFLICT DO NOTHING` cùng transaction với handler — event đã xử lý (giao lại, replay trước) chỉ được đánh dấu, handler không chạy lại. Handler lỗi lại → rollback, dead letter giữ nguyên (không ghi dead letter mới). Payload không phải envelope consumer nhận (placeholder, `schema_version` cao hơn, event platform cho consumer tenant) → `invalid`; event có `occurred_at` cũ hơn `outbox_retention` → `expired` (partition `processed_events` có thể đã gỡ, replay có thể áp hai lần) — cả hai giữ chưa xử lý để quyết định bằng tay. [Confirmed — owner "chốt hết"]
- Q: "Đánh dấu đã replay" và xóa? → A: Không xóa dòng nào (R21, ADR-0089 §4). Event `replayed`/`already_processed` → mọi dòng chưa xử lý của `(consumer, event_id)` đặt `resolved_at = now()`, `resolved_by = run_id` của lần chạy (bằng `<module>_platform`, quyền `UPDATE (resolved_at, resolved_by)` đã có; không migration). `run_id` là `target` trong metadata của audit `ops.dead_letters.replayed`, người chạy ghi trong `reason` (`EW_ACTOR`) — như `worker reconcile`. Message trong stream `DLQ_<MODULE>` không bị xóa: hết hạn theo retention của stream. [Confirmed — owner "chốt hết"]
- Q: Audit, metric, mã thoát? → A: Một audit `ops.dead_letters.replayed` mỗi lần `--execute` (outbox của module nhận, PlatformScope job `dead-letter-replay`; metadata: `run_id`, consumer, cửa sổ, bộ lọc, số dòng/event/dòng đã đánh dấu, số theo kết quả, `exit_code`); counter `eduworld_dead_letters_replayed_total{module, consumer, result}`; báo cáo JSON một dòng ra stdout (không payload, không envelope; lỗi đã che và cắt ≤ 10 mẫu), tóm tắt ra stderr; exit 0 tất cả đã xử lý, 2 còn `failed`/`invalid`/`expired`, 1 tham số sai hoặc consumer không khai báo, 3 lỗi compose/DB/audit. [Confirmed — owner "chốt hết"]

### Session 2026-11-29 (phạm vi transaction của consumer và lời gọi facade — [Confirmed — owner "chốt hết"]: phương án an toàn nhất)

- Q: Consumer `identity.tenant_default_assignments` vào DLQ với `permission denied for table tenant_default_assignments` (SQLSTATE 42501; 3 dead letter trên stack local từ 2026-11-21): `tenant.created` có `tenant_id` nên transaction của consumer chạy `EventScope` (role `identity_app`), còn bảng chỉ cấp cho `identity_platform`; unit of work `SystemPlatformScope` của `ApplyDefaultAssignments` **gia nhập** transaction đó thay vì mở transaction mới. Sửa thế nào? → A: [Confirmed — owner "chốt hết"] Không GRANT thêm (DATABASE_DESIGN: `<module>_app` không chạm bảng platform). Consumer khai báo `PlatformTx` (cùng cơ chế `identity.audit_sink`, EVENT_DESIGN §7) qua `consumer.DefaultAssignmentsOptions` mà wiring dùng: lệnh là lệnh platform (thay mặt System Admin của từng quy tắc mặc định), không đọc dòng tenant dưới RLS. Test `TestDefaultAssignmentsInConsumerTx` (`outbox.Replay` với options của wiring) FAIL đúng lỗi của stack rồi PASS.
- Q: Sau khi sửa quyền, `ApplyDefaultAssignments` gọi facade `applyTenantAssignments` của module sở hữu **bên trong** transaction của consumer; `UnitOfWork.Do` của module nhận thấy transaction trong context và gia nhập — SQL của learning/game/competition/chat chạy trên database identity. Chặn ở đâu? → A: [Confirmed — owner "chốt hết"] Ở `src/backend/pkg/modcall.Call` (điểm duy nhất của mọi lời gọi facade): callee nhận context đã `entx.Detach` (bỏ transaction/ReadSession của bên gọi, giữ Principal, scope, `Idempotency-Key`, deadline) và tự mở transaction trên database của mình (R13). Không đổi hợp đồng facade. Test: `TestDetach` (entx), `TestCalleeOutsideCallerTransaction` (modcall) FAIL rồi PASS; fake learning facade của identity từ chối khi thấy transaction của bên gọi.
- Q: `TestProjectionRebuildFromIdentity` FAIL trên `main`: `ref.students` của game có `inactive`, test chờ `deactivated`. Bên nào sai? → A: [Confirmed — owner "chốt hết"] Test sai. Theo F010 Clarifications 2026-11-28, `game.projection_identity` và `chat.projection_identity` nhận `student.placement_changed` và áp như competition (`inactive` → `status = inactive`); rebuild chọn `student.placement_changed` cho cả bốn module khi biết khối nên đường rebuild và đường event cho cùng một dòng. Câu "`student.synced` (game, chat: … `deactivated`)" của Session 2026-11-28 ở trên chỉ còn đúng cho consumer **không** nhận placement (nhánh dự phòng của `SnapshotEnvelopes`). Sửa kỳ vọng của test (mọi module `inactive`), không đổi code.

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Repository ent an toàn tenant và chỉ soft-delete (Priority: P1)

Backend dev khai báo entity bằng mixin; mọi truy vấn tự lọc tenant và bản ghi đã xóa; "xóa" luôn là soft-delete có audit.

**Why this priority**: R8, R21, R27; mọi module ở M-C1 dùng ngay.

**Independent Test**: Module thử trong testkit với entity mẫu `Widget` (mixin Base): query không scope, xóa, tạo lại cùng mã.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-01 | Mỗi entity PHẢI khai báo đúng một mixin `src/backend/pkg/entx`: `Base` cho T (UUIDv7 `id`, `tenant_id`, `created_at/by`, `updated_at/by`, `deleted_at/by`, `delete_reason` tối đa 64, `version`), `TenantAppendOnly` cho TA, `TenantOptional` cho T\* (`tenant_id` nullable), `TenantOptionalAppendOnly` cho TA\* (append-only, `tenant_id` nullable), `HybridContent` cho H (`tenant_id` nullable + `owner_scope`, tên cũ `PlatformBase`), `GlobalBase` cho G, `AppendOnly` cho GA | [BACKEND_DESIGN §5.2](../../docs/07-backend/BACKEND_DESIGN.md) · ADR-0039 · ADR-0089 §2 | — |
| F003-AC-02 | KHI truy vấn ent, interceptor PHẢI thêm điều kiện theo mixin của entity ([MULTITENANCY §4.4](../../docs/06-architecture/MULTITENANCY.md#44-quy-tắc-interceptor-theo-mixin-ba-loại-scope-và-cổng-bypass-adr-0089)): `Base` → `tenant_id IN (scope) AND deleted_at IS NULL`; `TenantAppendOnly` → `tenant_id IN (scope)`; `TenantOptional`/`TenantOptionalAppendOnly`/`HybridContent` → nhánh `tenant_id IS NULL` chỉ qua `PlatformScope` (H: hoặc được gán cho tenant trong scope); `GlobalBase` → `deleted_at IS NULL`; `AppendOnly` → không điều kiện; NẾU entity cần scope mà context không có scope và không `Bypass`, THÌ PHẢI trả `ErrMissingTenantScope` và không trả dòng nào | AGENTS R27 · [MULTITENANCY §4.1](../../docs/06-architecture/MULTITENANCY.md) · ADR-0089 §2–3 | TC-TEN-021 |
| F003-AC-03 | KHI gọi `Delete()`/`DeleteOne()`, hook PHẢI chuyển thành cập nhật `deleted_at`, `deleted_by` (người thực hiện) và `delete_reason`; NẾU entity không có trường soft-delete, THÌ PHẢI trả `ErrHardDeleteForbidden` | FR-ORG-011 · ADR-0028 | TC-TEN-022 |
| F003-AC-04 | Helper `entx.SoftDelete(ctx, entity, reason)` PHẢI ghi audit và event `<entity>.deleted` vào outbox trong cùng transaction với cập nhật `deleted_at` | FR-ORG-011 · AGENTS R21 | TC-TEN-015 |
| F003-AC-05 | Unique index trên bảng soft-delete PHẢI là partial `WHERE deleted_at IS NULL`; KHI bản ghi đã soft-delete, tạo bản ghi mới cùng khóa nghiệp vụ PHẢI thành công | FR-ORG-011 · DATABASE_DESIGN §1 | TC-TEN-015 |
| F003-AC-06 | `entx.UnitOfWork.InTenantTx` (write) PHẢI mở transaction, chạy `set_config('app.tenant_id', …, true)` và dùng client `<module>_app` cho scope một tenant, `<module>_platform` cho `CrossTenantScope`, `PlatformScope` (`PlatformScope(p)`, `SystemPlatformScope(job)`) và reason `Bypass` có quyền `<module>_platform`; NẾU ghi dòng `tenant_id IS NULL` bằng client `<module>_app`, THÌ RLS PHẢI từ chối; `entx.ReadSession.InTenantRead` (read) PHẢI làm như vậy trong transaction `READ ONLY` và được trỏ client replica; truy vấn tenant-scoped ngoài hai cơ chế này PHẢI lỗi | MULTITENANCY §5.2 · ADR-0005 | TC-TEN-005 |
| F003-AC-34 | KHI `Delete()`/`entx.SoftDelete` chạy qua `UnitOfWork` bằng role `<module>_app` trên bảng T có RLS (chỉ điều kiện tenant), lệnh cập nhật `deleted_at` PHẢI thành công và dòng đó PHẢI biến mất khỏi mọi truy vấn qua interceptor; chỉ `tenancy.Bypass(ctx, "trash")` PHẢI đọc lại được dòng đó | ADR-0089 §1 · ADR-0028 · AGENTS R21 | TC-TEN-022 |
| F003-AC-07 | NẾU `field.String` thiếu `MaxLen`, schema ent không khai báo đúng một mixin trong danh sách ADR-0089 (test liệt kê mọi schema), policy RLS chứa `deleted_at`, SQL tường minh thiếu điều kiện tenant + `deleted_at IS NULL`, có `DELETE FROM`/`TRUNCATE` ngoài package purge, hoặc bảng có `tenant_id` thiếu RLS, THÌ `entlint`/`tenancyguard` PHẢI fail kèm vị trí | NFR-MAINT-005 · ADR-0041 · MULTITENANCY §11 | TC-TEN-017, TC-TEN-024 |

---

### User Story 2 — Command/query tách write/read context, không mediator (Priority: P1)

Backend dev viết use case ghi trong write context (aggregate + `UnitOfWork` + outbox) và use case đọc trong read context (read model, chỉ đọc); presentation gọi handler qua interface có kiểu; authorization, validation, span là lời gọi tường minh; linter chặn query chạm phía ghi.

**Why this priority**: R26, NFR-MAINT-004, ADR-0087; mọi module ở M-C1 dựng use case theo khuôn này.

**Independent Test**: Module mẫu `Widget` trong testkit: command `CreateWidget`/`DeleteWidget` (write) và query `ListWidgets` (read) — lỗi sau khi ghi outbox, query bằng role chỉ đọc, adapter read cố ghi, validate độ dài, thiếu permission, fixture import cấm cho linter.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-08 | KHI command handler gọi `UnitOfWork.Do(ctx, fn)`, `entx.UnitOfWork` PHẢI mở một transaction trên primary DB, gắn transaction vào `ctx` để repository ghi và `outbox.Writer` dùng chung, commit khi `fn` trả `nil` và rollback khi `fn` trả lỗi hoặc panic | NFR-MAINT-004 · [BACKEND_DESIGN §4.1](../../docs/07-backend/BACKEND_DESIGN.md) · ADR-0087 | TC-SVC-001 |
| F003-AC-09 | NẾU command handler lỗi sau khi đã ghi nghiệp vụ và outbox, THÌ transaction PHẢI rollback và không còn event nào trong `infra.outbox_events`; query handler PHẢI chạy thành công với role DB chỉ đọc; NẾU adapter read model ghi trong `entx.ReadSession`, THÌ PHẢI lỗi (transaction `READ ONLY`) | NFR-MAINT-004 · ADR-0038 · ADR-0087 | TC-SVC-001 |
| F003-AC-10 | NẾU package `application/query` import `application/port/write`, `application/command`, `src/backend/pkg/entx` hoặc `src/backend/pkg/outbox`, hoặc package `infrastructure/persistence/read` import `src/backend/pkg/outbox` hay `persistence/write`, THÌ `go-arch-lint`/`depguard` (cấu hình nền `src/backend/tools/lint`) PHẢI fail kèm vị trí | AGENTS R13, R26 · ADR-0087 | — |
| F003-AC-11 | KHI `Validate()` của DTO input phát hiện chuỗi vượt giới hạn, handler mẫu PHẢI trả `422 VALIDATION_FAILED` với `errors[].code = MAX_LENGTH` trước khi mở transaction; KHI thiếu permission, handler PHẢI trả lỗi của `authz.Require` (F002) và PHẢI KHÔNG gọi repository | NFR-MAINT-005 · ADR-0041 · ADR-0087 | TC-TEN-024 |
| F003-AC-12 | NẾU repository lưu aggregate với `version` đã cũ, THÌ PHẢI trả `409 CONFLICT` và không ghi đè dữ liệu | BACKEND_DESIGN §5.5 · API_DESIGN §7 | — |
| F003-AC-33 | KHI handler gọi `observability.UseCase(ctx, "<module>.<kind>.<Name>")` (`kind` = `command`/`query`), HỆ THỐNG PHẢI mở span con của span HTTP/consumer, ghi metric thời gian theo `service`, `kind`, `usecase`, `result` và một dòng log kết quả có `trace_id`, `tenant_id`; log PHẢI KHÔNG chứa payload input | NFR-MAINT-004 · AGENTS R14, R18 · BACKEND_DESIGN §11 | — |

---

### User Story 3 — Idempotency cho thao tác quan trọng (Priority: P1)

Client gửi lại cùng request (mất mạng, retry) mà không tạo kết quả trùng.

**Why this priority**: R10, NFR-SEC-004 — submit, nộp thi, tạo party, lời mời dùng từ M-C2.

**Independent Test**: Command mẫu có `IdempotencyKey`; gửi lặp cùng/khác payload, song song, lỗi 5xx; user khác cùng key.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-13 | KHI request tới operation thay đổi trạng thái có `Idempotency-Key` hợp lệ, `src/backend/pkg/idempotency` PHẢI `INSERT` bản ghi theo `(user_id, route_template, idem_key, key_issued_on)` kèm hash body và response đã tuần tự hóa **trong cùng transaction `UnitOfWork`** với thay đổi nghiệp vụ; KHI gửi lại cùng payload, HỆ THỐNG PHẢI trả nguyên response đã lưu kèm header `Idempotent-Replayed: true` | NFR-SEC-004 · [API_DESIGN §6](../../docs/07-backend/API_DESIGN.md) · ADR-0089 §4 | — |
| F003-AC-14 | NẾU cùng key khác payload, THÌ PHẢI trả `409 IDEMPOTENCY_KEY_REUSED`; KHI hai request cùng key chạy đồng thời, request sau PHẢI chờ ở unique index tới khi transaction đầu commit rồi trả response đã lưu (`Idempotent-Replayed: true`), chỉ trả `409 IDEMPOTENCY_IN_PROGRESS` kèm `Retry-After` khi chờ vượt `lock_timeout`; NẾU operation bắt buộc key mà thiếu, THÌ PHẢI trả `428 IDEMPOTENCY_KEY_REQUIRED` | NFR-SEC-004 · API_DESIGN §4.1, §6 · ADR-0089 §4 | — |
| F003-AC-15 | NẾU transaction nghiệp vụ rollback (lỗi 4xx/5xx), THÌ bản ghi idempotency PHẢI không tồn tại (cho phép retry cùng key); bản ghi quá `idempotency_record_ttl` PHẢI bị bỏ qua khi đọc và PHẢI KHÔNG bị `DELETE` bởi ứng dụng | API_DESIGN §6 · ADR-0028 · ADR-0089 §4 | — |
| F003-AC-37 | NẾU `Idempotency-Key` không phải UUIDv7, hoặc timestamp trong key lệch quá `idempotency_record_ttl` so với giờ server, THÌ middleware PHẢI trả `400 BAD_REQUEST` trước khi mở transaction; KHI key hợp lệ, `key_issued_on` PHẢI được tính từ timestamp của key nên retry sau nửa đêm (UTC) vẫn bị PK chặn và replay | ADR-0089 §4 · API_DESIGN §6 | — |
| F003-AC-16 | Bản ghi idempotency của người dùng A PHẢI KHÔNG được trả cho người dùng B dùng cùng key và route | NFR-SEC-004 · AGENTS R8 | — |

---

### User Story 4 — Event không mất qua outbox → NATS, consumer idempotent, audit tập trung (Priority: P1)

Module phát domain event cùng transaction nghiệp vụ; module khác tiêu thụ đúng một lần theo nghĩa nghiệp vụ; mọi audit đi qua outbox.

**Why this priority**: R10, R26, ADR-0042; projection `ref.*` và audit tập trung ở M-C1 phụ thuộc.

**Independent Test**: testkit với NATS JetStream: commit, giết relay, chạy lại; giao trùng; event lỗi; event tenant lệch.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-17 | `outbox.Writer.Publish` PHẢI ghi `infra.outbox_events` trong cùng ent transaction của command, với envelope hợp lệ theo `specs/events/envelope.schema.json` và `traceparent` | ADR-0042 · [EVENT_DESIGN §2, §3](../../docs/07-backend/EVENT_DESIGN.md) | TC-SVC-001 |
| F003-AC-18 | Relay PHẢI publish lên `ew.evt.<module>.<event_type>` với header `Nats-Msg-Id = event_id` và chỉ đặt `published_at` sau khi JetStream ack; KHI relay bị dừng giữa chừng rồi chạy lại, event PHẢI được publish và PHẢI KHÔNG trùng phía consumer | ADR-0042 · EVENT_DESIGN §3 | TC-SVC-002 |
| F003-AC-19 | Consumer PHẢI ghi `infra.processed_events(consumer, event_id, event_occurred_at)` (lấy `occurred_at` từ envelope) trong cùng transaction với xử lý; KHI cùng event được giao lại, consumer PHẢI bỏ qua và ack | NFR-MAINT-004 · EVENT_DESIGN §7 · ADR-0089 §4 | TC-SVC-003 |
| F003-AC-38 | KHI cùng event được giao lại sau nửa đêm (UTC) so với lần xử lý đầu, consumer PHẢI vẫn phát hiện trùng (PK theo `event_occurred_at` bất biến), bỏ qua và ack, không xử lý lần hai | ADR-0089 §4 · EVENT_DESIGN §7 | TC-SVC-003 |
| F003-AC-20 | Consumer PHẢI dựng `TenantScope` từ `tenant_id` của envelope; event `tenant_id = null` PHẢI chỉ được consumer đăng ký phạm vi platform xử lý; NẾU payload tham chiếu tài nguyên của tenant khác, THÌ PHẢI chuyển DLQ | MULTITENANCY §4.1 mục 7 · EVENT_DESIGN §9 | — |
| F003-AC-21 | NẾU xử lý thất bại quá số lần giao của EVENT_DESIGN §7 hoặc payload sai schema, THÌ consumer PHẢI publish `ew.dlq.<module>.<consumer>`, ghi `infra.dead_letters` và `Term` message gốc mà không chặn message sau | EVENT_DESIGN §7 | — |
| F003-AC-22 | `audit.Recorder` hiện thực bằng outbox PHẢI phát `audit.recorded` với payload `actor_id`, `actor_type`, `action`, `target_type`, `target_id`, `result`, `reason`, `metadata` và PHẢI KHÔNG chứa PII hay nội dung chat | AGENTS R10, R14 · EVENT_DESIGN §4.1 | — |
| F003-AC-23 | Consumer `natsx` PHẢI vô hiệu cache Principal khi nhận `user_role.changed`, `role.updated`, `tenant_membership.changed`, `user.access_revoked`, `enrollment.changed`, `tenant.updated` | [API_DESIGN §12.2](../../docs/07-backend/API_DESIGN.md) · ADR-0066 | — |
| F003-AC-35 | Bảng `infra.outbox_events`, `infra.processed_events`, `infra.idempotency_records`, `infra.dead_letters` PHẢI KHÔNG bật RLS; `outbox.Writer` PHẢI ghi bằng role `<module>_app` (chỉ `INSERT` trên outbox), `outbox.Relay` PHẢI chạy bằng role `<module>_relay` (chỉ `SELECT, UPDATE (published_at, attempts)`); consumer PHẢI ghi `infra.dead_letters` bằng `<module>_app` (chỉ `INSERT`), màn xử lý event lỗi cập nhật cột xử lý bằng `<module>_platform`; NẾU bất kỳ role ứng dụng nào chạy `DELETE`/`TRUNCATE` trên `infra.*`, THÌ PHẢI lỗi quyền | ADR-0089 §4 · [DATABASE_DESIGN §3.9](../../docs/07-backend/DATABASE_DESIGN.md#39-outbox--processed-events) | — |
| F003-AC-36 | Job `infra-partition-maintenance` (role `<module>_partition_admin`) PHẢI tạo partition ngày của `infra.outbox_events`, `infra.processed_events`, `infra.idempotency_records`, `infra.dead_letters` trước tối thiểu 7 ngày (thiếu → cảnh báo P2) và gỡ partition quá `outbox_retention` (outbox đã publish, processed events), `idempotency_record_ttl` hoặc retention dead letter (EVENT_DESIGN §8); NẾU partition còn dòng outbox chưa publish hoặc dead letter chưa xử lý, THÌ job PHẢI từ chối gỡ và phát cảnh báo; job PHẢI KHÔNG chạm bảng nghiệp vụ partition (ADR-0070) | ADR-0089 §5–6 · ADR-0070 | — |
| F003-AC-39 | KHI vận hành chạy `worker projection rebuild --module=<module nhận> --source=<module nguồn> [--table=ref.<bảng>]`, HỆ THỐNG PHẢI dựng lại projection `ref.*` của module nhận bằng operation facade phân trang của module nguồn (vd. `listProjectionSnapshot` của identity, F010) gọi trong tiến trình qua `src/backend/pkg/modcall`, upsert theo `source_version` (PHẢI KHÔNG ghi đè bản mới hơn do consumer ghi song song), idempotent khi chạy lại; NẾU facade lỗi hoặc vượt deadline, THÌ lệnh PHẢI dừng với exit ≠ 0 và không để projection ở trạng thái xóa trắng; module sở hữu projection đăng ký bộ rebuild từng bảng vào khung `src/backend/pkg/projection` | DATABASE_DESIGN §2.17 (quy tắc projection 3) · [BACKUP_RECOVERY](../../docs/11-operations/BACKUP_RECOVERY.md) · ADR-0074 | TC-SVC-014 |
| F003-AC-40 | KHI vận hành chạy `worker replay --module=<module nhận> --consumer=<module>.<handler> --from=<RFC 3339> [--to] [--event-type] [--error] [--execute]`, HỆ THỐNG PHẢI giao lại các dead letter chưa xử lý khớp bộ lọc cho handler của đúng consumer đó trong tiến trình (không publish lại lên stream), mỗi event một transaction `UnitOfWork` theo scope của envelope cùng `INSERT infra.processed_events`; KHI không có `--execute`, lệnh PHẢI chỉ đọc (không gọi handler, không ghi, không audit); event đã có trong `processed_events` PHẢI không chạy handler lại; event xử lý xong PHẢI đánh dấu mọi dòng của nó `resolved_at`/`resolved_by = run_id` và PHẢI KHÔNG xóa dòng nào; NẾU handler lỗi lại, payload không hợp lệ hoặc event cũ hơn `outbox_retention`, THÌ dòng PHẢI giữ chưa xử lý và exit = 2; lần `--execute` PHẢI ghi một audit `ops.dead_letters.replayed` và đếm `eduworld_dead_letters_replayed_total` | [EVENT_DESIGN §7](../../docs/07-backend/EVENT_DESIGN.md) · AGENTS R10, R14, R21 · ADR-0089 §4 | TC-SVC-014 |

---

### User Story 5 — Gọi module khác an toàn qua facade trong tiến trình (Priority: P2)

Module gọi operation facade của module khác (sinh từ spec internal) qua `src/backend/pkg/modcall`, mang đủ ngữ cảnh trong `context`; lỗi hoặc chậm của module đích không làm bên gọi fail-open hay treo.

**Why this priority**: R29, NFR-MAINT-006, NFR-AVAIL-005; cần từ M-C1 (Principal) và M-C2.

**Independent Test**: Facade giả (sinh từ interface của spec internal thử) trả lỗi Problem, chậm quá deadline, panic; gọi qua `modcall.Call` từ module có và không có trong `x-allowed-callers`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-24 | `modcall.Call` PHẢI mở span `<caller>→<callee>.<operationId>`, ghi metric `eduworld_internal_client_*{caller,callee,operation,outcome}` và đặt deadline theo `module_call_deadline` (đọc/ghi/bước saga) khi context chưa có deadline ngắn hơn; PHẢI KHÔNG mở kết nối mạng, lấy token hay gửi header HTTP | NFR-MAINT-006 · ADR-0074 · [API_DESIGN §12.3](../../docs/07-backend/API_DESIGN.md) | — |
| F003-AC-25 | Mọi lời gọi facade PHẢI giữ trong `context` span cha, `TenantScope` (hoặc `CrossTenantScope`/`PlatformScope`), Principal gốc (on-behalf) và module gọi; NẾU operation khai báo `x-context-required` có `tenant_scope` hoặc `idempotency_key` mà context thiếu, THÌ `modcall` PHẢI trả lỗi lập trình `500` và PHẢI KHÔNG gọi facade; NẾU module gọi không có trong `x-allowed-callers` của operation, THÌ PHẢI trả `403 CALLER_NOT_ALLOWED` | NFR-MAINT-006 · API_DESIGN §12.1 · ADR-0074 | TC-SVC-006 |
| F003-AC-26 | `modcall` PHẢI KHÔNG retry, mở circuit breaker hay giới hạn bulkhead cho lời gọi facade; retry, circuit breaker, bulkhead theo `external_api_resilience` PHẢI chỉ nằm trong adapter tích hợp ngoài (Keycloak, SIS, object storage, SMTP) của module sở hữu | NFR-AVAIL-005 · ADR-0074 · API_DESIGN §12.3 | — |
| F003-AC-27 | KHI deadline vượt hoặc database của module đích không sẵn sàng, `modcall` PHẢI trả `503 UNAVAILABLE` có `retryable`; KHI facade panic, PHẢI recover thành `500 INTERNAL`; KHI facade trả lỗi Problem, PHẢI giữ nguyên `code`; PHẢI KHÔNG fail-open | NFR-AVAIL-005 · BACKEND_DESIGN §7 | TC-SVC-011 |
| F003-AC-28 | Adapter `authz.PrincipalResolver` ở composition root PHẢI gọi facade `identity` operation `resolvePrincipal` qua `modcall` và ánh xạ phản hồi không có membership (`404`) thành `authz.ErrNotMember` | AGENTS R29 · ADR-0074 · ADR-0040 | — |

---

### User Story 6 — Dừng có trật tự, không mất việc (Priority: P2)

Khi rolling deploy, binary ngừng nhận việc mới, hoàn tất việc đang làm, không mất event outbox.

**Why this priority**: NFR-AVAIL-004; deploy độc lập (NFR-DEPL-001) cần điều này.

**Independent Test**: Gửi SIGTERM khi có request đang chạy và lô consumer dang dở.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-29 | KHI binary `core-api` nhận SIGTERM, HỆ THỐNG PHẢI chuyển `/readyz` sang 503, chờ drain, đóng HTTP public (gồm route gateway nội bộ) trong thời hạn, drain subscription NATS request/reply rồi đóng pool; request đang xử lý PHẢI hoàn tất | NFR-AVAIL-004 · [BACKEND_DESIGN §13](../../docs/07-backend/BACKEND_DESIGN.md) | — |
| F003-AC-30 | KHI binary `worker` (mọi profile) nhận SIGTERM, HỆ THỐNG PHẢI ngừng fetch, chờ handler đang chạy trong giới hạn, commit + ack lô đã xử lý; message chưa ack PHẢI được giao lại; event outbox chưa publish PHẢI được relay lần chạy sau | NFR-AVAIL-004 · ADR-0042 | TC-SVC-002 |

---

### User Story 7 — Testkit và contract-first (Priority: P2)

Mọi module có integration test trên database/NATS/Valkey thật, fixture tenant A/B, contract test với spec public/event và facade test với spec internal.

**Why this priority**: NFR-MAINT-002, constitution IX.

**Independent Test**: Module mẫu dùng testkit chạy integration + contract/facade test trong CI.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F003-AC-31 | `src/backend/pkg/testkit` PHẢI dựng PostgreSQL 17, NATS 2.10 JetStream và Valkey 8 bằng testcontainers, chạy migration Atlas của module, tạo fixture tenant A/B, Principal theo role và context có `TenantScope` | NFR-MAINT-002 · BACKEND_DESIGN §15 | TC-TEN-005 |
| F003-AC-32 | `src/backend/pkg/testkit/contract` PHẢI kiểm request/response của handler theo spec OpenAPI public, request/response object của facade (bên nhận) theo ví dụ trong spec internal, payload event theo JSON Schema, và sinh fake facade cho bên gọi (facade test, `make test-contract`); `make specs-breaking` (oasdiff) PHẢI chặn breaking change trong `v1` | NFR-MAINT-002 · ADR-0010 | TC-SVC-015 |

### Edge Cases

- NẾU NATS không truy cập được, THÌ command vẫn commit; outbox tích lũy và relay bù khi NATS lên; `/readyz` của worker báo `nats: fail` (F003-AC-18).
- NẾU hai request cùng `Idempotency-Key` đến đồng thời, THÌ đúng một request xử lý nghiệp vụ, request kia chờ ở unique index rồi nhận response đã lưu; chỉ nhận `IDEMPOTENCY_IN_PROGRESS` khi chờ vượt `lock_timeout` (F003-AC-14).
- NẾU System Admin dùng `CrossTenantScope`, THÌ interceptor lọc theo danh sách tenant đã chọn và `InTenantTx` dùng client `<module>_platform` (F003-AC-06).
- NẾU consumer nhận event có `schema_version` cao hơn version hỗ trợ, THÌ chuyển DLQ, không đoán (F003-AC-21).
- NẾU command handler gọi facade module khác bên trong `UnitOfWork.Do`, THÌ vi phạm BACKEND_DESIGN §7.4; module mẫu gọi trước khi mở transaction (review + test mẫu, không cưỡng chế bằng linter).
- Thùng rác/khôi phục bản ghi soft-delete (đọc qua `tenancy.Bypass(ctx, "trash")`) do F020/F045; F003 chỉ cung cấp `Restore` helper (`Bypass` thuộc F002).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-ORG-011 | Hook soft-delete, interceptor `deleted_at IS NULL`, helper `SoftDelete`/`Restore`, `tenancyguard` | ADR-0028, MULTITENANCY §9, DATABASE_DESIGN §3.0 |
| NFR-MAINT-002 | `testkit/contract`, oasdiff trong CI | API_DESIGN §1, BACKEND_DESIGN §15 |
| NFR-MAINT-004 | `entx.UnitOfWork` + `ReadSession`, rule linter read/write, `observability.UseCase`, outbox trong transaction | BACKEND_DESIGN §4, EVENT_DESIGN §3, ADR-0087 |
| NFR-MAINT-005 | `entlint`, `Validate()` DTO trong handler mẫu | ADR-0041, DATABASE_DESIGN §1.4 |
| NFR-MAINT-006 | `src/backend/pkg/modcall`, adapter `PrincipalResolver` | API_DESIGN §12, BACKEND_DESIGN §7 |
| NFR-SEC-004 | Middleware `httpx.Idempotency` + store `src/backend/pkg/idempotency` (`infra.idempotency_records`) | API_DESIGN §6 |
| NFR-AVAIL-004 | Graceful shutdown `core-api`/`realtime`/`worker` | BACKEND_DESIGN §13 |
| NFR-AVAIL-005 | Deadline lời gọi facade, không fail-open | API_DESIGN §12.3 |

### Key Entities

- **Outbox event**: event nghiệp vụ chờ publish, theo envelope chuẩn, có khóa sắp xếp.
- **Processed event**: dấu đã xử lý theo (consumer, event).
- **Dead letter**: event xử lý lỗi quá số lần, chờ xử lý tay.
- **Idempotency record**: kết quả request theo (người dùng, method, route, key).
- **Unit of work**: một transaction ghi có ngữ cảnh tenant, gom ghi nghiệp vụ và outbox (write context).
- **Read session**: một transaction chỉ đọc có ngữ cảnh tenant, được dùng replica (read context).

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `idempotency_record_ttl` | Hạn bản ghi idempotency |
| `module_call_deadline` | Deadline đọc/ghi/bước saga của `modcall` |
| `jetstream_duplicate_window` | Cửa sổ khử trùng `Nats-Msg-Id` khi tạo stream |
| `event_stream_retention` / `outbox_retention` | Cấu hình stream `EVT_*`; thời hạn giữ partition outbox đã publish và `processed_events` trước khi job `infra-partition-maintenance` gỡ (ADR-0089 §5) |
| `principal_cache` | Phạm vi invalidate (F002) |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Không I/O ngoài DB trong transaction nghiệp vụ; không gọi facade module khác trong transaction | BACKEND_DESIGN §7, §8 |
| Không event sourcing; không mediator/bus chung, không dispatch theo `any` | AGENTS R26 · ADR-0087 |
| Không auto-migrate; Atlas review | AGENTS R27 · ADR-0039 |
| Integration test không mock database | BACKEND_DESIGN §15 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 0 event bị mất trong kịch bản giết relay/NATS giữa chừng (100 lần lặp).
- **SC-002**: 0 lần xử lý trùng khi cùng event được giao 2 lần (TC-SVC-003).
- **SC-003**: 100% truy vấn ent không có scope bị từ chối; 0 lệnh `DELETE FROM` ngoài package purge qua `tenancyguard`.
- **SC-004**: Lặp cùng request có `Idempotency-Key` 10 lần tạo đúng 1 kết quả.
- **SC-005**: Khi module đích lỗi hoặc chậm, bên gọi trả 503 trong ≤ `module_call_deadline`; module không phụ thuộc vẫn hoạt động.

## Ngoài phạm vi

- Thùng rác, khôi phục qua API và saga platform → F020, F045; purge chat gameplay (`chat_purger`) → F117.
- `infra.tenant_resource_assignments` → F020 (learning) và các module sở hữu tài nguyên gán được.
- Stream `CHAT_MESSAGES` và đường ghi chat → F115; NATS request/reply cho lệnh realtime → F090.
- Chaos test liên module (TC-SVC-010…013) → F132. Adapter tích hợp ngoài có resilience (`external_api_resilience`) → feature sở hữu (F010/F013 Keycloak, F011/F017 SIS, F027 object storage).

## Assumptions

- Thư viện: ent + pgx/v5, Atlas, nats.go (JetStream API mới), failsafe-go, oapi-codegen client, kin-openapi, testcontainers-go (ADR-0025, ADR-0039, ADR-0040).
- Payload `audit.recorded` và các event identity dùng để invalidate cache chưa có schema → thêm ở Phase 2 (contracts §6).
- D5, D6 theo đề xuất CODE_PLAN §3 [Confirmed].
