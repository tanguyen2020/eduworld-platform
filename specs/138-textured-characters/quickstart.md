# Quickstart: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F068 (rig, clip, mặt sinh bằng code), F070 (`AvatarBuilder`, S02, Tủ đồ), F096/F137 (trang Giấy phép), F133 (export, `check-build-size.mjs`).
- Máy dựng asset: Blender 4.5 LTS (`blender --version` → `4.5.x LTS`); Node 20+ (`npm ci --prefix scripts` trong worktree).
- Pack: tải Kenney "Mini Characters" từ trang [research.md](research.md) vào một **thư mục tạm mới ngoài repo**, giải nén ở đó; đối chiếu `pack_sha256` của manifest. Không mở file nào trong pack bằng tay; không mở `.blend`.
- Tích hợp: Godot 4.x của repo, chạy `res://scenes/bootstrap/bootstrap.tscn` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); backend local cho S02/Tủ đồ (`make up`, `make seed`, `make up-app`), tài khoản `hs.an.3a`, `hs.dung.7a`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `make godot-models-build SRC=<thư mục pack>` | Đủ `.glb` + atlas theo bảng tên; log in số tam giác/xương/material; không mở `.blend` | F138-AC-01, F138-AC-02 |
| 2 | Chạy lại lệnh 1 | Mọi file trùng sha256 với lần trước | F138-AC-01 |
| 3 | `node --test src/game/tools/blender/tests/` | Pass toàn bộ (lint, parser, asset thật) | F138-AC-03…AC-05, AC-08…AC-11, AC-13…AC-16 |
| 4 | `node src/game/tools/blender/lint_models.mjs` | 0 vi phạm; in tổ hợp avatar nặng nhất theo LOD | F138-AC-09, F138-AC-10 |
| 5 | Sửa một byte của `chr_hair_bob_a.glb`, chạy lint | Exit 1, báo sha256 lệch đúng file | F138-AC-09 |
| 6 | `make godot-models-previews` rồi xem `specs/138-textured-characters/screenshots/` | Contact sheet dáng người × màu da, tóc × màu tóc, trang phục, phụ kiện, mặt, LOD, khung hình mọi clip, MP4 turntable và clip | F138-AC-06, AC-07, AC-14, AC-15, AC-17 |
| 7 | (Tích hợp) `hs.an.3a` lần đầu vào game → S02 chọn preset, đổi tóc/màu tóc/da/trang phục | Preview là model có texture, đổi màu tức thì, vào Hub đúng ngoại hình | F138-AC-18, F138-AC-19 |
| 8 | (Tích hợp) Xóa `chr_outfit_rain_a.glb` khỏi bản build, trang bị áo mưa | Áo mưa hiện bằng mesh sinh bằng code, các slot khác vẫn có texture, không lỗi | F138-AC-18 |
| 9 | (Tích hợp) Chạy, nhảy, rơi từ bậc, ngồi ghế, vẫy tay, vỗ tay | Clip đúng trạng thái, chuyển mượt `chr_anim_blend_time`, mặt đổi theo trạng thái, chớp mắt | F138-AC-20, F138-AC-21 |
| 10 | (Tích hợp) Mở Hub trên Web (Compatibility) và Android (Mobile) | Cel shading + viền mực giống nhau, blob shadow trên Web | F138-AC-22 |
| 11 | (Tích hợp) Cài đặt → Thông tin → Giấy phép | Mục đồ họa liệt kê Kenney Mini Characters, CC0, sinh từ manifest | F138-AC-24 |
| 12 | (Tích hợp) `ZoneBenchmark --area=main_hub --avatars=40` trên Android tầm trung + Web | ≤ `scene_budget_hub`, ≥ 30 FPS p10 ≥ 27 | F138-AC-25, AC-27 |
| 13 | (Tích hợp) Export Web, `check-build-size.mjs` | Tải đầu ≤ 40 MB, nhân vật lõi ≤ `chr_textured_core_budget` | F138-AC-26 |
| 14 | (Tích hợp) Vào Quảng trường gặp Bưu tá Nhím | NPC rig `kid_base` với thân `chr_npc_postie_a` (mũ bưu tá, túi thư), mặt F068 chớp mắt, thở bằng clip `idle` của bộ clip phát hành | F138-AC-28 |

