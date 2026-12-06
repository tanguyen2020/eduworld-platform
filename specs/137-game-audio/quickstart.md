# Quickstart: F137 — Âm thanh game: nhạc theo vùng/màn, âm thanh UI và sự kiện, ambience, phù hợp giáo dục, asset CC0/MIT

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F060, F062, F063, F064, F071, F073, F114 (client), F133 (export Web, `scripts/godot/size`); backend local cho các màn cần dữ liệu (bài giao, bài kiểm tra, boss, Arena).
- Lệnh: `make up`, `make seed`, `make up-app`; mở `src/game/` bằng Godot 4.x, chạy `res://scenes/bootstrap/bootstrap.tscn` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); ffmpeg trong image CI cho `tools/audio/normalize.sh` và `lint_audio.mjs` (chạy local bằng container dùng một lần, không cài vào máy).
- Tài khoản demo: `hs.an.3a` (lớp 3, có lồng tiếng `g1_3`), `hs.dung.7a` (lớp 7, có bài kiểm tra mở); tai nghe hoặc loa; một máy không có đầu ra âm thanh.
- Asset: bộ asset thật trong `src/game/assets/audio/` (T012, agent tải 2026-11-29 từ nguồn đã liệt kê, manifest `audio_manifest.json`); trang nghe duyệt cho owner do agent dựng cục bộ (T047); scene test vẫn dùng file test tự sinh MIT + tiếng dự phòng.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Mở game trên Web, chạm "Chơi", đăng nhập | Nhạc `menu` chỉ bắt đầu sau lần chạm đầu; tiếng chạm nút nhẹ | F137-AC-03, F137-AC-18 |
| 2 | Vào Quảng trường Tia Sáng rồi qua cổng sang Vương quốc Số | Nhạc `hub` → nhạc vùng Toán crossfade ~1,5 s; ambience đổi; quay lại Hub không phát lại từ đầu | F137-AC-02, F137-AC-27 |
| 3 | Mở World map, Kho đồ, Cài đặt; đổi tab; đóng | Nhạc vùng giữ nguyên; tiếng mở/đóng/tab nhẹ | F137-AC-03, F137-AC-18 |
| 4 | `hs.an.3a` mở bài có lồng tiếng, bấm "Đọc to" | Nhạc nhỏ hẳn trong lúc giọng đọc, trở lại sau | F137-AC-07, F137-AC-09 |
| 5 | Trả lời đúng 3 câu liên tiếp rồi sai một câu (practice) | `correct` ×3 + `streak` một lần; sai → `try_again` nhẹ; luôn có ✓/✗ + chữ | F137-AC-21, F137-AC-23 |
| 6 | `hs.dung.7a` vào bài kiểm tra có giờ | Nhạc và ambience tắt; không tiếng tích tắc/đúng sai/chuông; nộp bài xong nhạc trở lại | F137-AC-08 |
| 7 | Mở thử thách `timed_challenge` | Nhạc tắt suốt thử thách | F137-AC-08 |
| 8 | Hoàn thành quest, nhận thưởng, lên cấp | Stinger tương ứng, nhạc giảm tạm, mỗi cái có hộp/toast hình | F137-AC-22, F137-AC-23 |
| 9 | Bật "Giảm chuyển động", lên cấp lần nữa | Stinger ngắn và nhỏ hơn | F137-AC-24 |
| 10 | Đánh boss, thắng; vào Arena, thua một trận | `boss_hit`/`boss_defeated` mềm; `match_start` không tích tắc; thua có giai điệu nhẹ + lời động viên | F137-AC-22, F137-AC-25 |
| 11 | Bạn gửi tin chat; có thông báo mới trong hộp thư; tắt "Hiện thông báo nhỏ" | Chat không tiếng; thông báo một tiếng chuông một lần; tắt công tắc → không tiếng | F137-AC-20 |
| 12 | Kéo từng thanh âm lượng về 0%, rồi 50% | Có hiệu lực ngay; 0% không phát; có tiếng mẫu khi chỉnh | F137-AC-10, F137-AC-31 |
| 13 | Chuyển tab trình duyệt / đưa app Android về nền trong lúc có thông báo | Nhạc dừng, không tiếng chuông; quay lại nhạc fade-in | F137-AC-11 |
| 14 | Chạy trên máy không đầu ra âm thanh | Không báo lỗi; mọi thông tin vẫn hiện bằng hình | F137-AC-23 |
| 15 | Chạy nhân vật trên đường làng; preset Thấp; tắt "Tiếng bước chân" | Bước chân nhẹ của chính em; Thấp → không; tắt → không | F137-AC-28 |
| 16 | Thêm file `.ogg` thiếu bản ghi manifest / license `CC-BY-4.0`, chạy lint | `lint_audio` exit 1 chỉ đúng file | F137-AC-13, F137-AC-14 |
| 17 | Chạy `normalize.sh` hai lần trên cùng file nguồn | Cùng `sha256`, manifest có số đo | F137-AC-15 |
| 18 | Export Web, chạy `scripts/godot/size` | Tải đầu ≤ 40 MB, âm thanh lõi ≤ `audio_core_budget`, mỗi vùng ≤ `audio_zone_budget` | F137-AC-29 |
| 19 | Android tầm trung, Hub 10 phút đổi vùng 5 lần | ≥ 30 FPS, không giật khi crossfade | F137-AC-30 |
| 20 | Mở Cài đặt → Thông tin → Giấy phép | Mục "Âm thanh" liệt kê tác giả/pack/license từ manifest | F137-AC-17 |

