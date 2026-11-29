# Quickstart: F135 — Học sinh tự đăng ký trong game vào tenant chung (bước phụ huynh, mã khôi phục, chống lạm dụng)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F010, F012, F013, F016, F045, F057, F061, F124, F125 (F136 nếu muốn gõ nickname ở S02).
- Lệnh: `make up`, `make seed`, `make up-app` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); Mailpit/SMTP local của stack để xem thư; mở `src/game/` bằng Godot 4.x, chạy `res://scenes/bootstrap/bootstrap.tscn` với `--device-id` mới cho mỗi kịch bản.
- Tài khoản: `sa.platform` (System Admin, portal), `ad.truong.a` (School Admin tenant khác, để kiểm phân quyền), một học sinh tenant `common` do System Admin tạo (đối chứng).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Mở game, S01 | Có nút "Tạo tài khoản"; tắt `self_registration_enabled` → nút ẩn | F135-AC-01, F135-AC-25 |
| 2 | Đăng ký khối 4, ngày sinh hợp lý, tên `lan.choi`, không email, đánh dấu đồng ý | `201`, màn mã khôi phục, vào S02; DB có bằng chứng, không họ tên | F135-AC-02…AC-06, AC-10, AC-11, AC-16 |
| 3 | Đăng ký khối 1 với năm sinh của học sinh 12 tuổi; tên `hs.abc`; bỏ ô đồng ý; gửi thêm `full_name` bằng curl | `422` theo field; không có user Keycloak mới | F135-AC-07 |
| 4 | Đăng ký lại tên `Lan.Choi` | "Tên đăng nhập đã có người dùng" | F135-AC-08 |
| 5 | Đặt đồng hồ server 22:00 ICT, đăng ký | `CurfewNotice` | F135-AC-09 |
| 6 | Đăng ký có email phụ huynh; mở thư trong Mailpit, bấm link; bấm lại | "Cảm ơn phụ huynh…"; lần 2 "Link đã hết hạn" | F135-AC-12, AC-13, AC-14 |
| 7 | Giả lỗi DB sau khi tạo user Keycloak (toxiproxy) | `503`; user Keycloak `enabled = false`; gửi lại cùng key → hoàn tất | F135-AC-05 |
| 8 | "Quên mật khẩu?" → mã đúng | Mật khẩu mới, mã mới; phiên cũ trên thiết bị khác bị đăng xuất | F135-AC-18, AC-21 |
| 9 | Mã sai 6 lần | 5 lần `401` chung, lần 6 `429`; đăng nhập bằng mật khẩu đúng vẫn được | F135-AC-19 |
| 10 | "Gửi link cho phụ huynh" với tài khoản có/không email đã xác nhận | Cả hai `202`; chỉ tài khoản có email nhận thư; trang đặt lại đổi được mật khẩu | F135-AC-20 |
| 11 | Một `device_id` đăng ký 4 lần; 40 `device_id` cùng IP | Lần 4 `429 REGISTRATION_LIMIT_REACHED`; 40 lần `201` | F135-AC-22, SC-005 |
| 12 | Đặt `self_registration_global_hourly_limit` = 2 (test) | Lần 3 `429 REGISTRATION_BUSY` | F135-AC-23 |
| 13 | Gửi lại cùng `Idempotency-Key`; khác body | Replay không có mã; khác body `409` | F135-AC-17, AC-24 |
| 14 | So quyền học sinh tự đăng ký với học sinh tenant chung đối chứng | Cùng kết quả (chat, bạn bè, club, ghép trận, quest, luyện tập); "Nhà trường giao" rỗng thân thiện | F135-AC-27, AC-28 |
| 15 | `sa.platform` lọc "Tự đăng ký", xem bằng chứng, đặt lại mật khẩu, khóa | Nhãn đúng; email che; mã khôi phục mới; audit; `ad.truong.a` → `404`/`403` | F135-AC-31…AC-33 |
| 16 | Gộp tài khoản tự đăng ký vào tài khoản trường (saga F045) | XP, vật phẩm, quest, attempts ở tài khoản đích | F135-AC-29 |
| 17 | Chạy dọn học sinh với ngày giả; ẩn danh hóa | Dọn như học sinh tenant chung; ẩn danh xóa ngày sinh, email, mã | F135-AC-30 |
| 18 | Điện thoại 844×390, 740×360; `en`, pseudo | Bố cục theo F125, không tràn chữ | F135-AC-34…AC-36 |
| 19 | Quét log APISIX/identity/client, `user://` | Không mật khẩu, mã, ngày sinh, email | F135-AC-26, AC-37 |
| 20 | Đăng nhập game bằng tài khoản nhân sự | `GAME_ACCESS_STUDENT_ONLY` như cũ | F135-AC-38 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=identity && make lint MOD=identity
make test MOD=identity && make test-integration MOD=identity   # testcontainers PostgreSQL + Keycloak
make migrate-lint MOD=identity
make specs-lint && make specs-breaking
make godot-test && make godot-export-check
make web-lint && make web-test
```

## 4. Bằng chứng cần nộp

- Số pass/fail Go unit/integration, GdUnit4, Vitest/Playwright; ma trận khối + ảnh trong `screenshots/` (F135-AC-36) với bảng màn × khối đã xem; kết quả kịch bản §2 với stack thật (ghi rõ kịch bản chỉ chạy với fake).

## 5. Bằng chứng

**Backend + portal (2026-11-28/29)** — số liệu test và gate ở [tasks.md](tasks.md) (mục "Bằng chứng triển khai backend + portal"). Kịch bản §2 chạy tự động trong integration (Keycloak và SMTP là TEST DOUBLE gắn nhãn, PostgreSQL thật): #2–#4, #6, #7, #9–#13, #15, #17 (ẩn danh hóa). Chưa chạy: #1, #5, #18 (màn Godot), #8 phiên trên thiết bị khác, #14 so quyền chéo module (chỉ có quét mã F135-AC-27), #16 saga gộp (câu hỏi mở F135-2).

**Stack compose thật (2026-11-29 01:05 ICT)** — image `core-api`/`worker`/`realtime` dựng lại từ nhánh (commit `de10869c`), `migrate --module=identity` (1 migration, 51 câu lệnh; authz catalog 119 permission). Gọi thẳng `core-api` (`localhost:8100/api/v1`) vì APISIX của stack đọc file route từ bản checkout `main` (route F135 có hiệu lực khi bản checkout đó cập nhật):

| Gọi | Kết quả |
|---|---|
| `GET /auth/game/registration-terms` | `200`, `enabled = true`, `terms_version = 2026-11-28`, văn bản vi |
| `POST /auth/game/register` lúc 01:05 ICT | `403 CURFEW_ACTIVE`, `reopen_at = 2026-11-28T23:30:00Z` (06:30 ICT), `Cache-Control: no-store`, không tạo user Keycloak hay bản ghi DB (F135-AC-09) |
| `POST /auth/game/password:recover` (mã sai) | `401 RECOVERY_INVALID` chung |
| `POST /auth/game/password:parent-link` | `202` |

Chưa tạo được tài khoản thật và chưa gọi `gameLogin` trên stack: giờ giới nghiêm platform (21:30–06:30) đang hiệu lực, và không đổi cài đặt của stack dùng chung vì một agent khác đang chạy E2E portal. Chạy lại kịch bản #2 sau 06:30 (T047).

**2026-11-29 (T033, T035, T038)** — kịch bản #14 chạy tự động trong `TestSelfRegisteredStudentParity` (core-api + worker events thật, Keycloak TEST DOUBLE): cùng kết quả cho học sinh tự đăng ký và học sinh đối chứng `platform_common`, "Nhà trường giao" `data: []`; #16 **không đạt** — saga F045 chỉ gộp trong một tenant, `mergeUsers` từ chối `404` không ghi gì (`TestSelfRegisteredMergeAcrossTenantsRefused`, câu hỏi mở F135-2, spec Clarifications 2026-11-29); #17 phần dọn: `TestSelfRegisteredCleanupLikeCommon`. Playwright @F135 trên stack compose: trang công khai `/phu-huynh/*` với link sai 2/2 PASS, công tắc tự đăng ký tắt → bật lại PASS. Job `migrate` của compose (image dựng lại từ `main` 96c38848): exit 0 — identity đã ở `20270204000101` (F135), đồng bộ catalog 120 permission / 12 role / 294 grant, menu 298 mục; game và chat áp `20270204000136` (F136) còn treo.

**Client Godot (2026-11-29)** — test viết trước đỏ → xanh, số liệu ở [tasks.md](tasks.md) (mục "Bằng chứng triển khai client Godot"). Kịch bản §2 phía client tự động hóa bằng FakeHttp: nút theo `enabled`, đủ bước không ô họ tên, `201` → mã → `gameLogin` (mật khẩu RAM xóa ngay), bước phụ huynh, mã + "Quên mật khẩu", giới nghiêm → `CurfewNotice`, "Nhà trường giao" rỗng.

**Ảnh (`screenshots/`, `f135_<màn>-after-<cỡ>-<ngôn ngữ>-<khối>.png`):** 12 màn (`login`, `register_grade`, `register_birth`, `register_account`, `register_account_error`, `register_parent`, `register_code`, `register_code_redacted`, `forgot_recover`, `forgot_recover_error`, `forgot_code`, `forgot_parent_sent`) × {844×390, 740×360} × 4 khối `vi` + 1280×720 (`g1_3`, `g8_9`) + mẫu `en` `g1_3` (1280×720, 740×360) = 144 ảnh, đã xem từng nhóm.

| Màn | Khối đã xem | Lỗi thấy khi xem ảnh / ma trận → đã sửa |
|---|---|---|
| `login` | g1_3, g8_9 | "Tạo tài khoản" (nút phụ, icon người) dưới "Đăng nhập"; ba lựa chọn "Quên mật khẩu?" mở trong thẻ; không lỗi |
| `register_grade`, `register_birth`, `register_account` | mọi khối | Không lỗi chặn; điện thoại: "Gõ lại mật khẩu" cuộn mới thấy (nút "Tiếp" luôn thấy) |
| `register_parent` | mọi khối | Ô "Tôi là phụ huynh và đồng ý" dưới nếp gập trên điện thoại → ô điều khoản ngắn hơn ở `compact`, ô đồng ý ngay dưới; hai nút "Đọc to" trùng tên → nút của điều khoản thành "Đọc to điều khoản"; chữ của ô đồng ý bị cắt từ ở 1280×720 → ô đồng ý cả hàng |
| `register_code`, `forgot_code` | mọi khối | Mã cỡ 96 + nút xếp dọc tràn màn điện thoại → nút "Đọc to" + "Đã ghi lại mã" cạnh mã, cỡ mã lớn nhỏ hơn ở `compact`; Mây ẩn ở bước mã (bản pseudo tràn ngang); nút "Đọc to" của mã kéo cả cột → co theo chữ |
| `register_code_redacted` | mọi khối | Dòng "Phụ huynh hãy ghi lại…" vẫn hiện khi không có mã → ẩn |
| `forgot_*` | mọi khối | Thông báo có icon + chữ; "Xong" luôn thấy; không lỗi |
| mẫu `en` | g1_3 | Không cắt chữ |

**Kiểm tra sống một lần trên gateway `localhost:9080` (2026-11-29 06:31 ICT, sau giờ giới nghiêm)** — gửi đúng các request của client Godot (không đổi cài đặt platform, không đụng học sinh demo): `getRegistrationTerms` `200` (`enabled = true`, `2026-11-28`); `registerStudent` (tên `e2e-selfreg-mx11nj11`, khối 4, `Idempotency-Key` UUIDv7) `201`, có mã đúng dạng, `Cache-Control: no-store`; gửi lại cùng key → `201`, `recovery_code_redacted = true`, `Idempotent-Replayed: true`, không có mã; `gameLogin` `200` (bootstrap khối 4, `feature_flags.social` vắng = hiện kết bạn). `createGameSession` chưa kiểm sống: script kiểm đọc `tenant_id` ở `tokens` thay vì `bootstrap` nên gửi thiếu `X-Tenant-Id` (`400`) — lỗi của script kiểm, không phải client (client lấy tenant từ bootstrap, có test); không đăng nhập lần hai theo giới hạn một lần. T047 (kịch bản §2 đầy đủ với Mailpit, khôi phục, link phụ huynh) vẫn mở.


**Kiểm tra sống của T033/T038 (2026-11-29 06:33–07:29 ICT, gateway `localhost:9080`, một học sinh `e2e-selfreg-01`, đăng nhập một lần)** — kịch bản #2, #6, #10, #14, #15:

| Bước | Kết quả |
|---|---|
| `registerStudent` (khối 4, email phụ huynh → Mailpit, `Idempotency-Key` UUIDv7; lần đầu gửi key UUIDv4 → `400`, không tạo gì) | `201`, mã khôi phục (không ghi log); Keycloak thật; `identity.users.account_source = self_registration`, `display_name` NULL, `full_name = ''`, ngày sinh mã hóa |
| `gameLogin` (một lần) → `createGameSession` → `endGameSession` | `200` (`is_common_tenant = true`, `social.friends_enabled = true`) → `201` → `204` |
| "Nhà trường giao" `GET /learning/my-assignments`, `/game/xp`, `/social/friends`, `/chat/channels` | `200` `data: []` · `200` level 1 · `200` `data: []` · `200` (có channel) |
| `ref.students` của learning, game, competition, chat | cả 4: tenant `common`, khối 4, `active` |
| Quét mọi bảng của 4 database module: ngày sinh, email phụ huynh, tên đăng nhập | 0 bảng chứa |
| Playwright @F135 link thật Mailpit | lần 1: "Cảm ơn phụ huynh đã xác nhận", mở lại → "Link đã hết hạn"; dừng ở bước kiểm URL trang đặt lại (đọc URL trước khi trang gỡ token — sửa test chờ form); lần 2 PASS: `parent-link` `202` → thư → mật khẩu mới + mã khôi phục mới hiện một lần; DB: `parent_email_confirmed_at` có, mã cũ bị thu hồi (1/2 còn hiệu lực) |
| Playwright @F135 System Admin (`sa.admin`, một lần đăng nhập mỗi lượt): nhãn "Tự đăng ký", bộ lọc "Nguồn tài khoản", bằng chứng (`2026-11-28`, email che) | lần 1: phần nhãn/bộ lọc/bằng chứng đạt, **audit `self_registration.evidence_viewed` không có** trong Nhật ký → tìm ra lỗi audit sink (spec Clarifications 2026-11-29, CHANGELOG Fixed); sau khi dựng lại image `worker` từ `main` 088a5d5f và tạo lại riêng container `worker`: PASS, `audit.audit_logs` có `self_registration.evidence_viewed` tenant `common` |
| Công tắc `self_registration_enabled` | tắt → `registration-terms` `enabled = false` → bật lại → `true` (PASS) |

Chưa chạy trên stack: #1, #3–#5, #7–#9, #11–#13, #16–#20 (đã có test tự động hoặc cần Godot/đồng hồ server/toxiproxy); #16 không đạt theo thiết kế F045 (F135-2).

**T047 — các kịch bản còn lại trên stack compose thật (2026-11-29 09:34–10:43 ICT, gateway `localhost:9080/api/v1`, Mailpit `localhost:8025`)** — script Node gửi đúng request của client Godot (kèm `X-Device-Id`, giãn 7 s giữa các lời gọi theo `login_rate` 10/phút/thiết bị), không in mật khẩu, mã, token, ngày sinh, email; không đổi cài đặt platform, không đụng học sinh demo. Học sinh mới: **một** tài khoản đầy đủ `e2e-selfreg-c22fc6` (khối 4, email phụ huynh Mailpit) + một user Keycloak mồ côi `e2e-selfreg-af320b` của lần chạy hỏng đầu (xem "Sự cố" dưới); đăng nhập học sinh: 2 lần; nhân sự: 1 lần.

| # | Bước (stack thật) | Kết quả | Đạt |
|---|---|---|---|
| 1 | `getRegistrationTerms` | `200`, `enabled = true`, `terms_version = 2026-11-28` (nút "Tạo tài khoản" hiện; tắt/bật công tắc đã kiểm ở lượt T038, bố cục S01 bằng GdUnit4) | ✓ |
| 2 | `registerStudent` khối 4, ngày sinh hợp lệ, có email phụ huynh, đồng ý | `201`, có mã khôi phục, `Cache-Control: no-store`; DB: `account_source = self_registration`, `display_name` NULL, bằng chứng điều khoản `2026-11-28` | ✓ |
| 3 | Khối 1 + ngày sinh của học sinh 12 tuổi + tên `hs.abc` + bỏ ô đồng ý; rồi gửi thêm `full_name` | `422 VALIDATION_FAILED` theo field `date_of_birth`, `username`, `parent_consent.accepted`; `full_name` → `422` (`body`, `additionalProperties`); 0 user `hs.abc` ở identity | ✓ |
| 4 | Đăng ký lại tên của học sinh viết HOA (key mới) | `409 USERNAME_TAKEN` | ✓ |
| 5 | Giờ giới nghiêm (chỉ quan sát) | Không có dòng ghi đè `curfew` trong `platform.platform_settings` → mặc định 21:30–06:30; lúc 09:38 ICT đăng ký `201` (ngoài giờ); trong giờ đã quan sát `403 CURFEW_ACTIVE` + `reopen_at` lúc 01:05 ICT (mục trên). Không đặt đồng hồ server | ✓ (quan sát) |
| 6 | Thư xác nhận trong Mailpit → `confirmParentEmail` → bấm lại | Thư "Xác nhận email phụ huynh cho tài khoản EduWorld của con" tới ngay; `204`, lần 2 `410 LINK_EXPIRED`; DB `parent_email_confirmed_at` có | ✓ |
| — | `gameLogin` → `createGameSession` với `X-Tenant-Id = bootstrap.tenant_id` → heartbeat | `200` (`is_common_tenant = true`) → `201` → `204` | ✓ |
| 7 | Lỗi DB sau khi tạo user Keycloak | Không giả lỗi trên stack dùng chung (cần toxiproxy); tự động: `TestRegisterStudentCompensatesKeycloak` | test tự động |
| 8 | "Quên mật khẩu" trên thiết bị khác (D2) với mã đúng | `200`, mật khẩu mới + mã mới khác mã cũ, `no-store`; phiên cũ trên D1: refresh token `401 REFRESH_TOKEN_INVALID`, heartbeat game session `409`; DB: 2 mã, 1 còn hiệu lực | ✓ |
| 9 | Mã đã dùng + 5 mã sai (D2) | `401 RECOVERY_INVALID` ×5 rồi `429 RATE_LIMITED` + `Retry-After`; sau đó `gameLogin` bằng mật khẩu mới `200` (không khóa đăng nhập) | ✓ |
| 10 | `requestParentPasswordReset`: tài khoản có email đã xác nhận / không email (`e2e-selfreg-mx11nj11`) / tên không tồn tại | Không email và không tồn tại: `202`, không thư. Tài khoản có email: ngay sau #9 → `429` (giới hạn `recovery_attempt_limit` theo tên đăng nhập trong 1 giờ tính cả lần thử sai của #9 — đúng thiết kế, không phải lỗi); chạy lại sau cửa sổ 1 giờ (10:42 ICT): `202` → thư "Đặt lại mật khẩu EduWorld của con" sau 31 s (link `/phu-huynh/dat-lai-mat-khau?token=…`) → `resetPasswordByParentLink` `200`, mã khôi phục mới, `no-store` → dùng lại link `410 LINK_EXPIRED` | ✓ |
| 11 | Một thiết bị đăng ký 4 lần; 40 thiết bị | Không chạy sống: cần ≥ 3 tài khoản mới (vượt giới hạn 2 học sinh của lượt này) và 40 lần là tràn stack dùng chung; tự động: `TestSelfRegistrationLimits` | test tự động |
| 12 | `self_registration_global_hourly_limit` = 2 | Không đổi cài đặt platform; tự động: `TestSelfRegistrationLimits` (`REGISTRATION_BUSY`) | test tự động |
| 13 | Cùng `Idempotency-Key` + cùng body; khác body | `201`, `Idempotent-Replayed: true`, `recovery_code_redacted = true`, không có mã; khác body `409 IDEMPOTENCY_KEY_REUSED` | ✓ |
| 14, 15 | So quyền với học sinh đối chứng; System Admin xem bằng chứng | Đã chạy sống ở lượt T033/T038 (mục trên) | ✓ |
| 16 | Gộp tài khoản chéo tenant | F135-AC-29 hoãn sang F139 (owner 2026-11-29) | hoãn |
| 17 | Dọn với ngày giả; ẩn danh hóa | Không đổi đồng hồ/cài đặt dọn trên stack; tự động: `TestSelfRegisteredCleanupLikeCommon`, ẩn danh hóa trong `self_registration_test.go` | test tự động |
| 18 | Điện thoại 844×390, 740×360; `en`, pseudo | 144 ảnh ma trận + GdUnit4 (mục "Ảnh" trên) | ✓ (Godot) |
| 19 | Quét log của request vừa gửi | `docker logs` core-api, worker, apisix, realtime, keycloak trong cửa sổ chạy: 0 lần xuất hiện của bất kỳ mật khẩu, mã khôi phục, token, link token nào (27 chuỗi bí mật qua ba lượt), 0 ngày sinh, 0 email phụ huynh | ✓ |
| 20 | `gameLogin` bằng tài khoản nhân sự `ad.truong.a` | `403 GAME_ACCESS_STUDENT_ONLY`, không token | ✓ |

**Sự cố của lần chạy đầu (09:34 ICT, đã xử lý):** script đầu không gửi `X-Device-Id` và chạy trong lúc máy đang biên dịch Go 6 core: `registerStudent` trả `503` (Keycloak Admin API chậm quá timeout — lần thứ ba tạo được user Keycloak nhưng request đã hết hạn nên không có `kcID` để bù), các lời gọi sau `429` (bucket `login_rate` không có thiết bị). Client Godot gửi lại **cùng** `Idempotency-Key` khi `503` nên tự nối lại user đó (F135-AC-05, `resume` theo dấu request); script đã mất key nên user Keycloak `e2e-selfreg-af320b` (không có dòng identity, không đăng nhập game được — `ACCOUNT_NOT_PROVISIONED`) được **tắt** (`enabled = false`) bằng Admin API như bước bù. Không có dòng nào ở database module.