## 3. Lệnh test tự động

```bash
node --test src/game/tools/blender/tests/          # parser GLB/PNG, lint, schema, asset thật
node src/game/tools/blender/lint_models.mjs        # lint repo (CI)
make godot-models-build SRC=<pack dir>             # dựng lại (cần Blender 4.5 LTS)
make godot-models-previews                          # ảnh xem trước (cần Blender)
make godot-test                                     # GdUnit4 (tích hợp)
make godot-export-check                             # export + ngân sách (tích hợp)
```

## 4. Bằng chứng cần nộp

- Log dựng (số liệu từng file), kết quả `node --test`, `lint_models.mjs`; sha256 hai lần dựng; ảnh/MP4 trong `screenshots/` (agent đã xem, owner duyệt); khi tích hợp: GdUnit4, ảnh parity, bảng benchmark, size-check.

## 5. Bằng chứng

- **2026-11-29 — kịch bản 1, 2 (F138-AC-01, AC-02):** Blender 4.5.10 LTS, `build_characters.py -- --src=<thư mục tạm của pack>` → 24 file `src/game/assets/models/chr/textured/` (1,8 MB: 23 `.glb` + atlas 13 KB); chạy hai lần → `sha256sum` trùng cả 24 file.
- **Kịch bản 3, 4 (F138-AC-03…AC-05, AC-08…AC-16):** `node --test src/game/tools/blender/tests/` → 22/22 pass (`lint_models.test.mjs` 15, `assets.test.mjs` 7); `node src/game/tools/blender/lint_models.mjs` → 24 file, avatar nặng nhất LOD0/1/2 = 7918/1580/713 tam giác (ngân sách 8000/3000/1000), material `chr_cloth,chr_hair,chr_skin`, 0 vi phạm.
- **Kịch bản 5:** test `sha256 mismatch` của `lint_models.test.mjs` (file sửa 4 byte → exit 1 đúng file).
- **Kịch bản 6 (F138-AC-06, AC-07, AC-14, AC-15, AC-17):** `render_previews.py` → `screenshots/chr_lineup_outfits.jpg`, `chr_skin_tones_body_types.jpg`, `chr_hair_styles_colors.jpg`, `chr_accessories.jpg`, `chr_expressions.jpg`, `chr_lods.jpg`, `chr_clips_contact_sheet.jpg` (PNG của script chuyển JPEG q88 để giảm dung lượng repo), `chr_turntable.mp4`, `chr_clips_reel.mp4`. Agent đã xem từng ảnh và lặp: hàn đỉnh trước khi bo tròn, hạ và thu gọn tay, phủ áo hở bụng, sửa trọng số mặt dán (mặt bị ẩn khi đầu quay), bỏ tròng kính, đổi cờ đỏ sao vàng thành cờ đuôi nheo trơn, đặt lại tư thế giữa các clip retarget. Ảnh trước (sinh bằng code): [F068 screenshots](../068-art-pass-2-chibi-anime/screenshots/avatars_after_lineup.png).
### 5.1 Bằng chứng v2 (owner giao quyết định 2026-11-29)

