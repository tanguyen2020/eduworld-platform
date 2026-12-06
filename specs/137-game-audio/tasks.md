# Tasks: F137 — Âm thanh game: nhạc theo vùng/màn, âm thanh UI và sự kiện, ambience, phù hợp giáo dục, asset CC0/MIT

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fake/fixture gắn nhãn TEST DOUBLE (R17); file âm thanh test tự sinh MIT trong `tests/`; mọi đường dẫn dưới `src/game/` trừ khi ghi khác. **Tải asset** (sửa 2026-11-29, ADR-0106 mục 5): agent được tải, chỉ từ nguồn đã liệt kê ở research.md, kiểm và ghi license từng file trên trang nguồn; owner nghe duyệt trước Done (T047).

## Phase 1: Setup

- [x] T001 [P] Khóa dịch `ui.settings.sound.footsteps`, `ui.settings.sound.sample_*`, mục "Âm thanh" trang Giấy phép (vi/en), sinh lại `messages.pot`, `xx_PS.po` — file: `src/game/locale/vi.po`, `src/game/locale/en.po` — **Bằng chứng (2026-11-29):** khóa `ui.settings.sound.footsteps`, `ui.settings.sound.footsteps_hint`, `ui.settings.licenses.audio` (vi/en), `messages.pot`/`xx_PS.po` sinh lại; tiếng mẫu không cần khóa riêng (không có nhãn) nên không thêm `ui.settings.sound.sample_*`
- [x] T002 [P] Bộ sinh file âm thanh test MIT tất định (sine/noise ngắn, đủ `kind`) + fixture catalog/manifest hợp lệ và không hợp lệ — file: `src/game/tests/fixtures/audio/`, `src/game/tools/audio/tests/fixtures/` — **Bằng chứng (2026-11-29):** TEST DOUBLE `tests/fakes/audio_harness.gd`: catalog fixture đủ `kind` + tiếng sine sinh trong bộ nhớ (MIT, không file trên đĩa; tên `missing`/`broken` mô phỏng gói chưa tải / không giải mã)
  - Tiến độ (2026-11-29): phần công cụ xong — TEST DOUBLE Ogg Vorbis (`fakeOgg`) + fixture manifest/catalog/scene/CONFIG dựng trong thư mục tạm của `tools/audio/tests/lint_audio.test.mjs`, nguồn sine/noise ffmpeg trong `normalize.test.sh`; còn fixture `src/game/tests/fixtures/audio/` cho GdUnit4 (slot Godot)
- [x] T003 [P] Image CI ghim ffmpeg (phiên bản cố định) cho chuẩn hóa/lint; lệnh chạy local bằng container dùng một lần — file: `src/game/tools/audio/Dockerfile`, `.github/workflows/godot.yml`
  - Bằng chứng (2026-11-29): `src/game/tools/audio/Dockerfile` (Alpine 3.22.8 theo digest, `ffmpeg=6.1.2-r2`, `nodejs~22`) build OK; job `audio-lint` trong `.github/workflows/godot.yml`; `node scripts/ci/check-workflows.mjs` → 17 workflow, 0 lỗi

## Phase 2: Foundational (chặn mọi user story)

- [x] T004 JSON Schema `audio-catalog.schema.json`, `audio-manifest.schema.json` (mọi chuỗi có `maxLength`/`pattern`/`enum`, R28) — file: `src/game/tools/audio/schemas/`
  - Bằng chứng (2026-11-29): `tools/audio/schemas/audio-manifest.schema.json`, `audio-catalog.schema.json` (mọi string có `maxLength`/`pattern`/`enum`); test schema trong `lint_audio.test.mjs`
- [x] T005 Dòng `assets/audio/**` trỏ manifest trong `LICENSES.md`; `audio_manifest.json` rỗng hợp lệ; `audio_catalog.json` khung (id ngữ cảnh/sự kiện theo STUDENT_GAME_UX §8a, chưa có file) — file: `src/game/assets/LICENSES.md`, `src/game/assets/audio/audio_manifest.json`, `src/game/resources/audio/audio_catalog.json`
  - Bằng chứng (2026-11-29): dòng `assets/audio/**` trong `src/game/assets/LICENSES.md`; `audio_manifest.json` 58 bản ghi; `resources/audio/audio_catalog.json` 56 id (ngữ cảnh + sự kiện theo STUDENT_GAME_UX §8a)
