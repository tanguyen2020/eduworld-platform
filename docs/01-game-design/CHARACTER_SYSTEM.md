# Character System

> Trạng thái: Draft · Phiên bản: 0.10 · Owner: Game Director + Senior Godot Developer · Cập nhật: 2026-12-30 (§4.2: mỗi NPC có tên một ngoại hình riêng, vẫy tay ra bên, người chơi khác ngồi đúng ghế; boss 3D đã chốt) · 2026-12-29 (§4.3: nhân vật sống — NPC quay lại chào và nói, nhìn quanh khi đứng lâu, boss 3D, xem trước tủ đồ chuyển động) · 2026-12-06 (F148: camera va chạm chỉ với lớp `camera_block`, tường biên vô hình không chắn camera, dò hình cầu `camera_collision_margin`, ẩn avatar cục bộ khi camera chạm hình bao — §3) · 2026-12-04 (thân bóng `ShadowBody`: nhân vật đổ bóng nắng từ thân low-poly ở Thấp/Trung bình — §4.2) · 2026-12-04 (F138-4: gộp mảnh avatar F068 của người chơi khác, impostor MultiMesh, không nhãn tên trên impostor — §4.2) · 2026-12-04 (F138 US6: NPC theo phong cách hybrid — §4.2 "NPC (hybrid)") · 2026-12-03 (F138 hybrid — quyết định coordinator, owner giao quyết định: bản phát hành giữ thân/tóc/trang phục F068, dùng bộ 22 clip `anim_kid_a` + dòng thời gian biểu cảm + crossfade cho nhân vật F068, viền mực chỉ trong 8 m — §4.2 "Bản phát hành (hybrid)") · 2026-11-29 (F138 v2 — owner giao quyết định: hình khối bo tròn, tư thế nghỉ tay buông, kiểu tóc khác dáng, mũ ôm mọi kiểu tóc, bộ 22 clip mới tự dựng có giải tiếp đất/không trượt chân, dòng thời gian biểu cảm theo clip — §4.2) · 2026-11-29 (ADR-0107 / F138: §4.2 nhân vật có texture — pack CC0 dựng bằng Blender, rig `kid_base` giữ tên xương, slot, 3 material + atlas, LOD, clip mới, `chr_anim_blend_time`, asset sinh bằng code làm dự phòng) · 2026-11-29 (§5.3: `nickname_reset_pending` trong GameProfile, ngưỡng nickname trong client-config — F136) · 2026-11-28 (ADR-0105: nickname tự gõ qua kiểm duyệt server, giữ gợi ý, báo cáo và đặt lại — §5.3, F136) · 2026-11-25 (ADR-0103: chibi anime cartoon 3D — rig `kid_base`, clip, biểu cảm, tỉ lệ, F068) · 2026-11-21 (ADR-0095: bỏ lớp, theo khối) · 2026-11-15
> Liên quan: [DOMAIN_MODEL §5](../06-architecture/DOMAIN_MODEL.md) · [WORLD_RENDERING](../08-game-client/WORLD_RENDERING.md) · [WORLD_DESIGN](WORLD_DESIGN.md) · [GAME_NETWORKING](../08-game-client/GAME_NETWORKING.md) · [CHILD_SAFETY](../10-security/CHILD_SAFETY.md) · [INVENTORY_ECONOMY](INVENTORY_ECONOMY.md) · [PROGRESSION_SYSTEM](PROGRESSION_SYSTEM.md)

## 1. Mục đích và phạm vi

Tài liệu là nguồn duy nhất cho nhân vật người chơi: tạo nhân vật, customization (cách mặc vật phẩm lên nhân vật), nickname, emote, controller, camera, animation, đồng bộ ngoại hình trong multiplayer. Item catalog, slot, kho đồ, Shop: [INVENTORY_ECONOMY](INVENTORY_ECONOMY.md). Level/XP: [PROGRESSION_SYSTEM](PROGRESSION_SYSTEM.md).

| Thành phần | Mục tiêu | Nhãn |
|---|---|---|
| Character Controller | Di chuyển third-person thân thiện, điều khiển được bằng bàn phím/chuột, gamepad, cảm ứng | [Confirmed] (§13.3) |
| Camera Controller | Camera theo sau, không gây chóng mặt cho trẻ nhỏ | [Confirmed] |
| Animation State Machine | Idle/walk/run/jump/interact/emote/sit/celebrate | [Confirmed] |
| Customization | Body, skin tone, hair, outfit, accessories, emotes (§3.3) | [Confirmed] |
| Inventory | Hiển thị vật phẩm sở hữu, trang bị | [Confirmed] |
| Character level | Hiển thị level/XP **do server tính** | [Confirmed] |

Không có vũ khí, sát thương, máu, chiến đấu (§3.1 — không bạo lực).

## 2. Character Controller

`player_controller.gd` trên `CharacterBody3D`:

| Tham số | Giá trị mặc định | Nhãn |
|---|---|---|
| Tốc độ đi / chạy | 3.0 / 5.5 m/s | [Confirmed] |
| Nhảy | cao 1.0 m, không double jump | [Confirmed] |
| Gia tốc / ma sát | 20 / 25 m/s² (dừng gọn, dễ điều khiển) | [Confirmed] |
| Dốc tối đa | 40° | [Confirmed] |
| Step height | 0.3 m | [Confirmed] |

- Input map trừu tượng (`move_forward`, `move_left`, `jump`, `interact`, `emote_wheel`, `open_quest`, `open_chat`) — hỗ trợ bàn phím, gamepad, và **virtual joystick + nút cảm ứng** trên Android (lớp UI `TouchControls` chỉ hiện trên thiết bị cảm ứng).
- Chế độ **click/tap-to-move** cho lớp 1–3 [Confirmed]: chạm vào mặt đất → `NavigationAgent3D` dẫn đường.
- Controller **không** gửi vị trí trực tiếp; `remote_player_sync.gd` lấy mẫu trạng thái và gửi qua `RealtimeClient` theo nhịp ở [GAME_NETWORKING](../08-game-client/GAME_NETWORKING.md) §5. Server kiểm tra tốc độ/biên (ADR-0011); nếu server trả `position_correction`, controller nội suy về vị trí đúng trong 200 ms.
- Khi mở UI toàn màn (exercise, exam, chat nhập liệu) controller tắt input di chuyển.

## 3. Camera Controller

`camera_rig.gd`: `SpringArm3D` + `Camera3D`. Giá trị số đọc từ `CharacterDefaults` (một nguồn client, đối chiếu [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md) `camera_distance`, `camera_pitch`, `camera_collision_margin` bằng test).