- **Dựng (kịch bản 1, 2):** `build_characters.py -- --src=<thư mục tạm của pack>` (pack tải lại, `pack_sha256` khớp manifest) → 24 file; dựng hai lần → `sha256sum` trùng 24/24. Log clip: mọi clip `ground_error_m` = 0,0; `walk` 0,4 s, `ground_speed` 3,0 m/s, trượt tối đa 0,20 m/s (~7 % tốc độ, ở khung nhấc mũi giày); `run` 0,4 s, `ground_speed` 5,5 m/s, trượt 0,0.
- **Kịch bản 3, 4:** `node --test src/game/tools/blender/tests/` → 24/24; `lint_models.mjs` → 24 file, avatar nặng nhất LOD0/1/2 = 7756/2910/914 tam giác (ngân sách 8000/3000/1000), 0 vi phạm.
- **Kịch bản 6 (ảnh v2, cùng khung hình với lượt đầu; ảnh cũ giữ nguyên):** `screenshots/chr_lineup_outfits-v2.jpg`, `chr_skin_tones_body_types-v2.jpg`, `chr_hair_styles_colors-v2.jpg`, `chr_accessories-v2.jpg`, `chr_expressions-v2.jpg`, `chr_lods-v2.jpg`, `chr_clips_contact_sheet-v2.jpg` (22 clip × 6 khung, mặt theo dòng thời gian), `chr_turntable-v2.mp4`, `chr_clips_reel-v2.mp4` (tên clip trên hình), `chr_before_after-v2.jpg` (lineup v1 trên, v2 dưới).
- **Agent xem và lặp (v2):** (1) bo tròn lần đầu vẫn vuông → Catmull-Clark 2 bậc trước khi kéo siêu-elipxoit; (2) viền màu răng cưa sau collapse → LOD bằng Un-Subdivide, sơn sau khi giảm; (3) áo lấy nhầm màu lớp trong → chuyển lớp theo đảo; (4) dải eo như cái khay → thu sát thân; (5) tóc: bím/đuôi ngựa ban đầu dính vào đầu hoặc còn búi → đổi nguồn bím, bỏ búi, che chỗ trống, đẩy đuôi ra sau-sang phải; spiky nâng cạnh bị méo → chỏm nhọn dựng bằng script; (6) mũ cũ phẳng, vành như que, tóc xuyên → vòm nắn theo tóc, vành ngắn nghiêng; (7) kính rơi lên trán, chìm vào mặt tròn → căn đường mắt, đặt trước mặt; (8) dáng đi: mũi giày dài làm chân sau cày đất → đế giày thật + pha bay ngắn + hất chân; (9) tay giơ thẳng chỉ chạm má (đầu chibi to) → giơ hình chữ V.
- **Còn lại:** owner duyệt ảnh v2 (T043); kịch bản 7–14 cần job tích hợp Godot.

### 5.2 Bằng chứng tích hợp Godot (2026-11-29)

- **Kịch bản 7, 9 (bằng fixture, không backend):** `tools/capture_screens.gd` (Compatibility + Mobile) → `screenshots/*-ingame-*.jpg`: S02 tạo nhân vật, Kho đồ, Tủ đồ, Hub có 6 bạn có texture, bánh xe emote, đang vẫy tay; 1280×720, 844×390, 740×360; vi g1_3 + g8_9, en g1_3. Agent xem từng ảnh và sửa: (1) mặt xanh ở LOD1 — `outline_scale` của pass viền ghi đè `skin_tint` (thiếu `instance_index`); (2) lông mi/má vằn — importer "sửa viền alpha" đổi RGB vùng alpha 0 (alpha là mặt nạ tô) → `fix_alpha_border=false`; (3) vằn bóng trên Mobile (tay áo/tay, tóc/đầu chồng sát) → nhân vật không nhận bóng nắng; (4) Tủ đồ không có cấu hình → đầu lơ lửng (thân chỉ có đầu + tay) → trang phục nền; (5) đám đông quá xa camera → đặt gần hơn trong ảnh. Không thấy T-pose, phụ kiện lệch neo (mũ trên đầu, kính trên mắt, ba lô sau lưng, cờ ở tay phải) hay xuyên hình ở các góc chụp.
- **Kịch bản 8:** `TexturedKit.unavailable = ["chr_outfit_rain_a"]` (test `test_missing_textured_file_falls_back_to_the_code_mesh_of_the_same_item`): áo mưa vẽ bằng mesh sinh bằng code, slot khác vẫn có texture, không lỗi.
- **Kịch bản 10:** SSIM ảnh lineup Mobile vs Compatibility 0,953 (`screenshots/chr_parity-ingame-*.png`, ngưỡng 0,9).
- **Kịch bản 11:** `test_license_page.gd` — mục "Đồ họa" từ `packs` của manifest.
- **Kịch bản 12 (máy dev, không phải thiết bị lab):** `ZoneBenchmark --area=main_hub --avatars=40`: Mobile 307k primitive / 116 draw call, Compatibility 141k / 208 (cùng đám đông bằng nhân vật F068: 507k / 296 và 214k / 270); proxy tĩnh 105k tam giác; 40 avatar dùng 3 material. FPS p10 trên Android tầm trung chưa đo (lab, TC-PERF-027).
- **Kịch bản 13:** export Web 34,70 MB Brotli ≤ 40 MB; nhân vật có texture trong PCK 0,88 MB ≤ 4 MB.
- **Kịch bản 14:** NPC theo phong cách hybrid (Clarifications 2026-12-04) — `tests/scene/npc/test_npc_hybrid.gd`, ảnh `screenshots/npc_*-hybrid-*`.
- **Chưa chạy:** kịch bản 7–9 với backend thật (`make up-app`, `hs.an.3a`).

