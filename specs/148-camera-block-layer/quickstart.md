# Quickstart: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

> Kiểm lớp `camera_block`, tường biên vô hình, hình học thật chắn camera, ẩn avatar khi camera quá sát, zoom/góc nghiêng. Phần 1–3 không cần backend; phần 4 chạy thật với stack local.

## 1. Chuẩn bị

- Godot 4.7.2 (`.godot-version`), `make godot-import` (chạy `--import` hai lần ở worktree mới).
- Script: `npm ci --prefix scripts` (không junction `node_modules`).
- Máy có GPU cho bước chụp ảnh (không `--headless`); thư mục ảnh tạm ngoài repo, ảnh chọn lọc chép vào `specs/148-camera-block-layer/screenshots/`.
- Ảnh **trước** chụp bằng công cụ chụp mới trên scene/script chưa có F148 (task T017) với cùng lệnh ở §2 bước 6; số đo "trước" của chạy thật ở task T001.

## 2. Kịch bản kiểm tra

1. **Lớp và lint** (F148-AC-01, AC-02, AC-04): `godot --headless --path src/game -s res://tools/lint_physics_layers.gd` → 0 vi phạm; sửa thử một scene (đưa `BoundarySouthCollision` về `Static`, hoặc bỏ `collision_layer` của `Terrain`) → exit 1 chỉ rõ file/node; `make godot-test` — `test_lint_physics_layers.gd`.
2. **Tường biên không chắn camera** (F148-AC-02, AC-03): `make godot-test` — `test_camera_block.gd`: với 12 vùng, nhân vật sát mỗi cạnh tường biên (Hub: z = 27,1 ở lối mở x = 0 và đoạn có hàng rào x = −15), camera quay ra ngoài ở yaw ±30° → `get_hit_length` = `spring_length` (≤ 1 cm); nhân vật đi vào tường bằng `move_and_slide` → không qua mép.
3. **Hình học thật chắn camera, không vào tường** (F148-AC-05, AC-06): cùng suite — nhân vật sát mặt bắc nhà `HouseSouthWest` của Hub, camera quay về phía nhà → SpringArm co, camera ở phía nhân vật của tường; quét yaw 0…360° bước 15° quanh góc nhà → truy vấn cầu bán kính `camera_collision_margin` − 1 cm tại camera không chạm hình `camera_block`.
4. **Ẩn avatar khi camera quá sát** (F148-AC-07): cùng suite + `test_camera_rig.gd` — sát tường nhà, zoom 4 m, góc nghiêng −10° → avatar ẩn (mesh `SHADOWS_ONLY`, `BlobShadow` còn hiện); bước ra chỗ trống → hiện lại ngay khung sau; hàm `camera_touches_avatar` đúng ở trong/ngoài/sát biên hình bao.
5. **Không va nhân vật; zoom/góc nghiêng** (F148-AC-08…AC-10): `test_camera_block.gd` (chỗ trống, một `RemotePlayer` đứng giữa nhân vật và camera → độ dài thực = đã chọn), `test_camera_rig.gd` (zoom kẹp 4–8, mặc định 6; góc nghiêng kẹp −10°…−55°; góc ban đầu −20°), `test_character_defaults.gd` (so CONFIG_DEFAULTS).
6. **Ảnh trên màn thật** (F148-AC-11): với mỗi khối `g1_3`, `g6_7`, `g8_9`:

   ```bash
   godot --path src/game --rendering-method gl_compatibility --rendering-driver opengl3 \
     -s res://tools/capture_screens.gd -- --out=<dir ngoài repo> --tag=after \
     --screens=hub_edge_south,hub_edge_house --sizes=844x390,1280x720 --locales=vi-VN --band=<khối>
   ```

   Xem từng ảnh: mép nam — thấy nhân vật trọn vẹn từ sau lưng, cao hơn đầu, nhìn về Cây Tia Sáng (trước: màn hình đầy tóc/mặt trong đầu); sát nhà — không thấy mặt trong của tường hay của đầu, nhân vật hoặc hiện trọn hoặc ẩn (bóng còn); HUD điện thoại (844×390) không che nhân vật ở mép nam. Ghi kết quả vào bảng §4.
7. **Chạy thật với stack local** (F148-AC-12): stack compose đang chạy, phiên học sinh DEV như các lượt chạy thật trước:

   ```bash
   godot --path src/game --rendering-method gl_compatibility --rendering-driver opengl3 --audio-driver Dummy \
     --device-id=<uuid> -s res://tools/live_world.gd -- --env=local --user=<username> --out=<dir ngoài repo> \
     --steps=hub,f148
   ```

   `LIVE_CHECK f148 camera_behind_player` đạt ở spawn và mép nam (in độ dài đã chọn/thực, vật chắn `-`).

## 3. Lệnh test tự động

```bash
make godot-lint        # gồm lint_physics_layers.gd (mới) + lint_layers.gd (tầng kiến trúc) và các lint hiện có
make godot-test        # GdUnit4 toàn bộ, gồm test_camera_block.gd, test_camera_rig.gd, test_lint_physics_layers.gd
node src/game/tools/gen_greybox_zones.mjs --check
node src/game/tools/gen_playground.mjs --check
godot --headless --path src/game -s res://tools/world/bake_navmesh.gd -- --area=social_zone --check
```

## 4. Bằng chứng cần nộp

- Số test GdUnit4 (toàn bộ + các suite mới), kết quả lint, `--check` của generator/navmesh.
- Ảnh trước/sau `hub_edge_south-*`, `hub_edge_house-*` ở 844×390 và 1280×720 cho `g1_3`, `g6_7`, `g8_9`; bảng khối × cỡ × màn với nhận xét khi xem ảnh.
- Dòng `LIVE_CHECK` của bước `f148` (commit stack, độ dài SpringArm).