## 3. Lệnh test tự động

```bash
make godot-test                                   # GdUnit4: tests/unit/audio, tests/scene/audio, ma trận khối, kiến trúc
node --test src/game/tools/audio/tests/           # lint_audio + schema catalog/manifest
bash src/game/tools/audio/tests/normalize.test.sh # tái lập sha256 (container ffmpeg dùng một lần)
make godot-export-check                           # export Web + ngân sách
```

## 4. Bằng chứng cần nộp

- Kết quả GdUnit4 (pass/fail), `node --test`, log job `audio-lint`; bảng ngân sách (lõi, từng vùng) từ export Web; số FPS thiết bị lab; danh sách file âm thanh đã owner nghe duyệt (`review.calm`) kèm manifest; ảnh tab Âm thanh 4 khối × 1280×720/844×390 (`screenshots/`).

## 5. Bằng chứng

- **2026-11-29 — kịch bản 18 (F137-AC-29, T038):** `GITHUB_RUN_NUMBER=137 bash scripts/godot/export.sh web` (Godot 4.7.2, export template trên máy dev) → `index.wasm` 39 514 754 B, `index.pck` 27 888 540 B (âm thanh `.oggvorbisstr` 18,01 MB trong PCK), `check_web_export` OK, `scan_artifact` OK, `check-secure-storage: web OK`; `lint_audio.mjs --budget --json` + `check-build-size.mjs --web=src/game/build/web --audio=…` → tải đầu Brotli **32,11 MB ≤ 40 MB**, lõi 3,55 MB ≤ `audio_core_budget` 6 MB, vùng lớn nhất `zone.learning_zone.science` 1,86 MB ≤ `audio_zone_budget` 8 MB (12 gói vùng), exit 0. Âm thanh vùng vẫn trong PCK lõi (spec Clarifications 2026-11-29 [Confirmed — owner "chốt hết"]).
- **2026-11-29 — `godot-export-check` (T045):** `--export-pack "Android" build/check/EduWorld.pck` → 27 936 012 B, `scan_artifact: OK (1 artifact(s), 17 patterns)`; PCK có `audio_catalog.json` + `audio_manifest.json`, không có `config/env/mock.json`.
- **Kịch bản 16, 17:** `node --test src/game/tools/audio/tests/` 18/18; `normalize.test.sh: all passed`; `lint_audio --measure --budget` (image `eduworld/audio-tools:local`) 58 file, 0 vi phạm.
- **Còn lại (T046):** kịch bản 1–15, 19, 20 với backend thật và thiết bị (FPS Android tầm trung SC-005, nghe trên loa/tai nghe, chuyển tab trình duyệt/nền Android) — cần người và thiết bị lab.
- **2026-12-06 — T046 với backend thật (stack compose `bd992c90`), client Godot 4.7.2 thật nối stack** (desktop Compatibility 1280×720, `--audio-driver Dummy`; driver TEST-ONLY `src/game/tools/live_world.gd`, `hs.an.3a` resume phiên, lượt cuối 39/39 kiểm tra đạt):
  - **Kịch bản 2 ✅** Hub: nhạc `hub` + ambience `amb.main_hub`; qua cổng gió → `zone.learning_zone.math` crossfade 1,5 s, ambience `amb.learning_zone.math`; "Về Quảng trường" → nhạc `hub` (id khác nên phát lại, F137-AC-02); vào lại Hub từ Hub (cùng id) **không** phát lại: vị trí nhạc 15,8 s → 21,6 s.
  - **Kịch bản 3 ✅** mở/đóng World map, Kho đồ, Cài đặt: nhạc vùng giữ nguyên, tiếng `ui_open`/`ui_close` ×3.
  - **Kịch bản 12 ✅** thanh nhạc 0 % → bus im lặng; 50 % → nghe được, `bus_volume` 0,5; trả lại giá trị cũ.
  - **Kịch bản 13 ✅ (mô phỏng)** `NOTIFICATION_APPLICATION_FOCUS_OUT` → nhạc giảm, `notification` không phát; `FOCUS_IN` → nhạc trở lại. ⏳ chuyển tab trình duyệt thật / nền Android thật.
  - **Kịch bản 14 ✅** driver âm thanh Dummy: không lỗi thiếu file/giải mã (`missing {}`, `decode failed {}`), mọi màn vẫn chạy.
  - **Kịch bản 15 ✅ một phần** preset Trung bình chạy 90 khung: 15 tiếng bước chân; tắt "Tiếng bước chân" → 0 (công tắc trả lại). ⏳ preset Thấp trên thiết bị.
  - **Kịch bản 20 ✅** Cài đặt → Thông tin → Giấy phép (ảnh `screenshots/live-licenses-1280x720-vi-g1_3.jpg`).
  - **Kịch bản 18 (lại, 2026-12-06)** `export.sh web`: `index.wasm` 39 514 754 B, `index.pck` 36 674 600 B, `check-build-size.mjs --web` tải đầu 36,10 MB Brotli ≤ 40 MB.
  - **⏳ còn lại:** 1 (chỉ bản Web: nhạc chờ chạm đầu), 4–11 (giọng đọc, practice, bài kiểm tra có giờ, `timed_challenge`, quest/thưởng/lên cấp, boss/Arena, chat/chuông — cần nội dung có lồng tiếng, đề có giờ, boss/arena trên stack và người nghe), 19 (FPS Android tầm trung SC-005, thiết bị lab).
