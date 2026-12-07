# Quickstart: F071 — Thế giới: 8 vùng đất, zone, world map, cổng, mở khóa, mạch truyện, NPC và hội thoại

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F026, F070 (và F014, F062).
- Lệnh: `make up`, `make seed` (nạp `src/backend/modules/game/seed/world/*` qua `PublishGameContent`), `make run-core-api`, `make run-worker PROFILE=events` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản demo: `hs.an.3a`, `hs.chi.3b` (TH Demo A), `hs.em.4a` (TH Demo C, tenant `pgd-demo`), `hs.dung.7a` (THCS Demo B), `ad.truong.a`.
- Phát event thử (trước khi F072 xong) bằng `nats pub ew.evt.game.quest.completed "$(cat <fixture>)"` trong `nats-box` (`make tools`), fixture ở `src/backend/modules/game/tests/fixtures/events/` (envelope chuẩn EVENT_DESIGN §2).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `hs.an.3a` (level 1, Xu 0) `listWorldAreas` | 12 `area_id` của 8 vùng, tên vi/en; `learning_zone.math` mở; `quest_zone.discovery_ocean` khóa | F071-AC-01, F071-AC-02 |
| 2 | Tắt môn Lịch sử ở cài đặt TH Demo A rồi `listWorldAreas` | Không có `learning_zone.history` | F071-AC-03 |
| 3 | `getWorldManifest`; đổi tên vùng ở seed v2 rồi publish | Bundle có `sha256`; `manifest_version` tăng, ETag đổi, tên mới hiện ở lần vào màn sau | F071-AC-04, F071-AC-05 |
| 4 | `enterWorldArea("learning_zone.math")` + `startLevel` | `room_id`, `spawn_point_id`, `level_id`; level session ghim version | F071-AC-07, F071-AC-11 |
| 5 | `enterWorldArea("challenge_mountain")` | `403 AREA_LOCKED` + `missing_requirements` (0/2 chương) | F071-AC-08 |
| 6 | `hs.an.3a` và `hs.em.4a` cùng vào `main_hub` (khác trường) | `room_id` khác nhau | F071-AC-09 |
| 7 | Phát `quest.completed` main quest chương 0 (2 lần) | 1 dòng `world_area_unlocks`, 1 `world.area_unlocked`, WS `world.area.unlocked`; chương 1–4 `available` | F071-AC-14, F071-AC-15, F071-AC-22 |
| 8 | `getNpcDialogue("npc.mr_numbers")` cho khối 3 và khối 7 | Graph đúng khối, vi/en; NPC sai → 404 | F071-AC-17 |
| 9 | Phát `quest.completed` cho mọi main quest chương 1 | Chương 1 `completed`, `story.chapter_completed` một lần, chương 5 mở | F071-AC-21, F071-AC-23 |
| 10 | Trong `learning_zone.math`: `reportDiscovery` điểm hợp lệ, gọi lại, gọi từ `main_hub` | 200 + % tăng; `409 DISCOVERY_ALREADY_FOUND`; `422 STEP_PRECONDITION_FAILED` | F071-AC-24, F071-AC-25 |
| 11 | Token `ad.truong.a` gọi `listWorldAreas` | `403 GAME_ACCESS_STUDENT_ONLY` | F071-AC-06 |
| 12 | Godot DEV-WEB-MID (PC chạy bản Web — ADR-0101): cổng gió Main Hub → Vương quốc Số; mở World Map; tài khoản khối 3 dùng bảng chọn hình | Chuyển vùng trong ngân sách; bản đồ % đúng, vùng khóa có điều kiện; 1 chạm dịch chuyển | F071-AC-12, F071-AC-26, F071-AC-27 |
| 13 | Godot: nói chuyện Ông Số → action `open_minigame` → xong tổng kết | Mở activity, quay về cạnh NPC, không tự nối hoạt động | F071-AC-19, F071-AC-20 |
| 14 | CI: `make godot-test` (zone lint + benchmark headless) | 0 ID trùng, trong ngân sách cảnh | F071-AC-13 |

## 3. Lệnh test tự động

```bash
make test MOD=game
make test-integration MOD=game
make test-contract
make godot-test
```

## 4. Bằng chứng cần nộp

