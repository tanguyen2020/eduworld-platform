# Quickstart: F063 — Activity player: renderer registry, renderer 11 loại câu hỏi, gợi ý, kết quả, công thức SVG

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F060, F061, F062; F030, F032 cho nghiệm thu Done (trước đó profile `mock`, nhãn MOCK).
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) §6); Godot `-- --env=local`.
- Tài khoản demo (mật khẩu `Demo@12345`): `hs.an.3a`, `hs.chi.3b` (th-demo-a), `hs.dung.7a` (pgd-demo), `ad.truong.a`, `qlcm.truong.a`.
- Dữ liệu: seed module learning có activity `quiz` đủ 11 dạng câu (có công thức, ảnh, audio, câu có 2 cấp gợi ý, phương án sai có `feedback`); `ad.truong.a` giao activity cho 3A với `result_release = manual`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `hs.an.3a` mở activity practice từ tab "Nhà trường giao"/thư viện | Khung player mở, thế giới 3D tạm dừng, renderer `quiz` | F063-AC-01, F063-AC-09 |
| 2 | Trả lời lần lượt 11 dạng câu trên PC rồi trên Android (chạm-chạm ghép cặp/kéo thả) | Mọi dạng gửi được; server chấm | F063-AC-02, F063-AC-03, F063-AC-05 |
| 3 | Câu có công thức + ảnh + audio | SVG sắc, đúng màu Theme; audio phát | F063-AC-04, F063-AC-18, F063-AC-19 |
| 4 | Bấm Gợi ý 3 lần ở câu có 2 cấp | Cấp 1, 2 hiện; lần 3 nút mờ | F063-AC-15, F063-AC-16 |
| 5 | Chọn phương án sai có feedback | Dải phản hồi hiện feedback của phương án + nút ví dụ mẫu | F063-AC-14, F063-AC-17 |
| 6 | Tắt mạng, trả lời 1 câu, bật mạng | Banner offline; câu gửi lại tự động | F063-AC-06 |
| 7 | Thoát ở câu 3, mở lại | Resume đúng câu 3, câu trả lời cũ còn | F063-AC-07 |
| 8 | Nộp; gọi lại submit (mô phỏng retry) | Kết quả hiển thị; 409 coi như thành công | F063-AC-08, F063-AC-21 |
| 9 | Làm bài giao `result_release = manual` | "Kết quả sẽ có khi nhà trường công bố" | F063-AC-23 |
| 10 | Đổi sang `en` khi activity chỉ có bản `vi` | Bản `vi` + nhãn "Chưa có bản tiếng Anh" | F063-AC-13 |
| 11 | Dùng `attempt_id` của `hs.dung.7a` khi đăng nhập `hs.an.3a` | 404, không hiển thị dữ liệu | F063-AC-11 |
| 12 | Build thiếu renderer `simulation`, mở activity `simulation` | Màn cần cập nhật, có telemetry | F063-AC-25 |

## 3. Lệnh test tự động

```bash
make godot-test
godot --headless --path src/game -s addons/gdUnit4/bin/GdUnitCmdTool.gd -a res://tests/contract/learning
```

## 4. Bằng chứng cần nộp

- Kết quả GdUnit4 (pass/fail), video/ảnh 11 dạng câu trên PC + mobile, ảnh công thức ở 2 DPI, trace_id của start/respond/submit, báo cáo FPS activity player trên DEV-AND-MID1.

## 5. Bằng chứng chạy trên backend thật (2026-12-06)

Stack compose local (`core-api`/`worker` build `da5fef14`, gateway `http://localhost:9080/api/v1`), Godot 4.7.2 headless, `EDUWORLD_IT_CLIENT_VERSION=0.1.0`, phiên lưu ngoài repo (`EDUWORLD_IT_SESSION_DIR`, đã xóa sau khi chạy). Lệnh: `godot --headless --path src/game -s res://addons/gdUnit4/bin/GdUnitCmdTool.gd --ignoreHeadlessMode -c -a res://tests/integration/learning/test_activity_flow.gd` → **1/1 PASSED** (T016). Đăng nhập mật khẩu: `hs.an.3a` 1 lần, `hs.dung.7a` 1 lần; các lượt sau vào lại bằng refresh token.

