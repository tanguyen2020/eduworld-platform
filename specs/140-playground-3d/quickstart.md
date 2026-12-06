# Quickstart: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F138 (pipeline Blender, manifest, `lint_models.mjs`, clip `sit`), F094 (Vườn Bạn Bè), F071 (điểm neo), F133 (export, size-check).
- Máy dựng asset: Blender 4.5 LTS; Node 20+ (`npm ci --prefix scripts` trong worktree). Pack CC0 tải theo [research.md](research.md) vào thư mục tạm mới ngoài repo; không mở `.blend` của Quaternius.
- Tích hợp: Godot editor 4.x của repo (bake `LightmapGI` cần GPU); backend local (`make up`, `make seed`, `make up-app`), tài khoản `hs.an.3a` + một bạn trong party.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `make godot-models-build SRC=<thư mục pack> TARGET=playground` | Đủ `.glb` theo công thức, log số tam giác/LOD/collision | F140-AC-08, F140-AC-09 |
| 2 | `node --test src/game/tools/blender/tests/` + `lint_models.mjs` | Pass; mô-đun hàng rào/lối đi khớp lưới ± 1 mm | F140-AC-08, F140-AC-10, F140-AC-11 |
| 3 | `make godot-models-previews TARGET=playground` | Contact sheet từng model + ảnh/MP4 toàn cảnh bố cục | F140-AC-02, F140-AC-14 |
| 4 | (Tích hợp) Vào Vườn Bạn Bè, đi qua cổng vòm vào sân chơi | Đủ các khu; không vật chắn spawn/cổng gió/Chú Ong/hạt giống | F140-AC-01, F140-AC-02 |
| 5 | (Tích hợp) Chạy vòng quanh mọi thiết bị, tap-to-move vào góc sân | Không kẹt, không góc chết, camera không bị hàng rào chắn | F140-AC-03, F140-AC-04 |
| 6 | (Tích hợp) Ngồi lên ghế, ghế picnic, xích đu | Ngồi cục bộ bằng clip `sit`, không lời gọi server | F140-AC-06 |
| 7 | (Tích hợp) `test_playground_walkable.gd` (lưới 1 m, bot 10 phút, 40 nhân vật) | Pass | F140-AC-03, F140-AC-05 |
| 8 | (Tích hợp) Bake `LightmapGI`, mở trên Android (Mobile) và Web (Compatibility) | Bóng tĩnh mềm, bóng nhân vật (Android) / blob shadow (Web), sương nhẹ, parity đạt | F140-AC-12 |
| 9 | (Tích hợp) Preset Thấp → Cao | Mật độ cây/hoa và tầm nhìn theo preset, MultiMesh cho vật lặp | F140-AC-13 |
| 10 | (Tích hợp) `ZoneBenchmark --area=social_zone` Mobile + Compatibility; thiết bị lab | ≤ `scene_budget_zone`, ≥ 30 FPS | F140-AC-15 |
| 11 | (Tích hợp) Export, `check-build-size.mjs` gói `social_zone` | ≤ 40 MB nén | F140-AC-16 |
| 12 | `gen_greybox_zones.mjs --check`, `zone_lint.gd` | Sạch | F140-AC-01, F140-AC-07 |

## 3. Lệnh test tự động

```bash
node --test src/game/tools/blender/tests/          # lint, mô-đun, asset thật
node src/game/tools/blender/lint_models.mjs        # lint repo (CI)
node src/game/tools/gen_greybox_zones.mjs --check  # điểm neo F071
make godot-test                                     # GdUnit4 (tích hợp): đi lại, seat, parity
make godot-export-check                             # export + ngân sách gói vùng
```

## 4. Bằng chứng cần nộp

- Log dựng, `node --test`, `lint_models.mjs`; ảnh/MP4 trong `screenshots/` (agent đã xem, owner duyệt); khi tích hợp: GdUnit4 (đi lại, seat), ảnh hai renderer, bảng benchmark, size-check gói vùng.

## 5. Bằng chứng tích hợp Godot (2026-12-03, T019–T028)

- Lệnh dựng lại scene/dữ liệu: `node src/game/tools/gen_playground.mjs` (sinh `Playground.tscn`; `--check` trong cổng), `godot --headless --path src/game -s res://tools/world/bake_navmesh.gd` (navmesh; `-- --check`), lightmap: mở `social_zone/Zone.tscn` trong editor → chọn `LightmapGI` → Bake Lightmaps (Godot 4.7 không có API bake headless; bake lại khi đổi `Playground.tscn`, `zone_social_art.gd` hay ánh sáng zone).
- GdUnit4: `test_playground_walkable.gd` 8/8, `test_renderer_parity_social.gd` 5/5 (SSIM 0,903), `test_zone_art_pass_4.gd` 8/8, `test_zone_benchmark.gd` pass; node: `tools/blender/tests/` 54/54, `scripts/godot/tests/` 58/58.
- Benchmark và dung lượng: [PERFORMANCE_BUDGET §8](../../docs/08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) ("Số đo sân chơi trong Godot").
- Ảnh trong game: `screenshots/pg_{overview,gate,child_eye}-ingame-*`, `pg_parity-ingame-*`, trước F140 `pg_overview-ingame-before-f094-*`; chụp lại bằng `godot --path src/game --rendering-method mobile -s res://tools/capture_zone.gd -- --area=social_zone --out=<dir> --shots=pg_overview,pg_gate,pg_child_eye --kids=8 --kit=code --size=1280x720` (`--playground=off` cho ảnh trước).
- 2026-12-03: owner duyệt (T018, T030) [Confirmed — owner delegated approval 2026-12-03] — bản phát hành vẽ sân chơi; ảnh ở cổng phát hành: thêm `--gate=release` (`pg_*-ingame-release-*`). Bot 10 phút + tap-to-move: `test_playground_walkable.gd` 10/10 (suite thường, bot chạy bằng bước vật lý nên ~15 s máy). Kiểm cổng phát hành: `test_release_adoption.gd`.
- Còn mở: kịch bản §2 với backend thật và FPS thiết bị lab (đo trong xác minh local F132/F133).

## 6. Quickstart §2 với backend thật (2026-12-06, T029)

Stack compose `bd992c90`, client Godot 4.7.2 thật nối stack (desktop Compatibility 1280×720, driver TEST-ONLY `src/game/tools/live_world.gd`, `hs.an.3a` resume phiên lưu ngoài repo):

- **Kịch bản 4 ✅** World map → Vườn Bạn Bè (`social_zone`) 2,1–2,4 s; có `Playground`; spawn không bị vật chắn (`screenshots/live-social_zone_spawn-1280x720-vi-g1_3.jpg`).
- **Kịch bản 5 ✅ một phần** chạy chéo 240 khung từ spawn vào sân: đi được 16,3 m, không kẹt (`live-walked_into_the_playground-1280x720-vi-g1_3.jpg`); ⏳ tap-to-move vào góc sân trên thiết bị (bot 10 phút đã có ở `test_playground_walkable.gd`).
- **Kịch bản 6 ✅** `playground.bench_east.0`, `playground.picnic.0`, `playground.swing.0`: `seated = true`, clip `sit`, **0 request** trong lúc ngồi.
- **Kịch bản 11 ✅** `check-build-size.mjs --web` 2026-12-06: gói `social_zone` 1,53 MB ≤ 40 MB.
- **⏳ còn lại:** 8 (parity Android Mobile), 10 (FPS thiết bị lab ≥ 30), 9 trên thiết bị.
