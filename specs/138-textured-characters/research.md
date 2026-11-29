# Research: F138 — Nhân vật model có texture: nguồn pack CC0, kỹ thuật dựng

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Quy tắc: [ADR-0107](../../docs/adr/ADR-0107-asset-do-hoa-nhap-co-texture-cc0-mit-dung-bang-blender-headless.md), [WORLD_RENDERING §8.5](../../docs/08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140)

> **Nguồn được phép tải.** Agent chỉ tải từ các nguồn trong file này (ADR-0107 mục 3, owner 2026-11-29). License phải được đọc **trên trang pack lúc tải** và trong file license của gói, ghi vào `model_manifest.json`; mục trong bảng R1 chỉ là nơi tìm, không mục nào được coi là đạt CC0 chỉ vì có trong danh sách. Kết quả lượt tải: [R4](#r4-kết-quả-lượt-tải-2026-11-29).

## R1. Ứng viên nhân vật

| Ứng viên | Trang nguồn | License cần thấy | Đánh giá | Kết luận |
|---|---|---|---|---|
| Kenney — Mini Characters (2.0) | `https://kenney.nl/assets/mini-characters` | "License: Creative Commons CC0" trên trang + `License.txt` trong gói | Nhân vật chibi đầu to (~0,4 chiều cao), 6 nữ + 7 nam đa dạng màu da và kiểu tóc, mỗi nhân vật 2 mesh (thân, đầu) ~900 tam giác, một texture palette 512², rig 7 xương (`root`, `torso`, `head`, `arm-*`, `leg-*`) gần trùng `kid_base`; 33 clip gồm `idle`, `walk`, `sprint`, `jump`, `fall`, `sit`, `interact-*`, `pick-up`, `emote-yes/no`; có phụ kiện hỗ trợ (kính, máy trợ thính, gậy, xe lăn) | **Chọn** làm nền lượt đầu |
| Kenney — Blocky Characters | `https://kenney.nl/assets/blocky-characters` | CC0 | Khối vuông kiểu đồ chơi, không chibi | Loại (không hợp ADR-0103) |
| Kenney — Animated Characters 1–3 | `https://kenney.nl/assets/animated-characters-1` | CC0 | Tỉ lệ người thật, đổi skin bằng texture | Loại (không chibi) |
| Quaternius — Universal Base Characters | `https://quaternius.com/packs/universalbasecharacters.html` | "License CC0" trên trang | Tỉ lệ người lớn/thiếu niên, trang phục lót; rig humanoid ~65 xương | Loại (không hợp lứa tuổi 1–9, không chibi) |
| Quaternius — Universal Animation Library 1/2 | `https://quaternius.com/packs/universalanimationlibrary.html` | "License CC0" trên trang | 120+ clip mocap-style trên rig humanoid nhiều xương | Để dành: rig không tương thích `kid_base` 8 xương (tay/chân một khối) |
| Quaternius — RPG Character Pack | `https://quaternius.com/packs/rpgcharacters.html` | "License CC0" trên trang | Chibi giả tưởng, cầm kiếm/cung/trượng | Loại (vũ khí) |
| Quaternius — Ultimate Animated Character / Modular Men/Women | `https://quaternius.com/packs/ultimatedanimatedcharacter.html` | "License CC0" | Người lớn, nghề nghiệp | Loại |
| Tự dựng bằng script (first-party) | `src/game/tools/blender/` | MIT | Atlas (màu từ token, mặt anime), clip theo công thức F068, phụ kiện thiếu trong pack (mũ sao, ba lô cú, cờ nhỏ) | Dùng bổ sung |

## R2. Kỹ thuật dựng (đã thử 2026-11-29 trên Blender 4.5.10 LTS)

- **Hàn đỉnh rồi bo tròn**: mesh Kenney tách đỉnh theo mặt (flat). Hàn đỉnh (`remove_doubles` 0,5 mm) + Subdivision Surface 1 bậc (giữ biên UV) cho hình khối mềm, tròn (Stylized 3D Cartoon) mà vẫn giữ dáng chibi; không hàn trước thì subdivision làm vỡ hình. LOD0 = bản bo tròn (~4× tam giác), LOD1 = hình khối gốc đã hàn, LOD2 = Decimate.
- **Phân loại mặt theo màu**: texture palette của pack là các ô màu phẳng; mỗi mặt lấy màu tại trọng tâm UV → nhóm da/tóc/áo/quần/giày/chi tiết theo xương ảnh hưởng chính và màu, rồi gán UV vào ô atlas của EduWorld (màu từ token) — "tô lại màu", không giữ màu gốc.
- **Mặt**: mặt gốc vẽ trên texture → phần đầu phía trước gán ô da trơn; mặt anime là mesh riêng ôm mặt trước của đầu, UV vào ô mặt của atlas, material `chr_skin` (alpha = 1 nền da nhân màu da nên không lộ đường nối, alpha = 0 cho mắt/má/miệng).
- **Rig**: tạo armature `kid_base` 8 xương hướng lên (+Z Blender = +Y glTF, roll 0) → rest rotation đơn vị khi xuất glTF; map xương Kenney: `root`→`root`, `torso`→`chest` (+ đỉnh dưới eo → `hips`, dải eo 2 ảnh hưởng), `head`→`head`, `arm-left`→`arm_l`, `arm-right`→`arm_r`, `leg-left`→`leg_l`, `leg-right`→`leg_r`. Quay mô hình 180° quanh trục đứng để nhìn −Z (glTF).
- **Clip**: công thức của `character_anim.gd` (Euler YXZ của Godot, độ, local của xương) chuyển sang quaternion Blender (thứ tự `ZXY`) trên xương rest đơn vị; clip pack retarget bằng chênh lệch quay thế giới so với tư thế nghỉ, chuyển sang không gian `kid_base`.
- **Xuất glTF**: `export_image_format = NONE` (không nhúng ảnh), `export_yup`, skin + animation (mỗi clip một animation glTF, khóa theo frame 30 fps, nội suy LINEAR sau khi lấy mẫu bezier).
- **Tinh chỉnh v2 (owner giao quyết định 2026-11-29)**: (1) *Bo tròn*: Subdivision 1 bậc trên lưới Kenney vẫn vuông vì pack có vòng đỡ cạnh; giải pháp: hàn đỉnh → Catmull-Clark 2 bậc → kéo từng phần về siêu-elipxoit với hệ số chỉ phụ thuộc **hướng** từ tâm (lớp chồng trên cùng tia giữ thứ tự, không xuyên nhau), tay/chân chỉ bo mặt cắt, giày giữ đế phẳng, tai thu nhỏ 0,8; xóa mặt nằm trong khối kín khác cùng xương (tay trong tay áo); thu dải eo rộng hơn thân (nguồn của cảm giác "cái khay"). (2) *LOD*: Decimate collapse làm răng cưa viền màu → LOD0/LOD1 = Un-Subdivide 2/4 bước của lưới dày (giữ dáng tròn, viền theo đường lưới), lớp/màu lấy lại theo mặt gần nhất **cùng đảo** (không lấy nhầm lớp áo bên trong), LOD2 = collapse. (3) *Tay*: tư thế nghỉ = hạ tay 66° từ chữ T + đưa trước 6° quanh khớp vai `kid_base` thay vì khung 0 clip `idle` của pack (tay đưa ra trước → "bưng khay"). (4) *Tóc*: thao tác theo công thức — xóa đảo (búi), loe chuông (bob), lọn xoăn Fibonacci, chuỗi hạt (bím, đuôi ngựa), chỏm nhọn; nguồn bím đổi female-f → female-d (búi bỏ, che chỗ búi bằng mảng tóc) vì hai búi bên của female-f nối liền mũ tóc. (5) *Mũ*: vòm nắn theo mọi điểm tóc LOD0 của 6 kiểu (bán kính lớn nhất trong nón 14° + 1,2 cm). (6) *Clip*: bỏ retarget pack (sit 0,17 s, fall 0,33 s, tay khay), dựng 22 clip bằng đường cong đơn điệu + giải tiếp đất FK + dáng đi không trượt chân với đế giày thật (mũi giày dài 0,22 m làm chân sau "cày" đất với hình chữ nhật góc nhọn: dùng đỉnh thật của đế tròn, pha bay ngắn, hất chân về trước khi nhấc). Đầu chibi to: tay giơ thẳng chỉ tới má → tay giơ hình chữ V.
- **Xem trước**: EEVEE Next, camera trực giao/phối cảnh cố định, một mặt trời + môi trường, material xem trước mô phỏng mặt nạ tô (atlas × màu token).

## R3. Nguồn đã loại

| Nguồn | Lý do loại |
|---|---|
| Model "free" CC-BY / CC-BY-SA trên các chợ asset | ADR-0107 chỉ CC0-1.0/MIT |
| Pack trả phí / "royalty-free" có EULA | Cấm (ADR-0102 mục 2) |
| Nhân vật người lớn, quân nhân, cướp biển, zombie, hiệp sĩ của pack Kenney | Không hợp lứa tuổi / bạo lực (R19, CHILD_SAFETY) |
| Clip `attack-*`, `die`, `holding-*-shoot`, `drive`, `wheelchair-*` của pack | Bạo lực / không có trạng thái tương ứng trong game |

## R4. Kết quả lượt tải 2026-11-29

Bản ghi đầy đủ ở [`src/game/assets/models/model_manifest.json`](../../src/game/assets/models/model_manifest.json) (`packs` + 24 `files`); văn bản license gốc ở `src/game/assets/models/licenses/kenney-mini-characters.txt`.

| Pack | Trang nguồn | License kiểm lúc tải | sha256 gói | File dùng |
|---|---|---|---|---|
| Kenney Mini Characters 2.0 | https://kenney.nl/assets/mini-characters | Trang: "License: Creative Commons CC0", "Download this package (40 assets) for free, CC0 licensed!"; `License.txt`: "Mini Characters (2.0) … License: (Creative Commons Zero, CC0)" | `add348e9…f1241bb7` | `Models/GLB format/character-{female-b,female-c,female-d,female-e,female-f,male-a,male-d,male-e,male-f}.glb` (sha256 từng file trong manifest) |

Chọn theo hình: tóc bob ← female-e, braids ← female-f (v2: female-d bỏ búi + bím dựng bằng script), curly ← male-a, ponytail ← female-d, short ← male-f, spiky ← male-d; trang phục school ← male-e, casual ← female-b, sport ← male-a, star ← female-c, rain ← female-e, explorer ← female-f; đầu chuẩn ← female-b; gọng kính ← male-a; clip retarget ← female-b (v2: bỏ, mọi clip tự dựng — MIT). Đã loại khi dựng: nhân vật người lớn (râu, cảnh sát, cướp biển, zombie, hiệp sĩ), vũ khí/khiên, clip đánh/ngã chết/cầm súng/lái xe/xe lăn; tròng kính (che mắt anime); áo hở bụng (phủ áo); cờ đỏ sao vàng (giống quốc kỳ — dùng cờ đuôi nheo trơn như F068).
