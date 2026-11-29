# Research: F140 — Sân Chơi Bạn Bè: nguồn pack CC0, vị trí, kỹ thuật

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Quy tắc: [ADR-0107](../../docs/adr/ADR-0107-asset-do-hoa-nhap-co-texture-cc0-mit-dung-bang-blender-headless.md), [WORLD_RENDERING §8.5](../../docs/08-game-client/WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140)

> **Nguồn được phép tải.** Agent chỉ tải từ các nguồn trong file này (ADR-0107 mục 3, owner 2026-11-29). License phải được đọc **trên trang pack lúc tải** và trong file license của gói, ghi vào `model_manifest.json`. Quaternius phát kèm file `.blend`: **không mở** (chỉ dùng glTF/FBX/OBJ). Mục trong bảng chỉ là nơi tìm, chưa phải license đã xác minh.

## R1. Vị trí trong thế giới

| Phương án | Ưu | Nhược | Kết luận |
|---|---|---|---|
| **Khu có hàng rào trong Vườn Bạn Bè (`social_zone`)** | Đúng mục đích vùng ("gặp bạn, vui chơi nhẹ", đã có góc sân chơi F094); cùng instance bạn bè/party; không đổi `area_id`, seed, API, mở khóa, cổng gió; khu phía đông (x ≈ 8…23, z ≈ 2…17 theo bố cục F094) còn trống sau khi bỏ góc xích đu/bập bênh | Ngân sách chung với cả vùng (`scene_budget_zone`) | **Chọn** |
| Khu trong Main Hub | Nhiều người qua lại | Quảng trường đã kín, `scene_budget_hub` sát trần (Mobile 148,6k/150k) | Loại |
| Vùng riêng `playground_zone` | Ngân sách riêng | Thêm `area_id`, seed, cổng, World Map, instance, backend config — lớn hơn nhu cầu | Loại (để mở nếu owner muốn) |

## R2. Ứng viên pack CC0

| Ứng viên | Trang nguồn | License cần thấy | Dùng cho |
|---|---|---|---|
| Kenney — Nature Kit | `https://kenney.nl/assets/nature-kit` | "License: Creative Commons CC0" + `License.txt` | Cây, bụi, hoa, đá, lối đi, hàng rào gỗ |
| Kenney — City Kit (Suburban) | `https://kenney.nl/assets/city-kit-suburban` | CC0 | Hàng rào, cây trồng ven đường, lối lát |
| Kenney — Furniture Kit | `https://kenney.nl/assets/furniture-kit` | CC0 | Ghế, bàn (ghế picnic) |
| Kenney — Fantasy Town Kit | `https://kenney.nl/assets/fantasy-town-kit` | CC0 | Đèn, cổng, hàng rào trang trí |
| Kenney — Holiday Kit | `https://kenney.nl/assets/holiday-kit` | CC0 | Trang trí theo mùa (gói World Event sau này) |
| Kenney — Platformer Kit | `https://kenney.nl/assets/platformer-kit` | CC0 | Hàng rào, hoa, khối trang trí tròn |
| Quaternius — Stylized Nature MegaKit | `https://quaternius.com/packs/stylizednaturemegakit.html` | "License CC0" trên trang | Cây, bụi, hoa, đá có texture kiểu Ghibli (chiều sâu) |
| Quaternius — Ultimate Stylized Nature | `https://quaternius.com/packs/ultimatestylizednature.html` | "License CC0" | Cây, cỏ, đá |
| Quaternius — Ultimate Nature / Simple Nature | `https://quaternius.com/packs/ultimatenature.html` | "License CC0" | Cây/đá phụ |
| Tự dựng (first-party, MIT) | `src/game/tools/blender/build_playground.py` | MIT | Thiết bị chơi (cầu trượt, xích đu, bập bênh, khung leo, vòng quay, hố cát), cổng vòm, nền cao su màu, biển hình — khối bo tròn/vát cạnh, vật liệu token |

Chưa thấy pack CC0 nào trong danh sách có thiết bị sân chơi trẻ em hợp phong cách; lúc tải sẽ rà lại nội dung từng pack (ghi kết quả ở R4).

## R3. Kỹ thuật

- **Mô-đun**: chiều dài mô-đun hàng rào/lối đi cố định (đề xuất 2 m, ghi trong công thức), pivot ở đầu đoạn để ghép lưới; trụ góc và cổng là model riêng.
- **Màu**: tô lại từ token (`art.palette.*`: `wood`, `grass`, `path`, `paving`, `cloth_*`, `flower_*`, `leaf*`, `metal`…; thêm token mới qua `design/game-tokens/art3d.json` + `make design-tokens` nếu cần màu nền cao su — R32).
- **Texture**: một atlas zone cho mọi model sân chơi (palette + chi tiết vẽ bằng script, lũy thừa 2), material ít nhất có thể (cel shader dùng chung).
- **Ánh sáng**: `LightmapGI` bake trong editor ở bước tích hợp (UV2 sinh khi import "Static Lightmaps", texel `lightmap_texel_size`), một mặt trời realtime cho bóng nhân vật, sương token `env.*`; Compatibility hiển thị lightmap đã bake.
- **Đi lại**: navmesh bake trong pipeline asset (WORLD_RENDERING §6.1), collision hậu tố `-col`/`-colonly`, kiểm bằng bot + lưới 1 m (TC-WLD-007).
- **Xem trước**: `render_previews.py` (chung với F138) — contact sheet từng model, ảnh/MP4 toàn cảnh bố cục.

## R4. Kết quả lượt tải

Chưa tải (lượt 2026-11-29 chỉ viết spec). Khi tải: ghi `packs` + `files` vào `src/game/assets/models/model_manifest.json`, văn bản license vào `src/game/assets/models/licenses/`, tóm tắt ở đây.
