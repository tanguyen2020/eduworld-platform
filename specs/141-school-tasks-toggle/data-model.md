# Data Model: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

## 1. Entity

| Bảng | Trạng thái | Cột (thay đổi) | Module · database |
|---|---|---|---|
| `platform.feature_flags` | Có sẵn (F015, bảng global G) — **thêm một dòng** | Migration `20270205000141_f141_school_assignments_flag.sql`: `flag_key = 'learning.school_assignments_in_game'`, `flag_kind = 'feature'`, `default_enabled = false`, `tenant_overrides = '{}'`, `description` (≤ 1000, tiếng Việt); `INSERT … ON CONFLICT (flag_key) DO NOTHING` (không ghi đè dòng đã có, không xóa gì). Ghi đè theo tenant về sau do System Admin đặt qua `putFeatureFlag` (`tenant_overrides ->> <tenant_id>`) | identity · `eduworld_identity` |

Không có bảng/cột mới, không ent schema mới (bảng viết tay trong migration F015). Cache: Valkey `ew:fg:<generation>:<tenant_id|platform>` (có sẵn, TTL `feature_toggle_cache_ttl`) thêm trường `f` — giá trị hiệu lực của flag `feature`; mục cũ không có `f` bị coi là miss (R9: chỉ là cache).

Bảng mặc định trong code (domain `settings`, một nguồn):

| Khóa | Mặc định khi không có dòng | Ghi chú |
|---|---|---|
| `social.friends_enabled` | `true` | F095-AC-23, ADR-0104 mục 10 (có sẵn — chuyển vào bảng chung) |
| `learning.school_assignments_in_game` | `false` | F141 (dòng seed cũng `false`) |

Client Godot (RAM, không lưu đĩa): đọc `AppState.feature_flags["learning.school_assignments_in_game"]` (vắng → `false`), `AppState.is_common_tenant`, `school.is_virtual` — không thêm trạng thái lưu.

## 2. Vòng đời / trạng thái

- Cờ của một tenant: **Tắt** (mặc định platform `false`, không ghi đè) → System Admin ghi đè **Bật** cho tenant (audit) → có thể **Tắt** lại hoặc **Theo mặc định platform** (`inherit`, gỡ ghi đè). Mặc định platform cũng đổi được (ảnh hưởng mọi tenant không ghi đè).
- Dữ liệu bài giao (module learning) không có trạng thái mới; cờ không làm đổi trạng thái bài.

## 3. Bất biến

- Giá trị hiệu lực = ghi đè của tenant nếu có, nếu không thì mặc định platform, nếu không có dòng thì bảng mặc định code (`false`).
- Chỉ `platform.feature_flag.write` (System Admin) ghi; mọi lần ghi có `reason`, `If-Match`, audit `feature_flag.updated`.
- Bootstrap và `getMyPermissions.feature_flags` luôn có khóa `learning.school_assignments_in_game`.