### 4.1. Kết quả lượt hiện thực 2026-12-06

| Kiểm | Lệnh | Kết quả |
|---|---|---|
| Test viết trước (đỏ trên code cũ) | GdUnit `test_character_defaults.gd`, `test_camera_rig.gd`, `test_lint_physics_layers.gd`, `test_camera_block.gd` | Đỏ: thiếu hằng camera, lint 80 vi phạm, 429 vị trí sát tường biên co SpringArm (mép nam Hub 0,41 / 6,00 m yaw 0°, 0,48 m ±30°) |
| Suite F148 | cùng bốn suite | Xanh: 5 + 9 + 8 + 3 test case, 0 lỗi |
| GdUnit4 toàn bộ | `-a res://tests` (389 suite) | 2152 test case, 0 lỗi, 2 fail, 33 skip, 117 orphan. Hai fail là test hiệu năng đo thời gian khi máy tải nặng (`test_boss_arena_budget` 3,574 > 3,15 ms, `test_chat_hub_perf` burst): chạy riêng → 2/2 xanh, 0 orphan. Orphan nằm ở `test_f110_band_matrix` 96, `test_f110_i18n_layout` 16, `test_window_close_button` 4, `test_social_actions` 1 (không suite nào chạm camera/vùng); hai suite sau chạy trên `main` chưa có F148 cũng ra đúng 4 + 1 orphan → có từ trước |
| Lint lớp vật lý | `lint_physics_layers.gd` | `OK (15 files)`; sửa thử → exit 1 chỉ rõ file:dòng (test) |
| Lint khác | `check_typed`, `lint_theme_overrides`, `lint_layers`, `lint_signals`, `lint_art`, `extract_pot --check`, `pseudo_locale --check`, `bake_art --check`, `brand_assets --check`, `gen_fixtures --check`, `check_no_admin_ui` | Tất cả exit 0 |
| Generator / navmesh | `gen_greybox_zones.mjs --check`, `gen_playground.mjs --check`, `bake_navmesh.gd -- --area=social_zone --check` | 12 vùng khớp; Playground khớp; navmesh không đổi |
| Tài liệu | `check-links`, `check-features`, `check-cross-features`, `check-mermaid`, `build-rtm --check` | 0 lỗi |
| Không chạy | `gdlint` (không cài trên máy), export Web + `check_web_export` | Để CI |

Ảnh ([screenshots/](screenshots/), Compatibility, `vi`, đã xem từng ảnh):

| Màn | Cỡ | `g1_3` | `g6_7` | `g8_9` | Nhận xét |
|---|---|---|---|---|---|
| `hub_edge_south` trước | 844×390, 740×360, 1280×720 | SpringArm 0,73–0,76 / 6,00 m | như `g1_3` | như `g1_3` | Màn hình đầy tóc/sau đầu nhân vật — lỗi chạy thật |
| `hub_edge_south` sau | 844×390, 740×360, 1280×720 | 6,00 / 6,00 m | như `g1_3` | như `g1_3` | Nhân vật trọn vẹn từ sau lưng, nhìn về Cây Tia Sáng; HUD điện thoại không che nhân vật; thân/tán cây trang trí ngoài hàng rào ở góc khung (không va chạm, camera không ở trong) |
| `hub_edge_house` trước | 844×390, 740×360, 1280×720 | 0,41 / 4,00 m | như `g1_3` | như `g1_3` | Nửa dưới màn hình là đỉnh đầu nhân vật |
| `hub_edge_house` sau | 844×390, 740×360, 1280×720 | 0,20 / 4,00 m, avatar ẩn | như `g1_3` | như `g1_3` | Camera ở phía nhân vật của tường, không thấy mặt trong tường/đầu; lần chụp đầu (hình bao chưa nới tới gốc camera) vẫn "đầy tóc" → sửa, chụp lại sạch |

Chạy thật `live_world.gd --steps=hub,f148` (F148-AC-12): **xanh** — 2026-12-06 11:51:50–11:52:30 UTC, client Godot 4.7.2 thật (Compatibility/OpenGL3 1280×720, `main` `5e829fac` + bước `step_f148`) nối stack local (`core-api`/`worker`/`realtime` dựng lại 11:24 UTC), `hs.an.3a` (`th-demo-a`, `g1_3`) vào lại bằng refresh token (đăng nhập mật khẩu duy nhất của lượt 11:47:58 UTC; phiên lưu ngoài repo, đã xóa sau lượt). 7/7 `LIVE_CHECK ok`:

```text
LIVE_CHECK ok hub.in_world main_hub
LIVE_CHECK ok f148.in_hub main_hub
LIVE_CHECK ok f148.camera_behind_player spawn , player (0.0, 0.000061, 9.0), spring 6.00/6.00, camera→head 6.07 m, blocker -
LIVE_CHECK ok f148.at_south_edge player (0.0, 0.000061, 26.41669), 0.38 m left
LIVE_CHECK ok f148.camera_behind_player spawn , player (0.0, 0.000061, 26.41669), spring 6.00/6.00, camera→head 6.07 m, blocker -
```

Ở mép nam Hub (còn 0,38 m tới tường biên vô hình) SpringArm giữ đủ 6,00/6,00 m (trước F148: ≈ 0,36 m, camera trong đầu nhân vật); ảnh `screenshots/live-f148-01-spawn.jpg`, `screenshots/live-f148-02-south_edge.jpg` (đã xem: nhân vật trọn vẹn từ sau lưng, nhìn về Cây Tia Sáng).