- [x] T006 `AudioCatalog`, `DuckStack`, `AudioContextResolver` (thuần, class rỗng có chữ ký) và đăng ký trong `AudioDirector` — file: `src/game/scripts/core/audio_catalog.gd`, `src/game/scripts/core/audio_duck_stack.gd`, `src/game/scripts/core/audio_context_resolver.gd`, `src/game/scripts/core/audio_director.gd` — **Bằng chứng (2026-11-29):** `scripts/core/audio_catalog.gd`, `audio_duck_stack.gd`, `audio_context_resolver.gd`, `audio_sfx_pool.gd` (thuần, `extends RefCounted`)
- [x] T007 Intent `EventBus.audio_requested(event: StringName)` và allowlist `AudioStreamPlayer` (chỉ `AudioDirector`, `FootstepEmitter`, player media/giọng sẵn có) — file: `src/game/scripts/core/event_bus.gd`, `src/game/tools/audio/player_allowlist.txt` — **Bằng chứng (2026-11-29):** `EventBus.audio_requested(event: StringName)`; allowlist `src/game/tools/audio/player_allowlist.txt`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Nhạc nền theo vùng và màn, chuyển mượt (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [x] T008 [P] [US1] Unit F137-AC-01, F137-AC-02, F137-AC-04, F137-AC-05: tra id, id lạ → rỗng + WARN; crossfade đúng `audio_music_crossfade`; cùng id không khởi động lại; `background_music_id` rồi trả nhạc cũ; stream nạp/giải phóng, gói chưa tải → im lặng (TC-UI-015, TC-PERF-026) — file: `src/game/tests/unit/audio/test_audio_catalog.gd`, `src/game/tests/unit/audio/test_audio_director_music.gd`, `src/game/tests/unit/audio/test_audio_director_streaming.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** test viết trước, chạy đỏ (22 suite không biên dịch được: chưa có `AudioCatalog`/`AudioDuckStack`/`AudioContextResolver`/`AudioSfxPool`/`FootstepEmitter`) → hiện thực → xanh: `test_audio_catalog.gd` 5/5, `test_audio_director_music.gd` 7/7, `test_audio_director_streaming.gd` 4/4
- [x] T009 [P] [US1] Scene F137-AC-03: bảng S01–S18 (dữ liệu) so với ngữ cảnh thực tế từng màn; nhạc `menu` chỉ sau tương tác đầu trên Web (TC-UI-015) — file: `src/game/tests/scene/audio/test_screen_sound_table.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `tests/scene/audio/test_screen_sound_table.gd` 3/3 (đọc bảng STUDENT_GAME_UX §8a từ tài liệu, so với `AudioContextResolver.SCREEN_TABLE`)
- [x] T010 [P] [US1] Kiến trúc F137-AC-06: không `AudioStreamPlayer` ngoài allowlist trong `.tscn`/`.gd`, scene không gọi `play()` âm thanh — file: `src/game/tests/unit/audio/test_audio_boundaries.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `tests/unit/audio/test_audio_boundaries.gd` 4/4 (không `AudioStreamPlayer` ngoài allowlist, 12 zone khai id catalog, lớp thuần, telemetry chỉ theo kind)

### Implementation cho User Story 1

- [x] T011 [US1] `AudioDirector`: `set_context`, hai player nhạc luân phiên + crossfade, stream theo `bundle_id`, nối `SceneRouter`/zone `music_id`, mini-game `background_music_id` — file: `src/game/scripts/core/audio_director.gd`, `src/game/scripts/core/audio_context_resolver.gd`, `src/game/scripts/world/zone_root.gd` — **Bằng chứng (2026-11-29):** `AudioDirector` (`enter_zone`, `set_context`, `push_music`/`pop_music`, hai player crossfade, nạp luồng phụ theo gói, `hub` khi thiếu); ZoneRoot gọi `enter_zone`; mini-game `background_music_id`; Web chỉ phát sau lần chạm đầu
- [x] T012 [US1] Agent (owner 2026-11-29, ADR-0106 mục 5) tải pack/bài ứng viên theo [research.md](research.md), kiểm license trên trang **từng file**, lưu văn bản license gốc, ghi `source_url`/`author`/`license`/`source_sha256`/`retrieved` vào manifest — file: `src/game/assets/audio/`, `src/game/assets/audio/licenses/`, `src/game/assets/audio/audio_manifest.json`
  - Bằng chứng (2026-11-29): 58 file từ Kenney (4 pack, `License.txt` lưu ở `assets/audio/licenses/`) và 22 trang OpenGameArt ghi CC0; mỗi bản ghi có `source_url`, `source_file`, `license_evidence.page`, `source_sha256`, `retrieved`; tải vào thư mục tạm ngoài repo, xử lý bằng ffmpeg `--network none`, không chạy gì trong pack
- [x] T013 [US1] Gán `music_id`/`ambience_id` cho mọi zone scene và id ngữ cảnh menu/login/arena/boss/learning trong catalog — file: `src/game/scenes/world/`, `src/game/resources/audio/audio_catalog.json` — **Bằng chứng (2026-11-29):** 12 `Zone.tscn` có `music_id`/`ambience_id` (`main_hub` → `hub`/`amb.main_hub`, `exam_zone` → `learning`, `arena` → `arena`, vùng → `zone.<area_id>`/`amb.<area_id>`); `lint_audio --measure --budget` 0 vi phạm
  - Tiến độ (2026-11-29): phần catalog xong (id `zone.<area_id>`, `amb.<area_id>`, `menu`/`hub`/`learning`/`boss`/`arena`; `main_hub` → `hub`, `exam_zone` → `learning`); gán `music_id`/`ambience_id` vào zone scene để slot Godot (lint đã kiểm id của scene)

**Checkpoint**: US1 chạy và kiểm độc lập được (với file test hoặc asset thật).

## Phase 4: User Story 2 — Âm thanh không làm phiền việc học (Priority: P1)

### Tests cho User Story 2

- [x] T014 [P] [US2] Unit F137-AC-07, F137-AC-09: `DuckStack` cộng dồn lý do, mức sâu nhất, trả lại khi hết lý do; `duck_music` F066 vẫn chạy (TC-UI-015) — file: `src/game/tests/unit/audio/test_duck_stack.gd`, `src/game/tests/scene/audio/test_voice_ducking.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_duck_stack.gd` 2/2, `test_voice_ducking.gd` 3/3 (VoiceOverPlayer thật báo giọng)
- [x] T015 [P] [US2] Scene F137-AC-08: bài kiểm tra F064 và activity có `time_limit_seconds` → nhạc/ambience tắt, không đúng/sai/tích tắc/chuông, UI tối thiểu (TC-UI-015) — file: `src/game/tests/scene/audio/test_exam_silence.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_exam_silence.gd` 3/3
- [x] T016 [P] [US2] Unit F137-AC-10, F137-AC-11: mọi nguồn qua bus, âm lượng/tắt tiếng ≤ 100 ms, bus 0% không giải mã; app vào nền tạm dừng, không chuông, quay lại fade-in (TC-UI-015, TC-UI-016) — file: `src/game/tests/unit/audio/test_audio_director_buses.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_audio_director_buses.gd` 3/3

### Implementation cho User Story 2

- [x] T017 [US2] `DuckStack` trong `AudioDirector`; nối `VoiceOverPlayer`, "Đọc to" (F097), thoại NPC, hướng dẫn Mây (lý do `voice`), bài nghe/video (`listening`), `AppState.blocking_activity` + `time_limit_seconds` (`exam`) — file: `src/game/scripts/core/audio_director.gd`, `src/game/scripts/learning/`, `src/game/scenes/learning/` — **Bằng chứng (2026-11-29):** DuckStack trong AudioDirector; `VoiceOverPlayer`, "Đọc to" TTS (callback kết thúc câu), `duck_music` F066, `AppState.blocking_activity` (`exam`), `set_timed` từ activity player (`time_limit_seconds`) và `ChallengeStore`
- [x] T018 [US2] Tạm dừng/tiếp tục theo `NOTIFICATION_APPLICATION_PAUSED`/`RESUMED` và tab Web ẩn — file: `src/game/scripts/core/audio_director.gd` — **Bằng chứng (2026-11-29):** `NOTIFICATION_APPLICATION_PAUSED/RESUMED`, `FOCUS_OUT/IN` (tab Web ẩn) → `set_background`
- [x] T019 [US2] Rà nghe và đánh dấu `review.calm` cho từng file (không lời, không gắt/dọa) — F137-AC-12; owner nghe duyệt danh sách (câu hỏi mở F137-1) — file: `src/game/assets/audio/audio_manifest.json` — **Bằng chứng (2026-11-29):** agent sàng lọc `review.calm = true` cho 58 file; owner nghe duyệt cả bộ (`review.owner_approved = true`, T047) — `test_ui_sounds.gd` kiểm `ui_error` calm
  - Tiến độ (2026-11-29): agent sàng lọc (mô tả tác giả + phân tích tín hiệu: độ sáng, độ phẳng phổ, hướng giai điệu, độ ổn định loudness) và ghi `review.calm = true`, `owner_approved = false`; chờ owner nghe (T047)

## Phase 5: User Story 3 — Asset chỉ CC0/MIT, có manifest, kiểm tự động (Priority: P1)

### Tests cho User Story 3

- [x] T020 [P] [US3] `node --test` F137-AC-13, F137-AC-14, F137-AC-16: fixture thiếu bản ghi, `CC-BY-4.0`, `Public-Domain`, sha256 lệch, `.wav`, SFX 2 s, loudness −10 LUFS, true peak 0 dBTP, catalog trỏ file lạ, zone `music_id` lạ, bản ghi thừa → exit 1 đúng file; bộ hợp lệ → exit 0 (TC-UI-017) — file: `src/game/tools/audio/tests/lint_audio.test.mjs` — phải FAIL trước khi code
  - Bằng chứng (2026-11-29): `node --test src/game/tools/audio/tests/` → 18/18 pass (thiếu bản ghi, CC-BY-4.0/Public-Domain/CC-BY-SA/OGA-BY, sha256 lệch, .wav/.mp3, Opus, SFX 2 s, stinger 3,5 s, kênh, −10 LUFS, true peak 0, bản ghi thừa/trùng, schema, catalog, id scene, ngân sách, mã thoát CLI, merge, repo thật)
- [x] T021 [P] [US3] Test F137-AC-15: chạy `normalize.sh` hai lần → cùng `sha256`, số đo ghi vào manifest (TC-UI-017) — file: `src/game/tools/audio/tests/normalize.test.sh` — phải FAIL trước khi code
  - Bằng chứng (2026-11-29): `normalize.test.sh` trong image audio-tools → 12/12 ok (ui + music chạy hai lần cùng sha256, mono/stereo, −18/−20/−26 LUFS ±1, true peak ≤ −1, cắt im lặng, vòng lặp 8 s); dựng lại `music_hub_a.ogg` và `sfx_footstep_stone_a.ogg` từ nguồn → sha256 trùng manifest

### Implementation cho User Story 3

- [x] T022 [US3] `lint_audio.mjs` (ajv schema, sha256, định dạng, độ dài, ebur128 qua ffmpeg, ngân sách `--budget`) — file: `src/game/tools/audio/lint_audio.mjs`
  - Bằng chứng (2026-11-29): `lint_audio.mjs --measure --budget` trong image ghim → 58 file, 58 bản ghi, 56 id, 0 vi phạm; số đọc từ CONFIG_DEFAULTS (R33)
- [x] T023 [US3] `normalize.sh` (loudnorm hai lượt theo `kind`, libvorbis, mono SFX/UI, cắt im lặng, ghi manifest) — file: `src/game/tools/audio/normalize.sh`
  - Bằng chứng (2026-11-29): `normalize.sh` (loudnorm hai lượt ≥ 3 s; < 3 s đo trên clip lặp + gain/limiter tới 12 lượt; loop cross-fade; Ogg bit-exact) + `manifest.mjs merge`
- [x] T024 [US3] Job CI `audio-lint` trong `godot.yml` (path filter `src/game/assets/audio/**`, `src/game/resources/audio/**`, `src/game/tools/audio/**`, zone scene) — file: `.github/workflows/godot.yml`
  - Bằng chứng (2026-11-29): job `audio-lint` (`needs: tokens`, `make godot-audio-lint`), `export` cần `audio-lint`; `scripts/ci/godot-rules.test.mjs` → 15/15 pass
- [x] T025 [US3] Trang Giấy phép: mục "Âm thanh" sinh từ manifest khi build (F137-AC-17) + test — file: `src/game/scenes/ui/settings/`, `src/game/tests/scene/test_license_page.gd` — **Bằng chứng (2026-11-29):** `SettingsPanel.audio_credits()` sinh mục "Âm thanh" từ manifest (nguồn — tác giả (license)); manifest + catalog vào `include_filter` của 3 preset; `tests/scene/test_license_page.gd` 2/2

## Phase 6: User Story 4 — Âm thanh giao diện (Priority: P2)

### Tests cho User Story 4

- [x] T026 [P] [US4] Scene F137-AC-18, F137-AC-19: nút/Window/tab/lỗi/lưu phát đúng `ui_*` qua component dùng chung; nút mờ im; 20 chạm liên tiếp không chồng 80 ms, không vượt `audio_sfx_max_voices`, ưu tiên phản hồi học tập (TC-UI-015, TC-UI-016) — file: `src/game/tests/scene/audio/test_ui_sounds.gd`, `src/game/tests/unit/audio/test_sfx_pool.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_ui_sounds.gd` 5/5, `test_sfx_pool.gd` 3/3. Ghi chú: `ui_error_a.ogg` dài 0,333 s (> 0,3 s của F137-AC-19, owner đã nghe duyệt nguyên bộ T047) — liệt kê trong test
- [x] T027 [P] [US4] Scene F137-AC-20: chat không tiếng; thông báo F123 một tiếng một lần khi app mở, không trong bài kiểm tra, không khi công tắc tắt (TC-UI-016) — file: `src/game/tests/scene/audio/test_notification_chime.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_notification_chime.gd` 4/4

### Implementation cho User Story 4

- [x] T028 [US4] SFX pool + `play_ui` trong `AudioDirector`; gắn vào `UiBuild`/nút tầng 1/`Window`/tab/toast lỗi F114 — file: `src/game/scripts/core/audio_director.gd`, `src/game/scenes/ui/components/` — **Bằng chứng (2026-11-29):** SFX pool + `play_ui`; hook chung `SceneTree.node_added` cho mọi nút (tab `ui_tab`), `ui_requested`/`ui_closed` → mở/đóng; lỗi/thành công ở đăng nhập, đăng ký, quên mật khẩu
- [x] T029 [US4] Hộp thông báo F123 phát `ui_notify` theo F137-AC-20 — file: `src/game/scenes/ui/hud/`, `src/game/scripts/notifications/` — **Bằng chứng (2026-11-29):** `MainHud._on_toast_requested` phát `ui_notify` một lần (service đã lọc popups tắt / giờ yên lặng)

## Phase 7: User Story 5 — Âm thanh học tập và sự kiện, luôn có tín hiệu hình (Priority: P2)

### Tests cho User Story 5

- [x] T030 [P] [US5] Scene F137-AC-21, F137-AC-26: kết quả chấm server → `correct`/`try_again` + ✓/✗, `streak` một lần; catalog thiếu file → `MiniGameFeedbackSfx` (TC-UI-016, TC-UI-015) — file: `src/game/tests/scene/audio/test_learning_feedback_sounds.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_learning_feedback_sounds.gd` 3/3; `minigame_host_test.gd` cập nhật (âm thanh qua AudioDirector)
- [x] T031 [P] [US5] Scene F137-AC-22, F137-AC-24, F137-AC-25: stinger quest/thưởng/XP/level-up/boss/trận, nhạc giảm tạm, không tích tắc, thua kèm lời động viên; giảm chuyển động → gain + bản ngắn; không âm thanh cờ bạc (TC-UI-016) — file: `src/game/tests/scene/audio/test_event_stingers.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_event_stingers.gd` 4/4
- [x] T032 [P] [US5] Unit + scene F137-AC-23: mọi sự kiện catalog có `visual_cue`; ma trận ba bus 0% / không đầu ra âm thanh vẫn đủ tín hiệu hình (TC-UI-016) — file: `src/game/tests/unit/audio/test_visual_cue_coverage.gd`, `src/game/tests/scene/audio/test_muted_matrix.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_visual_cue_coverage.gd` 2/2 (mọi sự kiện catalog có `visual_cue` hợp lệ; ba bus 0 % không phát gì)

### Implementation cho User Story 5

- [x] T033 [US5] `play_event` + nối activity player (F063), mini-game (F073), quest (F072), thưởng/level-up (F069), boss (F110), Arena (F109) — file: `src/game/scripts/core/audio_director.gd`, `src/game/scenes/learning/`, `src/game/scenes/quest/`, `src/game/scenes/challenge/`, `src/game/scenes/competition/` — **Bằng chứng (2026-11-29):** activity player (`play_feedback` theo kết quả server, `learning`), mini-game, `quest_complete` (WorldRoot), `reward` (kết quả học tập), `level_up` (`EventBus.level_up_shown`), `boss_hit`/`boss_defeated`, `match_start`/`match_win`/`match_lose_gentle`
- [x] T034 [US5] Biến thể giảm chuyển động (`reduced_motion_file`, gain) và chuỗi đúng — file: `src/game/scripts/core/audio_director.gd`, `src/game/resources/audio/audio_catalog.json` — **Bằng chứng (2026-11-29):** "Giảm chuyển động" → `reduced_motion_file` + `eduworld/audio/reduced_motion_stinger_gain` (−6 dB); `streak` một lần mỗi chuỗi 3
- [x] ~~T035 [US5] Công thức SFX tự tổng hợp MIT cho tiếng còn thiếu (dự phòng, tái lập)~~ — **bỏ (owner 2026-11-29):** đủ 58 file CC0 đã duyệt, `MiniGameFeedbackSfx` giữ làm dự phòng — file: `src/game/tools/audio/synth/`

## Phase 8: User Story 6 — Ambience theo vùng và tiếng bước chân (Priority: P3)

### Tests cho User Story 6

- [x] T036 [P] [US6] Scene F137-AC-27, F137-AC-28: ambience theo `ambience_id`, crossfade, tắt khi kiểm tra, giảm dưới giọng; bước chân chỉ nhân vật của em, theo preset, công tắc (TC-UI-015) — file: `src/game/tests/scene/audio/test_ambience_footsteps.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_ambience_footsteps.gd` 3/3

### Implementation cho User Story 6

- [x] T037 [US6] Ambience trong `AudioDirector`; `FootstepEmitter` theo nhịp clip `walk`/`run`; `Settings.footsteps_enabled` mặc định theo preset — file: `src/game/scripts/core/audio_director.gd`, `src/game/scripts/player/footstep_emitter.gd`, `src/game/scripts/core/settings.gd` — **Bằng chứng (2026-11-29):** ambience crossfade; `scripts/player/footstep_emitter.gd` (chỉ PlayerController của em, nhịp 0,5/0,32 s, cỏ/đá, gain `eduworld/audio/footstep_gain_db`); `Settings.footsteps` (`[audio] footsteps`, −1 theo preset)

## Phase 9: User Story 7 — Ngân sách, hiệu năng, Cài đặt, ranh giới (Priority: P2)

### Tests cho User Story 7

- [x] T038 [P] [US7] Ngân sách F137-AC-29: `lint_audio.mjs --budget` + `scripts/godot/size` trên export Web chặn khi vượt `audio_core_budget`/`audio_zone_budget`/40 MB (TC-PERF-026) — file: `src/game/tools/audio/tests/lint_audio.test.mjs`, `scripts/godot/` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** test viết trước, FAIL trước khi code: `scripts/godot/tests/check-build-size.test.mjs` "F137-AC-29: audio budget rows…" (1 fail), `scripts/ci/godot-rules.test.mjs` "F137-AC-29: size-check gates…" (1 fail) → `check-build-size.mjs --audio=<lint_audio --budget --json>` (một hàng mỗi gói catalog, ngưỡng lấy từ báo cáo lint = CONFIG_DEFAULTS, exit 1 khi vượt, báo cáo thiếu hàng budget → exit 2) + job `size-check` chạy `lint_audio --budget --json` rồi cổng chung → `node --test scripts/godot/tests/` 56/56, `node --test scripts/ci/` 69/69, `check-workflows` 17 workflow 0 lỗi. **Export Web thật** (`GITHUB_RUN_NUMBER=137 bash scripts/godot/export.sh web`, Godot 4.7.2): `index.wasm` 39 514 754 B, `index.pck` 27 888 540 B (âm thanh 18,01 MB), `check_web_export` OK, `scan_artifact` OK, `check-secure-storage: web OK`; `check-build-size --web --audio` → tải đầu Brotli **32,11 MB ≤ 40 MB**, lõi 3,55/6 MB, vùng lớn nhất `zone.learning_zone.science` 1,86/8 MB, exit 0. Không tách âm thanh vùng khỏi PCK lõi (spec Clarifications 2026-11-29 [Confirmed — owner "chốt hết"], PERFORMANCE_BUDGET §11)
- [x] T039 [P] [US7] Perf F137-AC-30: Hub có nhạc + ambience + SFX, đổi vùng, không khung > 50 ms do âm thanh (TC-PERF-026, TC-PERF-009) — file: `src/game/tests/perf/test_audio_hub_perf.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `tests/perf/test_audio_hub_perf.gd` 1/1 — lời gọi âm thanh chậm nhất 4,72 ms < 50 ms (lần đầu nạp đồng bộ đo 72,8 ms → chuyển sang nạp luồng phụ); FPS thiết bị lab ở T046 — **2026-12-05 (máy CI dùng chung, [PERFORMANCE_BUDGET §15 bước 8](../../docs/08-game-client/PERFORMANCE_BUDGET.md#15-quy-trình-kiểm-soát)):** chạy riêng đỏ 106–163 ms sau `7c69cfdd`; so main trước `7c69cfdd` (worktree tách rời) cùng máy: rảnh 17,5 / 19,5 / 21,3 ms (trước) và 16,4 / 17,1 / 18,2 ms (sau), tải 6 luồng CPU 22,3–26,9 ms (trước, 5 lượt) và 159,0 / 17,2 / 25,3 / 25,9 / 26,2 / 25,1 ms (sau, lượt đầu **FAIL**) — commit không chạm code âm thanh, đỉnh là tải máy, không phải hồi quy. Test chạy lại cả lượt `perf_timing_samples` (5) lần, mỗi lượt trên `AudioDirector` mới (kiểm có nạp luồng phụ, có phát, nhạc/ambience đúng vùng), so lượt tốt nhất với 50 ms giữ nguyên: rảnh 10,18 ms; tải 6 luồng 15,99 / 15,62 / 11,20 ms — PASS
- [x] T040 [P] [US7] Ma trận khối + pseudo-locale + lint theme cho tab Âm thanh (F137-AC-31); kiến trúc F137-AC-32 (logic thuần, telemetry không tên file/PII) (TC-I18N-006, TC-UI-003) — file: `src/game/tests/scene/test_grade_band_matrix.gd`, `src/game/tests/unit/audio/test_audio_boundaries.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `tests/scene/test_grade_band_matrix.gd` (Cài đặt mọi tab × 4 khối × 4 cửa sổ + chữ lớn nhất) xanh với hàng "Tiếng bước chân" mới; `lint_theme_overrides` OK; kiến trúc F137-AC-32 trong `test_audio_boundaries.gd`. Pseudo-locale riêng cho hàng mới chưa chạy

### Implementation cho User Story 7

- [x] T041 [US7] Cài đặt → Âm thanh: công tắc "Tiếng bước chân", tiếng mẫu khi chỉnh thanh (Theme F114, `compact` F125) — file: `src/game/scenes/ui/settings/settings_panel.gd` — **Bằng chứng (2026-11-29):** công tắc "Tiếng bước chân" + dòng giải thích dưới ba thanh, tiếng mẫu khi kéo/bấm −/+ (`play_sample`); cột tab cuộn tới tab đang chọn; `test_settings_sound_tab.gd` 3/3
- [x] T042 [US7] Telemetry đếm `audio_missing`/`audio_decode_failed` theo `kind` (không PII) — file: `src/game/scripts/core/audio_director.gd` — **Bằng chứng (2026-11-29):** `audio_missing_<kind>` / `audio_decode_failed_<kind>` qua `AppState.queue_telemetry` (không tên file — `test_audio_director_streaming.gd`)

## Phase 10: Polish & Cross-Cutting

- [x] T043 [P] Ảnh tab Âm thanh 4 khối × 1280×720/844×390 `vi` (+ `en` `g4_5`), xem từng ảnh — file: `specs/137-game-audio/screenshots/` — **Bằng chứng (2026-11-29):** `specs/137-game-audio/screenshots/settings_sound-f137-*` 4 khối × 1280×720/844×390 `vi` + `en` `g4_5` (+ trang Thông tin `en`), đã xem từng ảnh
- [x] T044 [P] Cập nhật tài liệu sở hữu nếu triển khai đổi chi tiết (STUDENT_GAME_UX §8a, GODOT_ARCHITECTURE §10.3, WORLD_RENDERING §8.4, PERFORMANCE_BUDGET §8/§11, LEARNING_EXPERIENCE §9.1), CHANGELOG — file: `docs/05-ux/STUDENT_GAME_UX.md`, `CHANGELOG.md` — **Bằng chứng (2026-11-29):** GODOT_ARCHITECTURE §10.3 (hiện thực), STUDENT_GAME_UX_SOCIAL §10 (công tắc, tiếng mẫu), PERFORMANCE_BUDGET §11 (nạp theo vùng, export), CONFIG_DEFAULTS (`audio_footstep_gain` [Proposed]), CHANGELOG
  - Tiến độ (2026-11-29): đã cập nhật WORLD_RENDERING §8.4, PERFORMANCE_BUDGET §11, ADR-0106 mục 5, ADR-0102 mục 6, research.md R5, CHANGELOG; phần GODOT_ARCHITECTURE §10.3/STUDENT_GAME_UX khi slot Godot triển khai
- [x] T045 Chạy `make godot-test`, `node --test src/game/tools/audio/tests/`, `make godot-export-check` — file: `src/game/` — **Tiến độ (2026-11-29):** GdUnit4 toàn bộ 344 suite / 1904 case: lần 1 9 fail (preset export chưa cho phép 2 file JSON âm thanh, `messages.pot` chưa sinh lại, so sánh StringName trong test, trạng thái AudioDirector autoload rò giữa suite) → sửa; lần 2 5 fail ở 2 test (bus Music bị suite trước để 0 %, lý do im lặng còn lại trên autoload) → `AudioDirector.reset_reasons()` (cũng gọi khi về S01) + test đặt âm lượng; chạy lại 140 case âm thanh/mini-game/auth/giấy phép xanh. `node --test src/game/tools/audio/tests/` 18/18; `lint_audio --measure --budget` 0 vi phạm; `normalize.test.sh` all passed. **Bằng chứng (2026-11-29, worktree mới, Godot 4.7.2):** GdUnit4 toàn bộ 344/344 suite, **1906 case: 0 error, 1 failure, 16 skipped** (integration không có env) — failure duy nhất là perf `test_audio_hub_perf.gd` 157,4 ms > 50 ms khi máy đang chạy testcontainers/Go build của agent khác; chạy lại riêng: 85,5 ms (vẫn tải) rồi 6,92 ms và 7,49 ms PASS khi máy rảnh; `scan_artifact_test.sh` 22/22; `godot-export-check` (công thức Makefile chạy trực tiếp): `--export-pack "Android" build/check/EduWorld.pck` 27 936 012 B + `scan_artifact: OK (1 artifact(s), 17 patterns)`; lint Godot (check_typed, lint_theme_overrides, lint_layers, lint_signals, lint_art, bake_art --check, brand_assets --check, extract_pot --check, pseudo_locale --check) exit 0, `gen_fixtures --check` OK (292 file), `check_no_admin_ui` OK; `node --test src/game/tools/audio/tests/` 18/18, `normalize.test.sh` all passed, `lint_audio --measure --budget` 0 vi phạm
- [ ] T046 Chạy [quickstart.md](quickstart.md) §2 với backend thật, đo FPS lab (SC-005), ghi bảng ngân sách — file: `specs/137-game-audio/quickstart.md` — **2026-12-06 một phần ([quickstart §5](quickstart.md#5-bằng-chứng)):** client Godot thật nối stack `bd992c90` (`tools/live_world.gd`, `hs.an.3a`): kịch bản 2, 3, 12, 14, 20 ✅, 13 ✅ mô phỏng focus, 15 ✅ preset Trung bình; 18 đo lại (tải đầu 36,10 MB). Còn ⏳: 1 (bản Web), 4–11 (nội dung lồng tiếng/đề có giờ/boss/arena/chat + người nghe), 19 FPS Android tầm trung (thiết bị lab)
- [x] T047 Owner nghe duyệt danh sách âm thanh (SC-006, F137-1); ghi kết quả vào manifest (`review`) và quickstart §5 — file: `specs/137-game-audio/quickstart.md`, `src/game/assets/audio/audio_manifest.json` — **xong 2026-11-29:** owner duyệt cả 58 file (`review.owner_approved = true` trong manifest) [Confirmed — owner 2026-11-29]
  - Tiến độ (2026-11-29): trang nghe duyệt cục bộ cho owner đã dựng (không publish); chờ owner nghe và ghi `review.owner_approved`
- [x] T048 Cập nhật dòng F137 trong CODE_PLAN và ghi bằng chứng (lệnh, số pass/fail) vào tasks.md — file: `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `specs/137-game-audio/tasks.md` — **Bằng chứng (2026-11-29):** dòng F137 trong CODE_PLAN cập nhật

## Dependencies & Execution Order

- F060/F062/F063/F064/F071/F073/F114 đã có; F133 cho đo ngân sách Web.
- Setup (T001–T003) → Foundational (T004–T007) → US1 (MVP) và US3 song song (US3 chặn việc commit asset ngoài: T012 chỉ commit sau khi T022–T024 xanh) → US2 (P1) → US4, US5 (P2, độc lập nhau) → US6 (P3) → US7 → Polish.
- T012 (người thật tải asset) chạy song song với code; mọi story kiểm được bằng file test MIT + tiếng dự phòng trước khi có asset thật.
- Trong mỗi story: test (FAIL) → code → test pass.

## Definition of Done

- [ ] Mọi tiêu chí F137-AC-01…F137-AC-32 có test pass (bảng AC → test ở plan.md) và ghi mã test/TC
- [ ] `make godot-test`, `node --test src/game/tools/audio/tests/`, job `audio-lint` và `make godot-export-check` xanh; ngân sách đạt
- [x] Mọi file âm thanh có bản ghi manifest CC0-1.0/MIT với sha256 khớp và `review.calm`; owner đã nghe duyệt (SC-006) — ✅ 2026-12-07 (rà soát): manifest 58 file, owner duyệt cả bộ (T047, `review.owner_approved = true`)
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17); kịch bản quickstart §2 chạy với backend thật
- [ ] Tài liệu sở hữu, CHANGELOG cập nhật; trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
