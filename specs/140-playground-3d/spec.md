# Feature Specification: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Feature Branch**: `140-playground-3d` · **Created**: 2026-11-29 · **Status**: In progress · **Module**: `src/game/` (+ `src/game/tools/blender/`, CI) · **Mốc**: M6 · **Phụ thuộc**: F094 (Vườn Bạn Bè `social_zone`), F138 (pipeline Blender, manifest, `lint_models.mjs`, clip `sit`), F071 (điểm neo theo seed, `gen_greybox_zones.mjs`), F133 (export, size-check)
**Input**: Owner 2026-11-29: "một SÂN CHƠI 3D chuyên nghiệp, đẹp, dựng bằng Blender: mặt sân, hàng rào bao quanh, cổng vào, khu trang trí; cây, tiểu cảnh, đạo cụ môi trường tạo chiều sâu; bố cục đủ chỗ cho nhân vật đi lại và tương tác (navmesh/collision, không góc chết); mỗi phần tử là model riêng tái sử dụng (`prop_*`/`env_*`/`veg_*` .glb, hàng rào/lối đi dạng mô-đun); vật liệu, màu (từ design/game-tokens), ánh sáng và bóng hài hòa (LightmapGI bake + một mặt trời cho bóng nhân vật, sương nhẹ, chạy trên Mobile và Compatibility/Web); ưu tiên chất lượng hình, không khối primitive thô; chỉ nguồn CC0 (Kenney Nature/City/Furniture, Quaternius Nature/Stylized), license từng file; quyết định trong spec sân chơi nằm đâu trong WORLD_DESIGN". Quyết định: [ADR-0107](../../docs/adr/ADR-0107-asset-do-hoa-nhap-co-texture-cc0-mit-dung-bang-blender-headless.md). FR nguồn: FR-GAME-024, FR-GAME-023, FR-GAME-001, FR-GAME-009; NFR-COMP-001, NFR-PERF-006, NFR-MAINT-007.

## Clarifications

### Session 2026-11-29 (quyết định owner và orchestrator)

