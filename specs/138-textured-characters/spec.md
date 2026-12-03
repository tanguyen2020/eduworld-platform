# Feature Specification: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Feature Branch**: `138-textured-characters` · **Created**: 2026-11-29 · **Status**: In progress · **Module**: `src/game/` (+ `src/game/tools/blender/`, CI) · **Mốc**: M6 · **Phụ thuộc**: F068, F070, F137 (và F062 Player/AvatarRig, F092/F095 RemotePlayer/thẻ hồ sơ, F096 trang Giấy phép, F133 job export/size-check)
**Input**: Owner 2026-11-29: "F138 không còn hoãn: nâng cấp nhân vật lên model có texture bằng Blender (đã cài Blender 4.5.10 LTS), không có họa sĩ 3D; base là pack nhân vật chibi/stylized CC0 miễn phí (Quaternius, Kenney), license kiểm từng file; Blender chạy headless bằng script Python commit trong repo để retarget/chuẩn hóa về rig `kid_base`, tách theo slot tùy biến, atlas texture, LOD, xuất .glb; chất lượng hình và animation tốt nhất có thể (idle, walk, run, jump, wave, emote, blend mượt); giữ mọi tính năng tùy biến/item catalog/luồng tạo nhân vật (model sinh bằng code còn làm dự phòng); ngân sách không đổi". Quyết định: [ADR-0107](../../docs/adr/ADR-0107-asset-do-hoa-nhap-co-texture-cc0-mit-dung-bang-blender-headless.md). FR nguồn: FR-GAME-022, FR-GAME-023, FR-GAME-004, FR-GAME-015, FR-GAME-003, FR-GAME-009; NFR-COMP-001, NFR-COMP-004, NFR-PERF-006, NFR-MAINT-007.

## Clarifications

### Session 2026-11-29 (quyết định owner và orchestrator)