### 5.3 Bằng chứng hybrid (quyết định coordinator 2026-12-03 — bản phát hành giữ nhân vật F068)

- **Clip mới trên F068 (F138-AC-14, AC-20, AC-21):** `test_f068_kit_clips.gd` 10/10 (đỏ trước khi code: thiếu API). Nhân vật F068 chơi 22 clip `anim_kid_a` (vị trí `root` × 0,947 = hông F068 0,30 m / bộ clip 0,317 m; tay xoay ra 6°; time scale `walk`/`run` = tốc độ / (`ground_speed` × 0,947 × tỉ lệ dáng người trục Z)); mặt F068 theo `extras.face` (`sad_gentle`: nhắm mắt → bình thường 0,45 s → vui 1,3 s); `land` sau khi rơi; 6 emote của bánh xe dùng clip của bộ; không chớp tư thế nghỉ khi chuyển trạng thái; thiếu `anim_kid_a` → clip F068 nướng sẵn.
- **Ảnh (agent xem từng ảnh):** `screenshots/chr_poses_kit_move-hybrid-mobile.jpg` (idle, walk, run, jump, fall, land, sit), `chr_poses_kit_emotes-hybrid-mobile.jpg` (wave, celebrate, cheer, clap, dance, thank, apologize), `chr_poses_kit_actions-hybrid-mobile.jpg` (nod, shake_head, think, sad_gentle, interact, pick_up, open, touch_board) + bản `-compatibility`, `chr_lineup-hybrid-mobile.jpg`; trong game (Web/Compatibility) `character-`, `hub_crowd-`, `hub_emote-`, `hub_emote_play-hybrid-web-{1280x720,844x390,740x360}-vi-{g1_3,g8_9}.jpg`. Nhận xét: tay F068 buông tự nhiên cạnh thân, không bưng khay; mặt đổi đúng (cười khi vẫy/cổ vũ, cố gắng khi chạy, ngạc nhiên khi nhảy, nhắm mắt khi buồn nhẹ); chân chạm đất ở mọi tư thế đứng; `jump` ở 35 % có tay giơ ngang (tư thế bật nhảy của clip, không phải T-pose); `thank`/`apologize` cúi sâu nên thấy đỉnh đầu. Tồn tại cũ của F068 (không đổi ở lượt này): ở khung tạo nhân vật cận cảnh trên Web, mảng mặt sáng hơn da đầu một chút; trong ảnh Hub/emote, camera sau lưng nên tay vẫy khó thấy — xem bảng tư thế.
- **F138-4 (Hub 40 avatar, máy dev Intel Iris Xe, FPS khóa 60 — không đại diện):** số đo trước/sau ở [PERFORMANCE_BUDGET §8](../../docs/08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) và T053; vẫn vượt `scene_budget_hub`, FPS thiết bị lab chưa đo.

### 5.4 Quickstart §2 với backend thật (2026-12-06, T041)

Stack compose `bd992c90`, client Godot 4.7.2 thật nối stack (desktop Compatibility 1280×720; driver TEST-ONLY `src/game/tools/live_world.gd`; phiên lưu ngoài repo, đã xóa sau lượt chạy).

