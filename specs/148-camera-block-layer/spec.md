# Feature Specification: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

**Feature Branch**: `148-camera-block-layer` · **Created**: 2026-12-06 · **Status**: In progress · **Module**: `src/game/` · **Mốc**: M3 · **Phụ thuộc**: F062, F068, F093, F094, F096
**Input**: Lỗi tìm thấy khi chạy thật Godot (2026-12-06): ở Quảng trường Tia Sáng, đứng sát bức tường biên vô hình phía nam (z ≈ 27,5), `SpringArm3D` của camera góc ba co còn ≈ 0,36 m và camera chui vào đầu nhân vật. [CHARACTER_SYSTEM §3](../../docs/01-game-design/CHARACTER_SYSTEM.md#3-camera-controller) yêu cầu "SpringArm tránh tường, có collision mask riêng `camera_block`", nhưng client chưa có lớp đó: `project.godot` không đặt tên lớp vật lý, mọi body ở lớp 1, `SpringArm3D` của `Player.tscn` dùng mask mặc định (lớp 1) nên va vào tường biên cao 2 m (hàng rào nhìn thấy chỉ cao 1,1 m; lối mở nhìn ra hồ ở phía nam không có hàng rào). Ngoài ra `CameraRig` kẹp zoom 3–9 m và góc nghiêng −60°…−5°, lệch với `camera_distance` 4–8 m và −10°…−55° của tài liệu sở hữu. Chỉ đổi client; không đổi contract, server hay luật nghiệp vụ (AGENTS R1, R33, R34). FR nguồn: FR-GAME-003 (camera controller); FR-GAME-009 (máy tầm trung — kiểm thêm mỗi khung phải rẻ); NFR-COMP-001.

## Clarifications

### Session 2026-12-06

Điểm tài liệu sở hữu đã định nghĩa ghi [Confirmed] kèm nguồn. Điểm tài liệu chưa định nghĩa được chốt bằng lựa chọn an toàn nhất cho học sinh lớp 1–9 và ghi [Proposed] (theo AGENTS §1 mục 5); khi hiện thực, mỗi điểm [Proposed] được ghi vào tài liệu sở hữu và CONFIG_DEFAULTS kèm nhãn [Proposed] (task T019).

- Q: Lớp `camera_block` là gì và va chạm nào thuộc lớp đó? → A: [Confirmed — CHARACTER_SYSTEM §3] SpringArm chỉ va với lớp riêng `camera_block`. [Proposed] Sơ đồ lớp vật lý 3D tối thiểu để không đổi hành vi di chuyển: lớp 1 tên `world` (mọi va chạm chặn di chuyển như hôm nay: mặt đất, công trình, tường biên; `CharacterBody3D` của người chơi và `Area3D` của vật tương tác vẫn dùng lớp/mask 1), lớp 2 tên `camera_block` (chỉ hình học **nhìn thấy được**). Body hình học thật thuộc cả lớp 1 và 2; tường biên chỉ thuộc lớp 1; `collision_mask` của `SpringArm3D` chỉ có lớp 2. Bảng lớp được ghi ở [WORLD_RENDERING §2](../../docs/08-game-client/WORLD_RENDERING.md#2-cấu-trúc-scene-theo-zone) (nơi sở hữu cây node và va chạm của zone), CHARACTER_SYSTEM §3 chỉ link.
- Q: "Hình học thật" và "tường vô hình" phân biệt thế nào? → A: [Proposed] Tường biên của mọi vùng (`Boundary{North,South,East,West}Collision`; ở Hub là `Hedge*Collision`) là giới hạn đi lại cao 2 m, phần nhìn thấy (hàng rào 1,1 m — `hub_art.gd`, `ZoneKit.BOUNDARY_HEIGHT`) luôn thấp hơn gốc camera (1,4 m, `CameraRig` trong `Player.tscn`), và camera luôn ở trên gốc vì góc nghiêng luôn âm — nên tường biên được coi là **tường vô hình** (không thuộc `camera_block`) ở mọi vùng, kể cả đoạn có hàng rào thấp. Các hình va chạm này chuyển sang một `StaticBody3D` riêng tên `Bounds` (lớp `collision_layer` chỉ là body, không phải từng shape, nên không thể để chung body `Static` với công trình). Mọi `StaticBody3D` còn lại trong scene zone (mặt đất `Terrain`, `Static` công trình/cây/đài phun nước, bảng `Board`, `Collision` của Sân Chơi Bạn Bè) là hình học thật, thuộc `camera_block`.
- Q: Camera có được va vào nhân vật (của mình, của bạn) không? → A: [Proposed] Không. Body người chơi cục bộ không thuộc `camera_block`; `RemotePlayer`, NPC không có body trên lớp đó. Như vậy bạn đi ngang sau lưng không làm camera giật vào, và SpringArm không bao giờ va vào chính capsule của mình.
- Q: Khoảng cách tối thiểu của camera là bao nhiêu? → A: [Confirmed — CHARACTER_SYSTEM §3, CONFIG_DEFAULTS `camera_distance` 4–8 m, mặc định 6] Khoảng cách học sinh chọn (cuộn chuột) luôn trong 4–8 m; góc nghiêng trong −10°…−55° (CHARACTER_SYSTEM §3); góc ban đầu −20° của [STUDENT_GAME_UX_CORE §6a](../../docs/05-ux/STUDENT_GAME_UX_CORE.md) nằm trong khoảng đó (F096-AC-07 giữ nguyên). Va chạm chỉ được làm camera gần hơn 4 m khi có **hình học thật** chắn giữa nhân vật và camera (ví dụ lùi sát tường nhà); ở chỗ trống và cạnh tường biên vô hình, camera giữ đúng khoảng cách đã chọn. Tài liệu không có ngưỡng gần hơn cho trường hợp va chạm — xem hai câu dưới.
- Q: Làm sao camera không bao giờ ở trong tường thật? → A: [Proposed] SpringArm dò bằng **hình cầu** (không phải tia) bán kính `camera_collision_margin` = 0,2 m — đúng giá trị `margin` hiện có của `SpringArm3D` trong `Player.tscn` (F062), không đặt số mới — nên tâm camera luôn cách mọi bề mặt `camera_block` ít nhất bán kính đó, kể cả khi tia đi sát mép góc nhà (tia chỉ giữ khoảng cách dọc theo tia). Mặt phẳng gần của camera (`near` mặc định của Godot, nhỏ hơn bán kính này) vì thế không cắt vào tường.
- Q: Khi tường thật buộc camera sát nhân vật, xử lý thế nào để không thấy "bên trong đầu"? → A: [Proposed] Tài liệu chưa định nghĩa ẩn/làm mờ. Chọn **ẩn mesh avatar của chính học sinh** (giữ bóng: mesh chuyển sang "chỉ đổ bóng"; bóng tròn dưới chân giữ nguyên) trong khi hình cầu camera chạm hình bao (AABB) hiển thị của avatar cục bộ; hết chạm thì hiện lại ngay. Không làm mờ dần: vật trong suốt tốn thêm pass và lỗi thứ tự vẽ trên Web/Compatibility và máy tầm trung (FR-GAME-009), còn ẩn/hiện không thêm chi phí vẽ. Ngưỡng là hình học (hình bao + `camera_collision_margin`), không thêm tham số mới. Chỉ ảnh hưởng màn hình của chính học sinh: không gửi gì lên server, người chơi khác vẫn thấy nhân vật bình thường.
- Q: Kiểm bằng gì để lỗi không quay lại? → A: [Proposed] (1) Lint mới `tools/lint_physics_layers.gd` (luật ở `tools/lib/physics_layer_rules.gd`) chạy trong `make godot-lint`: `project.godot` đặt tên lớp 1 `world`, lớp 2 `camera_block`; `SpringArm3D` của `Player.tscn` có mask chỉ lớp 2; trong mọi scene zone, `Bounds` không thuộc lớp 2, mọi `StaticBody3D` khác thuộc lớp 2, shape `Boundary*`/`Hedge*Collision` chỉ nằm dưới `Bounds`. Tên `lint_layers.gd` hiện có là lint **tầng kiến trúc** (R1, G-4), không đổi. (2) Scene test GdUnit nạp mọi vùng thật, đặt nhân vật sát từng cạnh tường biên và sát tường nhà, đo độ dài SpringArm.
- Q: Có làm pinch-zoom trên cảm ứng, auto-follow, chế độ hội thoại, làm mượt khi SpringArm duỗi lại không? → A: [Confirmed] Không trong F148 (xem Ngoài phạm vi, Câu hỏi mở F148-1).

### Session 2026-12-06 (hiện thực)

Điểm thiếu/mâu thuẫn phát hiện khi hiện thực, chốt bằng lựa chọn an toàn nhất cho học sinh:

- Q: Hình bao dùng để ẩn avatar là gì khi avatar chibi thấp hơn gốc camera? → A: [Confirmed — owner "chốt hết"] Hình bao hiển thị của avatar cục bộ cao ≈ 1,2 m, thấp hơn gốc `CameraRig` 1,4 m; vì góc nghiêng luôn âm nên camera luôn ≥ 1,4 m và hình cầu `camera_collision_margin` gần như không bao giờ chạm hình bao — ảnh sát nhà vẫn "đầy tóc" (US2). Hình bao dùng để so được **nới tới gốc camera** (điểm camera xoay quanh, ngay trên đầu): camera bị tường đẩy về sát gốc thì coi là chạm avatar. Vẫn là phép so hình học, không thêm tham số (F148-AC-07).
- Q: Ẩn mesh thế nào khi mesh vốn không đổ bóng (thân bóng `ShadowBody` ở Thấp/Trung bình, mặt decal)? → A: [Confirmed — owner "chốt hết"] `AvatarBuilder.set_camera_hidden` là nơi duy nhất đổi cách đổ bóng của mesh avatar (gộp với `set_shadow_body`): mesh có đổ bóng → `SHADOWS_ONLY`; mesh không đổ bóng (hoặc thân bóng đổ thay) → ra khỏi mọi lớp hiển thị (`layers = 0`) để không tự nhiên đổ bóng thêm; hết chạm trả đúng giá trị cũ. `CameraRig` chỉ quyết định khi nào ẩn (thay cho `_saved_shadow` trong data-model).
- Q: Body sinh lúc import (`-colonly`) của bộ kit Sân Chơi Bạn Bè không có trong văn bản scene — gắn lớp thế nào? → A: [Confirmed — owner "chốt hết"] Scene test bắt được 16 body thiếu `camera_block` (cầu trượt, xích đu, bập bênh, cổng…). Không sửa file `.import` của 42 model: `PlaygroundRoot` gọi `PhysicsLayers.mark_visible_geometry` lúc chạy (sau nhánh editor) để mọi `StaticBody3D` của bộ kit thuộc `world` + `camera_block`; hằng lớp một nguồn `scripts/world/physics_layers.gd` (lint dùng chung). `PlaygroundFallback` (góc F094) là hình học thật, lớp 3.
- Q: Lint có đòi lớp `world` không? → A: [Confirmed — owner "chốt hết"] Có: `Bounds` phải đúng lớp `world` (không `camera_block`), body khác phải có cả hai bit (F148-AC-05) — một body chỉ có `camera_block` sẽ để người chơi đi xuyên.
- Q: `camera_distance` của CONFIG_DEFAULTS chỉ ghi "4–8", thiếu mặc định 6 mà test cần? → A: [Confirmed — owner "chốt hết"] Dòng CONFIG_DEFAULTS ghi thêm "mặc định 6" theo CHARACTER_SYSTEM §3 (tài liệu sở hữu đã có), thêm `camera_pitch` và `camera_collision_margin` [Proposed].
- Q: Chạy thật `live_world.gd --steps=hub,f148` (F148-AC-12) cần học sinh đăng nhập mật khẩu trên stack? → A: [Confirmed — owner "chốt hết"] Lượt hiện thực này không đăng nhập bằng mật khẩu vào stack; bước `f148` đã có trong `live_world_runner.gd`, bằng chứng thay thế ngoại tuyến là scene test `test_camera_block.gd` + ảnh `hub_edge_south` (WorldRoot thật trên fixture). Bước chạy thật còn mở — F148 giữ In progress tới khi chạy.

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Tường biên vô hình không kéo camera vào người (Priority: P1) 🎯

Học sinh lớp 2 đi tới sát mép nam Quảng trường (lối nhìn ra hồ), quay mặt về phía Cây Tia Sáng. Camera vẫn ở sau lưng, cao hơn em, thấy nhân vật và quảng trường như lúc mới vào — không còn nhìn từ trong đầu nhân vật. Em vẫn không đi qua được mép quảng trường.

**Why this priority**: Đây là lỗi tìm thấy khi chạy thật và vi phạm trực tiếp CHARACTER_SYSTEM §3; mọi vùng có tường biên cùng kiểu nên lỗi lặp ở cả 12 vùng.

**Independent Test**: `tests/scene/world/test_camera_block.gd` (mọi vùng thật, nhân vật sát bốn cạnh tường biên, camera quay ra ngoài), `tests/unit/core/test_lint_physics_layers.gd`, `godot -s res://tools/lint_physics_layers.gd`; ảnh `hub_edge_south-*`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F148-AC-01 | `project.godot` PHẢI đặt tên lớp vật lý 3D: lớp 1 `world`, lớp 2 `camera_block`; `SpringArm3D` của `Player.tscn` PHẢI có `collision_mask` chỉ gồm lớp `camera_block` | FR-GAME-003 · `CHARACTER_SYSTEM` §3 | — |
| F148-AC-02 | Mọi hình va chạm tường biên của mọi scene zone (`Boundary*Collision`, `Hedge*Collision` của Hub) PHẢI nằm trong `StaticBody3D` tên `Bounds` thuộc lớp `world` và KHÔNG ĐƯỢC thuộc `camera_block`; TRONG KHI người chơi đi vào tường biên, `CharacterBody3D` của người chơi PHẢI vẫn bị chặn như trước (không đi qua được mép vùng) | FR-GAME-003 · `CHARACTER_SYSTEM` §2, §3 · `WORLD_RENDERING` §2 | — |
| F148-AC-03 | KHI người chơi đứng sát một cạnh tường biên của bất kỳ vùng nào (gồm mép nam Hub z ≈ 27,5, cả lối mở nhìn ra hồ) và camera quay ra phía ngoài tường, độ dài thực của SpringArm (`get_hit_length`) PHẢI bằng độ dài đã chọn (`spring_length`, sai số ≤ 1 cm) khi không có hình học thật nào giữa nhân vật và camera | FR-GAME-003 · `CHARACTER_SYSTEM` §3 · lỗi chạy thật 2026-12-06 | — |
| F148-AC-04 | Lint `tools/lint_physics_layers.gd` PHẢI chạy trong `make godot-lint` và thoát mã 1 (chỉ rõ file, node) khi: thiếu tên lớp 1/2 trong `project.godot`; mask của `SpringArm3D` khác đúng lớp `camera_block`; `Bounds` thuộc `camera_block`; một `StaticBody3D` khác trong scene zone không thuộc `camera_block`; shape `Boundary*`/`Hedge*Collision` nằm ngoài `Bounds`. Generator scene zone (`tools/gen_greybox_zones.mjs`, `tools/gen_playground.mjs`) PHẢI sinh đúng lớp để `--check` của chúng và lint cùng sạch | `CHARACTER_SYSTEM` §3 · `WORLD_RENDERING` §2, §10 · AGENTS R18 | — |

---

### User Story 2 — Không bao giờ nhìn thấy bên trong nhân vật hay bên trong tường (Priority: P1)

Học sinh lớp 7 lùi sát tường một ngôi nhà mái ngói ở Hub, xoay camera ra sau. Camera dừng ở phía em của bức tường, không xuyên qua tường. Khi camera buộc phải ở rất gần, nhân vật của em tạm ẩn (bóng vẫn còn) thay vì màn hình đầy tóc hay mặt trong của đầu; bước ra là nhân vật hiện lại. Bạn đi ngang sau lưng em không làm camera giật vào.

**Why this priority**: Hình học thật vẫn phải chắn camera (CHARACTER_SYSTEM §3); không được đổi lỗi "chui vào đầu" thành "chui vào tường".

**Independent Test**: `tests/scene/world/test_camera_block.gd` (tường nhà Hub, góc nhà, chỗ trống, nhân vật khác sau lưng), `tests/unit/player/test_camera_rig.gd`; ảnh `hub_edge_house-*`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F148-AC-05 | Mọi `StaticBody3D` hình học thật của scene zone (mặt đất, công trình, cây, đài phun nước, bảng, sân chơi) PHẢI thuộc cả `world` và `camera_block`; KHI hình học thật nằm giữa nhân vật và vị trí camera đã chọn, SpringArm PHẢI rút ngắn để camera ở phía nhân vật của bề mặt đó | FR-GAME-003 · `CHARACTER_SYSTEM` §3 | — |
| F148-AC-06 | HỆ THỐNG PHẢI giữ tâm camera cách mọi bề mặt `camera_block` ít nhất `camera_collision_margin` (SpringArm dò bằng hình cầu bán kính đó), kể cả khi xoay camera quanh góc nhà; test PHẢI kiểm ở nhiều góc xoay rằng truy vấn hình cầu bán kính `camera_collision_margin` − 1 cm tại vị trí camera không chạm hình `camera_block` nào | FR-GAME-003 · `CHARACTER_SYSTEM` §3 | — |
| F148-AC-07 | TRONG KHI hình cầu camera (bán kính `camera_collision_margin`) chạm hình bao hiển thị (AABB) của avatar người chơi cục bộ, HỆ THỐNG PHẢI ẩn các mesh của avatar đó khỏi camera (chuyển sang chỉ đổ bóng; bóng tròn dưới chân giữ nguyên) và KHI hết chạm PHẢI hiện lại trong cùng khung; trạng thái này KHÔNG ĐƯỢC gửi lên server hay đổi hiển thị của người chơi khác | FR-GAME-003 · `CHARACTER_SYSTEM` §3 · AGENTS R1 | — |
| F148-AC-08 | Body của người chơi cục bộ KHÔNG ĐƯỢC thuộc `camera_block`, và `RemotePlayer`/NPC KHÔNG ĐƯỢC có body thuộc `camera_block`; KHI người chơi đứng ở chỗ trống (kể cả có `RemotePlayer` đứng giữa nhân vật và camera), độ dài thực của SpringArm PHẢI bằng độ dài đã chọn | FR-GAME-003 · `CHARACTER_SYSTEM` §3, §8 | — |

---

### User Story 3 — Zoom và góc nghiêng đúng tài liệu (Priority: P2)

Học sinh cuộn chuột để kéo camera lại gần hoặc ra xa: camera dừng ở 4 m và 8 m; kéo chuột phải để nghiêng, camera không xuống thấp quá −10° (gần ngang tầm mắt, dễ chạm đồ vật) hay dốc quá −55°.

**Why this priority**: Khoảng cách tối thiểu học sinh chọn được là một phần của "camera không quá gần"; code đang lệch tài liệu sở hữu (R33).

**Independent Test**: `tests/unit/player/test_camera_rig.gd`, `tests/unit/player/test_character_defaults.gd`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F148-AC-09 | KHI học sinh zoom (`camera_zoom_in/out`), `CameraRig` PHẢI kẹp khoảng cách đã chọn trong `camera_distance` (4–8 m), mặc định 6 m; KHI học sinh xoay, góc nghiêng PHẢI kẹp trong −10°…−55°; góc ban đầu khi vào thế giới PHẢI vẫn là −20° (F096-AC-07) | FR-GAME-003 · `CHARACTER_SYSTEM` §3 · CONFIG_DEFAULTS `camera_distance` · `STUDENT_GAME_UX_CORE` §6a | — |
| F148-AC-10 | Giá trị camera (`camera_distance`, góc nghiêng, `camera_collision_margin`) PHẢI đọc từ một nguồn client duy nhất (`CharacterDefaults`) và test PHẢI so chúng với CONFIG_DEFAULTS/tài liệu sở hữu; `Player.tscn` và `camera_rig.gd` KHÔNG ĐƯỢC giữ bản sao số riêng | AGENTS R33 · `CHARACTER_SYSTEM` §3 | — |

---

### User Story 4 — Bằng chứng trên màn thật (Priority: P2)

**Independent Test**: ảnh `tools/capture_screens.gd` (màn `hub_edge_south`, `hub_edge_house`), chạy thật `tools/live_world.gd --steps=f148` trên stack local.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F148-AC-11 | HỆ THỐNG PHẢI có ảnh trước/sau ở mép nam Hub và sát tường nhà Hub, cửa sổ điện thoại 844×390 và máy tính 1280×720, khối `g1_3`, `g6_7`, `g8_9` (renderer Compatibility); ảnh "sau" PHẢI thấy nhân vật trọn vẹn từ sau lưng ở mép nam và không thấy mặt trong của đầu/tường ở cảnh sát nhà; lỗi phát hiện khi xem ảnh PHẢI được sửa hoặc ghi ở Câu hỏi mở | `DESIGN_SYSTEM` §9 · NFR-COMP-001 · NFR-COMP-004 | TC-UI-007 |
| F148-AC-12 | KHI chạy thật client Godot với stack local (`tools/live_world.gd --steps=hub,f148`), kiểm `camera_behind_player` PHẢI đạt ở điểm spawn và ở mép nam Hub (độ dài SpringArm bằng độ dài đã chọn), và GdUnit4 toàn bộ hiện có (F062, F068, F093, F094, F096, F140) PHẢI xanh | FR-GAME-003 · AGENTS R34 | — |

### Edge Cases

- NẾU người chơi đứng ở góc giữa hai cạnh tường biên, THÌ camera vẫn giữ đủ độ dài đã chọn ở mọi góc xoay (F148-AC-03).
- NẾU vừa có tường biên vừa có hình học thật phía sau (nhà sát mép vùng), THÌ chỉ hình học thật làm SpringArm co (F148-AC-03, F148-AC-05).
- NẾU camera va hình học thật đến mức chạm hình bao avatar, THÌ avatar ẩn, bóng còn; tránh ra thì hiện lại ngay (F148-AC-07).
- NẾU học sinh đang zoom 4 m mà va chạm kéo camera gần hơn, THÌ đó chỉ là co tạm do va chạm; khoảng cách đã chọn vẫn là 4 m và được trả lại khi hết vật chắn (F148-AC-05, F148-AC-09).
- NẾU một mesh nhập `.glb` sinh `StaticBody3D` lúc import (hậu tố `-colonly`), THÌ scene test nạp vùng thật PHẢI bắt được body thiếu `camera_block` dù lint văn bản không thấy (F148-AC-04, F148-AC-05).
- NẾU học sinh đang ở màn toàn màn hình (bài học, boss arena), THÌ không có camera góc ba — feature không áp dụng.

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-GAME-003 | Camera controller: lớp `camera_block`, tường biên vô hình không chắn camera, hình học thật chắn camera, ẩn avatar khi camera quá sát, zoom/góc nghiêng đúng tài liệu | `CHARACTER_SYSTEM` §3 · `WORLD_RENDERING` §2 |
| FR-GAME-009 | Kiểm mỗi khung rẻ (một phép so hình bao); ẩn/hiện thay vì vật trong suốt trên Web/máy tầm trung | `PERFORMANCE_BUDGET` · `GODOT_ARCHITECTURE` |

### Key Entities

- **Lớp vật lý 3D** (`project.godot` `layer_names/3d_physics`): `world` (1), `camera_block` (2).
- **`Bounds`** (`StaticBody3D` trong mỗi scene zone): giữ hình va chạm tường biên; lớp `world`.
- **`CameraRig`** (`scripts/player/camera_rig.gd`) + `SpringArm3D` (`Player.tscn`): kẹp zoom/góc nghiêng, mask `camera_block`, dò hình cầu, ẩn/hiện avatar cục bộ.
- **`CharacterDefaults`** (`scripts/player/character_defaults.gd`): nguồn client duy nhất của giá trị camera.
- **Lint lớp vật lý** (`tools/lint_physics_layers.gd`, `tools/lib/physics_layer_rules.gd`).

### Tham số

| Tham số | Dùng để |
|---|---|
| `camera_distance` 4–8 m, mặc định 6 (CONFIG_DEFAULTS, CHARACTER_SYSTEM §3) [Confirmed] | F148-AC-03, F148-AC-08, F148-AC-09 |
| Góc nghiêng −10°…−55° (CHARACTER_SYSTEM §3; đăng ký CONFIG_DEFAULTS `camera_pitch` ở T019) | F148-AC-09 |
| `camera_collision_margin` 0,2 m (giá trị `margin` hiện có của `Player.tscn`; đăng ký CONFIG_DEFAULTS ở T019) [Proposed] | F148-AC-06, F148-AC-07 |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Logic camera trong script gameplay/service client, scene chỉ cấu hình | AGENTS R1 |
| Một nguồn cho mỗi giá trị; bảng lớp ở `WORLD_RENDERING` §2, quy tắc camera ở `CHARACTER_SYSTEM` §3 | AGENTS R33 |
| Không đổi contract, server; không mở rộng ngoài spec | AGENTS R34 |
| Không tăng draw call/tam giác của cảnh Hub; kiểm mỗi khung không cấp phát | NFR-COMP-001 · `PERFORMANCE_BUDGET` §7 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 12/12 vùng: đứng sát mọi cạnh tường biên, camera giữ 100% độ dài đã chọn (test scene).
- **SC-002**: 0 vị trí test có tâm camera cách hình `camera_block` dưới `camera_collision_margin`; 0 khung test có camera chạm hình bao avatar mà avatar còn hiện.
- **SC-003**: Lint lớp vật lý 0 vi phạm; GdUnit4 toàn bộ xanh; ngân sách cảnh Hub không đổi.

## Ngoài phạm vi

- Pinch-zoom trên cảm ứng ("Cuộn chuột / pinch" ở CHARACTER_SYSTEM §3 — client hiện chỉ có cuộn chuột), auto-follow lớp 1–5, chế độ hội thoại NPC, camera shake/giảm chuyển động: feature sau, không làm ở F148.
- Làm mượt (tween) khi SpringArm duỗi lại sau vật chắn (Câu hỏi mở F148-1).
- Đổi độ cao/vị trí tường biên, bố cục vùng, navmesh, lightmap.
- Tia chạm của tap-to-move (`tap_to_move.gd`) và bóng tròn (`blob_shadow.gd`) giữ mask hiện có.

## Assumptions

- Godot 4.7.2: `collision_layer` thuộc body (không thuộc từng shape) nên tường biên phải sang body riêng; `SpringArm3D.shape` (hình cầu) dò bằng `cast_motion` và giữ khoảng cách bán kính tới bề mặt.
- Camera góc ba luôn ở trên gốc `CameraRig` (1,4 m) vì góc nghiêng luôn âm; mọi hàng rào biên cao 1,1 m nên phần nhìn thấy của tường biên không bao giờ nằm giữa gốc và camera.
- `RemotePlayer` hiện là `Node3D` không có body; NPC/vật tương tác là `Area3D` (SpringArm không va với Area).
- F140 (In progress) sinh `social_zone/Playground.tscn` bằng `gen_playground.mjs`; F148 chỉ thêm lớp cho body `Collision` do generator sinh — nếu F140 đang sửa cùng file thì rebase, không phải phụ thuộc.

## Câu hỏi mở

- F148-1 [Proposed — giữ hành vi hiện có]: SpringArm của Godot duỗi lại tức thì khi hết vật chắn; CHARACTER_SYSTEM §1 yêu cầu "không gây chóng mặt cho trẻ nhỏ" nhưng chưa định nghĩa làm mượt. F148 không thêm tween; nếu ảnh/chạy thật cho thấy giật, ghi lại để owner quyết ở feature sau.