| # | Kết quả | Bằng chứng (trace_id) |
|---|---|---|
| 1 | ✅ phần API: `listMyAssignments` → bài giao activity `quiz` "[DEV] Luyện bảng nhân" của `hs.an.3a` → `startActivityAttempt` (mode `assignment`) tiếp tục attempt đang làm; khung player + thế giới tạm dừng: scene test `test_activity_host.gd` (không có hình thật ở headless) | `d51c06fc381df376f66adbfb6a11a8c9` (list), `fcf8aedea89c4f9eb7cd53b43d525a22` (start) |
| 2 | ✅ một phần: bài DEV có 3 câu `single_choice` — mọi câu gửi được, server chấm (`is_correct` từ server); 11 dạng câu chỉ có trong fixture (ảnh `screenshots/`, T035); ⏳ Android chạm-chạm cần thiết bị | `a4a1be841df02176936cecd9ebd24b0e`, `37294a43850f3d3590cb9f0e9f06fce7` (`responses` 200; một lượt `429 RATE_LIMITED` được ApiClient tự thử lại — test trả lời nhanh hơn học sinh thật) |
| 3, 4, 5, 10 | ⏳ seed đã nạp trên stack 2026-12-06 04:01 UTC (`published_now=13`, 3 bài giao `created_now=3` cho DEMOA1 khối 3), chờ chạy Godot với `hs.an.3a`: nội dung đã có trong `make seed-content` (§6) — công thức (ảnh/audio chưa có), câu 2 cấp gợi ý, phương án sai có `feedback`, bài chỉ có bản `vi`; trước đó phủ bằng scene test + ảnh fixture (T027, T035) | — |
| 6 | ⏳ cắt mạng thật (toxiproxy/thiết bị) — phủ bằng `test_pending_writes.gd`, `test_activity_host.gd` | — |
| 7 | ✅ một phần: attempt đang làm từ lượt trước được mở lại, câu đã lưu (vị trí 1) không gửi lại; thoát giữa chừng/`:pause` bằng tay ⏳ | `fcf8aedea89c4f9eb7cd53b43d525a22` |
| 8 | ✅ nộp → `graded`; nộp lại (mô phỏng retry) → `409 ATTEMPT_ALREADY_SUBMITTED`, client đọc lại attempt và coi là thành công (F063-AC-21) | `5afb065914ba31a92593e3ee96e8ddfe` (submit 200), `45b6bd31f4566045670f90812f8dfddd` (409), `6bfa39aba5071442824bb23431ae060f` (GET) |
| 9 | ⏳ seed đã nạp trên stack 2026-12-06 04:01 UTC (`published_now=13`, 3 bài giao `created_now=3` cho DEMOA1 khối 3), chờ chạy Godot với `hs.an.3a`: bài giao `manual` "[DEV] Bài chờ nhà trường công bố kết quả" đã có trong `make seed-content` (§6) | — |
| 11 | ✅ chiều ngược (cùng phép kiểm): `hs.dung.7a` (`pgd-demo`) đọc attempt của `hs.an.3a` → `404 ATTEMPT_NOT_FOUND`, `LearningService.attempt` rỗng. Lộ lỗi client: mã `ATTEMPT_NOT_FOUND` chưa có khóa dịch → thông báo chung + telemetry `i18n.missing_key`; sửa test-first (`L10n.CODE_ALIASES` → `ui.error.NOT_FOUND`) | `a426ebc71530d162ab16eb304244fdb8` |
| 12 | ⏳ cần bản build thiếu renderer `simulation` | — |

**Lượt 3 — 2026-12-06 04:24–04:50 UTC, client Godot 4.7.2 thật nối stack `bd992c90`** (Compatibility/OpenGL 1280×720, driver TEST-ONLY `src/game/tools/live_world.gd` bước `f063`, `hs.an.3a` đăng nhập mật khẩu 1 lần 04:24:13, các lượt sau vào lại bằng refresh token; phiên lưu ngoài repo đã xóa). Bài giao seed §6: công thức `01a24983-24e5-7034-bd93-508bd51b7d74`, đủ dạng câu `01a24983-267a-7930-b749-2c4151e9bdc7`, manual `01a24983-2779-76b4-b6c5-bb2ae5600561`.