| # | Kết quả | Bằng chứng |
|---|---|---|
| 7 | ✅ S02 lần đầu vào game với 3 tài khoản chưa có hồ sơ (`hs.dung.7a`, `hs.em.4a`, học sinh `common` **tổng hợp** `e2e.f141g.e0883a`): 4 bước preset → tùy chỉnh → tên → xem lại; chọn preset 2, đổi tóc/màu tóc/da/trang phục **0 request** trong lúc chọn (preview cục bộ); "Xác nhận" `200`; vào Hub nhân vật đúng cấu hình đã chọn (`body_type`, `hair`, `outfit` khớp hồ sơ server). `hs.an.3a` đã có hồ sơ nên kiểm "avatar theo hồ sơ" ở Hub | `screenshots/live-s02_{preset,customize,name,preview}-1280x720-vi-g4_5.jpg`, `live-hub_after_s02-1280x720-vi-g4_5.jpg` |
| 9 | ✅ một phần: `idle → jump → fall → land → idle`; emote `emote_wave`, `emote_clap` qua EmoteWheel (state `emote`); ngồi ghế/picnic/xích đu bằng clip `sit` (F140). ⏳ đánh giá độ mượt chuyển clip, mặt đổi theo trạng thái — cần người xem | log `LIVE_CHECK f138.*` |
| 10 | ✅ Compatibility (renderer của Web) trên desktop; ⏳ Android (Mobile) | — |
| 11 | ✅ Giấy phép có "Kenney" (sinh từ manifest) | `live-licenses-1280x720-vi-g1_3.jpg` (F137) |
| 12 | ⏳ FPS thiết bị lab (Android tầm trung + Web) | — |
| 13 | ✅ `export.sh web` 2026-12-06: tải đầu 36,10 MB ≤ 40 MB, `chr textured core` 0,88 MB ≤ 4 MB | log ngoài repo |
| 8, 14 | ⏳ không chạy trong lượt này (cần bản build bỏ file / NPC Bưu tá có test scene `test_npc_hybrid.gd` pass) | — |

Ảnh Tủ đồ (`live-wardrobe-1280x720-vi-g1_3.jpg`): xem trước nhân vật nhỏ so với khung trái — ghi nhận để rà UX, không chặn tiêu chí.

### 5.5 Kiểm kê chuyển động nhân vật (2026-12-30, yêu cầu owner 2026-12-29 "nhân vật phải có animation và model 3D")

Cách đo: `tools/capture_anim.gd` quay nhân vật của mình, một người chơi khác và 14 NPC ở 11 khu (8 khung mỗi cảnh) và in góc quay từng xương; `tools/capture_screens.gd --seq=8` quay các màn. Fixture, Compatibility, máy dev; chưa xem trên thiết bị thật. "Trước" là `main` `fd2e10a43`. Góc = độ lệch lớn nhất so với khung đầu.

| Nhân vật | Model 3D, skinned | Trước | Sau | Mặt |
|---|---|---|---|---|
| Nhân vật của mình | Có (`kid_base`, 22 clip) | idle/walk/run/jump/fall/land/sit, 9 hành động, emote; walk: chân 54°, tay 44°; vẫy: tay 110°; chuyển clip 0,15/0,1 s | Thêm nhìn quanh khi đứng lâu | Đổi theo trạng thái, chớp mắt |
| Người chơi khác, ≤ 30 m | Có (cùng model, gộp mesh) | Nhịp chân cố định nên trượt khi tốc độ ở giữa đi và chạy; không có `land` | Nhịp chân theo tốc độ thật; có `land` | Như trên |
| Người chơi khác, > 30 m | Có | Cập nhật mỗi 4 khung hình | Không đổi (ngân sách) | Không thấy ở khoảng cách này |
| Người chơi khác, impostor | Có, MultiMesh | Tĩnh theo thiết kế F138-4 | Không đổi | Tĩnh |
| NPC (14 vị trí: Hub 3, Đấu trường 2, 9 khu còn lại mỗi khu 1; Núi Thử thách không có) | Có (lúc đo: 3 kiểu thân dùng chung; mỗi NPC một thân từ §5.6) | Chỉ thở (đầu ≤ 6°); đứng một mình, có người đến gần hay nói chuyện đều như nhau; các NPC thở cùng nhịp vì bước lệch pha không có tác dụng | Xoay về phía học sinh, vẫy chào, nói với miệng mở khép và cử chỉ tay, nhìn quanh, lệch pha thật | Thêm miệng nói |
| Boss (đấu trường) | Trước: không, hình vẽ 2D | Đứng yên giữa hai lần trả lời | Rồng con 3D: thở, nhìn quanh, phản ứng khi trúng / đánh trả / sang hiệp / hết năng lượng | Chớp mắt, đổi theo clip |
| Boss (thẻ chọn, thông tin) | Không, hình vẽ 2D | Tĩnh | Không đổi (một viewport 3D mỗi màn) | — |
| Tạo nhân vật (S02) | Có | Bàn xoay, tư thế đứng im; cắt mất chân, sáng từ dưới lên | Thấy cả người, thở, sáng từ trên | Chớp mắt |
| Tủ đồ, Cửa hàng (`AvatarPreview3D`) | Có | Một ảnh tĩnh mỗi lần đổi đồ, cắt chân | Chuyển động 30 khung/giây | Chớp mắt |
| Phối đồ (`CustomizationStudio`) | Có | Thấy cả người, tư thế đứng im | Thở, nhìn quanh | Chớp mắt |
| Sảnh nhóm, bạn bè, hồ sơ, trận đấu, song đấu, chat, lời mời | Không, ảnh 2D `AvatarThumb` theo thiết kế | Tĩnh | Không đổi | Tĩnh |
| Mây trong màn học | Không, linh vật 2D theo thiết kế | — | Không đổi | — |
| Người qua đường, thú cưng, bục trao giải 3D | Không có trong game | — | — | — |