- Kết quả test (pass/fail), trace_id kịch bản 4, 7, 10; video chuyển vùng trên DEV-AND-MID1; báo cáo benchmark zone.

## 5. Bằng chứng

**2026-12-06 — stack compose (`http://localhost:9080/api/v1`, `core-api`/`worker` `bd992c90`), client Godot 4.7.2 thật nối stack** (Compatibility/OpenGL, cửa sổ 1280×720, `--audio-driver Dummy`). Driver TEST-ONLY `src/game/tools/live_world.gd` + `tools/lib/live_world_runner.gd` (R17): Boot → Splash → resume/đăng nhập → WorldRoot với autoload thật, in một dòng `LIVE_CHECK` mỗi kiểm tra, lưu ảnh cho người duyệt. Phiên lưu ngoài repo (`EDUWORLD_IT_SESSION_DIR`, đã xóa sau lượt chạy); đăng nhập mật khẩu: `hs.an.3a` 03:06:52, `hs.dung.7a` 03:29:37, `hs.em.4a` 03:39:16, `qlcm.truong.a` 03:38:19 và 03:52:42 UTC (portal); các lượt khác resume phiên. Lượt cuối của An: 39/39 kiểm tra đạt; Em 19/19.

| # | Kết quả | Bằng chứng |
|---|---|---|
| 1 | ✅ `listWorldAreas` 12 `area_id`: An (khối 3) `learning_zone.math` mở, `quest_zone.discovery_ocean`, `arena`, `challenge_mountain`, `learning_zone.history` khóa; Dung (khối 7) Lịch sử mở | trace `2842d87f1604bd9c9e309163f8f3a26d` (An), `d7227b5094b81ad83623de39edb4691a` (Dung) |
| 2 | ✅ (lượt 3, 2026-12-06 04:23–04:40 UTC, chỉ API): `ad.truong.a` `PATCH /schools/01a1fc6d-7d86-7a81-8dc3-2bb74a1700b2/settings` (merge-patch, `If-Match`) `enabled_subject_codes` = `["math","vietnamese","english","science"]` → Godot của `hs.an.3a`: `listWorldAreas` 11 vùng, không có `learning_zone.history`, 0 cổng Lịch sử ở `main_hub`, bản đồ thế giới không có ô Lịch sử; trả về `null` → 12 vùng, Lịch sử hiện lại, 1 cổng | req `26b42b33-92ea-4f62-b505-64112ede9f83` (tắt), trace `4dba22bd7f9a42f7552beb7a1a75f1bb` (11 vùng); req `b9be45f0-3234-4337-bc80-69eab47b75bb` (khôi phục), trace `229bd407948465e9c82f4c5e22fb2d3b` (12 vùng) |
| 3 | ✅ trừ ETag (lượt 3, 2026-12-06; ETag + `304` **đã sửa backend 2026-12-06**, test `TestWorldManifest`, chờ rebuild `core-api` rồi chạy lại): manifest v122, 11 bundle có `sha256` (trace `82bbe72ee8af9b245bd37a7602bfd7d3`); console game-admin: `gd.thietke` tạo v3 từ v2 của `learning_zone.math` (`c34c1aac-8ceb-484a-80e7-f8268f97d933`) tên "[E2E] Vương quốc Số" → `submit_review` → `cm.duyet` duyệt → `lo.vanhanh` publish (release `01a249a4-5174-7381-be0a-985d81fda1ea`) → manifest 122→123, Godot hiện "[E2E] Vương quốc Số" trên bản đồ; rollback về v2 (release `01a249a6-0049-74ef-a21d-2670591747dd`) → manifest 123→124, tên trở lại "Vương quốc Số". ❌ **backend: `getWorldManifest` không gửi header `ETag`** (handler chỉ `writeJSON`) — trái F071-AC-05, cần sửa backend + rebuild | trace `65e8e15ba9c98ce7e2c3e87ca85d12de` (v123), `2220c537e16a867ea06f0898e34db960` (v124) |
| 4 | ✅ `enterWorldArea("learning_zone.math")` → `room_id` `da0f1c44-…`, `spawn_point_id` `learning_zone.math.default`, `level_id` `…071204`; `startLevel` `201` ghim `level_version` 1, `manifest_version` 122, `content_versions`; kết thúc `abandoned` `200` | trace `0fe20efc4e4aad91a21e4784ee52afdb`, level session `01a24965-b845-7527-9c27-d8c4bed7d4a4` |
| 5 | ✅ `challenge_mountain` → `403 AREA_LOCKED`, `missing_requirements` `chapters_completed` 0/2 (vi/en) | trace `e7a32beccbebb76c5b687c5a24e61e43` |
| 6 | ✅ `main_hub`: An (TH Demo A) `f119f130-0de0-5d3d-8a2d-5323cc344b1b`, Em (TH Demo C, `pgd-demo`) `f980b496-c360-587e-a628-558be146046a`, Dung (THCS Demo B, cùng tenant với Em) `ec89b2cf-1b31-5ab0-83d3-d946dbd2de40` — ba room khác nhau | trace `897289af89b4522f7987cbb4284b0907`, `c7d2b6685378fa4ebb7b1a4a2a004d59`, `152c76a7ec67f885e34f7f0a7e1f2999` |
| 7, 9 | ⏳ không chạy: phát `quest.completed` giả bằng `nats-box` sẽ mở chương/vùng trên dữ liệu dùng chung của các agent khác — phủ bằng integration testcontainers (consumer, idempotency, `world_area_unlocks`) | — |
| 8 | ✅ `getNpcDialogue("npc.mr_numbers")`: An graph khối 1–5, Dung khối 6–9, nút đầu `greet`, vi/en; NPC không tồn tại → `404 NOT_FOUND` | trace `e9b7f4f733bd82d0b294b71f69d31a7f`, `9f8a471517938de5e44be74551875236`, `857f8ddde9982e8c93154128f1efba98` |
| 10 | ✅ đi bộ tới `discovery.math.old_well` (0,9 m) → `200`, % vùng 0 → 33,33; gọi lại → `409 DISCOVERY_ALREADY_FOUND`; gọi từ `main_hub` → `409 STEP_PRECONDITION_FAILED` (status theo registry, Clarification của spec); dịch chuyển tức thời thay vì đi bộ → `409` (server kiểm vị trí) | trace `32cf0b3a87e5bf66aa5678c14b29cdc7`, `e21356b0c483fd64dbaeb70c6f8368a1`, `b6b7ef73e4239f91e6e03c20514c7e86`; Em `502f290750392007d52718369664c438` |
| 11 | ✅ token portal `qlcm.truong.a` (`azp = eduworld-portal`) + `X-Tenant-Id` TH Demo A trên `listWorldAreas` và `getWorldManifest` → `403 GAME_ACCESS_STUDENT_ONLY` (thiếu header → `400 TENANT_HEADER_REQUIRED` trước); `ad.truong.a` đang được agent khác dùng nên thay bằng nhân sự khác cùng tenant | trace `0d9f584ed066683ba775d35ec757a416`, `8234e2ae6553485785c1c10dca38b116` |
| 12 | ✅ trên client desktop Compatibility (renderer của bản Web), chưa phải bản Web export: cổng gió Hub → Vương quốc Số 575–805 ms (< `area_transition_max` 5 s); An khối 3 thấy bảng chọn hình (8 ô vùng mở, không %), Dung khối 7 thấy danh sách có % và điều kiện ("Chưa mở: Hoàn thành chương Lời mời"); 1 chạm ô Quảng trường → về Hub 527 ms. ⏳ DEV-WEB-MID với bản Web export | `screenshots/live-world_map-1280x720-vi-g1_3.jpg`, `live-world_map-1280x720-vi-g6_7.jpg`, `live-math_zone_after_gate-1280x720-vi-g1_3.jpg` |
| 13 | ✅ phần client: Ông Số nói đúng graph khối; Dung chọn → `open_minigame` mở MiniGameHost, đóng → đứng cạnh NPC (0,00 m), không tự mở hoạt động khác. **Lỗi tìm thấy và đã sửa (client):** khi action của lựa chọn thất bại (`give_quest` `404`), hộp thoại vẫn đi tiếp sang nút sau và để lại nút lựa chọn cũ → nay dừng ở câu dự phòng "Việc này chưa làm được lúc này, em quay lại sau nhé.", không còn nút lựa chọn. **Lỗi seed (đã sửa ở seed 2026-12-06 — `seed/story` thêm 12 main quest `[DEV]` chương 1–6, Ông Số khối 6–9 giao `…071111`, khối 3 có lựa chọn `open_minigame` `…5a01`; `TestSeedReferencesResolve` đỏ → xanh, `TestStorySeedQuests`; chạy lại kịch bản 13 trên stack sau `make seed-game` với học sinh khối 3 — chờ):** `mr_numbers` khối 1–5 giao quest `0193a5f4-6c1e-7b2a-9d1f-000000071111` không có trong seed (chương 1 `main_quest_ids` 071111/071112 không có quest); khối 6–9 mở minigame `…071401` → `404` ("Không tìm thấy bài này.") | `live-npc_dialogue-1280x720-vi-g1_3.jpg`, `live-npc_fallback-1280x720-vi-g1_3.jpg`, `live-npc_activity_opened-1280x720-vi-g6_7.jpg`; minigame trace `0ed0ed76f9f9d0478750ca5de2e37086`. **Lượt 3 (2026-12-06, stack `7bb1282a` sau `make seed-game`, hs.an.3a khối 3, phiên refresh token):** ✅ — graph v2 có 3 lựa chọn ở `greet` (trace `d359e7c5328f61083da268cc1ec5230d`); "Mình giúp được!" → `give_quest` `…071111` `:accept` 200 (trace `eac172259b4ee8083652f7909786b30d`); "Chơi trò ghép thẻ bảng nhân!" → `startMiniGame` `…5a01` 201 (trace `ae35685ecf57bd2dd5bc1444b37b9a39`) + `getActivityAttempt` 200 (trace `e42f07692e07cdc96aa00be2880b2215`) → MiniGameHost `PLAYING` câu 1/3 "[DEV] Nối phép nhân với kết quả đúng", đóng → cạnh NPC 0,00 m, không tự nối. **2 lỗi client tìm thấy và đã sửa:** (1) lựa chọn khối 3 không bao giờ hiện — `DialogueBubble` đọc khối ở `player.grade_level` (không có) thay vì `student.grade_level` của PlayerBootstrap, và `DialogueRunner` so `3 in [3.0]` (`test_dialogue_bubble_grade`, `test_dialogue_runner` đỏ → xanh); (2) `startMiniGame` trả attempt không có câu hỏi, client không đọc `getActivityAttempt` nên 0 câu → nộp ngay "Kết thúc trò chơi, 0 điểm" (`minigame_start_test` đỏ → xanh) | `f071-13-npc_dialogue-live-hsan3a-1280x720-vi.jpg`, `f071-13-npc_activity_opened-live-hsan3a-1280x720-vi.jpg` (scratch, đã xem) |
| 14 | ✅ phần zone/world: GdUnit `res://tests/unit/world` + `tests/scene/npc` + `tests/scene/hud` + `tests/unit/quest` + `tests/scene/quest` 100/100 (19 suite) trên máy dev; `make godot-test` toàn bộ chưa chạy lại trong lượt này | `runs/gdunit_touched.log` (ngoài repo) |

**Lượt 4 — 2026-12-06 23:32–23:34 UTC, stack dựng lại ở `main` `2d6bb18e` (có bản sửa `c8b5af0f`), client Godot thật** (`live_world.gd --steps=f149,f071_etag,balance`, bước TEST-ONLY `step_f071_etag`; `hs.an.3a` đăng nhập mật khẩu 1 lần 23:32:09 UTC, phiên lưu ngoài repo đã xóa): kịch bản 3 phần ETag ✅ — `getWorldManifest` `200` + `ETag "w148-331db5f6c35a260b3924556f"` (manifest v148, trace `3c91100bb8dc82888e818ff5b0a17b84`); gọi lại với `If-None-Match` = ETag đó → **`304`**, cùng ETag (trace `6b13fd5e119cc082cce27a989ecd5418`); `If-None-Match` cũ → `200` (trace `7c2cbb2246cff3037c7cb18da89bf987`). F071-AC-05 đạt trên stack.

Còn lại cho T048: 7, 9 (event NATS) trên stack riêng có quyền quản trị; 12 trên bản Web export DEV-WEB-MID; video chuyển vùng trên DEV-AND-MID1 (kịch bản 13 đã chạy lại ✅ ở lượt 3; ETag ✅ ở lượt 4).