- Q: Còn hoãn F138? → A: Không. Owner 2026-11-29 mở lại F138 (thay quyết định Deferred 2026-11-28), Blender 4.5.10 LTS đã cài trên máy làm việc. [Confirmed — owner 2026-11-29]
- Q: Ai tải pack? → A: Agent được tải asset đồ họa CC0/MIT từ nguồn đã liệt kê ([research.md](research.md): Kenney, Quaternius), kiểm license từng file trên trang nguồn, ghi URL/tác giả/license/sha256, file tải về là dữ liệu không tin cậy; owner duyệt ảnh trước Done (ADR-0107 mục 3–4, 7). [Confirmed — owner 2026-11-29]
- Q: Pack nền nào? → A: Lượt đầu dùng **Kenney "Mini Characters" 2.0** (CC0): nhân vật chibi đầu to, đa dạng màu da/kiểu tóc, rig 7 xương gần trùng `kid_base`, có clip đi/chạy/nhảy/rơi/ngồi/tương tác. Đã loại Quaternius "Universal Base Characters" (tỉ lệ người lớn/thiếu niên, trang phục lót — không hợp lứa tuổi và chibi), Quaternius "RPG Character Pack" (vũ khí, giả tưởng). Quaternius "Universal Animation Library" để dành (rig humanoid ~65 xương, không hợp rig chibi 8 xương). Chi tiết [research.md](research.md). [Proposed — orchestrator 2026-11-29, owner duyệt qua ảnh]
- Q: Giữ rig `kid_base` 8 xương hay rig nhiều xương hơn? → A: Giữ **8 xương cùng tên** (rest rotation đơn vị, vị trí rest theo model mới): pack nền có tay/chân một khối (không khuỷu/gối), clip F068 và `AnimDriver`/`AvatarRig`/điểm neo slot giữ tương thích hai chiều; chất lượng chuyển động đến từ đường cong nội suy, squash & stretch và clip mới, không từ số xương. [Proposed — orchestrator 2026-11-29]
- Q: Slot "top/bottom/shoes" như owner nêu? → A: Catalog hiện có slot `outfit` (một item cả bộ — [INVENTORY_ECONOMY §2](../../docs/01-game-design/INVENTORY_ECONOMY.md)); thêm slot cần đổi contract và kinh tế nên **không** làm ở F138. Mỗi `.glb` trang phục có ba mesh con tên `top`, `bottom`, `shoes` để feature sau tách slot mà không dựng lại (câu hỏi mở F138-1). [Proposed — orchestrator 2026-11-29]
- Q: Màu da/tóc tùy biến với texture thế nào? → A: Ba material dùng chung (`chr_skin`, `chr_hair`, `chr_cloth`) trên một atlas 512²; kênh alpha của atlas là mặt nạ tô: vùng da/tóc nhân màu token theo avatar, vùng mắt/má/miệng giữ màu atlas. Đủ 6 màu da × 8 màu tóc của token như hiện nay, không phải dựng file theo từng màu. [Proposed — orchestrator 2026-11-29]
- Q: Mặt gốc của pack (mắt hí, miệng vẽ trên texture)? → A: Thay bằng mặt anime theo [CHARACTER_SYSTEM §4.1](../../docs/01-game-design/CHARACTER_SYSTEM.md#41-rig-kid_base-clip-và-biểu-cảm) (mắt to lòng trắng, tròng hai tông, hai điểm sáng, má hồng, miệng nhỏ) vẽ bằng script vào atlas, năm mesh mặt `neutral`, `blink`, `happy`, `surprised`, `trying` như cơ chế đổi mặt hiện có. [Confirmed — ADR-0103; cách vẽ Proposed]
- Q: Có chạy Godot ở F138 không? → A: Phase asset (pipeline Blender, asset, manifest, lint, ảnh xem trước) làm trước; **tích hợp Godot** (import, shader cel có texture, `AvatarBuilder`, `AnimationTree`, benchmark) là job sau vì slot Godot đang bận. F138 chỉ Done khi cả hai phần xong và owner duyệt ảnh. [Confirmed — owner 2026-11-29]
- Q: Bộ ảnh lượt đầu (thân khối vuông, hai tay ngang trước bụng như bưng khay, tóc "curly" không xoăn, nhiều kiểu tóc giống nhau) — sửa thế nào khi owner không tự chỉnh được? → A: Giữ nền Kenney Mini Characters (CC0) và **tinh chỉnh bằng script** + **bộ animation mới** để gần nhất "Chibi anime cartoon 3D": bo tròn hình khối (đầu, thân, tay/chân, bàn tay, giày) trong ngân sách; tư thế nghỉ tay buông dọc thân, không clip nào giữ tư thế bưng khay; tóc curly dựng lại thành cụm lọn tròn, bob/ponytail/short/spiky/braids khác dáng rõ, mũ không xuyên tóc (sửa lỗi búi cao xuyên mũ); viền tay áo/gấu mềm, màu từ token; bộ clip mới tự dựng trên `kid_base` (locomotion có giải tiếp đất/không trượt chân ở tốc độ trong game, emote, tương tác), sửa `sit` 0,17 s / `fall` 0,33 s của pack; ảnh xem trước bản `-v2` giữ ảnh cũ để so sánh. Tích hợp Godot là job khác. [Confirmed — owner giao quyết định 2026-11-29]
- Q: NPC? → A: NPC chính (Bưu tá, Nông dân, Học giả — mesh sinh bằng code hiện có) dùng tổ hợp cố định của cùng bộ (`chr_npc_<tên>_a`) ở P3; chưa có thì giữ mesh sinh bằng code. [Proposed]

### Session 2026-11-29 — tích hợp Godot (owner "chốt hết": chọn phương án an toàn nhất)

- Q: Tốc độ đi/chạy (`player_controller.gd` đang 2,5 / 5,0 m/s, clip v2 giải không trượt ở 3,0 / 5,5)? → A: Theo tài liệu sở hữu CHARACTER_SYSTEM §2 / CONFIG_DEFAULTS `walk_speed`/`run_speed` = **3,0 / 5,5 m/s**; controller và driver đọc từ một nguồn trong client (`CharacterDefaults`, test so với CONFIG_DEFAULTS), không ghi số trong code; vẫn đặt time scale `walk`/`run` = tốc độ thật / `ground_speed` để joystick chậm không trượt chân; `max_speed_mps` của server (7) không đổi. [Confirmed — owner "chốt hết", quyết định coordinator 2026-11-29]
- Q: Client dùng file chưa được owner duyệt (T043 còn mở)? → A: Client chỉ dùng file có bản ghi manifest `review.agent_checked = true`; bản **release** còn cần `review.owner_approved = true` — tới khi owner duyệt, bản phát hành cho học sinh vẫn là nhân vật sinh bằng code; bản debug/editor (review, benchmark, ảnh) dùng bộ có texture. [Confirmed — owner "chốt hết" 2026-11-29]
- Q: 40 avatar × nhiều slot vượt ngân sách draw call? → A: `AvatarBuilder` gộp thân + mọi slot có texture thành một mesh skinned mỗi LOD (≤ 3 surface theo material, cache theo bộ file) như CHARACTER_SYSTEM §5.2; màu da/tóc là tham số instance trên 3 material dùng chung; LOD theo `chr_lod_distances` 8 / 18 / 30 m, impostor từ 30 m. [Confirmed — owner "chốt hết" 2026-11-29]
- Q: Nhân vật có texture bị vằn bóng (shadow acne) trên Mobile? → A: Nhân vật không nhận bóng nắng (`shadows_disabled`), vẫn đổ bóng (blob shadow trên Web) — giống Compatibility, an toàn cho parity; mặt decal không đổ bóng, không viền. [Confirmed — owner "chốt hết" 2026-11-29]
- Q: NPC (US6, P3)? → A: Giữ NPC sinh bằng code (F068: nón lá, áo bà ba, mũ bưu tá, khăn đóng) — bộ Kenney + catalog chưa có các món này, tổ hợp tóc/trang phục trẻ em sẽ làm mất nhận diện văn hóa của NPC; `chr_npc_*_a` cần phụ kiện NPC dựng bằng script (T037–T039 mở). [Confirmed — owner "chốt hết" 2026-11-29: phương án an toàn nhất]

### Session 2026-12-03 — hybrid (quyết định coordinator, owner giao quyết định F138)

- Q: So sánh trong game — nhân vật F068 sinh bằng code hay bộ có texture Kenney đẹp hơn? → A: F068 đẹp hơn (thon hơn, tay tự nhiên, gọn; bộ Kenney khối vuông, tay đưa ra trước, vỡ khối ở LOD1). **Bản phát hành giữ thân/tóc/trang phục/phụ kiện F068**; bộ có texture giữ sau cổng debug/manifest (không đặt `owner_approved`; T043 vẫn mở). [Confirmed — owner giao quyết định]
- Q: Lấy phần nào của F138 cho nhân vật F068? → A: (a) bộ 22 clip `anim_kid_a` trên rig `kid_base` của F068 (cùng tên xương, rest rotation đơn vị): vị trí `root` và `ground_speed` nhân tỉ lệ chiều cao hông, hai tay xoay ra 6° (`KidSkeleton.ARM_REST_SPREAD_DEG`) để tay buông tự nhiên bên thân tròn, không tư thế bưng khay, time scale theo tỉ lệ nên không trượt chân; (b) dòng thời gian biểu cảm `extras.face` → `set_expression` trên mặt F068; (c) crossfade `chr_anim_blend_time`. Bộ clip phát hành bằng cờ manifest `review.release_adopted` (chỉ cho clip first-party MIT không nguồn pack). [Confirmed — owner giao quyết định]
- Q: F138-4 (Hub 40 avatar vượt 100 draw call của `scene_budget_hub`)? → A: bỏ pass viền mực ở LOD1+ (avatar có texture: LOD1/LOD2 + mặt dùng bản sao material không viền; avatar F068: bỏ pass viền khi xa hơn 8 m) và giảm `full_characters` 10/20/40 → 6/10/20 (PERFORMANCE_BUDGET §5, CONFIG_DEFAULTS `quality_presets`); đo lại Hub trên Mobile + Compatibility (số ở PERFORMANCE_BUDGET §8): vẫn vượt ngân sách — phần còn lại (nhãn tên, impostor, mảnh avatar F068) để feature sau, F138-4 còn mở phần đó. [Confirmed — owner giao quyết định]

### Session 2026-12-03 — duyệt phát hành (T043) [Confirmed — owner delegated approval 2026-12-03]

- Q: Bộ nhân vật có texture (gốc Kenney) có vào bản phát hành không? → A: **Không** — "hybrid adopted; textured kit not adopted". Owner giao quyền duyệt ảnh cho orchestrator; so sánh cạnh nhau, bộ có texture thô và kém dễ thương hơn F068. Bản phát hành giữ nhân vật F068 + bộ 22 clip, mặt, crossfade (`anim_kid_a.glb` `release_adopted`); mọi file `chr/textured/` khác giữ `review.owner_approved: false` (chỉ hiện ở bản debug/ảnh so sánh). T043 đóng với quyết định này; F138-3 (duyệt bộ ảnh) đã trả lời.

### Session 2026-12-04 — NPC theo phong cách hybrid (US6, T037–T039) [Confirmed — owner "chốt hết"]

- Q: Bộ có texture đã bị loại khỏi bản phát hành (T043) — F138-AC-28 (NPC xuất từ "cùng bộ") làm thế nào? → A: NPC theo **phong cách bản phát hành (hybrid)**, không theo bộ có texture: `chr_npc_farmer_a`, `chr_npc_postie_a`, `chr_npc_scholar_a` do pipeline sinh bằng code (`tools/art/character_art.gd` → `bake_art.gd`, `.res`) dựng thân chibi F068 **skinned theo `kid_base`** với phụ kiện văn hóa dựng bằng script (nón lá + áo bà ba, mũ bưu tá + túi thư, khăn đóng + áo dài) gắn 100 % vào xương neo, không nướng mặt; `NPC.tscn` dùng `AvatarRig` (`allow_textured = false`) + `AnimDriver` phát bộ clip phát hành `anim_kid_a` (thiếu thì clip F068), mặt F068 chớp mắt, `idle` lệch pha theo `npc_id`, viền mực chỉ trong 8 m như avatar. Không dựng `.glb` NPC bằng Blender (bộ có texture không được phát hành nên file đó không bao giờ hiện cho học sinh) — phương án an toàn nhất, không thêm asset ngoài. Câu hỏi mở F138-5 đóng với quyết định này.
- Q: F138-4 phần còn lại (nhãn tên, impostor, mảnh avatar F068 — Hub 40 avatar vẫn 197 draw call trên Mobile)? → A: người chơi khác vẽ thân + trang phục + tóc + phụ kiện F068 thành **một** mesh skinned gộp (màu riêng từng avatar là tham số material, avatar cùng item dùng chung mesh), mặt giữ riêng; mọi impostor F068 là **một** MultiMesh; nhãn tên chỉ hiện khi avatar được vẽ đầy đủ (impostor ở xa không nhãn tên). Nhân vật của chính học sinh, ảnh xem trước, NPC giữ mảnh riêng. Hub 40 avatar: Mobile 79 draw call, Compatibility 100 — trong `scene_budget_hub`; primitive Mobile còn vượt do pass bóng nắng (PERFORMANCE_BUDGET §8). Quy tắc ở CHARACTER_SYSTEM §4.2. [Confirmed — owner "chốt hết" 2026-12-04]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Nhân vật có texture, đủ mọi item catalog (Priority: P1) 🎯 MVP

An (lớp 3) tạo nhân vật: chọn tóc buộc đuôi ngựa màu nâu, da tông 4, bộ đồ đi học; nhân vật hiện ra tròn trịa, áo có nếp, giày có đế, mắt to long lanh — đẹp hơn hình khối trơn trước đây, mà mọi lựa chọn cũ vẫn còn.

**Why this priority**: Đây là giá trị chính của feature; mọi story khác (license, clip, tích hợp, ngân sách) phục vụ bộ asset này.

**Independent Test**: Chạy `make godot-models-build SRC=<thư mục pack>` trên máy có Blender 4.5 LTS → thư mục `assets/models/chr/textured/` có đủ file theo bảng tên của CHARACTER_SYSTEM §4.2; `render_previews.py` xuất contact sheet mọi dáng người × màu da, kiểu tóc × màu tóc, trang phục, phụ kiện, biểu cảm; chạy lại lần hai ra file giống hệt.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F138-AC-01 | Pipeline PHẢI dựng toàn bộ asset nhân vật bằng một lệnh chạy Blender 4.5 LTS headless (`--background --factory-startup --disable-autoexec --python src/game/tools/blender/build_characters.py`) từ thư mục pack tải về + công thức `chr_recipe.json`, PHẢI không mở file `.blend` hay chạy script nào của pack, và chạy lại trên cùng nguồn PHẢI ra file giống hệt (cùng sha256) | FR-GAME-023 · ADR-0107 · [WORLD_RENDERING §8.5](../../docs/08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140) | TC-UI-018 |
| F138-AC-02 | Pipeline PHẢI xuất một `.glb` cho thân (`chr_body_kid_a`), mỗi kiểu tóc của catalog (`hair_bob_01`, `hair_braids_01`, `hair_curly_01`, `hair_ponytail_01`, `hair_short_01`, `hair_spiky_01` → `chr_hair_<kiểu>_a`), mỗi trang phục (`outfit_casual_01`, `outfit_explorer_01`, `outfit_rain_01`, `outfit_school_01`, `outfit_sport_01`, `outfit_star_01` → `chr_outfit_<tên>_a` có mesh con `top`, `bottom`, `shoes`), mỗi phụ kiện (`acc_backpack_owl`, `acc_cap_star`, `acc_flag_small`, `acc_glasses_round` → `chr_acc_<tên>_a`), năm mặt `chr_face_<biểu cảm>_a` và clip `anim_kid_a`, cùng atlas `chr_kit_a_albedo.png`; không item, dáng người (`kid_a`–`kid_d` qua `body_scale`), màu da hay màu tóc nào của catalog hiện có bị thiếu | FR-GAME-022 · FR-GAME-004 · [CHARACTER_SYSTEM §4.2](../../docs/01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138) | TC-UI-018 |
| F138-AC-03 | Mọi `.glb` PHẢI theo quy chuẩn §8.1 của WORLD_RENDERING: 1 unit = 1 m, Y-up, nhìn −Z, gốc tại đáy giữa; nhân vật cao 1,1–1,4 m với chiều cao đầu 1/3–1/2 chiều cao; tên file `<category>_<name>_<variant>.glb` | FR-GAME-022 · [WORLD_RENDERING §8.1](../../docs/08-game-client/WORLD_RENDERING.md#81-quy-chuẩn) · ADR-0103 | TC-UI-018 |
| F138-AC-04 | Mọi mesh nhân vật PHẢI skinned theo skeleton `kid_base` đúng 8 xương cùng tên và cha như `KidSkeleton` (rest rotation đơn vị trong glTF), tối đa 2 xương ảnh hưởng mỗi đỉnh; phụ kiện và tóc PHẢI gắn 100% vào xương của điểm neo slot (đầu, ngực, tay phải) | FR-GAME-022 · FR-GAME-003 · [CHARACTER_SYSTEM §4.1](../../docs/01-game-design/CHARACTER_SYSTEM.md#41-rig-kid_base-clip-và-biểu-cảm) | TC-UI-018 |
| F138-AC-05 | Mọi màu trong atlas và vật liệu PHẢI sinh từ design token (`design/game-tokens/`, `design/shared-tokens/`) bởi script, không mã màu viết tay trong công thức; vùng da và tóc PHẢI ở dạng xám sáng có mặt nạ tô (alpha = 1) để client nhân màu `avatar.skin_tone` / `avatar.hair_color`; tối đa 3 material `chr_skin`, `chr_hair`, `chr_cloth` | FR-GAME-022 · AGENTS R32 · NFR-MAINT-007 | TC-UI-018 |
| F138-AC-06 | Năm mặt PHẢI theo khuôn mặt "Stylized Anime 3D" của CHARACTER_SYSTEM §4.1 (mắt to có lòng trắng, tròng hai tông, hai điểm sáng, mi trên đậm, lông mày ngắn, má hồng, miệng nhỏ) với `neutral`, `blink`, `happy` (mắt cười, miệng mở), `surprised` (mắt tròn, miệng "o"), `trying` (mắt > <, giọt mồ hôi); mặt gốc của pack PHẢI không còn hiện | FR-GAME-022 · ADR-0103 · [CHARACTER_SYSTEM §4.1](../../docs/01-game-design/CHARACTER_SYSTEM.md#41-rig-kid_base-clip-và-biểu-cảm) | TC-UI-018 |
| F138-AC-07 | Asset PHẢI phù hợp học sinh lớp 1–9: chỉ dùng nhân vật trẻ em của pack, không vũ khí, khiên, râu, băng che mắt, trang phục người lớn/gợi cảm, biểu tượng chính trị/tôn giáo/thương hiệu hay chữ; người review đánh dấu `review.agent_checked` cho từng file | FR-GAME-022 · [CHARACTER_SYSTEM §5.0](../../docs/01-game-design/CHARACTER_SYSTEM.md#50-tạo-avatar-lần-đầu) · [CHILD_SAFETY](../../docs/10-security/CHILD_SAFETY.md) | TC-UI-018 |

---

### User Story 2 — License, manifest, lint tự động (Priority: P1)

CI báo đỏ khi ai đó thêm một `.glb` chưa có bản ghi manifest, sửa file mà quên cập nhật sha256, hay đưa vào model 15.000 tam giác.

**Why this priority**: Không có lint thì không được đưa asset ngoài vào repo (ADR-0107 mục 6); chặn trước khi commit asset.

**Independent Test**: `node --test src/game/tools/blender/tests/` với GLB/PNG fixture tự sinh: thiếu bản ghi, bản ghi thừa, sha256 lệch, `CC-BY-4.0`, `Public-Domain`, pack thiếu file license, 9.000 tam giác LOD0, 61 xương, 5 ảnh hưởng, 4 material, ảnh nhúng, PNG 600×600, `.blend` trong `assets/` → exit 1 đúng file; bộ hợp lệ và repo thật → exit 0.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F138-AC-08 | Mỗi `.glb`/`.png` dưới `src/game/assets/models/**/textured/` PHẢI có đúng một bản ghi trong `src/game/assets/models/model_manifest.json` (`path`, `kind`, `budget_class`, `license`, `derivative_license`, `author`, `sources[]` với `pack`, `file`, `source_sha256`, `sha256`, `generator`, `review`) và mỗi pack PHẢI có `page_url`, `author`, `license`, `license_evidence` (câu chữ trên trang lúc tải), `license_file`, `pack_sha256`, `retrieved`; manifest PHẢI hợp lệ theo JSON Schema có `maxLength` cho mọi chuỗi | FR-GAME-023 · ADR-0107 · AGENTS R28 | TC-UI-019 |
| F138-AC-09 | `lint_models.mjs` PHẢI fail và chỉ rõ file khi: thiếu bản ghi, bản ghi thừa/trùng, `sha256` không khớp, `license` hoặc license pack ngoài `CC0-1.0`/`MIT`, pack thiếu `license_file`, có `.blend`/`.fbx`/`.obj` dưới `src/game/assets/`, hoặc file không khớp dòng glob nào của `src/game/assets/LICENSES.md` có license trùng manifest | FR-GAME-023 · ADR-0107 · ADR-0102 | TC-UI-019 |
| F138-AC-10 | `lint_models.mjs` PHẢI đọc trực tiếp từ `.glb` số tam giác từng mức `_LOD0/_LOD1/_LOD2`, số xương, số xương ảnh hưởng mỗi đỉnh, số material, số ảnh nhúng, và từ `.png` kích thước, rồi fail khi vượt `character_asset_budget` (tổ hợp avatar nặng nhất: thân + mặt + tóc + trang phục + một phụ kiện mỗi slot ở mỗi LOD; ≤ 60 xương; ≤ 4 ảnh hưởng; ≤ 3 material; atlas lũy thừa 2 ≤ 512²; `.glb` nhân vật không nhúng ảnh) | FR-GAME-023 · FR-GAME-009 · [PERFORMANCE_BUDGET §8](../../docs/08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) | TC-UI-019, TC-PERF-027 |
| F138-AC-11 | Ngưỡng của lint PHẢI đọc từ CONFIG_DEFAULTS (`character_asset_budget`) và bảng PERFORMANCE_BUDGET §8, không ghi cứng trong script (R33); đổi giá trị trong tài liệu sở hữu PHẢI đổi kết quả lint mà không sửa code | FR-GAME-023 · AGENTS R33 | TC-UI-019 |
| F138-AC-12 | Asset PHẢI chỉ được tải từ nguồn đã liệt kê ở [research.md](research.md); với mỗi pack, license PHẢI được đọc trên trang nguồn lúc tải và trong file license của gói, văn bản license gốc PHẢI được lưu ở `src/game/assets/models/licenses/<pack>.txt`; pack PHẢI được tải vào thư mục tạm mới ngoài repo và xóa khi xong | FR-GAME-023 · ADR-0107 | TC-UI-019 |
| F138-AC-13 | Repo PHẢI chỉ chứa asset cuối (`.glb`, `.png`), script và công thức: không pack gốc, `.zip`, `.blend`, `.fbx`; `src/game/assets/LICENSES.md` PHẢI có dòng glob trỏ manifest đứng trên dòng `assets/models/**` tự làm để `lint_art.gd` vẫn đạt | FR-GAME-023 · ADR-0107 | TC-UI-019 |

---

### User Story 3 — Chuyển động có hồn, chuyển mượt (Priority: P1)

Bình (lớp 2) chạy nhún nhảy qua quảng trường, nhảy qua bậc thì nhân vật co chân rồi rơi và tiếp đất êm, dừng lại thì thở đều; bấm emote vẫy tay thì nhân vật nghiêng đầu cười. Không có cú giật khi đổi trạng thái.

**Why this priority**: Owner yêu cầu "chất lượng animation tốt nhất có thể"; clip là một nửa cảm nhận của nhân vật.

**Independent Test**: Đọc `anim_kid_a.glb` (node test + Blender): đủ 22 clip của bảng CHARACTER_SYSTEM §4.2 theo tên, độ dài và lặp đúng, `ground_speed` của `walk`/`run` = tốc độ trong CONFIG_DEFAULTS, dòng thời gian biểu cảm hợp lệ; clip lặp có khóa đầu = khóa cuối; mọi clip key đủ 8 xương + vị trí/scale `root` + scale `chest`; squash & stretch giữ thể tích; contact sheet và MP4 từng clip.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F138-AC-14 | `anim_kid_a.glb` PHẢI chứa bộ clip v2 của CHARACTER_SYSTEM §4.2 cùng tên, độ dài và chế độ lặp: locomotion `idle` (thở + chớp mắt), `walk`, `run`, `jump` (lấy đà → bật → trên không), `fall`, `land`, `sit`; emote `wave`, `celebrate`, `cheer`, `clap`, `dance`, `thank`, `apologize`, `nod`, `shake_head`, `think`, `sad_gentle` (khích lệ khi trả lời sai); tương tác `interact`, `pick_up`, `open`, `touch_board` — giữ mọi tên clip của F068 và F138 lượt đầu; tư thế nghỉ tay buông dọc thân; có lấy đà và quán tính, phù hợp trẻ em | FR-GAME-022 · FR-GAME-015 · [CHARACTER_SYSTEM §4.2](../../docs/01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138) | TC-UI-018 |
| F138-AC-15 | Mọi khung có chân trên đất của mọi clip PHẢI có điểm thấp nhất của đế giày ở y = 0 (sai số ≤ 1 mm); `walk`/`run` PHẢI được giải không trượt chân ở `walk_speed`/`run_speed` đọc từ CONFIG_DEFAULTS (R33) và ghi `extras.ground_speed`; clip PHẢI ghi `extras.face` chỉ dùng năm biểu cảm của bộ; PHẢI không có clip đánh, ngã chết, cầm vũ khí, lái xe, chế giễu, và không retarget clip của pack | FR-GAME-022 · FR-GAME-003 · [CHARACTER_SYSTEM §4](../../docs/01-game-design/CHARACTER_SYSTEM.md#4-animation-state-machine) | TC-UI-018 |
| F138-AC-16 | Mọi clip PHẢI key cùng tập track (quay của 8 xương, vị trí + scale của `root`, scale của `chest`) để blend không rơi về tư thế nghỉ; clip lặp PHẢI có khóa cuối bằng khóa đầu; squash & stretch PHẢI giữ thể tích (x·y·z trong 1 ± 0,02) | FR-GAME-022 · ADR-0103 | TC-UI-018 |
| F138-AC-17 | `render_previews.py` PHẢI xuất vào `specs/138-textured-characters/screenshots/` ảnh EEVEE với camera, ánh sáng, nền cố định: contact sheet các biến thể (dáng người × màu da, kiểu tóc × màu tóc, trang phục, phụ kiện, biểu cảm, LOD), contact sheet khung hình từng clip và turntable/clip dạng MP4; ảnh trước/sau so với nhân vật sinh bằng code | FR-GAME-022 · ADR-0107 | TC-UI-018 |

---

### User Story 4 — Tích hợp vào game, không mất tính năng (Priority: P2)

Chi (lớp 5) mở Tủ đồ đổi sang áo mưa, đổi màu tóc tím, trang bị kính tròn — nhân vật có texture đổi ngay; bạn của Chi trên máy chưa tải bộ mới vẫn thấy Chi bằng nhân vật cũ, không lỗi.

**Why this priority**: Asset chỉ có giá trị khi vào game; làm sau phase asset vì slot Godot đang bận (Clarifications).

**Independent Test**: Scene test GdUnit4: `AvatarBuilder.apply()` với mọi tổ hợp item/màu dùng model có texture; xóa một `.glb` → dùng mesh sinh bằng code của slot đó (`visual_fallback_used` không phát cho item có visual dự phòng); `set_expression` đổi mesh mặt; `AnimationTree` chuyển trạng thái với `chr_anim_blend_time`; ảnh so sánh Mobile/Compatibility.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F138-AC-18 | KHI `.glb` có texture của một slot có trên client, `AvatarBuilder` PHẢI dựng slot đó bằng model có texture gắn vào skeleton `kid_base` của `AvatarRig`; KHI thiếu file hoặc file không nạp được, PHẢI dùng mesh sinh bằng code (F068) của cùng item mà không lỗi; mọi item, dáng người, màu da, màu tóc, emote, luồng tạo nhân vật S02, Tủ đồ, RemotePlayer, thẻ hồ sơ PHẢI hoạt động như trước | FR-GAME-022 · FR-GAME-004 · FR-GAME-015 · [CHARACTER_SYSTEM §5.2](../../docs/01-game-design/CHARACTER_SYSTEM.md#52-item-definitions--hiển-thị) | TC-UI-018, TC-GAM-011 |
| F138-AC-19 | Màu da và màu tóc PHẢI áp qua tham số material dùng chung theo token `avatar.skin_tone`/`avatar.hair_color` (mặt nạ tô của atlas), đổi ngay trong preview, không dựng mesh mới; mắt, má, miệng PHẢI giữ màu atlas | FR-GAME-004 · AGENTS R32 | TC-UI-018 |
| F138-AC-20 | `AvatarBuilder.set_expression()` PHẢI đổi mesh mặt có texture theo biểu cảm và chớp mắt theo `avatar_blink` như hiện nay; `anim_driver.gd` PHẢI chọn biểu cảm theo trạng thái như CHARACTER_SYSTEM §4.1 | FR-GAME-022 · [CHARACTER_SYSTEM §4.1](../../docs/01-game-design/CHARACTER_SYSTEM.md#41-rig-kid_base-clip-và-biểu-cảm) | TC-UI-018 |
| F138-AC-21 | `AnimationTree` PHẢI dùng clip của `anim_kid_a.glb` cho mọi trạng thái của CHARACTER_SYSTEM §4 (gồm Fall, Land, Sit, Interact) với crossfade `chr_anim_blend_time`; KHI clip có texture chưa có, PHẢI dùng clip sinh bằng code (F068) | FR-GAME-003 · FR-GAME-022 | TC-UI-018 |
| F138-AC-22 | Model có texture PHẢI vẽ bằng shader cel + viền mực dùng chung (tham số từ token) trên renderer Mobile và Compatibility với ảnh so sánh đạt ngưỡng parity, có blob shadow trên Web như F068 | FR-GAME-022 · [PERFORMANCE_BUDGET §4](../../docs/08-game-client/PERFORMANCE_BUDGET.md#4-renderer-theo-nền-tảng) · ADR-0103 | TC-UI-007 |
| F138-AC-23 | Chọn model, màu, biểu cảm PHẢI nằm trong `AvatarBuilder`/`ItemVisual` (chỉ hiển thị); scene PHẢI không chứa quyết định sở hữu hay logic nghiệp vụ, server vẫn quyết định quyền sở hữu item | AGENTS R1 · AGENTS R5 · FR-GAME-004 | TC-GAM-011 |
| F138-AC-24 | Trang "Giấy phép" trong Cài đặt PHẢI liệt kê pack đồ họa nhập (tác giả, pack, license) sinh từ `model_manifest.json` khi build, không gõ tay | FR-GAME-023 · ADR-0107 | TC-UI-019 |

---

### User Story 5 — Đúng ngân sách máy tầm trung (Priority: P2)

Trong giờ ra chơi, 40 học sinh cùng đứng ở Quảng trường; điện thoại Android 4 GB của Dũng vẫn chạy 30 FPS và bản Web trên máy phòng tin học vẫn tải đầu dưới 40 MB.

**Why this priority**: Bắt buộc theo ADR-0057; ngân sách không đổi theo quyết định owner.

**Independent Test**: `lint_models.mjs --budget`; `ZoneBenchmark` Hub 40 avatar tổ hợp nặng nhất; `check-build-size.mjs` trên export Web; thiết bị lab.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F138-AC-25 | Mỗi avatar PHẢI dùng `_LOD0/_LOD1/_LOD2` theo khoảng cách và impostor > 30 m như CHARACTER_SYSTEM §5.2; Hub 40 avatar khác nhau PHẢI ≤ `scene_budget_hub` và ≥ 30 FPS (p10 ≥ 27) trên Android tầm trung preset Trung bình | FR-GAME-009 · NFR-COMP-001 · [PERFORMANCE_BUDGET §7](../../docs/08-game-client/PERFORMANCE_BUDGET.md#7-ngân-sách-theo-cảnh) | TC-PERF-027, TC-PERF-009 |
| F138-AC-26 | Asset nhân vật có texture trong PCK lõi PHẢI ≤ `chr_textured_core_budget` và tải đầu Web PHẢI vẫn ≤ 40 MB; job `size-check` PHẢI chặn khi vượt | NFR-COMP-004 · NFR-PERF-006 · [PERFORMANCE_BUDGET §11](../../docs/08-game-client/PERFORMANCE_BUDGET.md#11-thời-gian-tải-và-dung-lượng) | TC-PERF-027 |
| F138-AC-27 | Atlas PHẢI được nén theo nền tảng (ETC2/ASTC trên Android/iOS, S3TC/ETC2 trên Web) có mipmap; số material duy nhất của 40 avatar PHẢI là 3 (material dùng chung, tham số theo instance) | FR-GAME-009 · [PERFORMANCE_BUDGET §8](../../docs/08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) | TC-PERF-027 |

---

### User Story 6 — NPC cùng phong cách (Priority: P3)

Bưu tá Nhím và các NPC chính có cùng phong cách, rig và chuyển động với nhân vật học sinh của bản phát hành (hybrid).

**Why this priority**: Đồng bộ hình ảnh, nhưng NPC sinh bằng code vẫn dùng được.

**Independent Test**: `chr_npc_<tên>_a.res` là thân NPC skinned theo `kid_base` (phụ kiện gắn 100 % vào xương neo, không nướng mặt, trong ngân sách NPC); scene NPC dựng `AvatarRig` không dùng bộ có texture, phát bộ clip phát hành khi có, clip F068 khi không (Clarifications 2026-12-04).

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F138-AC-28 | Pipeline PHẢI xuất `chr_npc_postie_a`, `chr_npc_farmer_a`, `chr_npc_scholar_a` theo phong cách bản phát hành (hybrid, Clarifications 2026-12-04): thân F068 skinned theo `kid_base` với phụ kiện NPC dựng bằng script, trong ngân sách NPC chính; scene NPC PHẢI dựng chúng trên rig `kid_base` (không bao giờ dùng bộ có texture) với bộ clip phát hành khi có và clip F068 khi không | FR-GAME-022 · [CHARACTER_SYSTEM §4.2](../../docs/01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138) | TC-UI-018 |

### Edge Cases

- NẾU một avatar trang bị item mới của catalog mà bộ có texture chưa có file tương ứng, THÌ slot đó dùng mesh sinh bằng code, các slot khác vẫn có texture (không pha lẫn material lỗi).
- NẾU `body_scale` của dáng người làm phụ kiện lệch, THÌ phụ kiện vẫn theo xương neo (skinned 100%), không trôi.
- NẾU pack nguồn đổi phiên bản (sha256 gói khác), THÌ pipeline dừng và báo, không dựng âm thầm từ nguồn khác.
- NẾU renderer Compatibility không hỗ trợ nén ASTC, THÌ dùng ETC2/S3TC theo §14 PERFORMANCE_BUDGET.
- NẾU một tư thế clip làm tay xuyên đầu/thân (đầu chibi rất to: tay giơ thẳng chỉ tới má), THÌ biên độ được chỉnh trong `chr_anim.py` (tay giơ hình chữ V) trước khi đưa vào bộ.
- NẾU tốc độ thật khác `ground_speed` của clip đi/chạy, THÌ client đặt time scale = tốc độ / `ground_speed` để chân không trượt (tích hợp).
- NẾU owner không duyệt một biến thể, THÌ biến thể đó giữ mesh sinh bằng code (cờ `review.owner_approved = false` → client không dùng file).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-GAME-022 | Model nhân vật có texture: slot, rig, atlas, LOD, mặt, clip, tích hợp có dự phòng | [CHARACTER_SYSTEM §4.2](../../docs/01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138) |
| FR-GAME-023 | Nguồn CC0/MIT, tải và xử lý dữ liệu không tin cậy, manifest, lint, pipeline Blender tái lập, duyệt ảnh | [WORLD_RENDERING §8.5](../../docs/08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140), ADR-0107 |
| FR-GAME-004 (phần hiển thị) | Mọi tùy biến (da, tóc, trang phục, phụ kiện) trên model mới | [CHARACTER_SYSTEM §5](../../docs/01-game-design/CHARACTER_SYSTEM.md#5-customization) |
| FR-GAME-015 (phần hiển thị) | Luồng tạo nhân vật, 6 emote 3D mặc định trên model mới | [CHARACTER_SYSTEM §5.0, §7](../../docs/01-game-design/CHARACTER_SYSTEM.md#50-tạo-avatar-lần-đầu) |
| FR-GAME-003 (phần animation) | State machine dùng bộ clip mới, blend mượt | [CHARACTER_SYSTEM §4](../../docs/01-game-design/CHARACTER_SYSTEM.md#4-animation-state-machine) |
| FR-GAME-009 (phần nhân vật) | LOD, atlas nén, ngân sách nhân vật và tải đầu Web | [PERFORMANCE_BUDGET §8, §11](../../docs/08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) |

NFR: NFR-COMP-001, NFR-COMP-004, NFR-PERF-006, NFR-MAINT-007.

### Key Entities

- **CharacterPart**: một `.glb` của bộ (thân, tóc, trang phục, phụ kiện, mặt, NPC) skinned theo `kid_base`, có `_LOD0..2`, material theo tên.
- **CharacterAtlas**: `chr_kit_a_albedo.png` 512², RGB màu, alpha là mặt nạ tô.
- **ClipSet**: `anim_kid_a.glb` — mọi clip trên skeleton `kid_base`.
- **ModelManifest**: `packs` + `files` (nguồn, license, sha256, generator, review).
- **CharacterRecipe**: `chr_recipe.json` — nhân vật nguồn nào cho tóc/trang phục nào, ánh xạ màu nguồn → token, tham số LOD/bo tròn.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `character_asset_budget` | Ngân sách tam giác/xương/material/atlas của avatar (lint + benchmark) |
| `chr_textured_core_budget` | Dung lượng nhân vật có texture trong PCK lõi Web |
| `chr_anim_blend_time` | Crossfade giữa các clip |
| `avatar_blink` | Chớp mắt của mặt `neutral` |
| `scene_budget_hub`, `quality_presets` | Benchmark Hub 40 avatar, số nhân vật đầy đủ theo preset |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Asset tải về chỉ CC0-1.0/MIT, từ nguồn đã liệt kê, dữ liệu không tin cậy, manifest + lint, owner duyệt ảnh | ADR-0107 |
| Màu từ token, không hardcode | AGENTS R32 · NFR-MAINT-007 |
| Không logic trong scene, hiển thị không quyết định sở hữu | AGENTS R1 · AGENTS R5 |
| Mọi chuỗi trong schema manifest có giới hạn | AGENTS R28 |
| Ngưỡng đọc từ tài liệu sở hữu | AGENTS R33 |
| Mock/fixture gắn nhãn TEST DOUBLE; fixture là file tự sinh | AGENTS R17 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% item catalog hiện có (6 tóc, 6 trang phục, 4 phụ kiện), 4 dáng người, 6 màu da, 8 màu tóc, 5 biểu cảm, 10 clip của F068 có bản model/clip có texture tương ứng.
- **SC-002**: 0 file asset nhập thiếu bản ghi manifest, sha256 lệch hoặc license ngoài CC0-1.0/MIT (lint CI xanh).
- **SC-003**: Tổ hợp avatar nặng nhất ≤ `character_asset_budget` ở cả ba LOD.
- **SC-004**: Tải đầu Web ≤ 40 MB và nhân vật trong lõi ≤ `chr_textured_core_budget`; Hub 40 avatar ≥ 30 FPS trên Android tầm trung.
- **SC-005**: Owner duyệt ảnh xem trước (contact sheet + MP4) trước khi F138 chuyển Done.

## Ngoài phạm vi

- Slot trang phục tách `top`/`bottom`/`shoes` trong catalog và kinh tế (câu hỏi mở F138-1) — chỉ chuẩn bị mesh con.
- Item catalog mới (mũ, kính, xe lăn, gậy, máy trợ thính của pack) — đề xuất thêm sau (câu hỏi mở F138-2); không thêm item ở F138.
- Rig nhiều xương (ngón tay, khuỷu, gối), blend shape khuôn mặt, vật lý tóc/vải.
- Dựng lại asset bằng Blender trong CI (CI chỉ chạy lint Node; dựng lại là bước của người dựng asset).
- Sân chơi và môi trường → [F140](../140-playground-3d/spec.md).

## Assumptions

- Blender 4.5 LTS có trên máy dựng asset (owner 2026-11-29); CI không cần Blender.
- Godot 4.x của repo nhập được `.glb` có skin `kid_base` và cho gán material ngoài theo tên; shader cel hiện có mở rộng được cho texture + mặt nạ tô (việc tích hợp, US4).
- Câu hỏi mở cho owner: F138-1 tách slot trang phục; F138-2 thêm item hỗ trợ (kính, máy trợ thính, xe lăn) từ pack; F138-3 duyệt bộ ảnh (SC-005); F138-4 draw call Hub 40 người — 2026-12-03 đã bỏ viền ở LOD1+ và giảm `full_characters` 6/10/20 (Clarifications), 2026-12-04 gộp mảnh avatar F068 + impostor MultiMesh, impostor không nhãn tên: Hub 40 avatar trong 100 draw call (Mobile 79, Compatibility 100), còn mở primitive Mobile (bóng nắng); F138-5 đã đóng (2026-12-04): NPC theo phong cách hybrid, phụ kiện NPC dựng bằng script (Clarifications).