Đứng im ở các màn xem trước có một nguyên nhân chung: `AnimationTree` chờ ở nút `Start` cho tới khi có lệnh chuyển trạng thái, nên nhân vật không ai điều khiển thì không bao giờ vào `idle`. Đã sửa trong `AnimDriver.build_state_machine`.

**Khuỷu tay và đầu gối.** `kid_base` có 8 xương, tay và chân là đoạn thẳng. Đi và chạy đọc được với dáng chibi, hơi cứng; vẫy tay yếu nhất vì tay ngắn chỉ lên tới má và bị tóc che một phần (đã dựng lại, §5.6). Nâng rig là việc ngoài phạm vi ở đây (đề xuất trong báo cáo).

### 5.6 Ngoại hình riêng từng NPC, vẫy tay, ngồi ghế (2026-12-30)

Quay bằng `tools/capture_anim.gd --only=lineup` (cả 13 NPC một ảnh và từng NPC bốn phía), `--only=player,seat,npc`. Fixture, Compatibility, máy dev; chưa xem trên thiết bị thật.

| Mục | Trước | Sau | Kiểm tra |
|---|---|---|---|
| NPC có tên | 13 NPC dùng chung 3 thân (Robo Ben giống hệt Bưu tá Nhím) | 13 thân riêng, 1.660–2.972 tam giác, một surface; `npc_id` lạ → thân dân làng | `test_npc_looks.gd`: mỗi `npc_id` đặt trong 11 khu có thân riêng, hai thân bất kỳ khác màu trên hơn 30 % bề mặt, ≤ 10k tam giác |
| Vẫy tay | Tay giơ chéo lên, bàn tay nằm sau đầu và tóc | Tay ra bên ngang vai, người và đầu nghiêng về phía kia; clip phát hành và clip dự phòng F068 | `test_f068_kit_clips.gd` `test_wave_hand_stays_clear_of_head_and_hair` (đỏ với clip cũ) |
| Người chơi khác ngồi | Tư thế ngồi lơ lửng ở chỗ họ đứng trước khi ngồi | Trên ghế gần nhất trong tầm với, tên theo cùng | `test_remote_players.gd` `test_remote_student_sits_on_the_seat_not_beside_it` (đỏ trước khi sửa) |

Clip `wave` trong `anim_kid_a.glb`: trang của pack từ chối tải tự động (HTTP 403) nên không chạy lại toàn bộ `build_characters.py`. Clip không lấy gì từ pack: ba track xoay (tay phải, ngực, đầu) được tính lại bằng chính hàm `Clips.pose` của `chr_anim.py` trong Blender 4.5.10 và ghi vào file. Cùng cách đó với công thức cũ cho lại đúng file cũ (sai khác lớn nhất 1,2e-7). Lần dựng đầy đủ tiếp theo sẽ cho cùng clip.
