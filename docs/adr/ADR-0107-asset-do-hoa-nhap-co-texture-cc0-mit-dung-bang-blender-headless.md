# ADR-0107 — Asset đồ họa nhập có texture (CC0/MIT) dựng bằng Blender headless, agent được tải asset đồ họa

> **Trạng thái:** Accepted · Supersedes một phần [ADR-0102](ADR-0102-nguon-asset-do-hoa-theo-license-mit-hoac-de-dai-hon.md) (phần **đồ họa** của mục 6 — "agent không tải, chỉ liệt kê URL") và [ADR-0103](ADR-0103-art-direction-chibi-anime-cartoon-3d-thay-stylized-low-poly.md) (câu "asset của hướng mới vẫn tự làm bằng code; pack ngoài chỉ liệt kê URL để owner tự tải" ở mục 4) · **Ngày:** 2026-11-29 · **OQ:** OQ-16 · **Tài liệu:** [WORLD_RENDERING §8.5](../08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140) · [CHARACTER_SYSTEM §4.2](../01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138) · [WORLD_DESIGN §4.1](../01-game-design/WORLD_DESIGN.md#41-thị-trấn-trung-tâm-a-c-f) · [PERFORMANCE_BUDGET §8](../08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) · [Chỉ mục ADR](README.md)

## Bối cảnh

Đến 2026-11-29 mọi asset đồ họa của game là **tự làm bằng code** (`src/game/tools/art/*_art.gd`, bake `.res`, F067/F068/F093/F094): mesh tô theo slot bảng màu token, không texture, nhân vật 8 xương `kid_base` với clip sinh bằng code. ADR-0102 mục 6 cấm agent tự tải asset đồ họa (chỉ liệt kê URL để owner tải); ADR-0103 mục 4 giữ "asset hướng mới vẫn tự làm bằng code". F138 (nhân vật có texture) bị hoãn ngày 2026-11-28 vì "ưu tiên ứng dụng xong trước" và Blender chưa được cài.

Ngày 2026-11-29 owner quyết định ([Confirmed — owner 2026-11-29]):

- F138 không còn hoãn: nâng cấp nhân vật lên model có texture bằng **Blender** (đã cài Blender 4.5.10 LTS trên máy làm việc), không có họa sĩ 3D; base là pack nhân vật chibi/stylized **CC0 miễn phí** (Quaternius, Kenney), kiểm license từng file; Blender chạy headless bằng script Python commit trong repo; giữ mọi tính năng tùy biến, item catalog, luồng tạo nhân vật (asset sinh bằng code còn làm dự phòng); ngân sách không đổi.
- Feature mới: **sân chơi 3D** chuyên nghiệp dựng bằng Blender, mỗi phần tử là model tái sử dụng, nguồn chỉ CC0 (Kenney Nature/City/Furniture, Quaternius Nature/Stylized), license từng file.
- ADR-0102 mục 6 được nới cho **đồ họa**: agent được tự tải asset CC0/MIT từ các nguồn đã liệt kê, cùng quy tắc như âm thanh (ADR-0106 mục 5): kiểm license từng file trên trang nguồn, ghi URL/tác giả/license/sha256, owner duyệt ảnh trước khi Done; ghi lại bằng ADR rằng asset nhập có texture được dùng cạnh asset sinh bằng code.

## Phương án

1. **Cho phép asset nhập có texture (CC0/MIT) cạnh asset tự làm bằng code, dựng lại bằng script Blender headless commit trong repo, agent được tải từ nguồn đã liệt kê.**
2. Giữ mọi asset tự làm bằng code, chỉ tinh chỉnh công thức `*_art.gd`.
3. Nhập pack nguyên trạng (không qua Blender), chỉ đổi tên file.
4. Owner tự tải pack, agent chỉ dựng.

## Quyết định

1. **Hai loại asset đồ họa cùng tồn tại** [Confirmed — owner 2026-11-29]: (a) asset **tự làm bằng code** (`tools/art/*_art.gd` → `.res`, MIT — giữ nguyên quy tắc ADR-0102 mục 3) và (b) asset **nhập có texture**: model glTF 2.0 binary (`.glb`) + texture PNG do script Blender trong repo dựng từ pack CC0/MIT. Asset tự làm bằng code **không bị xóa**: chúng là dự phòng hiển thị cho tới khi asset nhập tương ứng đã tích hợp, qua lint/ngân sách và owner duyệt ảnh; client chọn asset nhập khi có, ngược lại dùng asset tự làm (không mất tính năng nào).
2. **License của asset đồ họa tải về** [Confirmed — owner 2026-11-29, "CC0/MIT … cùng quy tắc như âm thanh"]: chỉ `CC0-1.0` hoặc `MIT`. `Public-Domain` không kèm văn bản CC0, `CC-BY*`, `-SA`, `-NC`, `-ND`, họ GPL, EULA store và pack trả phí bị cấm. Danh sách license của ADR-0102 mục 1 vẫn áp cho asset tự làm và các trường hợp không tải về; font giữ `OFL-1.1`.
3. **Agent được tải asset đồ họa, chỉ từ nguồn đã liệt kê** [Confirmed — owner 2026-11-29; thay phần đồ họa của ADR-0102 mục 6]: nguồn được phép là **Kenney** (`https://kenney.nl/assets/<pack>`, trang ghi "License: Creative Commons CC0" và `License.txt` trong gói) và **Quaternius** (`https://quaternius.com/packs/<pack>.html`, trang ghi "License CC0", tải qua liên kết của chính trang đó); danh sách pack cụ thể nằm trong `research.md` của feature (F138 nhân vật, F140 sân chơi), thêm nguồn khác cần owner đồng ý. Với mỗi pack, agent đọc license **trên trang nguồn lúc tải** và trong file license của gói, ghi vào manifest: URL trang, URL/tên file gốc trong pack, tác giả, license, câu chữ license trên trang, `source_sha256` của gói và của file gốc, ngày tải; lưu văn bản license gốc trong `src/game/assets/models/licenses/<pack>.txt`. Ứng viên trong tài liệu chưa phải license đã xác minh.
4. **File tải về là dữ liệu không tin cậy** [Confirmed — cùng quy tắc ADR-0106 mục 5]: mỗi pack vào một thư mục tạm **mới, rỗng, ngoài repo**; không chạy, không mở script/HTML/shortcut nào trong pack; Blender chỉ mở **file model** (`.glb`, `.gltf`, `.fbx`, `.obj`) bằng script commit trong repo, luôn chạy `blender --background --factory-startup --disable-autoexec --python <script>` (không tự chạy script nhúng); **không mở file `.blend` của pack** (có thể chứa Python); thư mục tạm được xóa khi xong.
5. **Pipeline Blender tái lập** [Confirmed — owner 2026-11-29]: Blender **4.5 LTS** (ghim nhánh LTS; bản dùng ghi trong manifest `generator.blender`), script Python dưới `src/game/tools/blender/` (`SPDX-License-Identifier: MIT`) chuẩn hóa asset theo [WORLD_RENDERING §8.1](../08-game-client/WORLD_RENDERING.md#81-quy-chuẩn) (1 unit = 1 m, Y-up, nhìn −Z, pivot đáy giữa, tên `<category>_<name>_<variant>.glb`, hậu tố LOD/collision), tô lại màu từ design token (`design/game-tokens/`, R32 — không giữ màu gốc của pack khi đã có token tương ứng), gộp texture thành atlas, sinh LOD, xuất `.glb` + `.png` vào `src/game/assets/models/<category>/…`; nhân vật retarget về rig `kid_base` ([CHARACTER_SYSTEM §4.2](../01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138)). Repo chỉ chứa **asset cuối** và script: không commit pack gốc, file `.blend` hay `.fbx`.
6. **Manifest + lint trong CI** [Confirmed — owner 2026-11-29]: mỗi file asset nhập có một bản ghi trong `src/game/assets/models/model_manifest.json` (đường dẫn, nguồn, tác giả, license, câu chữ license, sha256 của file trong repo và của file gốc, ngày tải, script + tham số dựng, số đo); `src/game/assets/LICENSES.md` có dòng glob trỏ manifest (đứng trên dòng `assets/models/**` tự làm) để `lint_art.gd` vẫn đạt. Lint `lint_models.mjs` (Node, đọc trực tiếp `.glb`/`.png`) chặn: file thiếu bản ghi hoặc bản ghi thừa, sha256 lệch, license ngoài `CC0-1.0`/`MIT`, tam giác theo LOD, số xương, ảnh hưởng xương/đỉnh, số material, ảnh nhúng, kích thước texture vượt [PERFORMANCE_BUDGET §8](../08-game-client/PERFORMANCE_BUDGET.md#8-ngân-sách-asset) (giá trị đọc từ [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md), R33). Chi tiết: [WORLD_RENDERING §8.5](../08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140).
7. **Owner duyệt ảnh trước khi Done** [Confirmed — owner 2026-11-29]: mỗi feature asset nộp ảnh xem trước render bằng Blender EEVEE (camera/ánh sáng cố định) — contact sheet từng biến thể, từng animation, turntable/MP4 — trong `specs/<feature>/screenshots/`; agent tự xem và lặp chất lượng, owner duyệt (`review.owner_approved` trong manifest) trước khi feature chuyển Done.
8. **Art direction và ngân sách không đổi**: vẫn "Chibi anime cartoon 3D" (ADR-0103) với cel shading + viền mực trong Godot; ngân sách hiệu năng không đổi ([PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md), ADR-0057).

## Hệ quả

- (+) Nhân vật và môi trường có chi tiết, texture và animation tốt hơn mesh sinh bằng code mà không cần họa sĩ 3D và không chi phí license.
- (+) License, nguồn và ngân sách kiểm tự động (manifest + sha256 + lint đọc `.glb`), tái lập bằng script; agent tải được nên không chặn ở bước owner tải tay.
- (+) Asset tự làm giữ làm dự phòng: tích hợp Godot có thể đi từng bước, không bỏ tính năng.
- (−) Pack CC0 phù hợp phong cách chibi và lứa tuổi 1–9 ít: phải chuẩn hóa, tô lại màu, thay mặt, tự dựng phần thiếu; chất lượng cuối phụ thuộc vòng duyệt ảnh của owner.
- (−) Thêm công cụ: Blender 4.5 LTS trên máy dựng asset (CI chỉ chạy lint Node; dựng lại bằng Blender là bước của người dựng asset), shader toon có texture trong Godot (việc của tích hợp).
- (−) Việc phải làm cùng MR: ADR-0102 và ADR-0103 ghi superseded một phần; WORLD_RENDERING §8, CHARACTER_SYSTEM §4, WORLD_DESIGN §4.1/§11, PERFORMANCE_BUDGET §8/§11, CONFIG_DEFAULTS, PRD (FR-GAME-022…024), TEST_STRATEGY, CODE_PLAN (F138 Ready, F140 Ready).

## Phương án đã loại

- **Giữ mọi asset tự làm bằng code (phương án 2)**: owner muốn model có texture; mesh sinh bằng code khó đạt chi tiết trang phục, tóc, animation tốt.
- **Nhập pack nguyên trạng (phương án 3)**: sai quy chuẩn (tỉ lệ, trục, pivot, rig, màu ngoài token, nhiều material/texture), vượt ngân sách và không có kiểm license tự động.
- **Owner tự tải (phương án 4)**: owner đã cho agent tải theo cùng quy tắc như âm thanh.

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-11-29 | Tạo ADR (Accepted) | Owner 2026-11-29: F138 không còn hoãn, nhân vật có texture bằng Blender; sân chơi 3D (F140); nới ADR-0102 mục 6 cho đồ họa |