- Q: Sân chơi nằm đâu trong thế giới? → A: Một **khu có hàng rào của Vườn Bạn Bè** (`social_zone`, Thị trấn Trung Tâm), phía đông lối chính, tên song ngữ **Sân Chơi Bạn Bè · *Friendship Playground***; thay góc "sân chơi (xích đu, bập bênh)" sinh bằng code của F094. Lý do: Vườn Bạn Bè đã mang mục đích "gặp bạn, vui chơi nhẹ" ([WORLD_DESIGN §4.1](../../docs/01-game-design/WORLD_DESIGN.md#41-thị-trấn-trung-tâm-a-c-f)), chung instance với bạn bè/party; **không** thêm `area_id`, vùng hay cổng gió mới nên không đổi API, seed thế giới, điều kiện mở khóa, `zone_lint`. Đã loại: khu trong Main Hub (Quảng trường đã kín chỗ và ngân sách `scene_budget_hub` sát trần — 148,6k/150k), vùng riêng (thêm `area_id`, seed, cổng, bản đồ, instance — lớn hơn nhu cầu). [Proposed — orchestrator 2026-11-29, owner duyệt qua ảnh; ghi ở WORLD_DESIGN §4.1]
- Q: Nguồn asset? → A: Chỉ CC0 từ Kenney/Quaternius theo [research.md](research.md) (agent được tải, ADR-0107 mục 3–4); phần tử không có trong pack CC0 phù hợp (thiết bị chơi: cầu trượt, xích đu, bập bênh, khung leo, vòng quay, hố cát, cổng vòm) dựng bằng **script Blender first-party** (MIT) với khối bo tròn, vát cạnh, vật liệu token — không khối primitive thô. [Confirmed — owner 2026-11-29 nguồn CC0 · phần tự dựng Proposed]
- Q: Thiết bị chơi có tương tác vật lý (trượt, đu)? → A: Không ở F140: thiết bị là cảnh trang trí an toàn; ghế, ghế picnic, xích đu có điểm `seat` (chỉ hiển thị cục bộ, clip `sit` của F138, không logic server); trượt/đu là câu hỏi mở F140-1. [Proposed]
- Q: Bake ánh sáng chạy ở đâu? → A: `LightmapGI` bake trong Godot editor ở bước tích hợp (không bake lúc chạy, WORLD_RENDERING §6.1), texel `lightmap_texel_size`, lightmap trong gói vùng `social_zone`; một `DirectionalLight3D` thời gian thực cho bóng nhân vật (Mobile), blob shadow trên Web (Compatibility không có bóng nắng realtime). Blender chỉ dựng model (+ UV2 khi pack có sẵn; ngược lại Godot sinh UV2 khi import). [Proposed]
- Q: Làm trong lượt này? → A: Lượt 2026-11-29 chỉ viết spec; dựng asset sân chơi là job sau (sau phase asset của F138, dùng chung pipeline/lint); tích hợp Godot là job thứ ba. [Confirmed — owner 2026-11-29]

### Session 2026-11-29 (job asset T001–T018) [Confirmed — owner "chốt hết"]

- Q: Gói CC0 nào được dùng? → A: Kenney Nature Kit 2.1 (cây, bụi, nấm, đá, gốc cây), Platformer Kit 4.1 (thông, hoa, dương xỉ), Fantasy Town Kit 2.0 (đèn), City Kit Suburban 2.0 (bồn hoa); Furniture Kit rà nhưng không dùng (đồ trong nhà); Quaternius không dùng (MegaKit: luồng tải itch.io tự động bị từ chối; Ultimate Stylized Nature: lá thẻ alpha + normal map không hợp atlas token/cel) — chi tiết [research R4](research.md#r4-kết-quả-lượt-tải).
- Q: Kích thước và vị trí khu? → A: hàng rào 14 × 20 m (7 × 10 mô-đun 2 m), gốc `origin` = (15, 0, 10) của `social_zone` (x 8…22, z 0…20), cổng ở cạnh tây z 6…10 thẳng hàng spawn `social_zone.default` (z = 8); cây bóng mát ngoài rìa bắc/nam, tiểu cảnh ngoài hàng rào phía tây nam, dải 1,5 m giữa hàng rào đông và biên vùng để đi lại. Nguồn: `src/game/tools/blender/playground_layout.json`.
- Q: Mô-đun hàng rào/lối đi? → A: mô-đun 2 m chạy theo +X từ pivot đầu đoạn; hàng rào = đoạn thẳng (2 thanh ngang + 6 cọc màu), trụ (`fence_post`) ở mỗi mối nối, trụ góc (`fence_corner`) ở 4 góc, cổng vòm cầu vồng = 2 mô-đun (lòng cổng 3,06 m ≥ 2 × `playground_min_clearance`); lối đi = ô 2 × 2 m rộng 1,6 m (thẳng, cong 1/4 nối cạnh tây ↔ giữa cạnh bắc, ngã ba) — kiểm ± 1 mm ở `modules.test.mjs`.
- Q: Quy tắc khoảng trống khi vật đặt sát hàng rào hoặc thành cụm? → A: mọi cặp vật cản ≥ `playground_min_clearance`, trừ vật khai báo `attach: fence` (ghế, đèn, bồn hoa, biển) được cách hàng rào ≤ `attach_tolerance_m` = 0,35 m và thành viên một cụm (`group`: cây + bụi gốc, tiểu cảnh) được chạm nhau; xích đu có `keepout` 3,6 × 3,2 m cho vùng đu. Kiểm bằng `layout.test.mjs` (va chạm đọc từ nút `-colonly` của `.glb`).
- Q: Atlas và material? → A: một atlas zone `env_playground_a_albedo.png` 512² (ô 32 px phẳng hoặc dải màu giữa hai token / trộn token), một material `env_playground_a` cho mọi model sân chơi, `.glb` không nhúng ảnh (Godot gán material theo tên, như nhân vật F138); điểm ngồi là nút rỗng `seat_<i>` trong `.glb`.
- Q: Có thêm thú nhún không? → A: có — thú nhún hình ong (bạn của Chú Ong Kết Nối) và bọ rùa, là cảnh trang trí có điểm `seat`, như các thiết bị khác (không vật lý, câu hỏi mở F140-1 giữ nguyên).

### Session 2026-12-03 (job tích hợp Godot T019–T030) [Confirmed — owner "chốt hết": phương án an toàn nhất]

- Q: Bản phát hành có dùng sân chơi khi owner chưa duyệt ảnh (T018)? → A: Cùng quy tắc manifest của F138: client chỉ vẽ bộ sân chơi khi **mọi** file của `social_zone` trong manifest có `review.agent_checked` và (bản release) `review.owner_approved` (`TexturedKit.zone_kit_approved`); ngược lại vẽ góc sân chơi F094 (mesh `prop_social_playground_a` + va chạm) làm dự phòng như ADR-0107 mục 1 — không xóa asset sinh bằng code. Bản debug/editor (ảnh, benchmark, test) vẽ bộ sân chơi. Góc F094 bỏ khỏi `LAYOUT`/`BLOCKED` của `zone_social_art.gd` (vùng x 3,6…24,4, z −3,5…23,5 không rải cây/hoa ngẫu nhiên), cát dưới góc F094 chuyển vào mesh dự phòng.
- Q: Dựng scene thế nào? → A: `tools/gen_playground.mjs` sinh `Playground.tscn` từ `playground_layout.json` + `.glb` (một nguồn với ảnh Blender và test bố cục; `--check` trong cổng): phần tử duy nhất là instance `.glb` (importer chuyển `-colonly` thành va chạm, giữ `seat_<i>`), hàng rào/cây/bụi/hoa là `MultiMeshInstance3D` (`PlaygroundMultiMesh`) với va chạm lồi đọc từ nút `-colonly`; `PlaygroundRoot` (@tool) đặt LOD theo `env_lod_distances` [Proposed 10 / 25 m], material dùng chung `env_playground_a` (atlas, nén VRAM + mipmap) và bản không viền `env_playground_a_flat` cho mặt sân/lối đi/hoa.
- Q: Mật độ hoa theo preset? → A: Dùng cơ chế `decor` hiện có (ZoneArtQuality `decor_density` 25/60/100 %) trên tập rải ở mật độ `high` đã xáo trộn, thay vì mật độ riêng từng vùng của bố cục (tỉ lệ thấp/cao của bố cục 0,21–0,33 / 0,57–0,67 ≈ 0,25 / 0,6) — một quy tắc mật độ cho mọi vùng.
- Q: Hàng rào vẽ bằng MultiMesh có bake lightmap được không? → A: Không (MultiMesh nhận ánh sáng động + probe, WORLD_RENDERING §7); theo chỉ đạo coordinator hàng rào/cây/hoa là MultiMesh; chỉ LOD0 của mặt sân, thiết bị, ghế, đèn, cổng được bake.
- Q: Ngồi trên ghế? → A: `seat` là Interactable cục bộ (prompt "Ngồi"); dùng nó thì avatar (chỉ hình) dời lên điểm `seat_<i>` và chạy clip `sit`, thân nhân vật đứng yên tại chỗ; di chuyển/nhảy thì đứng dậy; không gọi server, không quy tắc nghiệp vụ.

### Session 2026-12-03 — duyệt phát hành (T018, T030) [Confirmed — owner delegated approval 2026-12-03]

- Q: Owner duyệt ảnh xem trước và ảnh trong game của Sân Chơi Bạn Bè? → A: **Duyệt** (owner giao quyền duyệt ảnh cho orchestrator). Mọi file `social_zone` của manifest đặt `review.owner_approved: true` (ADR-0107 mục 7, `lint_models.mjs` xanh) nên bản phát hành vẽ sân chơi; góc F094 chỉ còn là dự phòng khi thiếu file. Không sửa cổng trong code.
- Q: Bot 10 phút và tap-to-move (T029, phần còn lại của F140-AC-03)? → A: Test GdUnit trong suite thường: bot chạy 10 phút **thời gian game** bằng bước vật lý 60 Hz của `PlayerController` thật (không chờ frame, vài giây thời gian máy), seed cố định; tap-to-move bám navmesh (điểm chạm dời về điểm navmesh gần nhất, đi theo `map_get_path`; vùng chưa có navmesh đi thẳng như cũ).

### Session 2026-12-04 — primitive Mobile của `social_zone` [Confirmed — owner "chốt hết"]

- Q: `social_zone` trên Mobile 185,6k primitive > `scene_budget_zone` 120k (pass bóng nắng) — giảm thế nào mà không đổi hình ảnh? → A: mảnh có LOD đổ bóng từ LOD1 (bản sao chỉ-đổ-bóng phủ khoảng LOD0): 169,7k, draw call không đổi, ảnh trước/sau giống nhau. Phần còn vượt chỉ giảm được bằng cách đổi hình ảnh (bỏ bóng vật tĩnh, rút khoảng bóng, cắt hoa cỏ xa) hoặc bake bóng nắng vào lightmap trong editor — chưa làm, quyết sau khi đo thiết bị lab (PERFORMANCE_BUDGET §8).

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Sân chơi đẹp, đi lại được, an toàn (Priority: P1) 🎯 MVP

An (lớp 3) cùng ba bạn trong party đi từ quảng trường Vườn Bạn Bè qua cổng vòm vào Sân Chơi Bạn Bè: có cầu trượt, xích đu, hố cát, hàng cây bóng mát; cả nhóm chạy vòng quanh, ngồi lên xích đu và ghế, không ai bị kẹt ở góc nào.

**Why this priority**: Giá trị chính của feature; bố cục quyết định mọi asset cần dựng.

**Independent Test**: Scene test Godot headless của `social_zone` có sân chơi: navmesh phủ sân, mọi điểm navmesh tới được từ cổng, bot đi ngẫu nhiên 10 phút + tap-to-move tới mọi ô lưới 1 m không kẹt; `gen_greybox_zones.mjs --check` sạch; collision không chắn spawn/cổng gió/điểm neo; 40 nhân vật đặt cùng lúc không chồng nhau.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F140-AC-01 | Sân Chơi Bạn Bè PHẢI nằm trong scene `social_zone` (khu có hàng rào phía đông lối chính) mà không thêm `area_id`, cổng gió, điểm neo hay thay đổi seed thế giới; spawn `social_zone.default`, cổng `portal.social.to_hub`, `npc.buzzy`, `collectible.social.flower_seed` PHẢI giữ vị trí và không bị collision chắn; `gen_greybox_zones.mjs --check` và `zone_lint.gd` PHẢI sạch | FR-GAME-024 · [WORLD_DESIGN §4.1](../../docs/01-game-design/WORLD_DESIGN.md#41-thị-trấn-trung-tâm-a-c-f) · [WORLD_RENDERING §10](../../docs/08-game-client/WORLD_RENDERING.md#10-kiểm-thử--nghiệm-thu-một-zone) | TC-WLD-007 |
| F140-AC-02 | Sân chơi PHẢI có mặt sân (cỏ + nền mềm có màu), hàng rào thấp bao quanh, một cổng vào có vòm hướng về quảng trường, và các khu: cầu trượt, xích đu, bập bênh, khung/nhà leo thấp, hố cát, vòng quay chậm, ghế và chỗ ngồi picnic, bồn hoa/tiểu cảnh, cây bóng mát quanh rìa, đèn, biển hình không chữ | FR-GAME-024 · [WORLD_DESIGN §4.1](../../docs/01-game-design/WORLD_DESIGN.md#41-thị-trấn-trung-tâm-a-c-f) | TC-UI-020 |
| F140-AC-03 | Navmesh PHẢI phủ toàn bộ mặt sân đi được; mọi điểm navmesh trong sân PHẢI tới được từ cổng; lối đi và khoảng trống giữa hàng rào, thiết bị, ghế, cây PHẢI ≥ `playground_min_clearance`, cổng ≥ 2 × `playground_min_clearance`; bot đi ngẫu nhiên 10 phút và tap-to-move PHẢI không kẹt | FR-GAME-024 · FR-GAME-003 · [WORLD_RENDERING §10](../../docs/08-game-client/WORLD_RENDERING.md#10-kiểm-thử--nghiệm-thu-một-zone) | TC-WLD-007 |
| F140-AC-04 | Collision PHẢI là hình đơn giản hóa (hậu tố `-col`/`-colonly`, hộp/trụ) cho hàng rào, cổng, thiết bị, ghế, thân cây; cỏ, hoa, đá nhỏ PHẢI không có collision; hàng rào PHẢI thấp hơn tầm camera (không chắn SpringArm) | FR-GAME-024 · [WORLD_RENDERING §8.1](../../docs/08-game-client/WORLD_RENDERING.md#81-quy-chuẩn) · [CHARACTER_SYSTEM §3](../../docs/01-game-design/CHARACTER_SYSTEM.md#3-camera-controller) | TC-WLD-007 |
| F140-AC-05 | Sân PHẢI đủ chỗ cho `hub_instance_capacity` nhân vật đứng cùng lúc không chồng nhau (bán kính 0,4 m mỗi người) trên phần navmesh trong hàng rào | FR-GAME-024 · [WORLD_DESIGN §9](../../docs/01-game-design/WORLD_DESIGN.md#9-capacity-và-instance-adr-0012) | TC-WLD-007 |
| F140-AC-06 | Ghế, ghế picnic và xích đu PHẢI có điểm `seat` (kind `seat` của `Interactable`) chỉ hiển thị cục bộ (ngồi bằng clip `sit` khi có, F138), PHẢI không gọi server và không có logic trong scene | FR-GAME-024 · AGENTS R1 · [WORLD_RENDERING §5](../../docs/08-game-client/WORLD_RENDERING.md#5-interactive-objects) | TC-WLD-007 |
| F140-AC-07 | Sân chơi PHẢI an toàn và phù hợp lớp 1–9: thiết bị cao ≤ 2,5 m, bo tròn, không vật sắc/nguy hiểm; không chữ, logo, thương hiệu hay nội dung học tập trong scene (R2); `zone_lint.gd` (từ khóa an toàn) PHẢI đạt | FR-GAME-024 · AGENTS R2 · [CHILD_SAFETY](../../docs/10-security/CHILD_SAFETY.md) | TC-UI-020 |

---

### User Story 2 — Mỗi phần tử là model mô-đun tái sử dụng, nguồn CC0 có kiểm (Priority: P1)

Level designer kéo thêm ba đoạn hàng rào thẳng và một trụ góc vào sân, chúng khớp nhau đúng mô-đun; CI báo đỏ nếu ai đó đưa vào một cây 6.000 tam giác hay một model không có bản ghi license.

**Why this priority**: Owner yêu cầu "mỗi phần tử là model riêng tái sử dụng" và "license từng file"; lint chặn trước khi commit asset.

**Independent Test**: `lint_models.mjs` trên thư mục `textured/` của `prop`/`env`/`veg`: mọi file có bản ghi, license CC0-1.0/MIT, sha256 khớp, đúng ngân sách theo `budget_class`; test ghép mô-đun hàng rào/lối đi (đầu đoạn khớp lưới mô-đun ± 1 mm); contact sheet từng model.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F140-AC-08 | Mỗi phần tử sân chơi PHẢI là một `.glb` riêng tái sử dụng theo tên §8.1 (`prop_playground_<tên>_<biến thể>`, `env_playground_<tên>_<biến thể>`, `veg_<loài>_<biến thể>`); hàng rào và lối đi PHẢI là mô-đun (đoạn thẳng, góc, trụ, cổng; lối thẳng, cong, ngã ba) cùng chiều dài mô-đun, ghép khớp lưới ± 1 mm | FR-GAME-024 · [WORLD_RENDERING §8.1](../../docs/08-game-client/WORLD_RENDERING.md#81-quy-chuẩn) | TC-UI-020 |
| F140-AC-09 | Model nhập PHẢI chỉ từ pack CC0/MIT đã liệt kê ở [research.md](research.md) (Kenney Nature/City/Furniture…, Quaternius Nature/Stylized…), license kiểm trên trang + file license của gói, xử lý như dữ liệu không tin cậy; phần tử không có trong pack PHẢI dựng bằng script Blender first-party (MIT) với khối bo tròn/vát cạnh, không khối primitive thô | FR-GAME-024 · FR-GAME-023 · ADR-0107 · ADR-0103 | TC-UI-019 |
| F140-AC-10 | Mọi file PHẢI có bản ghi `model_manifest.json` và qua `lint_models.mjs` với `budget_class` của PERFORMANCE_BUDGET §8 (`prop_small` ≤ 500 tam giác; `prop_large` ≤ 3k/1k; `building` ≤ 10k/4k/1k; `vegetation` cây ≤ 2k; `terrain` tổng ≤ 40k mỗi zone; texture atlas zone lũy thừa 2 trong giới hạn §8) | FR-GAME-023 · FR-GAME-009 · [PERFORMANCE_BUDGET §8](../../docs/08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) | TC-UI-019, TC-PERF-028 |
| F140-AC-11 | Mọi model PHẢI theo §8.1 (1 unit = 1 m, Y-up, nhìn −Z, pivot đáy giữa, LOD `_LOD0/_LOD1` cho model > 1k tam giác) và tô lại màu từ design token (`art.palette.*`, `env.*` — R32), không giữ màu gốc của pack khi token tương ứng đã có | FR-GAME-024 · AGENTS R32 · NFR-MAINT-007 | TC-UI-019 |

---

### User Story 3 — Ánh sáng, vật liệu và chiều sâu hài hòa trên mọi nền tảng (Priority: P2)

Bình mở Vườn Bạn Bè trên máy tính phòng tin học (bản Web) và điện thoại: sân chơi có bóng đổ mềm dưới cây và thiết bị, sương nhẹ phía xa, màu hài hòa với phần còn lại của vùng; nhân vật có bóng (Android) hoặc blob shadow (Web).

**Why this priority**: Owner yêu cầu chất lượng hình là ưu tiên; làm sau khi bố cục và asset có.

**Independent Test**: Ảnh Godot Mobile/Compatibility cùng góc (TC-UI-007), bake lightmap thành công, ảnh xem trước Blender từng model và toàn cảnh.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F140-AC-12 | Mặt sân, hàng rào, cổng, thiết bị, ghế PHẢI được bake `LightmapGI` với `lightmap_texel_size` (vật nhỏ và cây lặp không bake, dùng probe); PHẢI có đúng một `DirectionalLight3D` thời gian thực cho bóng nhân vật, sương theo token `env.*` của vùng, ambient/tonemap theo WORLD_RENDERING §7; kết quả PHẢI hiển thị trên Mobile và Compatibility với ảnh so sánh đạt ngưỡng parity | FR-GAME-024 · FR-GAME-009 · [WORLD_RENDERING §7](../../docs/08-game-client/WORLD_RENDERING.md#7-lighting) | TC-UI-020, TC-UI-007 |
| F140-AC-13 | Rìa sân PHẢI có cây bóng mát, bụi, bồn hoa, tiểu cảnh tạo chiều sâu; vật lặp ≥ 10 bản PHẢI vẽ bằng `MultiMeshInstance3D`; mật độ trang trí và `visibility_range_end` PHẢI theo preset (`quality_presets`) | FR-GAME-024 · [PERFORMANCE_BUDGET §13](../../docs/08-game-client/PERFORMANCE_BUDGET.md#13-kỹ-thuật-tối-ưu-bắt-buộc) | TC-PERF-028 |
| F140-AC-14 | `render_previews.py` PHẢI xuất contact sheet từng model (cùng camera/ánh sáng) và ảnh/MP4 toàn cảnh bố cục sân chơi vào `specs/140-playground-3d/screenshots/`; ảnh trong game trước/sau trên hai renderer khi tích hợp; owner duyệt (`review.owner_approved`) trước Done | FR-GAME-024 · ADR-0107 | TC-UI-020 |

---

### User Story 4 — Đúng ngân sách vùng (Priority: P2)

Vườn Bạn Bè có sân chơi vẫn chạy 30 FPS trên Android tầm trung với 40 người, và gói vùng tải nhanh trên đường truyền trường.

**Why this priority**: Bắt buộc theo ADR-0057.

**Independent Test**: `ZoneBenchmark --area=social_zone` Mobile + Compatibility; `check-build-size.mjs` gói vùng.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F140-AC-15 | `social_zone` có sân chơi PHẢI ≤ `scene_budget_zone` trên Mobile và Compatibility (vượt > 5% chặn merge theo `perf_budget_tolerance_ci`) và ≥ 30 FPS trên Android tầm trung preset Trung bình | FR-GAME-009 · NFR-COMP-001 · [PERFORMANCE_BUDGET §7](../../docs/08-game-client/PERFORMANCE_BUDGET.md#7-ngân-sách-theo-cảnh) | TC-PERF-028 |
| F140-AC-16 | Gói nội dung `social_zone` (model, atlas, lightmap) PHẢI ≤ 40 MB nén (`build_size`); texture PHẢI nén theo nền tảng có mipmap | NFR-PERF-006 · [PERFORMANCE_BUDGET §11](../../docs/08-game-client/PERFORMANCE_BUDGET.md#11-thời-gian-tải-và-dung-lượng) | TC-PERF-028 |

### Edge Cases

- NẾU 40 người cùng dồn vào cổng, THÌ cổng đủ rộng (≥ 2 × `playground_min_clearance`) và không có collision vô hình chặn.
- NẾU học sinh lớp 1–3 dùng tap-to-move chạm vào thiết bị chơi, THÌ đường đi tới điểm gần nhất trên navmesh, không đứng kẹt trên nóc thiết bị.
- NẾU preset Thấp tắt bóng nắng, THÌ nhân vật dùng blob shadow, lightmap vẫn giữ bóng tĩnh.
- NẾU bake lightmap vượt dung lượng gói vùng, THÌ tăng `lightmap_texel_size` (giảm độ phân giải) trước khi bỏ bake (đề xuất owner duyệt).
- NẾU pack CC0 thiếu một phần tử, THÌ dựng bằng script first-party và ghi trong research; không dùng nguồn ngoài danh sách.
- NẾU người chơi đứng sau hàng rào nhìn vào, THÌ camera không bị hàng rào chắn (hàng rào thấp).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-GAME-024 | Sân Chơi Bạn Bè: vị trí, bố cục, thành phần, đi lại, tương tác ngồi, ánh sáng, chiều sâu | [WORLD_DESIGN §4.1](../../docs/01-game-design/WORLD_DESIGN.md#41-thị-trấn-trung-tâm-a-c-f), [WORLD_RENDERING §7](../../docs/08-game-client/WORLD_RENDERING.md#7-lighting) |
| FR-GAME-023 | Nguồn CC0, manifest, lint, pipeline Blender tái lập, duyệt ảnh | [WORLD_RENDERING §8.5](../../docs/08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140), ADR-0107 |
| FR-GAME-001 (phần hình ảnh) | Thế giới 3D thân thiện, phong cách ADR-0103 | [WORLD_DESIGN §11](../../docs/01-game-design/WORLD_DESIGN.md#11-art-direction) |
| FR-GAME-009 (phần vùng) | Ngân sách vùng, MultiMesh, bake, nén texture | [PERFORMANCE_BUDGET §7, §8, §13](../../docs/08-game-client/PERFORMANCE_BUDGET.md#7-ngân-sách-theo-cảnh) |

NFR: NFR-COMP-001, NFR-PERF-006, NFR-MAINT-007.

### Key Entities

- **PlaygroundLayout**: công thức bố cục (vị trí khu, hàng rào theo mô-đun, cổng, lối đi, điểm `seat`, vùng rải cây) — dữ liệu dựng, không nội dung học tập.
- **EnvModel**: một `.glb` `prop_*`/`env_*`/`veg_*` có `budget_class`, LOD, collision, material atlas zone.
- **ModelManifest**: như F138 (`packs` + `files`).

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `playground_min_clearance` | Bề rộng lối đi/khoảng trống tối thiểu, cổng ≥ 2 lần |
| `lightmap_texel_size` | Độ phân giải lightmap của phần tĩnh |
| `hub_instance_capacity` | Số người phải đứng vừa trong sân |
| `scene_budget_zone`, `perf_budget_tolerance_ci`, `build_size`, `quality_presets` | Ngân sách vùng, gói vùng, mật độ trang trí |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Asset tải về chỉ CC0-1.0/MIT, từ nguồn đã liệt kê, dữ liệu không tin cậy, manifest + lint, owner duyệt ảnh | ADR-0107 |
| Màu từ token, không hardcode | AGENTS R32 · NFR-MAINT-007 |
| Không logic, chữ, nội dung học tập trong scene | AGENTS R1 · AGENTS R2 |
| Phong cách Chibi anime cartoon 3D (khối tròn, vát cạnh) | ADR-0103 |
| Ngưỡng đọc từ tài liệu sở hữu | AGENTS R33 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% thành phần của F140-AC-02 có mặt, mỗi phần tử một `.glb` riêng qua lint.
- **SC-002**: 0 điểm kẹt sau 10 phút bot ngẫu nhiên; 100% ô lưới 1 m của navmesh trong sân tới được từ cổng.
- **SC-003**: `social_zone` có sân chơi ≤ `scene_budget_zone` trên Mobile và Compatibility; gói vùng ≤ 40 MB.
- **SC-004**: Owner duyệt ảnh xem trước và ảnh trong game trước khi F140 chuyển Done.

## Ngoài phạm vi

- Trượt cầu trượt, đu xích đu, quay vòng quay có vật lý/animation riêng (câu hỏi mở F140-1).
- Mini-game hay quest gắn sân chơi (dùng cơ chế quest/mini-game hiện có, nội dung CMS — feature sau).
- Vùng/`area_id` mới, đổi seed thế giới, API.
- Nhân vật có texture → [F138](../138-textured-characters/spec.md).

## Assumptions

- Pipeline Blender, manifest và `lint_models.mjs` của F138 có trước (dùng chung; F140 thêm `budget_class` môi trường nếu F138 chưa có).
- Godot editor (GPU) có trong bước tích hợp để bake `LightmapGI`; Compatibility của Godot 4.x hỗ trợ hiển thị lightmap đã bake.
- Câu hỏi mở cho owner: F140-1 tương tác trượt/đu; F140-2 duyệt vị trí (khu của Vườn Bạn Bè) và bố cục qua ảnh; F140-3 thêm sân chơi theo mùa/sự kiện (gói trang trí World Event).