| Tham số | Giá trị | Ghi chú |
|---|---|---|
| Khoảng cách | 4–8 m, mặc định 6 | Cuộn chuột / pinch |
| Góc pitch | −10° … −55° | Không cho nhìn từ dưới lên |
| Xoay | chuột phải kéo / vuốt một ngón vùng trống / stick phải | |
| Auto-follow | Từ từ quay về sau lưng khi di chuyển (bật mặc định cho lớp 1–5) | Giảm thao tác |
| Va chạm | SpringArm tránh tường, có collision mask riêng `camera_block` (chỉ hình học nhìn thấy được — bảng lớp ở [WORLD_RENDERING §2.1](../08-game-client/WORLD_RENDERING.md#21-lớp-vật-lý-f148)); tường biên vô hình của vùng, body người chơi, người chơi khác, NPC không chắn camera. [Proposed] (F148): SpringArm dò bằng hình cầu bán kính `camera_collision_margin` (0,2 m) nên tâm camera luôn cách bề mặt `camera_block` ít nhất bán kính đó; khi hình cầu camera chạm hình bao hiển thị của avatar cục bộ (nới tới gốc camera — điểm camera xoay quanh, ngay trên đầu nhân vật chibi) thì mesh avatar chuyển sang chỉ đổ bóng (mesh không đổ bóng ra khỏi mọi lớp hiển thị; bóng tròn giữ nguyên), hết chạm thì hiện lại ngay; chỉ trên màn hình của chính học sinh, không gửi lên server. SpringArm duỗi lại tức thì khi hết vật chắn (làm mượt: Câu hỏi mở F148-1) | Khoảng cách học sinh chọn chỉ bị co tạm khi có hình học thật chắn |
| Giảm chuyển động | Tắt camera shake, giảm FOV kick khi bật setting | Accessibility |
| Chế độ hội thoại | Khi nói chuyện NPC: camera chuyển góc 2 shot, tween 0.4 s | |

## 4. Animation State Machine

`AnimationTree` dùng `AnimationNodeStateMachine` + BlendSpace1D cho locomotion.

```mermaid
stateDiagram-v2
  [*] --> Locomotion
  state Locomotion {
    Idle --> Walk: speed > 0.1
    Walk --> Run: speed > 3.5
    Run --> Walk
    Walk --> Idle
  }
  Locomotion --> Jump: jump
  Jump --> Fall: vy < 0
  Fall --> Land: on_floor
  Land --> Locomotion
  Locomotion --> Interact: interact
  Interact --> Locomotion: done
  Locomotion --> Emote: emote(emote_id)
  Emote --> Locomotion: hết clip / di chuyển
  Locomotion --> Sit: ghế / chỗ ngồi
  Sit --> Locomotion: di chuyển
  Locomotion --> Celebrate: quest_completed / correct_streak
  Celebrate --> Locomotion
```

- Clip dùng chung một skeleton humanoid (retarget từ `AnimationLibrary` `kid_base`). Tất cả body type share skeleton để cosmetic tương thích.
- `anim_driver.gd` nhận **trạng thái logic** (speed, on_floor, action) chứ không đọc input — cùng driver dùng cho `Player` và `RemotePlayer` (remote nhận trạng thái từ snapshot). Tốc độ đi/chạy của controller và `ground_speed` của clip đọc từ cùng một nguồn trong client (`CharacterDefaults` = `walk_speed`/`run_speed` của CONFIG_DEFAULTS), không ghi số trong `player_controller.gd`.
- Chuyển giữa các clip (locomotion ↔ emote, đi ↔ chạy, nhảy → rơi → tiếp đất) dùng crossfade `chr_anim_blend_time` ([CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md)) để không giật; mọi clip key cùng tập track (§4.1) nên blend không rơi về tư thế nghỉ.
- Emote/celebrate là one-shot; emote không có clip nào gợi ý chế giễu/xúc phạm (review an toàn nội dung).

### 4.1. Rig `kid_base`, clip và biểu cảm

Nguồn quy tắc của nhân vật theo art direction "Chibi anime cartoon 3D" ([ADR-0103](../adr/ADR-0103-art-direction-chibi-anime-cartoon-3d-thay-stylized-low-poly.md)); triển khai [F068](../../specs/068-art-pass-2-chibi-anime/spec.md).

| Khía cạnh | Quy tắc | Nhãn |
|---|---|---|
| Tỉ lệ (3D Chibi) | Chiều cao đầu = 1/3–1/2 chiều cao thân (hiện 0,58 / 1,2 m ≈ 0,48); nhân vật cao 1,1–1,4 m; tay (vai → bàn tay) và chân ngắn hơn chiều cao đầu; thân tròn. Không tỉ lệ anime người thật | [Confirmed — ADR-0103] |
| Khuôn mặt (Stylized Anime 3D) | Mắt to có lòng trắng, tròng hai tông (`eye`, `eye_iris`), hai điểm sáng (`eye_light`), đường mi trên đậm; lông mày ngắn; miệng nhỏ; má hồng (`cheek`); tóc dạng lọn khối có mái (ahoge ở kiểu tóc ngắn); mọi màu là slot `art.palette.*` | [Confirmed — ADR-0103] |
| Biểu cảm | `neutral` (mặc định, chớp mắt mỗi 3,4 s trong 0,12 s), `happy` (mắt cười ^ ^, miệng mở), `surprised` (mắt tròn, miệng "o"), `trying` (mắt > <, giọt mồ hôi). Mỗi biểu cảm là một mesh mặt riêng gắn xương đầu; đổi qua `AvatarBuilder.set_expression()` (không có logic trong scene) | [Confirmed] · thời gian chớp mắt [Proposed] |
| Biểu cảm theo trạng thái | `idle`/`walk` → `neutral`, `run` → `trying`, `jump` → `surprised`, emote → `ItemVisual.expression` của emote (mặc định `happy`; `emote_apologize` → `trying`); `anim_driver.gd` chọn theo trạng thái logic, không đọc input | [Proposed] |
| Rig | Skeleton `kid_base` 8 xương: `root` (squash & stretch, nảy), `hips`, `chest` (thở), `head`, `arm_l`, `arm_r`, `leg_l`, `leg_r` (định nghĩa `scripts/player/kid_skeleton.gd`); thân và trang phục skinned (tối đa 2 xương/đỉnh ở eo), tóc và phụ kiện gắn `BoneAttachment3D` (đầu, ngực, tay phải); mọi body type dùng chung skeleton (`body_scale`) | [Confirmed] |
| Clip (3D Animated Cartoon) | Locomotion lặp: `idle` (thở 2,4 s), `walk` (0,8 s), `run` (chạy nhún 0,5 s, nghiêng người, squash khi chạm đất, stretch khi bay), `jump` (stretch khi bật, co chân, giơ tay); emote một lần: `wave`, `celebrate` (hai lần nhảy), `clap`, `dance`, `thank` (cúi chào), `apologize` (cúi sâu). Squash & stretch giữ thể tích (x·y·z = 1) | [Confirmed] · độ dài clip [Proposed] |
| NPC | Cùng rig `kid_base` và cùng phong cách bản phát hành với học sinh (F138 hybrid, §4.2 "NPC"): thân NPC skinned có phụ kiện văn hóa, mặt F068 có chớp mắt, clip `idle` của bộ clip phát hành lệch pha theo `npc_id` | [Confirmed — owner "chốt hết" 2026-12-04] |

### 4.2. Nhân vật có texture (F138)

Nguồn quy tắc của **model nhân vật có texture** dựng từ pack CC0 bằng script Blender headless ([ADR-0107](../adr/ADR-0107-asset-do-hoa-nhap-co-texture-cc0-mit-dung-bang-blender-headless.md); triển khai [F138](../../specs/138-textured-characters/spec.md); pipeline và lint ở [WORLD_RENDERING §8.5](../08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140)). Tỉ lệ, khuôn mặt, biểu cảm của §4.1 giữ nguyên; bộ clip của model có texture là bộ v2 ở bảng cuối mục (giữ tên clip F068, thêm clip mới) — clip sinh bằng code của §4.1 vẫn là dự phòng.

| Khía cạnh | Quy tắc | Nhãn |
|---|---|---|
| Nguồn hình khối | Pack nhân vật chibi CC0 trong [research F138](../../specs/138-textured-characters/research.md) (lượt đầu: Kenney "Mini Characters"), chỉ nhân vật trẻ em, không vũ khí/trang phục người lớn; hình khối được bo tròn, mượt (Stylized 3D Cartoon), **tô lại màu** từ token (`avatar.*`, `art.palette.*`), mặt gốc thay bằng mặt anime của §4.1 | [Confirmed — owner 2026-11-29] nguồn CC0 · chọn pack [Proposed] |
| Rig | Giữ skeleton `kid_base` **8 xương cùng tên** (`root`, `hips`, `chest`, `head`, `arm_l`, `arm_r`, `leg_l`, `leg_r`), rest rotation đơn vị (trục glTF: Y-up, nhìn −Z), vị trí rest theo model mới (cao 1,2 m, đáy chân y = 0); ≤ 2 ảnh hưởng xương/đỉnh (dải eo giữa `hips` và `chest`); vì cùng tên xương và quy ước trục, clip của F068 chạy được trên model mới và ngược lại | [Confirmed] tên xương (giữ tương thích) · vị trí rest [Proposed] |
| Slot (file `.glb`) | Thân `chr_body_kid_a` (đầu + tay — phần da); tóc `chr_hair_<kiểu>_a` (6 kiểu của catalog); trang phục `chr_outfit_<tên>_a` (6 bộ của catalog), mỗi bộ gồm ba mesh con có tên `top`, `bottom`, `shoes` để sau này tách slot nếu catalog thêm (không thêm slot ở F138 — slot chuẩn do [INVENTORY_ECONOMY §2](INVENTORY_ECONOMY.md) sở hữu); phụ kiện `chr_acc_<tên>_a` (4 món của catalog, gắn theo điểm neo §5.2 — mũ, ba lô, cờ dựng bằng script; kính lấy gọng của pack, bỏ tròng để mắt anime lộ ra; cờ là đuôi nheo trơn như F068, không hình giống quốc kỳ/biểu tượng); mặt `chr_face_<biểu cảm>_a` (`neutral`, `blink`, `happy`, `surprised`, `trying`); clip `anim_kid_a` (một file, mọi clip). Dáng người `kid_a`–`kid_d` vẫn là `body_scale`. Không có hình học ẩn chồng nhau (thân không có phần bị trang phục che) | [Proposed] |
| Material và texture | Tối đa **3 material** mỗi avatar: `chr_skin` (atlas × màu da `avatar.skin_tone`), `chr_hair` (atlas × màu tóc `avatar.hair_color`), `chr_cloth` (atlas, không tô thêm). Một atlas chung `chr_kit_a_albedo.png` (512², lũy thừa 2) cho mọi slot; kênh alpha của atlas là **mặt nạ tô** (1 = nhân màu da/tóc, 0 = giữ màu atlas: mắt, điểm sáng, má hồng, miệng). File `.glb` không nhúng ảnh; client gán material dùng chung theo tên (cel shading + viền mực của [DESIGN_SYSTEM §5.3](../05-ux/DESIGN_SYSTEM.md#53-token-3dart-art3djson)). **Trong Godot** (F138 tích hợp): ba preset `mat_chr_skin`/`mat_chr_hair`/`mat_chr_cloth` sinh từ token (`make design-tokens`) dùng `toon_textured.gdshader` (atlas × mặt nạ tô, cùng dải sáng cel với `toon.gdshader`) + viền mực skinned `toon_textured_outline.gdshader`; màu da/tóc là **tham số theo instance** (`skin_tint`, `hair_tint`) nên mọi avatar dùng chung đúng 3 material; atlas nén VRAM (S3TC/BPTC + ETC2/ASTC) có mipmap, không "sửa viền alpha" khi import (alpha là mặt nạ tô, không phải độ trong suốt). Nhân vật **không nhận** bóng nắng (`shadows_disabled`: các lớp chồng sát như tay áo/tay, tóc/đầu tự vằn bóng; Compatibility vốn không có bóng nắng) nhưng vẫn đổ bóng lên đất (blob shadow trên Web) | [Proposed] · tích hợp [Confirmed — owner "chốt hết" 2026-11-29] |
| LOD | Mỗi mesh có `_LOD0` (bo tròn, mượt), `_LOD1` (hình khối gốc), `_LOD2` (giản lược); tổng một avatar nặng nhất ≤ `character_asset_budget` theo từng mức; impostor > 30 m như §5.2. **Trong Godot**: `AvatarBuilder` gộp thân + mọi slot có texture thành **một mesh skinned mỗi LOD** (≤ 3 surface theo material, thứ tự da → tóc → vải; cache theo bộ file nên avatar mặc giống nhau dùng chung mesh) + mặt biểu cảm là decal skinned riêng (không viền, không đổ bóng, nhấc 4 mm khỏi đầu); chọn LOD bằng `visibility_range` theo `chr_lod_distances` (LOD0 < 8 m, LOD1 8–18 m, LOD2 ≥ 18 m); RemotePlayer cắt LOD2 ở 30 m và hiện impostor từ đó (cùng quy tắc số nhân vật đầy đủ theo preset của §5.2) | [Confirmed] ngân sách · cách chia, khoảng cách [Confirmed — owner "chốt hết" 2026-11-29] |
| Hình khối (v2) | Hình khối của pack được **bo tròn bằng script** (`chr_refine.py`): hàn đỉnh → chia lưới Catmull-Clark → kéo từng phần về siêu-elipxoit theo hướng từ tâm (đầu tròn, thân hình hạt đậu, tay/chân tròn mặt cắt, bàn tay tròn, giày đế phẳng mũi tròn; lớp chồng nhau như tóc/da đầu, tay áo/tay giữ thứ tự), xóa mặt bị che cùng xương, dải eo/viền áo rộng hơn thân được thu về sát thân; LOD0/LOD1 = bỏ chia lưới (giữ dáng tròn, viền màu sạch), LOD2 = giản lược. **Tư thế nghỉ**: tay buông dọc thân (hạ 66° từ tư thế chữ T, đưa trước 6°) — không clip nào giữ tư thế "bưng khay" | [Confirmed — owner giao quyết định 2026-11-29] · tham số [Proposed] |
| Tóc (v2) | Mỗi kiểu tóc có dáng riêng: `bob` (loe chuông tới hàm, mái thẳng), `braids` (hai bím tết 4 hạt + dây buộc, che chỗ búi cũ), `curly` (cụm lọn tròn xếp theo xoắn Fibonacci trên mũ tóc, nhỏ dần ở đỉnh), `ponytail` (đuôi ngựa buộc cao, vắt sang phải, thấy được ở góc ¾ và bên), `short` (gọn sát đầu), `spiky` (chỏm nhọn mềm hướng lên-ra sau). Mũ `acc_cap_star` được nắn theo **mọi** kiểu tóc của bộ (đỉnh mũ = đỉnh tóc cao nhất + 1,2 cm theo từng hướng) nên không tóc nào xuyên mũ; vành mũ chỉ ở phía trước | [Confirmed — owner giao quyết định 2026-11-29] · dáng từng kiểu [Proposed] |
| Clip (v2) | Bộ clip **tự dựng toàn bộ** bằng `chr_anim.py` (không còn retarget clip của pack), giữ tên clip của F068 và F138, thêm clip mới — bảng dưới. Mọi clip key cùng tập track (quay 8 xương, vị trí + scale `root`, scale `chest`), squash & stretch giữ thể tích, clip lặp khóa cuối = khóa đầu; **giải tiếp đất** bằng động học thuận: điểm thấp nhất của đế giày chạm đất y = 0 ở mọi khung có chân trên đất (không lơ lửng, không lún). `walk`/`run` được giải **không trượt chân** ở `walk_speed`/`run_speed` của [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md) (chân đứng xoay quanh gót rồi mũi với dθ/dt = −v/D(θ)); vì nhân vật chibi chân ngắn (khớp hông 0,32 m) nên ở 3,0 m/s `walk` là bước nhún nhanh có pha bay ngắn (chu kỳ 0,4 s), `run` có pha bay rõ. Clip mang `extras.ground_speed` (m/s ở time scale 1) và `extras.face` (dòng thời gian biểu cảm "t biểu_cảm|…": chớp mắt trong `idle`/`sit`, `happy` ở emote vui, `trying` khi chạy). Không clip đánh, ngã chết, vũ khí, chế giễu | [Confirmed — owner giao quyết định 2026-11-29] · độ dài/biên độ [Proposed] |
| Dùng `chr_anim_blend_time` | Crossfade 0,15 s giữa locomotion ↔ emote/tương tác; 0,1 s cho `jump` → `fall` → `land` (clip `jump` kết thúc đúng tư thế trên không của `fall`, `land` bắt đầu từ tư thế đó nên blend ngắn không giật). `walk`/`run`: client đặt time scale = tốc độ thật / `ground_speed` (giữ không trượt chân khi tốc độ khác mặc định, BlendSpace1D đồng bộ pha vì hai clip cùng 0,4 s và cùng pha chạm gót). `sit` lặp tại chỗ (scene đặt hông lên ghế). Emote/tương tác một lần rồi về Locomotion bằng crossfade. **Trong Godot** (`anim_driver.gd`): trạng thái `idle`/`walk`/`run`/`jump` (đang lên) → `fall` (đang xuống, hoặc rời mép sau 4 khung trên không) → `land` (chạm đất khi đứng yên; di chuyển thì vào thẳng `walk`/`run`), `sit`, emote và hành động một lần `interact`/`pick_up`/`open`/`touch_board`/`cheer`/`think`/`sad_gentle`/`nod`/`shake_head`; time scale `walk`/`run` = tốc độ thật / `ground_speed`, kẹp 0,35–1,6; mặt theo `extras.face` của clip một lần (sự kiện `blink` giữ mắt nhắm tới sự kiện sau), chớp mắt tự động của `idle`/`sit` vẫn theo `avatar_blink`; dùng vật tương tác chạy clip theo loại (`collectible` → `pick_up`, bảng → `touch_board`, `discovery`/`quest_object`/`minigame_station` → `interact`); `extras` (`loop`, `face`, `ground_speed`) được đọc lúc import (`tools/import/chr_clips_post_import.gd`), track giữ đúng tập quay 8 xương + vị trí/scale `root` + scale `chest` | [Proposed] · trạng thái Godot [Confirmed — owner "chốt hết" 2026-11-29] |
| Dự phòng | Mesh/clip sinh bằng code (`tools/art/`, F068) **giữ nguyên** làm dự phòng: client dùng model có texture khi có và qua ngân sách, ngược lại dùng asset sinh bằng code — mọi item, dáng người, màu, biểu cảm, emote, luồng tạo nhân vật, Tủ đồ, RemotePlayer, NPC vẫn hoạt động. Quy tắc trong client (`TexturedKit`): avatar có texture khi có thân + đủ 5 mặt; mỗi slot có texture khi `ItemVisual.textured_model` của item có file, nạp được và bản ghi manifest (đóng gói cùng bản build) có `review.agent_checked` — bản **release** còn cần `review.owner_approved` (biến thể owner chưa duyệt giữ mesh sinh bằng code); slot thiếu file vẽ mesh sinh bằng code của **cùng item**, không phát `visual_fallback_used`; thiếu `anim_kid_a` → clip F068 (trạng thái mới mượn clip gần nhất) | [Confirmed — owner 2026-11-29] · cổng manifest [Confirmed — owner "chốt hết" 2026-11-29] |
| Bản phát hành (hybrid) | So sánh trong game cho thấy nhân vật sinh bằng code F068 đẹp hơn bộ có texture (thon hơn, tay tự nhiên, gọn; bộ Kenney khối vuông, tay đưa ra trước, vỡ khối ở LOD1). Bản phát hành **giữ thân, tóc, trang phục, phụ kiện F068** và lấy phần tốt của F138: (a) **bộ 22 clip** `anim_kid_a` trên rig `kid_base` của F068 (`TexturedKit.clips_for_rig`): giữ quay của clip (rest rotation đơn vị ở cả hai rig), vị trí `root` và `ground_speed` nhân tỉ lệ chiều cao hông (F068 0,30 m / bộ clip 0,317 m) để đế giày vẫn chạm đất, hai tay xoay ra ngoài `ARM_REST_SPREAD_DEG` = 6° (thân F068 tròn, clip F068 cũ không bao giờ khép tay dưới 6°) nên tay buông tự nhiên, không có tư thế bưng khay; time scale `walk`/`run` = tốc độ thật / (`ground_speed` × tỉ lệ × tỉ lệ thân theo trục Z của dáng người) nên không trượt chân; (b) **dòng thời gian biểu cảm** `extras.face` → `set_expression`/nhắm mắt trên mặt F068; (c) **crossfade** `chr_anim_blend_time` của `AnimationTree` (mọi clip đủ tập track nên không chớp về tư thế nghỉ). Bộ clip là tác phẩm first-party (MIT, không nguồn pack) nên được phát hành bằng cờ manifest `review.release_adopted` (chỉ hợp lệ cho `character_clips` MIT không nguồn pack — `lint_models.mjs` chặn chỗ khác); model có texture **không được dùng cho bản phát hành** — T043 xong với quyết định "hybrid adopted; textured kit not adopted" (so sánh cạnh nhau: bộ Kenney có texture thô và kém dễ thương hơn F068), `owner_approved` giữ `false`, model chỉ hiện ở bản debug/ảnh so sánh [Confirmed — owner delegated approval 2026-12-03]. Thiếu `anim_kid_a` → clip nướng sẵn F068 (dự phòng) | [Confirmed — owner giao quyết định, coordinator 2026-12-03] |
| Viền mực theo khoảng cách (F138-4) | Viền mực (pass `next_pass` — một draw call mỗi surface) chỉ vẽ trong khoảng `chr_lod_distances` đầu tiên (8 m): avatar có texture vẽ viền ở LOD0, LOD1/LOD2 và mặt dùng bản sao material dùng chung không có pass viền (`TexturedKit.without_outline`); avatar F068 bỏ pass viền của material riêng khi RemotePlayer xa hơn 8 m (`RemotePlayerSync.outline_at`). Số nhân vật vẽ đầy đủ theo preset là `quality_presets` (PERFORMANCE_BUDGET §5) | [Confirmed — owner giao quyết định, coordinator 2026-12-03] |
| Gộp mảnh avatar F068 (F138-4) | Người chơi khác (`RemotePlayer`, `merge_code_parts`) vẽ thân, trang phục, tóc và phụ kiện F068 thành **một** mesh skinned trên rig `kid_base` (`CodeAvatarMerge`): mảnh skinned giữ trọng số xương, mảnh trên `BoneAttachment3D` đổi sang không gian rest của skeleton và gắn 100 % vào xương của neo. Màu riêng từng avatar (da, màu tóc, màu item) là mảng `part_albedo` của material avatar (mặt tô của mảnh k: UV.y = 2 + k), nên avatar mặc cùng item dùng chung mesh gộp (cache theo mesh + vị trí rest). Mặt biểu cảm giữ mesh riêng; mảnh gốc vẫn trong cây (ẩn), đổi trang phục là dựng lại. Nhân vật của chính học sinh, ảnh xem trước và NPC giữ mảnh riêng. Chỉ hiển thị, không quy tắc game | [Confirmed — owner "chốt hết" 2026-12-04] |
| Impostor và nhãn tên (F138-4) | Impostor của mọi người chơi ở mức IMPOSTOR (avatar F068) là instance của **một** `MultiMeshInstance3D` của `RemotePlayerSync` (một draw call cho cả đám đông, không đổ bóng); avatar có texture giữ impostor riêng theo khoảng cách. Nhãn tên (`Label3D`) chỉ hiện khi avatar được vẽ đầy đủ — người chơi ở xa chỉ hiện impostor, **không** nhãn tên (người ở gần vẫn đọc được tên như trước). Người rời phòng mờ dần trên impostor riêng | [Confirmed — owner "chốt hết" 2026-12-04] |
| Bóng nắng từ thân bóng (2026-12-04) | Ở preset có `character_shadow` = "body" (Thấp, Trung bình — [PERFORMANCE_BUDGET §5](../08-game-client/PERFORMANCE_BUDGET.md#5-preset-chất-lượng)) mọi nhân vật trong zone (người chơi, NPC, người chơi khác) **không** đổ bóng nắng từ mesh avatar mà từ một `ShadowBody` chỉ-đổ-bóng: 7 ellipsoid low-poly trên rig `kid_base` (đầu rộng hơn 12 % cho tóc/mũ, ngực, hông, hai tay, hai chân; 472 tam giác, mỗi đỉnh gắn 100 % vào một xương nên theo mọi clip), một mesh dùng chung cho mọi avatar cùng rest của rig. Preset Cao giữ bóng từ mesh đầy đủ; xem trước avatar trong UI không đổi. Hình bóng mất chi tiết tóc/trang phục nhưng giữ dáng chibi (đầu to, thân, tay chân) — ảnh trước/sau ở PERFORMANCE_BUDGET §8 | [Confirmed — owner "chốt hết"] |
| NPC (hybrid) | NPC chính (`chr_npc_<tên>_a`, ngoại hình từng NPC ở hàng dưới) theo **phong cách bản phát hành** (không theo bộ có texture đã bị loại): thân chibi F068 skinned theo `kid_base` cùng trang phục, tóc và phụ kiện dựng bằng script trong `tools/art/npc_art.gd`, gắn 100 % vào xương neo (đầu, ngực, hông; áo dài hòa theo thân như áo), không nướng mặt; `NPC.tscn` = `AvatarRig` (`allow_textured = false`: bộ có texture không bao giờ thay NPC) + `AnimDriver` phát bộ clip `anim_kid_a` đã chỉnh theo rest F068 (thiếu bộ clip → clip F068), mặt F068 chớp mắt, clip `idle` lệch pha theo `npc_id`; viền mực chỉ trong 8 m như avatar. Ngân sách NPC chính của PERFORMANCE_BUDGET §8 (≤ 10k tam giác; mỗi NPC ≈ 1,2–3,0k, một surface) | [Confirmed — owner "chốt hết" 2026-12-04] |
| Ngoại hình từng NPC (2026-12-30) | Mỗi NPC có tên ở [WORLD_DESIGN §2.3](WORLD_DESIGN.md#23-npc-chính-confirmed--người-duyệt-2026-11-15-adr-0056) có thân riêng, chọn theo `npc_id` (`npc.<tên>` → `chr_npc_<tên>_a`), nhận ra được cả bằng dáng lẫn bằng màu: **Mây** tóc và thân cụm mây, khăn xanh, cài mặt trời; **Bưu tá Nhím** gai nhím, mũ bưu tá, túi thư; **Thợ may Bông** tóc bông, búi tóc là gối cắm kim, tạp dề, thước dây; **Thủ thư Gió** tóc xanh bay theo gió, kính tròn, áo dài, ôm sách; **Chú Ong Kết Nối** râu ong, cánh, áo sọc; **Ông Số** mũ cử nhân, ria trắng, bàn tính trên ngực; **Bà Chữ** búi tóc cài bút, kính, áo dài cam; **Robo Ben** robot có ăng-ten, tai loa, màn hình ngực; **Tiến sĩ Lá** mầm cây trên đầu, kính bảo hộ, áo choàng trắng; **Cụ Sử** khăn đóng, râu dài, sách sử; **Giám khảo Đá** thân đá phủ rêu, dải cổ trắng; **Trọng tài Sấm** tóc tia chớp, áo sọc trọng tài, còi; **Bà Lịch** hai búi tóc mặt trăng – mặt trời, tờ lịch trên ngực. Hai thân dân làng `farmer` (nón lá, áo bà ba) và `scholar` (khăn đóng, áo dài) dành cho `npc_id` chưa có ngoại hình riêng. Hai NPC bất kỳ khác màu trên hơn 30 % bề mặt (test `test_npc_looks.gd`) | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| Duyệt | Ảnh xem trước EEVEE (contact sheet mọi biến thể, mọi clip, turntable/MP4) trong `specs/138-textured-characters/screenshots/`; owner duyệt trước khi F138 Done | [Confirmed — owner 2026-11-29] |


**Bộ clip `anim_kid_a` (v2, F138)** — độ dài ở 30 fps; lặp = clip lặp; mặt = biểu cảm theo thời gian (`extras.face`). Trạng thái theo §4.

| Clip | Nhóm / trạng thái §4 | Độ dài | Lặp | Mô tả | Mặt |
|---|---|---|---|---|---|
| `idle` | Locomotion — Idle | 2,4 s | có | Thở (ngực phồng, vai nâng nhẹ), lắc lư trọng tâm, tay buông đung đưa | `neutral`, chớp mắt ở 1,55 s |
| `walk` | Locomotion — Walk | 0,4 s | có | Bước nhún không trượt chân ở `walk_speed`, hông lắc nâng chân bước, tay đánh ngược chân, thân xoay nhẹ | `neutral` |
| `run` | Locomotion — Run | 0,4 s | có | Chạy có pha bay, người đổ trước 10°, tay đánh mạnh, squash khi chạm đất, không trượt chân ở `run_speed` | `trying` |
| `jump` | Jump (cất cánh → trên không) | 0,5 s | không | Nhún lấy đà (squash) → bật (stretch) → co chân, dang tay; khung cuối = tư thế của `fall` | `surprised` |
| `fall` | Fall | 0,8 s | có | Trên không: tay dang chao nhẹ, chân đạp nhẹ | `surprised` |
| `land` | Land | 0,4 s | không | Chạm đất squash mạnh → bật lại → ổn định, tay hạ theo quán tính | `trying` → `neutral` |
| `sit` | Sit | 2,4 s | có | Ngồi ghế: chân duỗi trước, tay đặt lên gối, thở. Người chơi khác đang `sit` được vẽ trên ghế gần nhất trong tầm với quanh vị trí nhận từ server (ngồi chỉ là hiển thị cục bộ, không gửi mã ghế) | `neutral`, chớp mắt |
| `wave` | Emote `emote_wave` | 1,8 s | không | Lấy đà, đưa tay phải ra bên ngang vai rồi vẫy lên xuống 2,5 lần/s, người và đầu nghiêng về phía kia (tay chibi ngắn, giơ cao hơn sẽ khuất sau đầu và tóc) | `happy` |
| `celebrate` | Emote `emote_celebrate`, Celebrate | 1,8 s | không | Hai lần nhảy dang tay hình chữ V (tay chibi ngắn: giơ thẳng chỉ tới má) | `happy` |
| `cheer` | Celebrate ngắn (trả lời đúng) — mới | 1,2 s | không | "Yay!": một cú vung nắm tay phải + nhảy nhỏ | `happy` |
| `clap` | Emote `emote_clap` | 1,5 s | không | Vỗ tay 6 lần trước ngực, nhún theo nhịp | `happy` |
| `dance` | Emote `emote_dance` | 2,0 s | không | Nhún lắc hai bên theo nhịp 0,5 s, tay giơ luân phiên | `happy` |
| `thank` | Emote `emote_thank` | 1,4 s | không | Cúi chào 26°, hai tay trước bụng | `happy` |
| `apologize` | Emote `emote_apologize` | 1,8 s | không | Cúi sâu 34° nhẹ nhàng | `trying` |
| `nod` | Gật đầu (chưa là emote catalog) | 0,9 s | không | Gật hai lần | `happy` |
| `shake_head` | Lắc đầu (chưa là emote catalog) | 1,0 s | không | Lắc đầu hai lần, nhỏ dần | `neutral` |
| `think` | Suy nghĩ — mới | 2,0 s | không | Tay phải chống cằm, nghiêng đầu, gõ nhẹ | `neutral`, chớp mắt |
| `sad_gentle` | Trả lời sai (khích lệ) — mới | 1,8 s | không | "Ôi…": vai xuôi, cúi đầu, rồi gật nhẹ ngẩng lên mỉm cười (không bi kịch) | `blink` → `neutral` → `happy` |
| `interact` | Interact | 0,8 s | không | Với tay phải về trước bấm/chạm | `neutral` |
| `pick_up` | Interact — nhặt đồ | 1,0 s | không | Cúi người, hai tay với xuống, đứng lên ôm đồ | `neutral` → `happy` |
| `open` | Interact — mở (rương, cửa) — mới | 1,0 s | không | Hai tay với trước rồi kéo về, ngả nhẹ ra sau | `neutral` → `surprised` |
| `touch_board` | Interact — chạm bảng — mới | 1,0 s | không | Với tay phải lên-ra trước chạm bảng, kiễng chân (stretch) | `neutral` → `happy` |

### 4.3. Nhân vật sống: idle, NPC, boss, xem trước

Yêu cầu gốc: "nhân vật phải có animation và model 3D" [Confirmed — owner 2026-12-29]. Các dòng dưới là cách thực hiện; tham số ở [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md). Tất cả chỉ là hiển thị cục bộ, không gọi server, không có quy tắc game.

| Khía cạnh | Quy tắc | Nhãn |
|---|---|---|
| Đứng lâu | Đứng yên `chr_idle_fidget` giây thì nhìn quanh một lần (clip `look_around`), di chuyển thì ngắt ngay. Áp dụng cho học sinh, người chơi khác, NPC, boss và mọi màn xem trước | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| NPC thấy học sinh | Trong `npc_notice_distance` NPC xoay người về phía học sinh, vừa xoay vừa bước tại chỗ, rồi vẫy tay một lần (`wave`), không vẫy lại trong `npc_greet_cooldown`. Học sinh đi xa thì xoay về hướng ban đầu. Không chạy gì khi học sinh cách hơn 25 m ([WORLD_RENDERING §9](../08-game-client/WORLD_RENDERING.md#9-npc)) | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| NPC nói | Khi khung thoại hiện lời của NPC, NPC mở khép miệng (mặt `talk`) và làm cử chỉ tay (clip `talk`, lặp) trong khoảng thời gian đọc câu đó; đóng khung thoại thì dừng | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| Người chơi khác | Clip `walk`/`run` chạy theo tốc độ thật giữa hai khung hình nên chân không trượt khi cần gạt cho tốc độ giữa đi và chạy; nhảy xong có `land` như nhân vật của mình | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| Boss | Rồng con thân thiện `chr_boss_a`, model 3D skinned theo `kid_base`, dùng chung bộ clip và mặt. Trúng tia sáng: `land` (lún xuống); trả lời chưa đúng: `dance`; sang hiệp: `cheer` và đổi màu; hết năng lượng: `sad_gentle` và chuyển xám. Thẻ boss trong cửa sổ chọn vẫn là hình vẽ | [Confirmed — owner request 2026-12-29] |
| Xem trước ở Tủ đồ/Cửa hàng | Nhân vật thở, chớp mắt, nhìn quanh; vẽ tối đa 30 khung/giây, dừng khi màn không hiện | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| Clip `talk`, `look_around` | Bake từ `tools/art/character_anim.gd` (MIT, first-party); hông và chân đứng yên, khóa đầu trùng khóa cuối | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |
| "Giảm chuyển động" | Không nhìn quanh, không vẫy, không bước xoay, không cử chỉ của boss; NPC quay mặt ngay lập tức và vẫn mở khép miệng khi nói; xem trước chỉ vẽ khi đổi đồ hoặc xoay | [Confirmed — owner yêu cầu 2026-12-29, agent chính duyệt khung hình 2026-12-30] |

## 5. Customization

### 5.0. Tạo avatar lần đầu

Khi `GameProfile.avatar_config` chưa có (lần đầu vào game sau đăng nhập), client mở màn **Tạo nhân vật** trước khi vào Main Hub:

```mermaid
flowchart LR
  A["Đăng nhập lần đầu"] --> B["Chọn preset gợi ý<br/>(6 nhân vật mẫu)"]
  B --> C["Tùy chỉnh: dáng người, màu da,<br/>kiểu tóc, màu tóc, trang phục mặc định"]
  C --> D["Chọn nickname từ danh sách sinh tự động"]
  D --> E["Xem trước: nhân vật xoay, vẫy tay"]
  E --> F["Xác nhận: PUT /game/profile/avatar + PATCH /game/profile"]
  F --> G["Vào Main Hub, quest hướng dẫn đầu tiên"]
```

| Quy tắc | Chi tiết |
|---|---|
| Preset | 6 preset [Confirmed] đa dạng, trung tính, phù hợp lứa tuổi; học sinh có thể bỏ qua tùy chỉnh và dùng preset |
| Dáng người (`body_type`) | 3–4 dáng trẻ em stylized, không phân biệt giới tính bắt buộc; không có tùy chọn cơ thể người lớn |
| Màu da, màu tóc | Bảng màu cố định, miễn phí cho mọi học sinh |
| Trang phục ban đầu | Bộ mặc định miễn phí; trang phục khác mở khóa qua phần thưởng hoặc Shop Xu ([INVENTORY_ECONOMY](INVENTORY_ECONOMY.md)) |
| Không cho phép | Ảnh thật, tải ảnh lên, nhập tên tự do, chi tiết gợi cảm/bạo lực, biểu tượng chính trị/tôn giáo |
| Lớp 1–3 | Ít bước hơn (preset + màu tóc + xác nhận), nút lớn, có giọng đọc hướng dẫn |
| Đổi lại | Vào Tủ đồ bất cứ lúc nào; đổi `body_type`/màu da miễn phí |

Server đánh dấu `game_profiles.avatar_created_at`; event `avatar.created` (dùng cho achievement "Lần đầu xuất hiện" và funnel analytics).

### 5.1. Data model (khớp DOMAIN_MODEL §5)

`GameProfile.avatar_config` (JSON lưu server, kiểm tra quyền sở hữu khi lưu). Mục này là **nguồn duy nhất** của cấu trúc `AvatarConfig`: tham chiếu vật phẩm bằng **mã** `item_id` (chuỗi `varchar(64)`, không phải UUID), phụ kiện theo **slot**, tối đa `emote_wheel_slots` (6) emote; contract OpenAPI/AsyncAPI theo cấu trúc này:

```json
{
  "schema_version": 1,
  "body_type": "kid_a",
  "skin_tone": "tone_04",
  "hair":      { "item_id": "hair_ponytail_01", "color": "hair_col_03" },
  "outfit":    { "item_id": "outfit_explorer_01" },
  "accessories": [ { "slot": "head", "item_id": "acc_cap_star" }, { "slot": "back", "item_id": "acc_backpack_owl" } ],
  "emote_slots": ["emote_wave", "emote_clap", "emote_dance", "emote_celebrate", "emote_thank", "emote_apologize"]
}
```

| Trường | Ràng buộc server |
|---|---|
| `body_type`, `skin_tone`, màu tóc | Thuộc danh mục miễn phí (mọi học sinh) |
| `hair.item_id`, `outfit.item_id`, `accessories[].item_id`, `emote_slots[]` | Phải có `InventoryItem(student_id, item_id)` hoặc là item mặc định |
| `accessories[].slot` | `head`, `face`, `back`, `hand` — tối đa 1 item/slot (danh sách slot chuẩn: [INVENTORY_ECONOMY](INVENTORY_ECONOMY.md) §2) |
| `emote_slots` | Tối đa `emote_wheel_slots` (6 ô wheel) [Confirmed]; mỗi phần tử là mã emote đã sở hữu |
| `pet` | 1 pet trang trí đi theo nhân vật (không chỉ số), item `kind = pet` |
| `title`, `frame`, `badge_showcase[]` | Danh hiệu, khung avatar, tối đa 3 huy hiệu trưng bày trên thẻ hồ sơ |

**Equipment slot**: theo danh sách chuẩn ở [INVENTORY_ECONOMY](INVENTORY_ECONOMY.md) §2. Server từ chối item sai slot (`422 EQUIP_SLOT_INVALID`).

**Avatar preset của học sinh:** lưu tối đa 3 bộ phối đồ (`avatar_presets`) để đổi nhanh [Confirmed].

**Ngoại hình theo tiến trình:** một số trang phục/khung/danh hiệu chỉ mở ở level hoặc thành tựu nhất định ([PROGRESSION_SYSTEM](PROGRESSION_SYSTEM.md) §4.4), hiển thị cho người khác như dấu hiệu tiến bộ trong game, không lộ thông tin học tập.

API: `GET /api/v1/game/profile` · `PUT /api/v1/game/profile/avatar` (body = `avatar_config`, server trả 422 `ITEM_NOT_OWNED` nếu vi phạm).

**Thông tin trường/khối trên hồ sơ người chơi (ADR-0060, ADR-0061, ADR-0095):** thẻ hồ sơ hiển thị nickname, avatar, level, danh hiệu, huy hiệu trưng bày cho mọi người theo policy. Thông tin tổ chức (trường — tên song ngữ, tỉnh/thành, khối; không còn lớp — ADR-0095) lấy từ dữ liệu SIS đã đồng bộ khi đăng nhập và chỉ hiển thị:

| Người xem | Thấy |
|---|---|
| Chính học sinh | Trường, tỉnh/thành, khối (mục "Hồ sơ của em" trong [Cài đặt](../05-ux/STUDENT_GAME_UX_SOCIAL.md)) |
| Mọi người chơi khác (kể cả bạn bè, cùng trường, cùng khối, liên trường) | Không thấy trường/khối/tỉnh — chỉ nickname và thông tin game (R16, ADR-0054; không còn ngoại lệ "bạn cùng lớp" — ADR-0095) |

Học sinh không sửa được trường/khối trong game (dữ liệu do SIS sở hữu); thông tin sai thì báo nhà trường (văn phòng trường) để sửa ở SIS. Học sinh tenant chung thấy "EduWorld chung · Khối n".

### 5.2. Item definitions & hiển thị

- `ItemDefinition` và loại vật phẩm: [INVENTORY_ECONOMY](INVENTORY_ECONOMY.md) §2.2. Item là nội dung game có version (ADR-0043); `InventoryItem` hiển thị theo version hiện hành trong content manifest. Thay đổi hình ảnh item không thu hồi item đã cấp.
- Client có `resources/items/<item_id>.tres` (`ItemVisual`: mesh/scene, material override, icon) — **chỉ mô tả hiển thị**. Item mới đến qua cosmetic bundle PCK ([WORLD_RENDERING](../08-game-client/WORLD_RENDERING.md) §8.2).
- Nếu client chưa có visual của item (bundle chưa tải) → hiển thị item mặc định thay thế, tải bundle nền.
- Màu độ hiếm (viền, hào quang item, khung icon) lấy từ mã màu nghiệp vụ dùng chung `rarity.*` (`design/shared-tokens/`, ADR-0047) để CMS và game hiển thị cùng màu. Material nhân vật/item dùng preset toon/outline sinh từ `design/game-tokens/art3d.json`.
- Mỗi version item/nhân vật/bộ trang phục được publish sẽ có **thumbnail và turntable render headless** ([WORLD_RENDERING](../08-game-client/WORLD_RENDERING.md) §8.3) để Game Studio và CMS hiển thị; icon item trong game có thể dùng cùng ảnh render (cỡ nhỏ).
- `avatar_builder.gd` lắp avatar: gắn mesh vào `BoneAttachment3D` theo slot (trang phục skinned gắn thẳng skeleton `kid_base`, §4.1), đổi material theo skin tone/màu tóc qua palette token (`design/game-tokens/art3d.json` nhóm `avatar`, khóa là mã danh mục — [DESIGN_SYSTEM §5.3](../05-ux/DESIGN_SYSTEM.md#53-token-3dart-art3djson)) — dùng chung cho Player, RemotePlayer, CustomizationStudio, thẻ profile.
- **Hiệu năng (máy tầm trung, ADR-0057):** avatar ghép từ nhiều phần phải nằm trong ngân sách nhân vật (tam giác LOD0/1/2, một atlas texture, số xương, số material) và số nhân vật render đầy đủ theo preset do [PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md) §5, §8 sở hữu. `avatar_builder.gd` gộp mesh các slot thành một mesh skinned và bake palette vào một material khi avatar không đổi trong phiên; RemotePlayer ngoài giới hạn hiển thị đầy đủ dùng LOD thấp, xa hơn dùng impostor billboard; nhân vật dùng object pool khi vào/ra tầm nhìn. Item mới không đạt ngân sách bị chặn ở CI import.

### 5.3. Nickname

Nguồn quy tắc nickname ([ADR-0105](../adr/ADR-0105-nickname-tu-go-qua-kiem-duyet.md), thay quy tắc "chỉ chọn từ danh sách, không nhập tự do"; triển khai [F136](../../specs/136-free-text-nickname/spec.md)).

- **Hai cách đặt, như nhau cho mọi khối** [Confirmed — owner 2026-11-28]: học sinh **tự gõ** nickname, hoặc chạm một **gợi ý** sinh tự động từ bộ từ đã duyệt (tính từ + con vật + số, vd. "Cú Mèo Chăm Chỉ 27"; nút "Gợi ý khác"). Áp ở màn tạo nhân vật (S02) và màn đổi tên (Cài đặt → Hồ sơ của em). Lớp 1–3 vẫn hoàn tất bằng chạm gợi ý, không bắt buộc gõ. Màn có dòng nhắc "Đừng dùng tên thật của em". Mỗi gợi ý (`nickname_option_id`) còn hiệu lực `nickname_suggestion_ttl` = **10 phút** **[Confirmed — Technical Architect 2026-11-16]**; hết hạn → client xin danh sách mới.
- **Định dạng** (server kiểm, client chỉ kiểm sơ bộ để thân thiện): chuẩn hóa Unicode NFC, bỏ khoảng trắng đầu/cuối, gộp khoảng trắng; chỉ chữ Latin kể cả chữ tiếng Việt có dấu, chữ số, khoảng trắng đơn; ≥ 1 chữ cái; tối đa `nickname_max_digits` = **4** chữ số; dài `nickname_min_length` = **3** đến **32** ký tự (điểm mã) [Confirmed — owner 2026-11-28 (3–32, bộ ký tự) · giới hạn chữ số, chặn emoji/chữ hệ khác: Confirmed — owner "chốt hết"].
- Nickname tối đa **32 ký tự** ở mọi nơi (DB `varchar(32)`, OpenAPI/AsyncAPI `maxLength: 32`) và **duy nhất trong tenant**, **không phân biệt hoa thường** (khóa so trùng `nickname_key` = chữ thường + NFC + khoảng trắng đã gộp, unique partial `(tenant_id, nickname_key) WHERE deleted_at IS NULL`), không phải duy nhất theo trường **[Confirmed — Technical Architect 2026-11-16; không phân biệt hoa thường: Confirmed — owner "chốt hết", ADR-0105]**.
- **Kiểm duyệt ở server, không tin client (R5)** [Confirmed — owner 2026-11-28]: thứ tự định dạng → kiểm duyệt bằng pipeline của chat (facade `moderateDisplayText`, `context = nickname`: cùng chuẩn hóa tiếng Việt, danh mục từ nhạy cảm CMS, công tắc hiệu lực, bước PII luôn chạy — số điện thoại, email, URL, tài khoản/ứng dụng mạng xã hội, [MODERATION §3.3](../03-social-multiplayer/MODERATION.md#33-bước-4--pii-detector-stepspii-luôn-chạy)) → chặn họ tên thật hoặc tên trường của chính học sinh (facade identity `screenNicknamePersonalData`, chỉ trả `allowed`/`blocked`) → kiểm trùng. Mọi lý do nội dung trả **một** thông điệp chung thân thiện (`422 NICKNAME_NOT_ALLOWED`), không nêu từ khớp (R15). Kiểm duyệt lỗi hoặc quá `nickname_moderation_deadline` = **1 s** → không lưu (fail-closed, `503`); học sinh vẫn chọn được gợi ý. Mỗi học sinh tối đa `nickname_attempt_rate` = **10 lần/10 phút** gửi nickname tự gõ (`429`; mọi lần gửi đều được đếm trước các bước kiểm tra, kể cả lần sai định dạng; bộ đếm không sẵn sàng → `503`); chỉ đo, không tự phạt. Lần đổi của học sinh vượt giới hạn tháng bị từ chối `409` trước khi gọi kiểm duyệt. Chuỗi bị từ chối không được ghi log/audit/telemetry (R14) [cơ chế: Confirmed — owner "chốt hết"].
- Đổi nickname: tối đa `nickname_change_monthly_limit` = **1 lần/tháng** **[Confirmed — Technical Architect 2026-11-16]** (policy trường chỉ siết chặt hơn); lần đặt đầu và lần chọn lại sau khi bị đặt lại không tính.
- **Báo cáo và đặt lại** [Confirmed — owner 2026-11-28; cơ chế: Confirmed — owner "chốt hết"]: người chơi báo cáo nickname ("Tên không phù hợp", [MODERATION §5](../03-social-multiplayer/MODERATION.md#5-report-flow)); `school_admin` (học sinh trường mình), `tenant_admin`, System Admin đặt lại bằng `resetStudentNickname` (có lý do, audit); Platform Safety Team (`safety_moderator`) đặt lại bằng sanction `nickname_reset` khi xử lý vi phạm ([MODERATION §7](../03-social-multiplayer/MODERATION.md#7-sanctions)). Sau đặt lại nickname = `NULL`: người khác thấy chuỗi trung tính "Bạn mới", học sinh chỉ làm lại bước Tên ở lần vào sau. Danh mục thay đổi về sau không tự đặt lại nickname đã được chấp nhận.
- **Client biết lý do mở bước Tên** [Confirmed — owner "chốt hết" 2026-11-29]: `GameProfile.nickname_reset_pending` = true khi nickname đang trống vì bị đặt lại và học sinh chưa chọn tên mới (suy từ lịch sử `game.nickname_changes`, không thêm cột); client mở bước Tên với câu thân thiện của MODERATION §7 thay vì đoán theo avatar, không nêu ai đặt lại. `getClientConfig` trả `nickname_min_length`, `nickname_max_digits` của server để client gợi ý sớm (chỉ gợi ý, server luôn kiểm lại — R5) ([F136](../../specs/136-free-text-nickname/spec.md) AC-33, AC-34).
- Ẩn danh hóa học sinh thay nickname ở hồ sơ **và** trong lịch sử đổi tên (`game.nickname_changes`) vì nickname tự gõ có thể chứa dữ liệu cá nhân ([DATA_PRIVACY](../10-security/DATA_PRIVACY.md)).
- Nickname hiển thị là văn bản thuần ở mọi nơi (không BBCode/markup). Tên thật không bao giờ hiển thị trên đầu nhân vật trong khu công cộng ([CHILD_SAFETY](../10-security/CHILD_SAFETY.md)).

### 5.4. Nguồn mở khóa

Cosmetic mở khóa qua `RewardGrant` (hoàn thành bài tập, quest, sự kiện, thành tựu, thi đấu) hoặc mua bằng Xu trong Shop ([INVENTORY_ECONOMY](INVENTORY_ECONOMY.md) §5). **Không có mua bằng tiền thật** [Confirmed] (OQ-14). Không có item ảnh hưởng tới kết quả học tập hay lợi thế thi đấu.

## 6. Inventory UI

| Màn hình | Nội dung |
|---|---|
| Tủ đồ (Wardrobe) | Lưới theo tab `kind`, lọc "mới", preview trên `CustomizationStudio` (nhân vật xoay được) |
| Chi tiết item | Tên, độ hiếm, **nguồn nhận** ("Hoàn thành nhiệm vụ Phép nhân kỳ diệu") — khuyến khích học, không hiển thị giá |
| Emote wheel | Chọn 6 emote đã trang bị |
| Bộ sưu tập | Collection và tiến độ ([INVENTORY_ECONOMY](INVENTORY_ECONOMY.md) §6) |

API: `GET /api/v1/game/inventory?kind=&cursor=` · `GET /api/v1/game/inventory/catalog` (định nghĩa item mà học sinh thấy được). Inventory là read model từ server; client không tự cộng item. Giao diện Tủ đồ dùng component và Theme của game design system (ADR-0047). Lớp 1–3 dùng giao diện ít tab hơn (gộp outfit/hair/accessory thành "Trang phục").

## 7. Emotes

- Kích hoạt: phím `emote_wheel` / nút cảm ứng → chọn emote → gửi lệnh `hub.player.emote` qua realtime (server rate limit `emote_rate` 1 emote/2 s, kiểm tra emote đã trang bị) → server broadcast `hub.player.emoted` tới người trong interest area → `RemotePlayer` phát clip. (Tên message theo quy ước REALTIME_ARCHITECTURE §4; định nghĩa chuẩn ở AsyncAPI.)
- Emote là cách giao tiếp an toàn mặc định cho mọi lứa tuổi (kết hợp Quick Message — xem CHAT_SYSTEM).
- **Bộ emote 3D mặc định miễn phí** [Confirmed theo Master Prompt mới §13.5]: `emote_wave` (vẫy tay), `emote_clap` (vỗ tay), `emote_dance` (nhảy), `emote_celebrate` (ăn mừng), `emote_thank` (cảm ơn), `emote_apologize` (xin lỗi). Emote thêm mở khóa qua phần thưởng/Shop.
- Emote dùng được trong hub, trận đấu, party lobby và boss encounter (phát trên nhân vật, cùng rate limit). Trong khung chat dùng emoji/sticker theo [CHAT_SYSTEM](../03-social-multiplayer/CHAT_SYSTEM.md); không thêm loại tin nhắn mới.
- Không có emote mang tính chế giễu, khiêu khích hay bạo lực; danh sách emote là nội dung platform có duyệt (ADR-0027, ADR-0043).

## 8. Đồng bộ appearance trong multiplayer

```mermaid
sequenceDiagram
  participant A as Client A
  participant RT as realtime
  participant B as Client B
  A->>RT: room.join(room_id)
  RT-->>B: hub.player.joined { eid, nickname, level, avatar_config_hash, avatar_config }
  B->>B: avatar_builder.build(avatar_config) (tải bundle nếu thiếu)
  A->>RT: PUT /api/v1/game/profile/avatar (REST) → event avatar.updated
  RT-->>B: hub.player.appearance_changed { eid, avatar_config_hash, avatar_config }
```

- Snapshot vị trí 10 Hz (`hub.snapshot.updated`, entity `{eid, p, r, a}`) **không** chứa appearance; appearance gửi khi join và khi thay đổi (kèm `avatar_config_hash` để client cache theo hash).
- `eid` là định danh entity ẩn danh theo room (không phải `student_id`) [Confirmed] — giảm lộ ID ra người chơi khác; xem [REALTIME_ARCHITECTURE §6](../06-architecture/REALTIME_ARCHITECTURE.md).
- Thông tin hiển thị cho người khác: nickname, avatar, level, badge đang đeo. Không hiển thị trường/khối với mọi người chơi khác (CHILD_SAFETY, ADR-0095).

## 9. Kiểm thử

| Test | Loại |
|---|---|
| Controller: tốc độ tối đa, dốc, step, không xuyên tường ở 30 FPS và 60 FPS | Scene test GdUnit4 |
| `avatar_builder` với mọi tổ hợp slot hợp lệ; item thiếu visual → fallback | Unit |
| Camera (F148): mask `camera_block`, hình cầu `camera_collision_margin`, zoom 4–8 m, góc nghiêng −10°…−55°, ẩn/hiện avatar cục bộ (`test_camera_rig.gd`); 12 vùng thật — sát mọi tường biên camera giữ đủ độ dài, tường nhà chắn camera ở phía nhân vật, người chơi khác không chắn (`test_camera_block.gd`); lint lớp vật lý (`lint_physics_layers.gd`) | Unit + scene test GdUnit4 + lint |
| AnimationTree chuyển trạng thái đúng theo input logic | Scene test |
| 40 RemotePlayer với avatar khác nhau đạt ngân sách cảnh Hub đông ([PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md) §7, AC-PERF-001/002) | Benchmark CI + thiết bị lab |
| Server từ chối item không sở hữu (422) | API test backend |
