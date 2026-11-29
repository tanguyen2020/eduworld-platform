# Quickstart: F136 — Nickname tự gõ qua kiểm duyệt (giữ "Gợi ý"), báo cáo và đặt lại nickname

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc Done: F070 (GameProfile, gợi ý nickname), F116 (pipeline + `moderateDisplayText`), F121 (case, sanction), F052 (trang học sinh portal), F122 (hàng đợi case); F125 (`compact`).
- Lệnh: `make up`, `make seed`, `make up-app`; mở `src/game/` bằng Godot 4.x, chạy `res://scenes/bootstrap/bootstrap.tscn` hai instance với `--device-id` khác nhau ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Danh mục từ nhạy cảm test: chỉ placeholder (ví dụ `tu_cam_mau_01`) nạp qua seed danh mục của F116 — không dùng từ thật (R15).
- Tài khoản demo: `hs.an.3a`, `hs.binh.3a` (TH Demo A), `hs.dung.7a` (tenant khác), `ad.truong.a` (School Admin TH Demo A), một `safety_moderator` platform; một học sinh chưa có nickname (tạo mới hoặc đặt lại).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Học sinh mới đến bước Tên S02 | Ô gõ có bộ đếm, dòng "Đừng dùng tên thật của em", chip gợi ý + "Gợi ý khác"; lớp 1–3 chạm chip là xong | F136-AC-01 |
| 2 | Gõ "Mn" rồi "Siêu Nhân 123456" | Nút "Tiếp" mờ kèm gợi ý độ dài/chữ số; không gọi API | F136-AC-02 |
| 3 | Gõ "Siêu Nhân Sao Băng", xác nhận | `updateGameProfile {nickname}` `200`; Mây chào bằng tên mới; `game_profile.updated` | F136-AC-03, F136-AC-04 |
| 4 | Gửi body có cả `nickname` và `nickname_option_id` (curl) | `422 VALIDATION_FAILED` | F136-AC-03 |
| 5 | Chạm chip rồi sửa một chữ | Gửi `nickname` tự gõ, không gửi option id | F136-AC-06 |
| 6 | Gõ lần lượt: "Minh 0912 345 678", "mail a còng gmail chấm com", "zalo minhxinh", "@minh_123", placeholder danh mục, họ tên thật của em, tên trường của em | Mỗi lần: `422 NICKNAME_NOT_ALLOWED` cùng một câu, chuỗi giữ trong ô, không nêu lý do | F136-AC-05, F136-AC-10…F136-AC-12, F136-AC-16 |
| 7 | `hs.binh.3a` gõ "siêu nhân sao băng" | `409 NICKNAME_UNAVAILABLE` "Tên này đã có bạn dùng rồi" | F136-AC-13 |
| 8 | Dừng container của chat (hoặc fake trả lỗi) rồi gõ tên | `503`, không lưu; chọn chip gợi ý vẫn được | F136-AC-14 |
| 9 | Gửi 11 tên trong 10 phút | Lần 11 `429` + `Retry-After`; không có sanction | F136-AC-15 |
| 10 | Cài đặt → Hồ sơ của em → Nickname: đổi lần 1 rồi lần 2 trong tháng | Lần 1 `200`; lần 2 khóa ô với ngày đổi lại được (không đếm ngược) | F136-AC-07, F136-AC-08 |
| 11 | Client thứ hai trong Hub quan sát | Nhãn trên đầu, thẻ người chơi đổi sang tên mới | F136-AC-09 |
| 12 | `hs.binh.3a` chạm nhân vật `hs.an.3a` → Báo cáo → "Tên không phù hợp" | `201`, lời cảm ơn; case có bản chụp nickname phía server | F136-AC-17, F136-AC-18 |
| 13 | `safety_moderator` chọn "Đặt lại nickname" trên case | Sanction `nickname_reset`; game đặt `nickname = NULL`; người khác thấy "Bạn mới"; `hs.an.3a` vào lại chỉ làm bước Tên | F136-AC-19, F136-AC-20, F136-AC-23 |
| 14 | `ad.truong.a` mở trang học sinh `hs.binh.3a` → "Đặt lại nickname" (hộp thoại hiện nickname hiện tại qua `listTenantStudentNicknames`) với lý do; thử với học sinh trường khác; `hs.binh.3a` tự gọi API | `200` + audit; trường khác `404`; học sinh `403`; gửi lại cùng key → cùng kết quả | F136-AC-21, F136-AC-22 |
| 15 | Pseudo-locale `xx-PS`, `en`; lint theme | Không tràn chữ; không màu/cỡ chữ hardcode | F136-AC-24, F136-AC-25 |
| 16 | Điện thoại 844×390 và 740×360, mở bàn phím ảo ở bước Tên | Ô gõ nằm trên bàn phím, nút ≥ ngưỡng | F136-AC-25, F136-AC-26 |
| 17 | Đặt nickname "[b]An[/b] Vui" (nếu qua kiểm tra định dạng thì bị chặn vì ký tự) và quét mã hiển thị | Ký tự `[`/`]` bị chặn ở định dạng; mọi nơi hiển thị nickname là văn bản thuần | F136-AC-27 |
| 18 | `hs.dung.7a` (tenant khác) dùng "Siêu Nhân Sao Băng"; gửi `X-Tenant-Id` sai; token nhân sự gọi `updateGameProfile` | Tenant khác được phép; `403 TENANT_MISMATCH`; `403 GAME_ACCESS_STUDENT_ONLY` | F136-AC-28, F136-AC-29 |
| 19 | Xem log/trace sau bước 6 | Không có chuỗi bị từ chối; audit chỉ mã kết quả | F136-AC-30 |
| 20 | Ẩn danh hóa học sinh có lịch sử đổi tên | `game_profiles` và `nickname_changes` không còn nickname cũ | F136-AC-31 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=game && make gen-check MOD=chat && make gen-check MOD=identity
make test MOD=game && make test-integration MOD=game
make test MOD=chat && make test-integration MOD=chat
make test MOD=identity && make test-integration MOD=identity
make test-contract && make arch-check
make specs-lint && make specs-breaking
make godot-test && make godot-export-check
make web-lint && make web-test
```

## 4. Bằng chứng cần nộp

- Số pass/fail của từng lệnh §3 (lưu ý giới hạn CPU: tối đa 2 shard integration), bảng AC → test ở plan.md đã tick, ảnh ma trận khối trong `screenshots/` theo F136-AC-26 với bảng màn × khối đã xem từng ảnh, kịch bản §2 chạy với backend thật (ghi rõ bước nào chỉ chạy với fake).

## 5. Bằng chứng

2026-11-29, phần Godot client — máy local, Godot 4.7.2 (headless cho GdUnit4, Compatibility/OpenGL cho ảnh), FakeHttp + fixture contract/profile (TEST-ONLY, AGENTS R17) — **chưa** chạy với backend thật (T042).

**Test (viết trước, đỏ → xanh — chi tiết ở [tasks.md](tasks.md)):** 7 suite mới F136 = 31 test xanh (`test_nickname_editor_state` 8, `test_character_creation_nickname` 7, `test_nickname_reset_flow` 2, `test_profile_nickname` 3, `test_report_nickname` 3, `test_nickname_plain_text` 3, `test_f136_band_matrix` 5); GdUnit4 toàn bộ 1810 test, 16 skip — lần chạy toàn bộ còn 1 đỏ (pseudo `g1_3` 740×360: ô gõ dưới nếp gập sau từ chối/đặt lại) → sửa (cuộn ô vào tầm nhìn khi mở bước Tên và sau thông báo) → chạy lại các suite liên quan 137/137 và 59/59 xanh; lint Godot (check_typed, theme override, layers, signals, art, bake_art, brand_assets, extract_pot, pseudo_locale, gen_fixtures, no admin UI) xanh.

**Kịch bản §2 tự động hóa bằng fake:** 1–3, 5 (`test_character_creation_nickname`), 2 (gợi ý, không gọi API), 6 (một câu chung, chuỗi giữ — phía client), 7–9 (409/503/429 phía client), 10 (`test_profile_nickname`), 12 (`test_report_nickname`), 13 phía client (`test_nickname_reset_flow`), 15–16 (`test_f136_band_matrix`), 17 (`test_nickname_plain_text`). Bước 4, 8 (dừng chat), 11, 14, 18–20 cần stack thật/backend — đã có test backend (tasks T013–T039).

**Ảnh (`screenshots/`, `f136_<màn>-after-<cỡ>-<ngôn ngữ>-<khối>.png`):** 9 màn (`name_empty`, `name_typing`, `name_hint`, `name_suggest`, `name_not_allowed`, `name_unavailable`, `name_reset`, `profile_left`, `profile_locked`) × {1280×720, 844×390, 740×360} × `vi` × {`g1_3`, `g6_7`, `g8_9`} + mẫu `en` `g1_3` (1280×720, 740×360) = 99 ảnh, đã xem từng nhóm.

| Màn | Khối đã xem | Lỗi thấy khi xem ảnh → đã sửa |
|---|---|---|
| `name_*` | g1_3, g6_7, g8_9 | Nhãn bước "Chọn mẫu", "Màu tóc" dính nhau ở đầu cửa sổ → hàng bước dùng `ToolbarBox` (có khoảng cách) |
| `name_not_allowed`, `name_unavailable` | mọi khối | Thông báo có icon cảnh báo đỏ + chữ; "Gợi ý khác" thành nút xanh chính; trên 740×360 khu chọn nhỏ (dải lời Mây của `g1_3`) nhưng ô gõ, thông báo và "Xác nhận" thấy ngay |
| `name_reset` | mọi khối | Chỉ bước "Tên", dải "Tên của em chưa phù hợp, em chọn tên mới nhé" trên cùng; không lỗi |
| `profile_*` | g1_3, g6_7, g8_9 | Tab "Hồ sơ của em" mất icon khi đang chọn (icon bút nét xanh trên nền xanh) → icon tab trắng `tab_team`; "Đổi tên" nằm dưới nếp gập trên điện thoại (ma trận báo) → đặt cạnh ô gõ |
| mẫu `en` | g1_3 | Không cắt chữ; "Don't use your real name" một dòng |

### 5.1. Kịch bản §2 với stack thật (T042, 2026-11-29)

Stack compose local từ `main` (gateway `http://localhost:9080/api/v1`, gateway nội bộ `:9180`); học sinh `hs.an.3a` (A), `hs.binh.3a` (B) — TH Demo A, `hs.dung.7a` (D) — `pgd-demo`; nhân sự `ad.truong.a`, `sm.antoan`, `sa.admin`. Mỗi học sinh đăng nhập bằng mật khẩu **một lần** (A, B, D); mọi lượt sau (API, Godot) dùng refresh token của phiên đó (`refreshGameToken`; Godot: `LiveBackend.sign_in` với `EDUWORLD_IT_SESSION_DIR`, không gửi lại mật khẩu). Bằng chứng thô (status/code, không token) nằm ngoài repo.