| # | Kết quả | Bằng chứng (trace_id) |
|---|---|---|
| 2 | ✅ PC: bài "đủ dạng câu" — `fill_in_blank`, `short_answer`, `numeric` (đúng), `matching`, `ordering`, `drag_drop` (sai) đều gửi được, server chấm; bài công thức phủ `single_choice`, `multiple_choice`, `true_false` → 9/11 dạng trên stack (2 dạng còn lại chỉ có trong fixture/ảnh T035); ⏳ Android chạm-chạm cần thiết bị | submit `8574e69e99e6bed5fb877adc8a75c7b8` |
| 3 | ❌ → 🔧 **đã sửa backend 2026-12-06** (khối `math` + `ActivityRender.math_assets` có `svg_url` = `<EW_CDN_BASE_URL>/ew-media-public/math/<sha>.svg`; chờ rebuild `core-api` rồi chạy lại). Lỗi gốc — **backend**: khối công thức chỉ có `math_ref`, không có `svg_url` (contract `MathAssetRef.svg_url` bắt buộc) → client tự ghép `http://localhost:8090/math/<sha>.svg` → `404`; tệp có ở `/ew-media-public/math/<sha>.svg` (`200`). Cần learning `render_transform.go` điền `svg_url` từ `EW_CDN_BASE_URL` + bucket rồi rebuild; ảnh/audio chưa có trong seed | — |
| 4 | ✅ "Gợi ý" 1/2 → 2/2, nút mờ, lần bấm thứ 3 không gửi request | hints:next `0d0b36f2dcdaef014f961bd7592f8e40`, `002620ca7e1afde0eb77d7842e830d5b` |
| 5 | ✅ (stack rebuild `3198f5b0` có bản sửa `ab489467` + seed mới, 06:33 UTC) bài giao "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)" `01a24a09-fb65-7501-84a9-8c3e663fd353`: chọn "54" ở câu 1 → "Chưa đúng: 54 là 6 × 9. Em thử lại nhé." + nút "Xem ví dụ giải từng bước" (`worked_example_ref` `01a24a09-f0dc-76c1-9922-03d68dbcd777`); bấm → `getLesson` `200`, overlay chỉ đọc mở với tiêu đề "[DEV] Ví dụ mẫu: 7 × 8 từ 7 × 7". ⏳ **nội dung overlay: chờ spec bước ví dụ mẫu (blocks) + seed summary** — contract `Lesson` (getLesson của học sinh) không có `blocks`, lesson seed chỉ có khối `worked_example` và không có `summary` nên overlay chỉ có tiêu đề (coordinator 2026-12-06: seed thêm `summary`, feature spec mới đưa các bước tới học sinh). **Kiểm lại 08:12 UTC** (seed học tập publish lesson `worked-mul7` v2 có `summary` lúc 07:28): overlay hiện tiêu đề + tóm tắt "[DEV] Em đã nhớ 7 × 7 = 49. 7 × 8 là thêm một lần 7 nữa: 49 + 7 = 56. Vậy 7 × 8 = 56." ✅ (mở qua handler của host với ref trên vì attempt đã qua câu 1; ảnh `f063-05-worked_example_summary-live-hsan3a-1280x720-vi.jpg`, đã xem); các bước từng bước (blocks) để [F149](../149-worked-example-steps/spec.md): backend `getLesson.worked_examples` + `feedback.worked_example_block_id` đã xong 2026-12-06, overlay từng bước của client còn chờ. **Kiểm lại 11:51 UTC** (client `5e829fac` có overlay F149, stack dựng lại 11:24 UTC): attempt mới, câu 1 chọn "54" → phản hồi + nút → overlay F149 từng bước: "Đề bài", "Bước 1/3" → "Tiếp" ×2 → 3 bước + "Em thử nghĩ:", "Đóng" về câu hỏi ✅ ([F149 quickstart §4](../149-worked-example-steps/quickstart.md#4-bằng-chứng-cần-nộp)); công thức trong bước vẫn chỉ chữ dự phòng vì #3 | lượt đầu: submit `5f0a875a16708ab09dadb1bd11eeca2e`; lượt sau sửa: start `0a9a82952768155cdb61169cb0891707`, responses `bfefa5fba05dcf8571b1685cab9ce662`, getLesson `05734d16dd3dab8d7ddc15d5aa407cbc`; kiểm lại: getLesson v2 `99137979c581e4a4e510e064cf5de40b`; F149: responses `c95665d8bbf94270cf85dd51e927d030`, getLesson `a3096aca5197b25f8e152ac0cd9dfb4c` |
| 9 | ❌ → 🔧 **đã sửa backend 2026-12-06** (`result_release` trong mọi response attempt; chờ rebuild `core-api` rồi chạy lại). Lượt đầu: (a) **backend**: `ActivityAttempt` (spec + `AttemptView`) không có `result_release` → client coi là công bố ngay; (b) **client**: review bị giữ (200, `score: null`, `items: []`) hiện "Kết quả học tập" rỗng; (c) **client**: nút "Gợi ý" hiện dù server chỉ cho gợi ý với FeedbackTiming `immediate`. (b), (c) đã sửa test-first ([STUDENT_GAME_UX_LEARNING §3.5](../../docs/05-ux/STUDENT_GAME_UX_LEARNING.md#35-trạng-thái); `test_activity_result`, `test_hint_panel` đỏ → xanh). **Chạy lại sau sửa client (06:28 UTC, stack `3198f5b0`):** ✅ attempt mới (`feedback_timing` `after_close`, `result_release` vẫn rỗng) không có nút "Gợi ý"; nộp → review 200 bị giữ → "Bài đã nộp! Kết quả sẽ có khi nhà trường công bố." (1 lần gọi review). (a) backend vẫn cần thêm `result_release` vào attempt | lượt đầu: submit `5a73d470c5e2b042c58de1cb8652a19f`, review `37408d43f47cfb10507f8db9a613b0e5`; chạy lại: start `b56bcb8c5a3bb0e706ef2998b7e7b917`, submit `23ada91379590c053d5a04c982439e4b`, review `71c1058677c02cf115ee9011ed41feaf` |
| 10 | ❌ → 🔧 **đã sửa backend 2026-12-06** (`translation_missing` so với ngôn ngữ của `Accept-Language`, attempt vẫn ghi ngôn ngữ đã hiển thị theo ADR-0056; chờ rebuild `core-api` rồi chạy lại). Lỗi gốc — **backend**: `attempt_commands.go displayLanguage()` lưu ngôn ngữ **đã phục vụ** nên `attemptview.Render(..., a.DisplayLanguage)` luôn `translation_missing=false` → ở `en` tiêu đề vẫn bản `vi` nhưng không có nhãn "Chưa có bản tiếng Anh"; cần sửa backend (lưu ngôn ngữ yêu cầu hoặc so với ngôn ngữ phục vụ) + test | — |

**Lượt 4 — 2026-12-06 23:31–23:37 UTC, stack dựng lại ở `main` `2d6bb18e` (có bản sửa backend `c8b5af0f`: `svg_url`, `result_release`, `translation_missing`) + seed học tập 23:20 UTC, client Godot thật** (`live_world.gd`, Compatibility/OpenGL3 1280×720, `hs.an.3a` đăng nhập mật khẩu 1 lần 23:32:09 UTC, các lượt sau resume bằng refresh token; phiên lưu ngoài repo đã xóa). Lệnh: `--steps=f149,f071_etag,balance` rồi `--steps=f063_math,f063,f063_manual`.

| # | Kết quả | Bằng chứng (trace_id) |
|---|---|---|
| 3 | ✅ công thức trong **đề** và trong overlay ví dụ mẫu: khối `math` có `svg_url` = `http://localhost:8090/ew-media-public/math/daf47681….svg` → `200`, 1751 byte, sha256 khớp `math_ref`; `MathInline.loaded` 1/1 (đề câu 1 "7 × 8", câu 3 phân số ½ hiện SVG). ❌ **client (UX)**: phương án là công thức (câu 2 "Phép nhân nào bằng 24?", câu 4 `multiple_choice`) hiện SVG **rất nhỏ** (~10 px) làm icon của nút **cộng thêm** chữ dự phòng "4 nhân 6" — `question_renderer_base.gd` `_make_choice()` đặt `b.text = fallback_text()` khi phương án chỉ có công thức và `_load_icon()` gán `button.icon` ở cỡ `font_px(button)` (cỡ chữ `RichTextLabel` mặc định, không phải cỡ chữ ô đáp án) nhưng không xóa chữ dự phòng khi SVG đã tải. Học sinh vẫn đọc được ("4 nhân 6") nhưng công thức không "sắc, rõ" theo F063-AC-04/AC-18 — cần sửa client (ảnh `screenshots/live2-f063-03-formula_options_tiny-1280x720.jpg`) | getLesson `1609fbac4c2f5f5a9e4e53e32bffacaf`; ảnh `live2-f063-03-formula_stem_wrong_answer-1280x720.jpg` |
| 4 | ✅ "Gợi ý" 1/2 → 2/2, nút mờ, lần 3 không gửi | — |
| 5 | ✅ bài "(bản mới nhất)": chọn "54" → "Chưa đúng: 54 là 6 × 9…" + nút "Xem ví dụ giải từng bước" → overlay F149 3 bước có công thức SVG ([F149 quickstart §4](../149-worked-example-steps/quickstart.md#4-bằng-chứng-cần-nộp)); bài "(luyện tập)" ghim quiz v1 không có `worked_example_ref` nên không có nút (đúng mô hình ghim version, §6) | responses `8077c8b51d8233ddb0f883798a25b656` |
| 2 | ✅ PC: `fill_in_blank`, `short_answer`, `numeric`, `matching` đúng, `ordering`, `drag_drop` sai — server chấm; **câu `interactive` `balance_scale@1.0`** (câu 7 của "[DEV] Bài tập đủ dạng câu (bản mới nhất)", attempt mới): hiện đĩa trái 3 × 7, khay 10/8/5/2/1, "Còn 8 lượt"; chạm 10, 8, 2, 1 → cân thăng bằng (phải 21 = trái 21), `response` = `{state: {right_weights: [10,8,2,1]}, action_log: [4 × place]}` → "Kiểm tra" → server phát lại action log và chấm **đúng** ("Đúng rồi! Em giỏi quá!", lời giải "Đĩa trái nặng 3 × 7 = 21 g. Đặt 10 g + 8 g + 2 g + 1 g = 21 g…"). Đơn vị "g" chỉ có trong đề và lời giải; quả cân chỉ ghi số (10, 8, …) — không có "g". Ghi nhận UX: dòng trạng thái cân ("… thăng bằng") nằm dưới mép khung ở 1280×720 (phải bấm "Xem thêm"), chân cân bị dải phản hồi che một phần. 10/11 dạng câu trên stack (`image_based` chỉ có trong fixture/ảnh T035); ⏳ Android chạm-chạm | balance responses `cc047b907b851afa7e289b75139ec894`; ảnh `live2-balance_scale-01-rendered-1280x720.jpg`, `live2-balance_scale-03-graded-1280x720.jpg` |
| 9 | ✅ **backend đã có `result_release`**: attempt bài giao manual trả `feedback_timing "after_close"`, `result_release "manual"`; không có nút "Gợi ý"; nộp → `RESULTS_LATER` "Bài đã nộp! Kết quả sẽ có khi nhà trường công bố." (9a/9b/9c đều đạt) | ảnh `live2-f063-09-results_later-1280x720.jpg` |
| 10 | ✅ **backend đã sửa**: `en` khi activity chỉ có `vi` → tiêu đề bản `vi` "[DEV] Quiz phép nhân có công thức và gợi ý" + nhãn "English version not available" (`translation_missing = true`) | ảnh `live2-f063-10-en_no_translation-1280x720.jpg` |

Kết luận lượt 4: 3 (đề, ví dụ mẫu), 5, 9, 10 đạt trên stack; còn: 3 phương án công thức (lỗi client ở trên), 6 (cắt mạng thật), 12 (bản build thiếu renderer), Android (DEV-AND-MID1), T034 — T036 chưa đóng.

Còn chờ: các bước ⏳ ở trên (chạy seed §6 trên stack rồi sửa backend cho 3, 9a, 10 rồi chạy lại; nội dung overlay ví dụ mẫu (5: chờ spec bước ví dụ mẫu + seed summary); cắt mạng, thiết bị Android), T034 (DEV-AND-MID1).

## 6. Dữ liệu seed DEV cho các kịch bản (2026-12-06)

Nạp bằng `EW_SEED_PASSWORD=<mật khẩu demo> make seed-content` sau `make up-app` + `make seed-check` (file [player_g3.dev.json](../../src/backend/modules/learning/seed/content/player_g3.dev.json), [demoa1_g3_player.dev.json](../../src/backend/modules/learning/seed/assignments/demoa1_g3_player.dev.json); chi tiết: [seed README](../../src/backend/modules/learning/seed/README.md)). Nội dung platform chỉ gán `th-demo-a`, khối 3 `DEMOA1` (`hs.an.3a`), chỉ bản `vi`, dữ liệu tự soạn `[DEV]`. Trạng thái: ⏳ chờ chạy seed trên stack — nội dung đã qua `TestDevSeedContent` (testcontainers), chưa nạp vào stack local.

| Bài giao (tab "Nhà trường giao") | Nội dung | Phục vụ kịch bản |
|---|---|---|
| "[DEV] Công thức, gợi ý và phản hồi (luyện tập)" — `practice`, kết quả `immediate` | quiz "[DEV] Quiz phép nhân có công thức và gợi ý": câu 1 `7 × 8` (công thức trong đề), câu 2 "Phép nhân nào bằng 24?" (3 phương án là công thức), câu 3 phân số `½` dạng khối, câu 4 `multiple_choice` (phương án là công thức), câu 5 `true_false` `9 × 4 = 36`; mỗi câu 2 cấp gợi ý; mọi phương án có `feedback` (vd. chọn 54 ở câu 1 → "Chưa đúng: 54 là 6 × 9…" + nút "Xem ví dụ mẫu" mở lesson "[DEV] Ví dụ mẫu: 7 × 8 từ 7 × 7", `worked_example_ref` của câu 1 — chỉ sau câu sai) | 3 (công thức — ảnh/audio chưa có), 4, 5 (dải phản hồi + nút ví dụ mẫu), 10 (đổi `en`), 1, 7, 8 |
| "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)" — `practice`, `follow_latest` | cùng quiz công thức; mỗi lượt mới nhận version quiz hiện hành (bài "(luyện tập)" ở trên ghim version lúc giao — CONTENT_MODEL §5.2) | 5 trên stack đã nạp trước khi câu 1 có `worked_example_ref` |
| "[DEV] Bài tập đủ dạng câu (luyện tập)" — `practice` | bài tập tương tác "[DEV] Bài tập phép nhân đủ dạng câu": `fill_in_blank`, `short_answer` ("mười", chấp nhận không dấu), `numeric`, `matching`, `ordering`, `drag_drop` | 2 (cùng quiz trên: 9/11 dạng câu) |
| "[DEV] Bài chờ nhà trường công bố kết quả" — `graded`, `result_release = manual` | cùng quiz công thức (phản hồi `after_close`, không có nút Gợi ý) | 9 |

Chưa phủ bằng seed: `image_based` và câu có ảnh/audio (cần pipeline media — chỉ `make seed-media` có audio, trong `audio_lesson`). Câu `interactive` có trong seed từ 2026-12-07: câu `devseed-pl-t7` (`balance_scale@1.0`, đĩa trái 3 × 7 g, khay 10/8/5/2/1 g) là câu 7 của bài tập `all-types` — chạy lại `make seed-content` (hội tụ: câu mới, bài tập lên version mới) rồi làm bài giao "[DEV] Bài tập đủ dạng câu (bản mới nhất)" (`follow_latest`; bài "(luyện tập)" ghim version cũ 6 câu); client kiểm offline bằng `test_balance_scale_widget.gd` + ảnh `screenshots/activity_balance_scale*`. Nút "Xem ví dụ mẫu" (F063-AC-17): backend điền `AnswerFeedback.worked_example_ref` từ 2026-12-06 (trước đó luôn rỗng — CHANGELOG Fixed); cần build lại `core-api` rồi chạy lại `EW_SEED_PASSWORD=<mật khẩu demo> make seed-content` (không xóa database). Stack local đã nạp `player_g3` lúc 2026-12-06 04:01 UTC (§5) khi câu 1 chưa có `worked_example_ref`; lần chạy lại hội tụ theo file ([seed README — Chạy lại](../../src/backend/modules/learning/seed/README.md#chạy-lại-hội-tụ-theo-file-seed)): câu 1 lên version 2 có `worked_example_ref`, quiz lên version 2 trỏ câu mới (version 1 giữ `published`, R11), các mục khác không đổi; tạo thêm bài giao "(bản mới nhất)" `follow_latest`. Kiểm kịch bản 5 bằng bài "(bản mới nhất)" — bài "(luyện tập)" cũ ghim quiz version 1 nên không có nút (đúng mô hình ghim version của bài giao). Overlay chỉ hiện tiêu đề/tóm tắt lesson vì `getLesson` (schema `Lesson`) không trả khối nội dung.

