# Quickstart: F110 — Godot — màn boss co-op, thẻ dữ kiện bước `interdependent`, danh sách bạn bè

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F095, F101, F102, F103 (cho nghiệm thu Done; trước đó dùng profile `mock` của F060, nhãn MOCK), F063, F069, F072, F092.
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) §6); hai instance Godot `-- --env=local --device-id=<khác nhau>`.
- Tài khoản demo (mật khẩu seed): `hs.an.3a` (A), `hs.binh.3a` (B) cùng khối 3 cùng trường; `hs.chi.3b` (C, cùng khối 3 cùng trường, chưa là bạn); `hs.dung.7a` (D, khác tenant); `ad.truong.a` (nhân sự).
- Dữ liệu seed module game (dữ liệu tổng hợp `[DEV]`, R17 — [seed README](../../src/backend/modules/game/seed/README.md#console-f110-f111)): `make seed-content` (quiz + 2 thẻ dữ kiện) → `make seed-game-content` (boss khối 3 "[DEV] Hộ Vệ Đèn Lồng" `party_optional` hai hiệp, quest co-op `collective_count` có một bước `interdependent` 2 vai) (cũng gán boss cho `th-demo-a` qua `/admin/tenant-assignments` từ F145; trước F145 việc này do `make seed-game`).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | A chạm cổng boss, bấm "Chơi một mình" | `BossArena` tải; boss chỉ-party chỉ có nút "Rủ bạn" | F110-AC-01 |
| 2 | A tạo party với B (F102), chọn boss, cả hai Ready, Bắt đầu | Cả hai vào `BossArena`, `PartyReadyList` đổi ✓ | F110-AC-02 |
| 3 | Phase 1 bắt đầu | Năng lượng có %, phase 1/2, đồng hồ khớp server; mỗi người câu hỏi riêng | F110-AC-03, F110-AC-04 |
| 4 | A trả lời đúng, B trả lời sai | A thấy tia sáng, B thấy boss "phản đòn" + giải thích; màn A không biết B sai; năng lượng giảm trên cả hai ≤ 1 s | F110-AC-05, F110-AC-06 |
| 5 | Để hết giờ phase 1 | Băng "Thử lại hiệp này với câu hỏi mới", tiến độ phase trước giữ | F110-AC-07 |
| 6 | Ngắt mạng B 30 s rồi bật lại; sau đó B đăng nhập trên thiết bị thứ ba | Màn A: B mờ + nhãn; B về đúng phase và câu đang mở | F110-AC-09 |
| 7 | Hạ boss | "Hạ {boss}!" + phần thưởng của chính mình; quay về lobby khi phiên kết thúc; level-up (nếu có) hiện sau kết quả | F110-AC-08 |
| 8 | Trận khác: B bấm Rời, xác nhận | B về lobby; A tiếp tục | F110-AC-10 |
| 9 | Benchmark `BossArenaBenchmark` trên Android tầm trung | ≥ 30 FPS preset Trung bình | F110-AC-11 |
| 10 | A, B nhận quest co-op từ lobby, A làm 12 câu, B 3 câu | Thanh chung 75%; B thấy chưa đạt đóng góp; A không thấy số câu của B | F110-AC-12, F110-AC-13 |
| 11 | Bước `interdependent` bắt đầu | A thấy vai + thẻ của A, chỉ thấy tên vai của B; A chia sẻ → thẻ hiện ở B ≤ 1 s | F110-AC-14, F110-AC-15, F110-AC-16 |
| 12 | Mỗi người bấm "Trả lời câu cuối" | Hai activity riêng | F110-AC-17 |
| 13 | Ngắt mạng B quá grace | A nhận toast "Em giữ thêm vai…", thẻ đã chia sẻ còn | F110-AC-18 |
| 14 | A bấm `F` | Danh sách bạn có B online (biểu tượng + chữ), không tên thật/trường/khối, không nhóm "bạn cùng lớp" | F110-AC-19, F110-AC-20 |
| 15 | A tạo mã bạn bè; C nhập mã chữ thường | Ô tự viết hoa; lời mời tạo; A thấy ở tab Lời mời; C từ chối → A vẫn thấy "Đang chờ" | F110-AC-21, F110-AC-23 |
| 16 | A bấm "Kết bạn" trên D (qua mock — khác tenant) | Thông điệp "Em chỉ kết bạn được với bạn cùng trường" hoặc lỗi chung, không lộ thông tin D | F110-AC-22 |
| 17 | A mở hồ sơ B: Mời party, Tắt tiếng, Chặn | ≤ 2 chạm mỗi thao tác; sau chặn B biến khỏi danh sách; tab Đã chặn có B, bỏ chặn được | F110-AC-24, F110-AC-25 |
| 18 | A bật "Ẩn trạng thái" | B thấy A offline | F110-AC-26 |
| 19 | Đổi `vi`↔`en`, pseudo-locale `xx`, `lint_theme_overrides.gd` | Không cắt chữ; 0 override; trạng thái có chữ | F110-AC-27, F110-AC-28 |
| 20 | Đăng xuất A; takeover; `ad.truong.a` đăng nhập game | Store xóa, không file `user://`; nhân sự bị chặn `GAME_ACCESS_STUDENT_ONLY` | F110-AC-29, F110-AC-30 |

## 3. Lệnh test tự động

```bash
make godot-test          # GdUnit4 unit + scene + contract + integration headless (2 client)
make godot-export-check
make design-tokens-check
```

## 4. Bằng chứng cần nộp

- Kết quả `make godot-test` (pass/fail), video kịch bản 3–7 và 11–13 trên hai thiết bị, ảnh `FriendsScreen`/`BossHud` ở `vi`/`en`, PC/mobile, số đo FPS kịch bản 9.

## 5. Bằng chứng 2026-11-28 (phần Godot client)

Chạy trên máy local, Godot 4.7.2 (headless cho GdUnit4, Compatibility/OpenGL cho ảnh), FakeHttp + FakeWebSocketPeer + fixture contract (TEST-ONLY, AGENTS R17) — **chưa** chạy với backend thật. GdUnit4 toàn bộ: 1571 test, 1548 pass, 16 skip; 13 lỗi chỉ ở `test_manifest_verifier`/`test_prefetch_scheduler` (F133, có sẵn trên `origin/main`). Lint Godot (check_typed, theme, layers, signals, art, bake_art, brand_assets, extract_pot, pseudo_locale, gen_fixtures, check_no_admin_ui) xanh.

| Tiêu chí | Test (pass) |
|---|---|
| F110-AC-01, AC-10 | `tests/unit/boss/test_boss_client.gd` (7) |
| F110-AC-02, AC-03, AC-09 | `tests/unit/boss/test_boss_store.gd` (7) |
| F110-AC-04, AC-05 | `tests/scene/test_question_panel_host.gd` (5) |
| F110-AC-02, AC-03, AC-06, AC-07 | `tests/scene/test_boss_hud.gd` (6) |
| F110-AC-08 | `tests/scene/test_boss_result.gd` (4) |
| F110-AC-11 (CI guard) | `tests/perf/test_boss_arena_budget.gd` (1) — FPS lab chưa đo |
| F110-AC-12, AC-13 | `tests/scene/test_party_progress_strip.gd` (4) |
| F110-AC-14, AC-15, AC-16 | `tests/unit/quest/test_coop_quest_service.gd` (6) |
| F110-AC-14, AC-16, AC-17, AC-18 | `tests/scene/test_interdependent_panel.gd` (8) |
| F110-AC-19, AC-20, AC-21 | `tests/unit/social/test_social_service.gd` (5) |
| F110-AC-22, AC-24, AC-25 | `tests/unit/social/test_social_actions.gd` (7) |
| F110-AC-23 | `tests/scene/test_friend_code_widget.gd` (3) |
| F110-AC-19, AC-24, AC-26 | `tests/scene/test_friends_screen.gd` (8) |
| F110-AC-27 | `tests/scene/test_f110_i18n_layout.gd` (3) |
| F110-AC-28 | `tests/scene/test_f110_theme.gd` (3), `tests/scene/test_f110_band_matrix.gd` (4: 19 màn × 4 khối × 4 cửa sổ, probe vật lý 12/40 CSS px), `tests/scene/ui/test_window_close_button.gd` (thêm friends, boss_info, coop_step) |
| F110-AC-02, AC-05, AC-06, AC-09, AC-16, AC-27, AC-28 (polish điện thoại) | `tests/scene/test_f110_compact_polish.gd` (8: thẻ thành viên gọn, câu yêu cầu chỉ ở nhóm, dải phản hồi, "Hiệp", tab bước `interdependent`, ma trận tiếng Anh 844×390/740×360) + `F110Matrix.answers_cut`/kiểm thẻ vai trong `test_f110_band_matrix.gd` |
| F110-AC-29 | `tests/unit/test_f110_privacy_arch.gd` (5) |
| F110-AC-30 | `tests/unit/test_f110_auth_errors.gd` (4) |
| Contract | `tests/contract/test_f110_fixtures.gd` (5) |

Ảnh review (`screenshots/`, 75 ảnh): mọi màn F110 ở 1280×720, 844×390, 740×360, `vi`, `g1_3`; mẫu `en` ở 1280×720 và 844×390 (`friends`, `friends_find`, `boss_info`, `boss_question`, `boss_result_time_up`, `coop_step`). Lệnh: `godot --path src/game --rendering-method gl_compatibility --rendering-driver opengl3 -s res://tools/capture_screens.gd -- --out=<dir> --screens=f110_… --sizes=1280x720,844x390,740x360 --locales=vi-VN --band=g1_3`.

Ảnh polish điện thoại 2026-11-28 (`screenshots/*-polish-*`, 78 ảnh): 19 màn (trừ `hub_coop`, `game_menu` — không đổi) ở 1280×720, 844×390, 740×360 `vi` `g1_3` + mẫu `en` (`boss_question`, `boss_wrong`, `boss_result_time_up`, `boss_info`, `coop_step`, `friends`, `friends_find`) ở cả ba cỡ; Compatibility/OpenGL. Ảnh `-after-` cũ giữ để so sánh.

Còn chờ: kịch bản §2 với backend thật và hai thiết bị (T035, T037), số đo FPS kịch bản 9 (SC-004).

## 6. Chạy thật hai client (T035, 2026-12-05)

Stack compose local (core-api `be510a68`, `EW_REALTIME_PUBLIC_URL = ws://localhost:9080/realtime/v1`), Godot 4.7.2 headless, `LiveBackend` dùng lại phiên đã lưu (`EDUWORLD_IT_SESSION_DIR`); không dùng `hs.an.3a`.

**Bạn bè — `tests/integration/test_friends_headless.gd`** (A `hs.binh.3a`, B `hs.chi.3b` — bạn của A, C `hs.nam.2` — cùng trường, chưa là bạn, D `hs.dung.7a` — tenant khác): 1 case, 0 failure (4 s 849 ms).

| Kịch bản §2 | Bước chạy thật | Kết quả |
|---|---|---|
| #14 | `listFriends` của A có B `online` (presence server, trace `67969b06307de47b4f2be076162d38ee`); payload chỉ nickname + avatar, không tên thật/trường/khối (R16), không nhóm theo lớp | ✓ |
| #15 | A tạo mã (`createFriendCode` `201`, trace `6b0855551942b1f7ba19b727f567004f`); C nhập chữ thường → chuẩn hóa, `redeemFriendCode` `201` (trace `0e0801273ccfdd7cf92dffe665da4d08`); A thấy ở lời mời đến và từ chối (`204`, trace `ef9b97fc01cceb5992ebc52df0b7d9f7`); lời mời đi của C không bao giờ hiện "bị từ chối" | ✓ |
| #16 | A gửi lời mời tới D (tenant khác) → `404 NOT_FOUND` (trace `13cc7d9f49efba6b050964bda759a6cd`), không trả gì về D | ✓ |
| #17 (một phần) | A tắt tiếng B → B trong `listMutes`; bỏ tắt tiếng → hết (trace `ac1311d8c48b5243e74caf72e4e9e34f`, `6342d1b541b91ba1b3640343278f051e`); đường chặn chạy trong test chat F119 ([F119 quickstart §5.5](../119-godot-chat-ui/quickstart.md#55-chạy-lại-hai-client-t032-2026-12-05)) | ✓ |
| #18 | A ẩn trạng thái (`presence.status.set hidden`) → `presence.friend.updated` của B thấy A offline; bật lại | ✓ |

**Boss party — chạy lại sau khi có seed (2026-12-05, 02:51 UTC)** — `make seed-game-content` publish boss "[DEV] Hộ Vệ Đèn Lồng" (`math.boss.dev_lantern_guardian`, `party_optional`, 2 hiệp, khối 3), quest co-op `math.g3.dev_lantern_coop`, lễ hội DEV; `cmd/seed` gán boss cho `th-demo-a` (`infra.tenant_resource_assignments`, `resource_type = boss`). `test_boss_party_headless.gd` (A `hs.chi.3b`, B `hs.binh.3a`): **pass 1/1 (8 s 422 ms)** — `listEligibleActivities` có `boss:true` (mọi thành viên đủ điều kiện); encounter `01a2441c-024d-7ac6-b24e-54e101f86999` phase 0/2, năng lượng 100 %; mỗi người một câu riêng, payload câu không có answer key/feedback/scoring rule (R6); câu đầu của A được chấm đúng và tính (`counted`), cả hai thấy `state_version` mới sau 181 ms; B rời → về lobby, A vẫn ở encounter; giải tán sạch. Lượt đầu (02:46) fail đúng chỗ test sai: test gửi đáp án bất kỳ ngay lập tức nên server không tính (đoán nhanh dưới `rapid_guess_min_response_ms` hoặc sai) và — đúng thiết kế, không lộ ai trả lời sai (F110-AC-06) — không phát trạng thái mới; test nay chờ quá thời gian đoán nhanh và trả lời như người chơi (tính từ đề của quiz DEV) tới khi một câu được tính. Phủ #2, #3, #4 (phần A đúng → cả hai thấy trạng thái mới), #8. Quest co-op (#10–#13) chưa chạy thật: chưa có test headless co-op. Seed: quest co-op đã gán `th-demo-a` (lần gán đầu `503` vì hai lần dựng manifest đua `manifest_version` — đã sửa trong code, có hiệu lực khi build lại core-api; chạy lại `make seed-game-content` 2026-12-05 17:45 UTC gán xong); hai thẻ dữ kiện platform đã publish nhưng **chưa gán được**: CHECK `tra_resource_type_ck` của learning không có `learning_material` (`409 CONFLICT`) — sửa bằng migration `20270203000044_f110_learning_material_assignment`, cần `make migrate-learning` trên stack rồi chạy lại `make seed-content`.

**Thẻ dữ kiện trên stack (2026-12-06, 00:59 UTC, owner đồng ý áp migration local)** — service `migrate --all` áp `20270203000044_f110_learning_material_assignment` cho `eduworld_learning` (1 migration, 2 câu lệnh; module khác không có gì mới); `core-api` dựng lại từ `3014bce7` (có bản sửa đua manifest `LockSeries`); `go run ./modules/learning/cmd/seed-content` xong, `infra.tenant_resource_assignments` có 6 dòng `learning_material` (2 thẻ "[DEV] Thẻ dữ kiện …" × `th-demo-a`, `pgd-demo`, `common`); `go run ./modules/game/cmd/seed-content` chạy lại idempotent (`items=6 refs=9 assignments=4`, không tạo mới). Còn: T035 (test headless quest co-op).

Lần chạy trước (02:2x): **bị chặn bởi seed** — tạo/mời/chấp nhận party pass (party `01a243b5-d251-70b6-b072-0e21791934d7`, trace tạo `c85bd8746cb0dcae01daf85ee64cd3ff`), nhưng `listEligibleActivities` (trace `f590ec5c32c264ceb1b91e80f1c8f388`) chỉ trả 12 mục `explore`, không có boss: seed module game (`make seed-game`, `make seed-game-content`) chưa có boss khối 3 hai phase (`solo` + `party`) như §1 yêu cầu, cũng chưa có quest co-op `collective_count` có bước `interdependent`. Test dừng sạch (giải tán party, kết thúc hai phiên). #2–#8, #10–#13 phần chạy thật còn chờ seed boss/co-op.

**Quest co-op bước `interdependent` — `tests/integration/test_coop_quest_headless.gd` (2026-12-06, 23:33–00:05 UTC)** — stack compose local (`core-api` `3014bce7`, migration learning `20270203000044`, seed DEV `seed/console`), Godot 4.7.2, A `hs.chi.3b` (leader), B `hs.binh.3a`, phiên lưu `EDUWORLD_IT_SESSION_DIR`. Năm lượt chạy (4 headless, 1 có renderer để chụp ảnh); lượt cuối mỗi loại: mọi bước chạy hết, **còn 1 khẳng định đỏ** (nickname người giữ vai, xem dưới) — T035 giữ `[ ]` tới khi build lại `core-api`.

| Kịch bản §2 | Bước chạy thật | Kết quả |
|---|---|---|
| #10 (F110-AC-12, AC-13; TC-PTY-007, TC-PTY-010) | `listEligibleActivities` có `quest:math.g3.dev_lantern_coop:true`; A chọn, cả hai Ready, Bắt đầu → hai `party.session.started`; mỗi người làm attempt **của mình** (`startQuestActivity` → `ActivityHost` tải đúng attempt mode `quest`) tới khi nhóm đủ 20 câu đúng: 7 attempt (A 12, B 9 câu đúng), bước `count` hoàn thành cho cả hai; mọi `party_progress` chỉ có `step_id`/`collective_progress`/`my_contribution_met`/`shared_completed`, không chứa id hay số liệu của bạn; cuối cùng `collective_progress` 1,0, `my_contribution_met` đúng ở cả hai | ✓ |
| #11 (F110-AC-14, AC-15, AC-16) | `quest.roles.assigned` (auto): A `lantern_counter`, B `string_keeper`; mỗi client chỉ đọc được thẻ có render của vai mình (vai kia chỉ có tên — `QuestStepClue` không `content`), không có answer key; leader đổi vai (`assignQuestStepRoles` `200`) → hai client theo server, thẻ đi theo vai, không toast "Em giữ thêm vai"; B (không phải leader) đổi vai → `403 PARTY_NOT_LEADER` + câu thân thiện `ui.error.PARTY_NOT_LEADER`; A chia sẻ khi phản hồi đầu bị mất → client gửi lại **cùng** `Idempotency-Key` (2 request, 1 khóa), B nhận `quest.clue.shared` **đúng một lần** (chờ thêm 3 s) và thẻ lên bảng chung của B 526–569 ms (headless) / 869 ms (có renderer) sau tin nhắn; B chia sẻ lại → cả hai bảng có 2 thẻ | ✓ trừ nickname |
| #12 (F110-AC-17) | Mỗi người bấm "Trả lời câu cuối" → attempt riêng; B đọc attempt của A → `404 ATTEMPT_NOT_FOUND`; bước `puzzle` và quest `completed` cho cả hai; không thẻ nào trong `user://` | ✓ |
| F110-AC-14 (nickname) | Màn bước của mỗi người hiện vai của bạn **không có nickname**: `quest.roles.assigned` gửi `nickname` rỗng | ✓ (2026-12-06 00:44 UTC, `core-api` + `worker` `da5fef14`) — trước đó ✗: `quest.roles.assigned` gửi `nickname` rỗng, sửa ở `0ecd5d20` |

**Chạy lại sau khi build (2026-12-06, 00:44–00:46 UTC):** `core-api` và `worker` dựng lại từ `da5fef14` — bước `interdependent` được bật bởi consumer `game.party_quest_on_step_completed` chạy trong **worker**, nên chỉ build lại `core-api` (lượt 00:18 UTC) vẫn đỏ đúng 2 khẳng định nickname; sau khi build lại `worker`: `test_coop_quest_headless.gd` **PASSED 1/1 (51 s)**, cả hai client resume phiên lưu (không đăng nhập mật khẩu), B thấy thẻ của A 582 ms sau `quest.clue.shared`, quest `completed` cho cả hai.

Lỗi lộ ra khi chạy thật và đã sửa (test đỏ → xanh): (1) `ActivityHost` mở từ quest tạo attempt luyện tập mới thay vì tải attempt quest (`LearningService.start_request` ưu tiên `attempt_id`); (2) thân thẻ dữ kiện rỗng — client không đọc `content.blocks` của block `rich_text`; (3) leader đổi vai bị báo "Em giữ thêm vai"; (4) backend đọc nickname sau commit (không còn transaction) nên `quest.roles.assigned` mất nickname — `TestInterdependentStep` đỏ với code cũ, xanh với bản sửa. Ảnh màn bước thật của hai client: `screenshots/f110_coop_step-live-{a,b}-{1280x720,844x390}.png` (thẻ có dữ kiện, bảng chung 2 thẻ, nút lớn, không chồng chữ; danh sách "Cả nhóm" cuộn xuống). Boss party chạy lại cùng phiên 2026-12-06 00:05 UTC: pass 1/1.