| # | Kết quả với stack thật | Đạt |
|---|---|---|
| 3 | A `PATCH /game/profile {nickname: "Siêu Nhân Sao Băng"}` → `200`, `nickname` mới, `setup_required = false`; B thấy tên mới trên thẻ bạn bè (`listFriends`) | ✓ |
| 4 | Cả `nickname` và `nickname_option_id` → `422 VALIDATION_FAILED` (`body`); `nickname: null` → `422 VALIDATION_FAILED` (`nickname`); hai lần này không bị đếm vào `nickname_attempt_rate` | ✓ |
| 6 | "Minh 0912 345 678", "mail a còng gmail chấm com", "zalo minhxinh", "@minh_123", họ tên thật của A, tên trường của A → cả 6 lần `422 NICKNAME_NOT_ALLOWED`, cùng một `detail` "Tên này chưa dùng được, em thử tên khác hoặc chọn tên gợi ý nhé." (`Content-Language: vi`), không echo chuỗi, không lý do. Mục "placeholder danh mục" **không chạy**: danh mục platform của stack chưa có term nào (chỉ category, R15) và thêm term là đổi dữ liệu platform — đã có test integration với placeholder (T013–T020) | ✓ (5/6 dạng + họ tên/trường) |
| 7 | B gửi "siêu nhân sao băng" (chữ thường) → `409 NICKNAME_UNAVAILABLE` (câu "Tên này đã có bạn dùng rồi" do client hiển thị theo mã — `test_character_creation_nickname`) | ✓ |
| 8 | **Không chạy**: kiểm duyệt chat chạy trong cùng `core-api` (modular monolith), không dừng riêng được; `503` fail-closed có test integration (T013–T020) | — |
| 9 | Lần gửi thứ 11 trong 10 phút (10 lần tự gõ trước: 6 từ chối, 1 thành công, 3 `NICKNAME_CHANGE_LIMIT`) → `429 RATE_LIMITED` + `Retry-After: 581`; `listSanctions` của A sau đó chỉ có sanction `nickname_reset` của bước 13 (giới hạn lần thử không tự phạt) | ✓ |
| 10 | Đổi lần 2 trong tháng → `409 NICKNAME_CHANGE_LIMIT`, `retry_after = 2026-11-30T17:00:00Z` (00:00 ICT ngày 1/12); `getGameProfile`: `nickname_changes_left = 0`, `nickname_change_available_at` cùng mốc | ✓ |
| 11 | Một phần: tên mới / "Bạn mới" lan tới thẻ của B qua `listFriends` (projection chat); nhãn Hub giữa hai client Godot chưa chạy | ◐ |
| 12 | B `createReport {target_type: user, reason: inappropriate_content, context.reported_field: nickname}` → `201` + lời cảm ơn; case `inappropriate_content` mở với `evidence[].reported_nickname = "Siêu Nhân Sao Băng"` (chụp phía server) | ✓ |
| 13 | **`sm.antoan` bị chặn**: `assignModerationCase`/`actOnModerationCase` gửi `X-Tenant-Id` của case → `403 TENANT_MISMATCH` (identity chỉ resolve tenant đích cho System Admin — **F012 T058** chưa làm); đọc chi tiết case (không `X-Tenant-Id`) được sau khi được giao. Chuỗi sanction chạy bằng `sa.admin` (trưởng ca): giao case cho `sm.antoan` → `nickname_reset` → `200`, `actions[]` có `sanction_id`; A: `nickname = null`, `nickname_reset_pending = true`, `setup_required = true`; B thấy A với nickname rỗng (client hiện "Bạn mới"); Godot `tests/integration/character/test_nickname_reset_live.gd` (A, resume không mật khẩu): S02 chỉ bước Tên + câu "Tên của em chưa phù hợp, em chọn tên mới nhé", chạm gợi ý → `PATCH` một lần, không gọi avatar → server `nickname = "Gấu Trúc Tốt Bụng 90"`, `nickname_reset_pending = false` — 1/1 pass | ◐ (thiếu vai `safety_moderator`) |
| 13 (chạy lại 2026-11-29, `sm.antoan`) | Sau F012 T058: B (`hs.binh.3a`, phiên lưu) báo nickname của `hs.chi.3b` (`tests/integration/character/test_nickname_report_live.gd` → `201`, case `inappropriate_content` mở); `sm.antoan` nhận case **ở hàng chờ** (F122 T067 — chi tiết case `403` trước khi được giao) → `assignModerationCase` `200`, "Đặt lại nickname" → `actOnModerationCase` `200` có `Idempotency-Key` + `X-Tenant-Id` của case, sanction `nickname_reset` `issued_by_kind = moderator` (Playwright `safety-team-live.spec.ts` 1/1) — **F136-AC-19 với vai `safety_moderator` đạt**. Phần Godot (AC-20/23) không áp dụng được trên `hs.chi.3b`: tài khoản chưa từng tạo nhân vật (không avatar) nên S02 mở luồng tạo lần đầu (`test_nickname_reset_live.gd` fail đúng điều kiện); bằng chứng Godot vẫn là lượt `hs.an.3a` ở trên. `hs.an.3a` không dùng lại: lần đăng nhập mật khẩu duy nhất của ngân sách bị `503` | ✓ (AC-19) |
| 14 | Playwright `apps/portal/tests/e2e/school-lms/student-nickname-reset.spec.ts` (`ad.truong.a`, B): hộp thoại hiện nickname hiện tại (`listTenantStudentNicknames` `200`), lý do → `resetStudentNickname` `200` có `Idempotency-Key`, `nickname: null`, thông báo thành công — 1/1 pass; sau đó B `nickname_reset_pending = true`, B tự gọi API → `403 PORTAL_ACCESS_STAFF_ONLY`; `ad.truong.a` đặt lại D (tenant khác) → `404`; gửi lại cùng key → `200` + `Idempotent-Replayed: true`; B chọn gợi ý mới → `200` (không tính giới hạn tháng) | ✓ |
| 18 | D (`pgd-demo`) đặt "Siêu Nhân Sao Băng" khi A đang giữ tên đó → `200`; A gửi `X-Tenant-Id` của `pgd-demo` (GET và PATCH) → `403 TENANT_MISMATCH`; token portal của `ad.truong.a` gọi `updateGameProfile` → `403 GAME_ACCESS_STUDENT_ONLY` | ✓ |
| 19 | Log `core-api`, `worker`, `realtime`, APISIX 3 giờ gần nhất: 0 dòng chứa chuỗi bị từ chối; log use case `UpdateGameProfile` chỉ có mã (`NICKNAME_NOT_ALLOWED` 6, `NICKNAME_CHANGE_LIMIT` 3, `RATE_LIMITED` 2, `NICKNAME_UNAVAILABLE` 1, `ok` 5) | ✓ |
| 20 | **Không chạy** trên stack dùng chung (ẩn danh hóa không hoàn tác được); test integration T040 | — |
| 1, 2, 5, 15–17 | Phía client, chạy bằng fake + fixture trong GdUnit4 toàn bộ (§5) | ✓ (fake) |

Trạng thái học sinh sau lượt chạy (dữ liệu người dùng, không phải seed): A `nickname` = "Gấu Trúc Tốt Bụng 90" (đã dùng lượt đổi tháng 11), B "Chim Sẻ Ngộ Nghĩnh 38", D "Siêu Nhân Sao Băng"; A và B là bạn bè (điều kiện của F102/F119, trước đó chưa có).
