# Performance Budget — Ngân sách hiệu năng client (máy tầm trung)

> Trạng thái: Draft · Phiên bản: 0.8 · Owner: Senior Godot Developer + Technical Artist · Cập nhật: 2026-12-07 (`test_chat_hub_perf` lần nhanh nhất của từng tin, `test_boss_arena_budget` và mở bảng F069 lấy lần nhanh nhất — §15 bước 8) · 2026-12-05 (`test_audio_hub_perf` chuyển sang lượt tốt nhất của `perf_timing_samples` lượt — §15 bước 8) · 2026-12-04 (bóng nắng vật tĩnh bake vào shadowmask ở Thấp/Trung bình + thân bóng nhân vật, số đo `social_zone`/Hub — §5, §8) · 2026-12-04 (F140: bóng nắng từ LOD1, số đo `social_zone` — §8) · 2026-12-04 (đo thời gian UI trên CI = lần nhanh nhất của `perf_timing_samples` lần — §15 bước 8) · 2026-12-04 (F138-4: gộp mảnh avatar F068 + impostor MultiMesh, Hub 40 avatar trong 100 draw call — §8) · 2026-12-03 (F140: số đo sân chơi trong Godot, `env_lod_distances` — §8) · 2026-12-03 (F138-4: nhân vật đầy đủ 6/10/20 thay 10/20/40, viền mực nhân vật chỉ trong 8 m, số đo Hub 40 avatar sau hybrid — §5, §8) · 2026-11-29 (ADR-0107 / F138, F140: §8 asset nhập có texture — ngân sách không đổi, lint đọc `.glb`; §11 `chr_textured_core_budget`) · 2026-11-29 (F137: số đo âm thanh §11) · 2026-11-28 (F137: §8 âm thanh Ogg Vorbis + stream, §11 phần âm thanh của tải đầu Web và gói vùng — ADR-0106) · 2026-11-25 (ADR-0103/F068: ngân sách giữ nguyên với art direction mới, blob shadow trên Web) · 2026-11-24 (ADR-0101: bỏ Windows, client chỉ Web/Android/iOS) · 2026-11-15
> Liên quan: [ADR-0057](../adr/ADR-0057-chay-tren-may-tam-trung-hang-thiet-bi-va-ngan-sach-hieu-nang.md) · [ADR-0013](../adr/ADR-0013-nen-tang-client-release-1-0-gom-windows-android-ios-web.md) · [ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md) · [ADR-0047](../adr/ADR-0047-hai-he-thong-giao-dien-game-godot-3d-va-admin-ops-cms-lms.md) · [ADR-0055](../adr/ADR-0055-cong-thuc-toan-vat-ly-hoa-hoc-mathjax-4-hien-thi-mathlive-nh.md) · [GODOT_ARCHITECTURE](GODOT_ARCHITECTURE.md) · [WORLD_RENDERING](WORLD_RENDERING.md) · [CHARACTER_SYSTEM](../01-game-design/CHARACTER_SYSTEM.md) · [DESIGN_SYSTEM](../05-ux/DESIGN_SYSTEM.md) · [TEST_STRATEGY](../12-project/TEST_STRATEGY.md)

**Mục lục:** 1. Mục đích và phạm vi · 2. Hạng thiết bị tham chiếu · 3. Mục tiêu khung hình · 4. Renderer theo nền tảng · 5. Preset chất lượng · 6. Tự phát hiện và độ phân giải động · 7. Ngân sách theo cảnh · 8. Ngân sách asset · 9. Ngân sách UI 2D · 10. Ngân sách mạng (10.1 phòng máy) · 11. Thời gian tải và dung lượng · 12. Pin và nhiệt · 13. Kỹ thuật tối ưu bắt buộc · 14. Web export · 15. Quy trình kiểm soát · 16. Tiêu chí nghiệm thu

## 1. Mục đích và phạm vi

Stakeholder yêu cầu game **đặc biệt phải chạy được trên máy tầm trung** (ADR-0057, [Confirmed]). Tài liệu này là **nguồn duy nhất** cho mọi con số hiệu năng phía client Godot: hạng thiết bị, FPS, renderer, preset, ngân sách cảnh/asset/UI/mạng, thời gian tải, dung lượng và quy trình kiểm soát. Tài liệu khác (WORLD_RENDERING, CHARACTER_SYSTEM, DESIGN_SYSTEM, DEPLOYMENT, PRD) chỉ **link** tới đây, không lặp số.

Ngoài phạm vi: hiệu năng server/API (NFR-PERF trong [PRODUCT_REQUIREMENTS](../00-overview/PRODUCT_REQUIREMENTS.md), [MONITORING](../11-operations/MONITORING.md)) và năng lực realtime ([REALTIME_ARCHITECTURE](../06-architecture/REALTIME_ARCHITECTURE.md)).

Quy tắc: tính năng nào vượt ngân sách ở hạng **Tầm trung** phải có phương án giảm chất lượng; **không** được loại thiết bị tầm trung để giữ tính năng.

## 2. Hạng thiết bị tham chiếu

Theo ADR-0057 [Confirmed, chốt sau khảo sát thiết bị trường — OQ-04] và [ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md): không có bản Windows; **PC (gồm PC phòng máy) chơi bản Web** trong trình duyệt được hỗ trợ (§14), nên cột Web mô tả cả cấu hình PC chạy trình duyệt và PC dùng ngân sách, preset, mục tiêu khung hình của Web.

| Hạng | Android | iOS | Web (PC chạy trình duyệt) | Preset mặc định |
|---|---|---|---|---|
| **Tối thiểu** | RAM 3 GB, Android 9, GPU OpenGL ES 3.0 | — | WebGL 2 trên PC CPU 4 nhân ~2 GHz, RAM 4 GB, GPU tích hợp hỗ trợ OpenGL 3.3 | Thấp |
| **Tầm trung (mục tiêu chính)** | RAM 4 GB, SoC tầm Snapdragon 680 / Helio G85, GPU Mali-G52 / Adreno 610 | iPhone 11 / iPad thế hệ 8, iOS 15 | Chrome/Edge mới trên PC Intel Core i3 thế hệ 10 / Ryzen 3 3200G, RAM 8 GB, iGPU Intel UHD 630 / Radeon Vega 8 | Trung bình |
| **Cao** | RAM ≥ 6 GB, SoC cận cao cấp | iPhone 13 trở lên | — (Web tối đa preset Trung bình, §14) | Cao |

### 2.1. Thiết bị kiểm thử tham chiếu (lab) [Confirmed]

| Mã | Thiết bị | Hạng | Renderer kiểm thử |
|---|---|---|---|
| DEV-PC-MIN | PC văn phòng i3 thế hệ 6–8, 4 GB RAM, Intel HD 520/620 + Chrome/Edge bản mới (bản Web) | Tối thiểu | Compatibility (WebGL 2) |
| DEV-PC-MID | Mini PC/laptop i3-10100 (UHD 630), 8 GB RAM (chạy bản Web qua DEV-WEB-MID) | Tầm trung | Compatibility (WebGL 2) |
| DEV-PC-AMD | Ryzen 3 3200G (Vega 8), 8 GB RAM + Chrome/Edge bản mới (bản Web) | Tầm trung | Compatibility (WebGL 2) |
| DEV-AND-MIN | Android 3 GB RAM, Helio G35/G37 (PowerVR) | Tối thiểu | Compatibility |
| DEV-AND-MID1 | Android 4 GB RAM, Snapdragon 680 (Adreno 610) | Tầm trung | Mobile (Vulkan) |
| DEV-AND-MID2 | Android 4 GB RAM, Helio G85 (Mali-G52) | Tầm trung | Mobile (Vulkan) |
| DEV-TAB-MID | Tablet Android 10" 4 GB RAM phổ biến ở trường | Tầm trung | Mobile |
| DEV-IOS-MID | iPhone 11 hoặc iPad thế hệ 8 | Tầm trung | Mobile (Metal) |
| DEV-WEB-MID | DEV-PC-MID + Chrome và Edge bản mới | Tầm trung | Compatibility (WebGL 2) |

Danh sách cập nhật theo kết quả khảo sát thiết bị thực tế tại các trường pilot.

## 3. Mục tiêu khung hình

Cột Mobile / Web áp dụng cho Android, iOS và Web, gồm PC phòng máy chạy bản Web (không còn cột PC native — [ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md)).

| Hạng | Mobile / Web | Đo theo |
|---|---|---|
| Tối thiểu (Thấp) | ≥ 30 FPS (frame time ≤ 33,3 ms) | FPS p10 (10% khung chậm nhất; cùng định nghĩa `fps_p10` của GAME_ANALYTICS) |
| **Tầm trung (Trung bình)** | **ổn định 30 FPS** (khóa 30), p10 ≥ 27 FPS | FPS p10, khung giật > 100 ms ≤ 1/phút |
| Cao (chỉ Android, iOS) | 30 FPS khóa (60 tùy chọn) | FPS p10 |

- **Ngân sách thời gian một khung** ở hạng Tầm trung mobile (33,3 ms): game logic + script ≤ 6 ms, vật lý ≤ 3 ms, animation ≤ 4 ms, render CPU ≤ 10 ms, GPU ≤ 28 ms, còn lại dự phòng [Confirmed].
- Màn học tập (activity player) không được giật khi học sinh thao tác: phản hồi chạm/nhấn ≤ 100 ms.

## 4. Renderer theo nền tảng

| Nền tảng | Renderer mặc định | Dự phòng tự chuyển | Ghi chú |
|---|---|---|---|
| Android | **Mobile** (Vulkan) | **Compatibility** (OpenGL ES 3.0) với GPU trong danh sách đen Vulkan hoặc khi khởi tạo lỗi | Danh sách GPU cấu hình qua `client-config` |
| iOS | **Mobile** (Metal qua MoltenVK) | — | |
| Web (gồm PC phòng máy, ADR-0101) | **Compatibility** (WebGL 2) | — | Xem §14 |
| Thumbnail/turntable (server) | Forward+ preset cố định | — | ADR-0047, không ảnh hưởng client |
| Desktop chạy từ editor/bản debug (Windows, macOS, Linux — không phát hành, ADR-0101) | Mobile; Forward+ ở preset Cao | Compatibility | Chỉ để phát triển: `QualityPolicy` coi mọi nền tảng ngoài Android/iOS/Web là nhánh desktop (giới hạn 60 FPS ở preset Trung bình/Cao); không có ngân sách, thiết bị tham chiếu hay nghiệm thu cho nhánh này |

- Lựa chọn renderer lưu ở `user://settings.cfg`; lần khởi động lỗi do renderer → tự chuyển sang Compatibility ở lần sau và gửi telemetry.
- Art direction stylized/toon phải đạt **renderer parity** giữa Mobile và Compatibility (shader toon dùng tính năng chung, không phụ thuộc SSAO/SSR/SDFGI); kiểm tra theo [WORLD_RENDERING](WORLD_RENDERING.md) và [DESIGN_SYSTEM](../05-ux/DESIGN_SYSTEM.md). Trên Compatibility (Web) mặt trời không có bóng thời gian thực ở mọi preset (F067, [WORLD_RENDERING §7](WORLD_RENDERING.md#7-lighting)); nhân vật dùng blob shadow ở đó (F068). Art direction "Chibi anime cartoon 3D" ([ADR-0103](../adr/ADR-0103-art-direction-chibi-anime-cartoon-3d-thay-stylized-low-poly.md)) giữ nguyên các ngân sách §7, §8: khối tròn làm bằng pháp tuyến mượt (không thêm tam giác), chỉ vát cạnh khối đủ dày, vật thể lặp/xa/NPC giữ bậc chia gốc, mặt đất và trang trí nhỏ không đổ bóng; đo bằng benchmark có renderer (§15) trên cả Mobile và Compatibility.

## 5. Preset chất lượng

| Thiết lập | Thấp | Trung bình (mặc định tầm trung) | Cao |
|---|---|---|---|
| Render scale 3D (UI luôn 1,0) | 0,75 (động 0,6–0,75) | 0,9 (động 0,7–1,0) | 1,0 |
| Giới hạn FPS | 30 | 30 | 60 |
| Bóng | Blob shadow cho nhân vật (F068), không bóng realtime | 1 directional, 1 cascade, shadow map 1024, khoảng cách 25 m; vật tĩnh không đổ bóng realtime — bóng của chúng bake vào shadowmask của lightmap zone, chỉ nhân vật (thân bóng low-poly) và vật động đổ bóng realtime | 2 cascade, 2048, 40 m; mọi vật tĩnh và nhân vật (mesh đầy đủ) đổ bóng realtime |
| Khoảng cách nhìn (visibility range) | 40 m | 70 m | 120 m |
| LOD bias (`mesh_lod_threshold`) | 4,0 | 2,0 | 1,0 |
| Nhân vật render đầy đủ (LOD0/1) | 6 | 10 | 20 |
| Khử răng cưa | Tắt | FXAA | MSAA 2x (Forward+/Mobile) |
| Hậu kỳ | Tắt (chỉ tone mapping) | Tắt | Bloom + glow nhẹ |
| Mật độ cỏ / vật trang trí | 25% | 60% | 100% |
| Hạt (particle) tối đa cùng lúc | 300 | 800 | 2.000 |
| Độ phân giải video bài học | 480p | 720p | 720p (1080p tùy chọn) |
| Animation UI / chuyển cảnh | Rút gọn (fade) | Đầy đủ, tắt hiệu ứng nền động | Đầy đủ |
| Outline toon | Tắt dần, hết ở 12 m [Proposed] | Bật, tắt ở > 30 m | Bật |
| Viền mực nhân vật (pass riêng) | Chỉ trong 8 m (`chr_lod_distances` đầu tiên) | Chỉ trong 8 m | Chỉ trong 8 m |
| Âm thanh đồng thời | 16 voice | 24 voice | 32 voice |

Học sinh đổi preset và từng thiết lập trong Cài đặt; lựa chọn lưu theo thiết bị (`user://settings.cfg`), không đồng bộ lên server.

- **F138-4 (2026-12-03, [Confirmed — owner giao quyết định, coordinator])**: số nhân vật vẽ đầy đủ giảm từ 10/20/40 xuống **6/10/20** (nhánh desktop chỉ để phát triển: 6/15/30) và viền mực nhân vật — một pass vẽ thêm mỗi surface — chỉ còn trong 8 m quanh camera ([CHARACTER_SYSTEM §4.2](../01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138)); ngoài khoảng đó nhân vật vẫn đủ hình, chỉ không có nét viền (ở cỡ hiển thị nhỏ nét viền gần như không thấy). Số đo ở §8.

## 6. Tự phát hiện và độ phân giải động

- **Lần chạy đầu** (sau đăng nhập, trước khi vào Hub, ≤ 5 giây): chạy cảnh benchmark ngắn (camera quay quanh Hub mẫu) đo frame time p50/p10 + đọc RAM, tên GPU, renderer khả dụng → chọn preset. Có thể bỏ qua và chọn tay.
- Danh sách GPU/SoC đã biết (`client-config.device_profiles`) ép preset hoặc renderer cho thiết bị có lỗi biết trước.
- **Độ phân giải động**: bộ điều khiển (`QualityManager`) theo dõi frame time trung bình 2 giây; vượt mục tiêu 10% → giảm render scale 0,05; dưới mục tiêu 20% trong 10 giây → tăng 0,05; giới hạn theo preset (§5). UI không bị scale.
- Nếu ở render scale tối thiểu mà vẫn dưới mục tiêu trong 30 giây → gợi ý hạ preset (không tự đổi giữa trận/bài).
- Nhiệt độ/hạn chế pin (Android `PowerManager` thermal status qua plugin) ≥ "moderate" → hạ trần FPS/scale một mức.

## 7. Ngân sách theo cảnh

Áp dụng cho hạng **Tầm trung, preset Trung bình**, cho Android, iOS và Web (gồm PC phòng máy chạy bản Web; không có ngân sách PC native — ADR-0101).

| Cảnh | Tam giác hiển thị | Draw call | Texture | RAM tiến trình | Vật thể động | Hạt |
|---|---|---|---|---|---|---|
| **Hub đông** (40 người chơi trong instance) | ≤ 150k | ≤ 100 | ≤ 256 MB | ≤ 1 GB | ≤ 60 (người chơi + NPC + vật tương tác) | ≤ 800 |
| Vùng môn học / khám phá (≤ 40 người) | ≤ 120k | ≤ 90 | ≤ 256 MB | ≤ 900 MB | ≤ 50 | ≤ 600 |
| Private instance (party ≤ 8) | ≤ 100k | ≤ 80 | ≤ 200 MB | ≤ 800 MB | ≤ 30 | ≤ 500 |
| Boss co-op (≤ 8 người + boss) | ≤ 120k | ≤ 90 | ≤ 220 MB | ≤ 900 MB | ≤ 25 | ≤ 1.000 (đỉnh 3 s) |
| Trận 1v1 / đội (≤ 8 người) | ≤ 80k | ≤ 70 | ≤ 180 MB | ≤ 750 MB | ≤ 20 | ≤ 400 |
| **Activity player** (thế giới 3D tạm dừng phía sau) | ≤ 30k (nền mờ/ảnh chụp) | ≤ 40 | ≤ 128 MB thêm cho media/SVG của bài | ≤ 700 MB | Chỉ UI | ≤ 100 (hiệu ứng đúng/sai) |

- Năm vùng môn học (F093) và sáu vùng còn lại (F094: Thư viện Gió, Vườn Bạn Bè, Đại dương Khám Phá, Núi Thử Thách, Tháp Thử Thách, Đấu trường — đều là `hub_instance` ≤ 40 người) đo bằng `tests/perf/ZoneBenchmark.tscn --area=<area_id>` trên Mobile và Compatibility theo dòng "Vùng môn học / khám phá" (`scene_budget_zone`); cảnh xa (đồi, mặt đất xa, biển) là mesh riêng vẽ bằng preset không viền, không đổ bóng vì mọi pass (viền, bóng nắng) đều được tính vào primitive.
- Main Hub (F094): cảnh xa (đất xa, đồi, Núi Thử Thách chân trời) là mesh riêng `env_hub_far_a` vẽ bằng preset không viền, không đổ bóng như các vùng; marker `WorldAnchor` không đổ bóng — giữ `scene_budget_hub` khi Hub có đủ vật thể quest F072 (Mobile 148,6k primitive / 66 draw call, Compatibility 87k / 84).
- Khi mở activity player toàn màn, thế giới 3D **tạm dừng render** (thay bằng ảnh chụp mờ) hoặc giảm còn 10 FPS; mạng hub tiếp tục ở tần suất thấp.
- Ánh sáng động: 1 `DirectionalLight3D` + ≤ 4 `OmniLight3D`/`SpotLight3D` trong tầm nhìn; không GI realtime.
- Physics: chỉ người chơi cục bộ, NPC di chuyển và vật tương tác là body động; props tĩnh dùng `StaticBody3D` gộp collider.

## 8. Ngân sách asset

| Loại asset | Tam giác (LOD0 / LOD1 / LOD2) | Texture | Khác |
|---|---|---|---|
| Nhân vật người chơi (tổng body + trang phục + phụ kiện) | ≤ 8k / 3k / 1k; impostor billboard > 30 m | 1 atlas 512² (Mobile/Web) · 1024² (preset Cao) | ≤ 60 xương, ≤ 4 bone influence, ≤ 3 material |
| NPC chính | ≤ 10k / 4k / 1,5k | 1024² | ≤ 70 xương |
| Boss | ≤ 25k / 10k / 4k | 2 × 1024² | ≤ 100 xương, VFX theo ngân sách hạt |
| Prop nhỏ | ≤ 500 | Palette/atlas chung của zone | `visibility_range_end` theo preset |
| Prop lớn | ≤ 3k / 1k | Atlas zone | |
| Tòa nhà | ≤ 10k / 4k / 1k | Atlas zone 1024²–2048² | Occluder bake |
| Thực vật lặp (cây/cỏ/đá) | Cây ≤ 2k, cỏ ≤ 50/cụm | Atlas | Bắt buộc `MultiMeshInstance3D` |
| Mặt đất/địa hình mỗi zone | ≤ 40k tổng | ≤ 4 lớp texture | |

- **Nén texture theo nền tảng:** Android ETC2 + ASTC (VRAM compressed), iOS ASTC, Web: S3TC/ETC2 theo hỗ trợ WebGL 2 (xuất cả hai). Mipmap bật cho texture 3D; UI không mipmap.
- **Âm thanh** ([ADR-0106](../adr/ADR-0106-am-thanh-game-phu-hop-giao-duc-va-nguon-cc0-mit.md), F137): mọi file Ogg Vorbis; nhạc nền và ambience stream (không nạp toàn bộ vào RAM), `audio_music_bitrate` (trong khoảng 96–128 kbps); hiệu ứng ≤ 1 giây ở dạng nén nạp sẵn, mono; tối đa `audio_sfx_max_voices` tiếng cùng lúc; tổng âm thanh nạp sẵn mỗi zone ≤ 16 MB. Phân bổ dung lượng ở §11.
- **Video bài học:** Ogg Theora, 480p/720p theo preset (§5), bitrate ≤ 1,5 Mbps ở 720p.
- **Atlas và material:** mỗi zone ưu tiên một material toon dùng palette texture chung; số material duy nhất trong cảnh Hub ≤ 40.
- Asset vượt ngân sách bị **chặn ở bước import CI** (script kiểm tra số tam giác, kích thước texture, số xương) trừ khi có ngoại lệ ghi rõ.
- **Asset nhập có texture** ([ADR-0107](../adr/ADR-0107-asset-do-hoa-nhap-co-texture-cc0-mit-dung-bang-blender-headless.md), F138/F140) dùng **cùng** ngân sách bảng trên (không có ngưỡng riêng): nhân vật tính theo tổ hợp avatar nặng nhất (thân + mặt + tóc + trang phục + một phụ kiện mỗi slot) ở từng LOD, ≤ 3 material và một atlas 512² dùng chung; môi trường dùng atlas zone. `lint_models.mjs` đọc số tam giác/xương/ảnh hưởng/material/ảnh trực tiếp từ `.glb` và kích thước PNG ([WORLD_RENDERING §8.5](WORLD_RENDERING.md#85-asset-đồ-họa-nhập-có-texture-dựng-bằng-blender-f138-f140)); mesh sinh bằng code giữ làm dự phòng không tính vào cảnh khi asset nhập được dùng.
- **Số đo Sân Chơi Bạn Bè** (F140, 2026-11-29, `lint_models.mjs`): 42 `.glb` + atlas 512² = **1,57 MB** (gói `social_zone` ≤ 40 MB); thiết bị/ghế ≤ 2,9k / 1k (cầu trượt 2 890 / 960), cây ≤ 1 862 / 686 / 215, đoạn hàng rào 400, trụ 92, mặt đất `terrain` tổng 3,4k (≤ 40k). Bố cục đặt 116 phần tử = **70k tam giác ở LOD0** (hàng rào 38 đoạn ≈ 15k, 13 cây ≈ 24k) + rải hoa 23 / 55 / 88 bụi theo preset Thấp/Trung bình/Cao (≈ 8k / 19k / 30k): tích hợp phải dùng LOD1 theo `visibility_range` và MultiMesh cho hàng rào/cây/hoa, rồi đo `ZoneBenchmark --area=social_zone` so với `scene_budget_zone` (T021); nếu vượt, giảm mật độ rải và cây ngoài rìa trước khi đổi model.
- **Số đo sân chơi trong Godot** (F140 tích hợp, 2026-12-03, máy dev Intel Iris Xe — FPS khóa 60, chưa đo thiết bị lab; `ZoneBenchmark --area=social_zone`, preset Trung bình, max / trung vị): mảnh lặp (hàng rào, cây, bụi, hoa, ghế, đèn, ô lối đi) là MultiMesh, LOD môi trường theo `env_lod_distances` 10 / 25 m [Proposed] (LOD1+ và mặt sân/vật nhỏ dùng material không viền `env_playground_a_flat`), mật độ rải giảm còn bồn 0,3/0,6/0,9, rìa 0,12/0,28/0,45, vườn 0,4/0,8/1,2. Trước F140 (góc F094): Mobile 112k primitive / 30 draw call, Compatibility 66k / 38; lượt tích hợp đầu (chưa LOD/flat): Mobile 341k / 110; **sau**: Mobile **190k / 80** (trung vị 153k / 61), Compatibility **115k / 74** (trung vị 103k / 57); thêm 40 avatar F068: Mobile 321k / 205, Compatibility 169k / 185. Proxy tĩnh (CI `test_zone_benchmark.gd`) 88–92 draw call / 116,6k–120,3k tam giác ≤ `scene_budget_zone` 90 / 120k + 5 %. Primitive của renderer Mobile vượt 120k vì mặt trời thời gian thực vẽ lại hình học tĩnh trong pass bóng (Compatibility không có bóng thời gian thực); đề xuất nếu thiết bị lab dưới 30 FPS: bake bóng nắng của vật tĩnh vào lightmap và chỉ để nhân vật đổ bóng thời gian thực. Gói sân chơi trong `index.pck` của bản Web: **1,53 MB** Brotli (≤ 40 MB), tải đầu Web **34,70 MB** (≤ 40 MB).
- **Bóng từ LOD1** (F140, 2026-12-04) [Confirmed — owner "chốt hết"]: mảnh có LOD của sân chơi (thiết bị, cổng, ghế, cây) đổ bóng nắng từ mesh LOD1 ở mọi khoảng cách — LOD0 không đổ bóng, một bản sao LOD1 chỉ-đổ-bóng (`SHADOWS_ONLY`) phủ khoảng LOD0 (`PlaygroundRoot.add_shadow_proxies`) — để pass bóng của renderer Mobile không vẽ lại LOD0 đầy đủ; không thêm draw call, ảnh trước/sau không khác biệt nhìn thấy (`specs/140-playground-3d/screenshots/pg_*-shadow_lod1_{before,after}-*`); proxy tĩnh CI bỏ qua bản sao chỉ-đổ-bóng như bỏ qua pass bóng. `social_zone` Mobile (cùng máy và cách đo như dòng dưới): **185,6k → 169,7k** primitive (trung vị 148,8k → 142,9k), draw call 81 (không đổi); Compatibility 113k / 74 (không có bóng thời gian thực); thêm 40 avatar F068 (sau gộp F138-4): Mobile 298,7k / 102 (trước 321k / 205). **Vẫn vượt `scene_budget_zone` 120k trên Mobile** (đã xử lý 2026-12-04 bằng bake bóng vật tĩnh — dòng "Bóng nắng vật tĩnh bake vào lightmap" bên dưới): phần còn lại là pass bóng của mesh tĩnh F094 gộp (`Static`), cây `Ambient` và mảnh LOD1 (tắt hết bóng vật tĩnh còn ≈ 113k) — các cách giảm tiếp đều đổi hình ảnh (bỏ bóng vật tĩnh, rút `directional_shadow_max_distance`, cắt hoa cỏ xa) nên chưa làm; đề xuất giữ nguyên tới khi đo thiết bị lab, nếu dưới 30 FPS thì bake bóng nắng của vật tĩnh vào lightmap trong editor (WORLD_RENDERING §7) và chỉ để nhân vật đổ bóng thời gian thực.
- **Số đo Hub 40 avatar sau hybrid F138** (2026-12-03, máy dev Intel Iris Xe — FPS bị khóa 60 nên không đại diện, thiết bị lab chưa đo; `ZoneBenchmark --area=main_hub --avatars=40`, 40 avatar nặng nhất, preset Trung bình, max / trung vị theo khung): Hub trống Mobile 152k primitive / 52 draw call, Compatibility 92k / 76. Nhân vật F068 (bản phát hành) **trước** (20 đầy đủ, viền mọi khoảng cách): Mobile **504k / 295**, Compatibility **215k / 270**; chỉ bỏ viền ngoài 8 m: Mobile 365k / 295 (trung vị 275k / 205), Compatibility 172k / 220; **sau** (viền ≤ 8 m + 10 đầy đủ): Mobile **283k / 197** (trung vị 224k / 144), Compatibility **148k / 188** (trung vị 123k / 152). Bộ có texture (chỉ debug) cùng quy tắc: Mobile 257k / 102 (trung vị 187k / 81), Compatibility 129k / 155 (trung vị 102k / 124). Thử thêm 8 đầy đủ: F068 Mobile 271k / 183, Compatibility 147k / 188 — phần còn lại chủ yếu là 40 nhãn tên `Label3D` (≈ 16–32 draw call trong khung nhìn) và impostor (≈ 11–16), mỗi cái một draw call, cộng các mảnh riêng của avatar F068 (thân, mặt, tóc, trang phục, 4 phụ kiện) và bóng nắng trên Mobile. **Vẫn vượt `scene_budget_hub`** (150k / 100) trên cả hai renderer: bước tiếp theo đề xuất gộp impostor + nhãn tên bằng MultiMesh/atlas và gộp mảnh avatar F068 thành một mesh như bộ có texture (câu hỏi mở F138-4 còn mở phần này); FPS p10 trên Android tầm trung đo theo [lab_hub40_protocol](../../src/game/tests/perf/lab_hub40_protocol.md).
- **Số đo Hub 40 avatar sau gộp F138-4** (2026-12-04, cùng máy và cách đo như trên, `ZoneBenchmark --area=main_hub --avatars=40 --kit=code`): mỗi người chơi khác F068 vẽ một mesh gộp + mặt (≤ 4 pass gần, ≤ 3 xa kể cả bóng), mọi impostor là một MultiMesh, impostor không nhãn tên ([CHARACTER_SYSTEM §4.2](../01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138)). Draw call: Mobile **197 → 79** (trung vị 144 → 53), Compatibility **188 → 100** (trung vị 152 → 66) — **trong `scene_budget_hub`** (100) trên cả hai renderer. Primitive: Compatibility 148k → **142,9k** (trong 150k); Mobile 283k → **271,6k** (trung vị 212k) — **vẫn vượt 150k**: phần lớn là pass bóng nắng của Mobile (Hub trống đã 139–152k), không phải số mảnh avatar; xử lý 2026-12-04 bằng bake bóng vật tĩnh + thân bóng nhân vật (dòng dưới). CI giữ cận cấu trúc (`tests/perf/test_hub_draw_calls.gd`: ≤ 4 pass mỗi avatar đầy đủ, impostor 0 pass riêng, nhãn tên = số avatar đầy đủ), số engine là benchmark này. Ảnh trước/sau giống nhau: `specs/138-textured-characters/screenshots/hub_crowd-merge_{before,after}-*`, `chr_merge_{off,on}-*`.
- **Bóng nắng vật tĩnh bake vào lightmap + thân bóng nhân vật** (2026-12-04) [Confirmed — owner "chốt hết"; tham số `static_shadows` / `character_shadow` của `quality_presets` [Proposed]]: ở Thấp/Trung bình mọi mảnh tĩnh của Main Hub và Vườn Bạn Bè (mesh gộp `Static`, MultiMesh `Ambient`, sân chơi, cổng, vật tương tác — mọi LOD) tắt bóng thời gian thực, bóng của chúng lấy từ shadowmask bake trong `LightmapGI` ([WORLD_RENDERING §7](WORLD_RENDERING.md#7-lighting)); mỗi nhân vật đổ bóng từ một **thân bóng** low-poly ≤ 600 tam giác (472) gắn rig `kid_base` thay cho mọi mảnh avatar ([CHARACTER_SYSTEM §4.2](../01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138)); preset Cao giữ bóng thời gian thực như cũ. Cùng máy và cách đo như trên (`ZoneBenchmark`, best-of-N, preset Trung bình, max / trung vị primitive, draw call), Mobile: `social_zone` **169,7k → 114,0k** (trung vị 142,9k → 101,7k), 81 → 60 draw call — **trong `scene_budget_zone` 120k**; Hub trống 139,3k → **92,4k** (120,0k → 74,9k), 51 → 43; Hub 40 avatar (`--kit=code`) **271,6k → 155,0k** (212,2k → 127,2k), 79 → 70 — **vẫn vượt 150k khoảng 3 % ở khung nặng nhất** (trung vị trong ngân sách): phần còn lại là chính các avatar (Compatibility, không có pass bóng, đã 142,9k), bóng vật tĩnh còn lại của Hub chỉ ≈ 4,7k (Cây Tia Sáng đổi cấp lúc chạy + thân bóng) — giữ nguyên tới khi đo thiết bị lab. Compatibility gần như không đổi (social 113,1k / 74, Hub 85,0k / 71, Hub 40 avatar 142,9k / 100). Thấp: Mobile = Compatibility (social 100,5k, Hub 78,0k, Hub 40 avatar 128,9k). Cao (thiết kế giữ bóng thời gian thực): Mobile social 184,2k / 81, Hub 146,2k / 51, Hub 40 avatar 364,7k / 101. Lightmap + shadowmask hai zone làm tải đầu Web tăng 34,69 → **36,00 MB** (Brotli, `check-build-size --web`, trong 40 MB — §11). Ảnh trước/sau (Mobile + Web, 1280×720 và 844×390): `specs/140-playground-3d/screenshots/social_pg_*-static_bake_{before,after}-*`, `specs/138-textured-characters/screenshots/hub_*-static_bake_{before,after}-*` — mặt đất, lối đi và sân chơi sáng như trước, bóng cây/cổng/nhà vẫn có (từ shadowmask), bóng nhân vật đậm hơn một chút [Confirmed — owner giao duyệt 2026-12-04].
- **Số đo nhân vật có texture trong Godot** (F138 tích hợp, 2026-11-29, máy dev Intel Iris Xe, preset Trung bình, `ZoneBenchmark --area=main_hub --avatars=40`, 40 avatar nặng nhất — đủ 4 phụ kiện): mỗi avatar có texture = một mesh skinned gộp ≤ 3 surface + mặt (≤ 8 pass có viền), 40 avatar dùng đúng **3 material**; proxy tĩnh (CI `test_textured_avatars_budget.gd`) Hub 46,3k + avatar 58,6k = **105k tam giác** ≤ 150k. Renderer: Mobile **307k primitive / 116 draw call** (Hub trống 141k / 52; cùng đám đông bằng nhân vật sinh bằng code F068: 507k / 296, FPS p10 15), Compatibility **141k / 208** (Hub trống 86k / 74; F068: 214k / 270) — nhân vật có texture rẻ hơn F068 nhưng 20 nhân vật vẽ đầy đủ (preset Trung bình) vẫn vượt `scene_budget_hub` về draw call (≥ 8 pass/nhân vật × 20 > 100) như trước F138: cần đo FPS trên thiết bị lab (TC-PERF-027) và quyết định giảm `full_characters` hoặc bỏ viền ở LOD1+ (câu hỏi mở F138-4).

## 9. Ngân sách UI 2D

| Chỉ số | Ngân sách (Tầm trung) |
|---|---|
| Thời gian CPU cho UI mỗi khung | ≤ 3 ms (mobile/Web) |
| Số `Control` hiển thị đồng thời trên HUD | ≤ 150 |
| Danh sách dài (chat, inventory, bạn bè) | Bắt buộc ảo hóa (chỉ tạo item trong tầm nhìn + đệm), tái dùng node |
| Cập nhật HUD | Theo sự kiện/signal, không cập nhật mỗi frame; số liệu dạng chữ cập nhật ≤ 4 lần/giây |
| UI trong không gian 3D (`SubViewport`) | ≤ 4 viewport hoạt động cùng lúc, cập nhật `UPDATE_WHEN_VISIBLE`/khi đổi nội dung, độ phân giải ≤ 512² |
| Font | Dynamic font có cache glyph; tối đa 2 họ font; MSDF cho chữ trong 3D |
| Công thức (SVG) | Rasterize một lần theo DPI rồi cache texture (ADR-0055); không rasterize lại mỗi frame |
| Animation UI | Tween ngắn ≤ 300 ms; preset Thấp rút gọn |

## 10. Ngân sách mạng

| Luồng | Ngân sách | Ghi chú |
|---|---|---|
| Đồng bộ Hub (40 người) | ≤ 30 KB/s xuống, ≤ 3 KB/s lên | Snapshot 10 Hz theo interest grid ([REALTIME_ARCHITECTURE](../06-architecture/REALTIME_ARCHITECTURE.md)) |
| Trận/boss | ≤ 10 KB/s | Sự kiện theo câu hỏi/phase |
| Chat | ≤ 2 KB/s trung bình | |
| Mạng tối thiểu chơi được | 4G hoặc Wi-Fi 1 Mbps, RTT ≤ 200 ms | Trên 300 ms: hiển thị chỉ báo mạng yếu |
| Tải nội dung vùng (PCK) | Tải nền khi đang ở vùng trước; tiếp tục được khi rớt mạng | §11 |

### 10.1. Ngân sách phòng máy (classroom budget) [Confirmed]

Ngân sách trên tính cho **một** học sinh. Phòng máy trường học dùng chung một đường truyền: 40 máy cùng tải gói vùng 40 MB đầu tiết là khoảng 1,6 GB, vượt khả năng của đường truyền trường phổ thông. Release 1.0 thiết kế theo các quy tắc sau (nguồn: [EDU_FIT_REVIEW](../12-project/EDU_FIT_REVIEW.md) CLS-03; NFR-PERF-019 trong [PRODUCT_REQUIREMENTS](../00-overview/PRODUCT_REQUIREMENTS.md)):

| Hạng mục | Mục tiêu / quy tắc | Ghi chú |
|---|---|---|
| Đường truyền tham chiếu của phòng máy | 20 Mbps chia sẻ cho 40 máy | Giá trị thiết kế; đo thực tế ở trường pilot (OQ-04) |
| Lưu lượng nền khi cả lớp đang chơi (sau khi đã có nội dung) | ≤ 40 × (Hub + chat) theo bảng §10, tức ≤ 1,3 MB/s xuống cho cả phòng | Không tải PCK/media trong lúc cả lớp đang chơi nếu đã có gói cài sẵn |
| Tải đầu tiết khi máy chưa có nội dung | Không phụ thuộc tải 40 MB/máy cùng lúc: ưu tiên gói cài sẵn hoặc cache LAN | Không đạt được thì game vẫn vào được Hub với nội dung lõi trong bản cài |
| **Gói nội dung cài sẵn** | Bản Android cho trường (MDM/USB) kèm PCK các vùng theo khối của trường; cập nhật delta theo hash | Không có bộ cài Windows (ADR-0101); bản Web (PC phòng máy) dùng cache trình duyệt theo hash (§14) |
| **Tải trước ngoài giờ** | Thiết bị Android dùng chung (`shared_device: true`) tải PCK/media mới trong khung giờ trường cấu hình (mặc định 18:00–06:00) khi máy bật | Tôn trọng khung giờ truy cập của trường; không đăng nhập học sinh |
| **Cache LAN tùy chọn theo hash** | Trường có thể đặt một máy chủ cache HTTP trong LAN (reverse proxy) cho CDN nội dung; client Android thử `lan_cache_url` trong `device.cfg` trước, kiểm tra SHA-256 của mọi gói (khóa content-addressed, ADR-0044), lỗi thì về CDN; bản Web không đọc `device.cfg` — cách bản Web trên PC phòng máy dùng cache LAN là [TBD] (câu hỏi mở theo ADR-0101) | Chỉ nội dung công khai (PCK, media công khai); không cache API, câu hỏi đề, answer key hay media private |
| Chế độ dữ liệu thấp | Tắt tải trước vùng kế tiếp, giảm chất lượng media video/âm thanh | Bật tự động khi đo băng thông thấp (trung bình các lần tải nội dung dưới `low_data_bandwidth_threshold` = 1 Mbps, mạng tối thiểu của §10) hoặc do trường bật (`device.cfg` `low_data_mode`) |
| Đo đạc | Telemetry không PII: dung lượng tải theo nguồn (gói cài sẵn/LAN/CDN), tỷ lệ cache LAN hit | Dashboard trong [MONITORING](../11-operations/MONITORING.md) |

Tham số `classroom_reference_bandwidth` (đường truyền tham chiếu), `offhours_prefetch_window` (khung giờ tải trước), `lan_cache_url` là [Confirmed — Technical Architect 2026-11-15], `low_data_bandwidth_threshold` là [Proposed] (F133), đăng ký ở [CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md). Phân phối bản Android cho trường (MDM/USB): [DEPLOYMENT](../11-operations/DEPLOYMENT.md).

**Hiện thực (F133):**
- **`device.cfg`** (ConfigFile `[device]`, `user://device.cfg` — đường dẫn từ project setting `eduworld/device/config_path`; MDM/managed config của Android hoặc gói APK trường ghi): `shared_device`, `lan_cache_url`, `low_data_mode`, `preinstalled_bundles_dir` (mặc định `res://preinstalled` — gói APK trường đặt PCK ở `assets/preinstalled/<sha256>.pck`), `grade_bands` (khối mà máy tải trước). Bản Web không có `device.cfg` (ADR-0101).
- **Chỉ mục gói có chữ ký**: `<bundles CDN>/index/<client_version>.json` + `.sig` (RSA-SHA256, [`bundle-index.schema.json`](../../specs/schemas/bundle-index.schema.json)); client kiểm chữ ký và hình dạng trước khi dùng, sai thì bỏ toàn bộ chỉ mục và gửi `client_error` `bundle_index_invalid`. Gói theo khóa `bundles/<sha256>.pck`, kiểm SHA-256 trước khi giữ.
- Thứ tự nguồn, cache LRU theo `build_size` (§11) và telemetry nguồn tải: [GODOT_ARCHITECTURE §11](GODOT_ARCHITECTURE.md#11-build--export-pipeline).

## 11. Thời gian tải và dung lượng

| Chỉ số | Mục tiêu (Tầm trung) |
|---|---|
| Khởi động lạnh đến Hub (đã đăng nhập, nội dung đã cache) | ≤ 20 giây |
| Chuyển vùng (vùng đã tải) | ≤ 5 giây |
| Mở activity player | ≤ 2 giây (media đã preload) |
| Bản cài Android (APK/AAB base) | ≤ 300 MB |
| Bản cài iOS | ≤ 300 MB |
| Web tải đầu (wasm + pck lõi, đã nén) | ≤ 40 MB; phần còn lại tải theo vùng. Âm thanh trong lõi (UI, phản hồi học tập, stinger, nhạc `menu` + `hub`) ≤ `audio_core_budget`; nhân vật có texture trong lõi (F138: `.glb` sau import + atlas, mọi item hiện có) ≤ `chr_textured_core_budget` |
| Gói nội dung mỗi vùng (PCK) | ≤ 40 MB nén; trong đó nhạc + ambience của vùng ≤ `audio_zone_budget` |
| Bộ nhớ cache nội dung trên thiết bị | ≤ 1,5 GB, xóa LRU theo vùng ít dùng |

- Nội dung vùng tải **theo nhu cầu** qua CDN với hash bất biến ([WORLD_RENDERING](WORLD_RENDERING.md), [DEPLOYMENT](../11-operations/DEPLOYMENT.md)); vùng chưa tải hiển thị trạng thái "Đang chuẩn bị vùng đất" có tiến độ.
- Shader được biên dịch trước ở màn hình tải (warm-up) để tránh giật lần đầu.
- **Âm thanh đo 2026-11-29** (F137, `lint_audio.mjs --budget` theo `bundle_id` của catalog): lõi 3,55 MB / `audio_core_budget` 6 MB (UI, phản hồi, stinger, bước chân, nhạc `menu`/`hub`/`learning`/`boss`); vùng lớn nhất `zone.learning_zone.science` 1,86 MB / `audio_zone_budget` 8 MB; tổng 58 file 17,25 MB. Client F137 (2026-11-29) nạp nhạc/ambience theo vùng trên luồng phụ khi vào vùng và bỏ khỏi bộ nhớ khi rời (gói `core` giữ lại); file chưa có trên máy → `hub`/im lặng, không lỗi. Các gói vùng (PCK) chưa tách khỏi PCK lõi trong pipeline export (`src/game/config/bundles.json` rỗng — mọi vùng, cả hình lẫn tiếng, vẫn trong bản cài), nên toàn bộ âm thanh vẫn nằm trong PCK lõi; khi tách PCK vùng (F133 `build-bundles.sh`), `bundle_id` của catalog quyết định file đi gói nào.
- **Export Web đo 2026-11-29** (F137 T038, Godot 4.7.2, `scripts/godot/export.sh web`): `index.wasm` 39 514 754 B, `index.pck` 27 888 540 B (trong đó 18,01 MB âm thanh `.oggvorbisstr` — đọc bảng file của PCK), **tải đầu Brotli 32,11 MB ≤ 40 MB** (dư 7,89 MB). `check-build-size.mjs --web=… --audio=<lint_audio --budget --json>` (job `size-check`) chặn cả ba ngưỡng: tải đầu Web, `audio_core_budget` (lõi 3,55 MB), `audio_zone_budget` (mỗi vùng ≤ 1,86 MB). Giữ âm thanh vùng trong PCK lõi khi tải đầu còn ≤ 40 MB [Confirmed — owner "chốt hết" 2026-11-29: phương án an toàn nhất — chưa có pipeline export PCK vùng và CDN gói (F130), tách sớm làm nhạc vùng im ở mọi môi trường]; khi cổng 40 MB báo vượt, âm thanh ngoài gói `core` (≈ 13,7 MB = 17,25 − 3,55 MB, chia theo `bundle_id`) là phần đầu tiên chuyển sang gói vùng.
- **Export Web đo 2026-11-29 sau F138** (`scripts/godot/export.sh web`, Godot 4.7.2; bộ nhân vật có texture + manifest vào PCK lõi, atlas nén S3TC + ETC2): `index.wasm` 39 514 754 B, `index.pck` 31 264 920 B, **tải đầu Brotli 34,70 MB ≤ 40 MB**; hàng mới của `check-build-size.mjs` (đọc bảng file của `index.pck`): nhân vật có texture **0,88 MB** (49 file) ≤ `chr_textured_core_budget` 4 MB.

## 12. Pin và nhiệt

- Mobile khóa **30 FPS** mặc định (§3); không cho 60 FPS ở preset Trung bình.
- Ứng dụng xuống nền: dừng render, giảm mạng về heartbeat; Web tab ẩn: `requestAnimationFrame` tự dừng.
- Màn đứng yên (đọc bài, chờ trong lobby) > 10 giây: giảm render 3D xuống 15 FPS.
- Mục tiêu tiêu thụ pin trên DEV-AND-MID: ≤ 15%/giờ chơi ở preset Trung bình [Confirmed]; nhiệt độ không kích hoạt throttle mức "severe" trong phiên 30 phút.

## 13. Kỹ thuật tối ưu bắt buộc

| Kỹ thuật | Bắt buộc ở |
|---|---|
| Occlusion culling (`OccluderInstance3D` bake) | Mọi zone có tòa nhà/tường |
| LOD (mesh LOD tự động + `visibility_range`) | Mọi mesh > 1k tam giác |
| `MultiMeshInstance3D` / instancing | Mọi vật thể lặp ≥ 10 bản |
| Bake lightmap (`LightmapGI`), không GI realtime (SDFGI/VoxelGI cấm) | Mọi zone tĩnh |
| Impostor/billboard nhân vật xa | Hub, vùng đông |
| Object pooling (người chơi từ xa, hạt, UI item, projectile hiệu ứng) | Toàn client |
| Streaming vùng (scene + PCK theo vùng, giải phóng vùng cũ) | Chuyển vùng |
| Gộp collider tĩnh, không physics cho props | Mọi zone |
| Không SSAO/SSR/volumetric fog trên Mobile/Compatibility | Preset Thấp/Trung bình |
| Precompile shader tại màn tải | Mọi bản build |

## 14. Web export

- Renderer **Compatibility** (WebGL 2), export **single-threaded** (không cần COOP/COEP) [Confirmed].
- Preset tối đa: Trung bình; không Forward+.
- Giới hạn bộ nhớ heap wasm khởi tạo 512 MB, tối đa 1 GB; không preload toàn bộ vùng.
- Tải theo gói: lõi ≤ 40 MB (§11), vùng tải sau; dùng cache trình duyệt + Cache Storage theo hash.
- Âm thanh khởi động sau tương tác đầu của người dùng (chính sách trình duyệt).
- Kiểm thử trên DEV-WEB-MID với Chrome và Edge bản mới (bắt buộc). Safari/Firefox không được hỗ trợ trong Release 1.0 (không kiểm thử, lỗi riêng không chặn release); không chặn truy cập, trình duyệt thiếu WebGL 2 nhận trang thông báo (F133) [Confirmed — owner 2026-11-20, OQ-04].

## 15. Quy trình kiểm soát

1. **Ngân sách trong merge request:** asset mới ghi số tam giác/texture/xương; zone mới ghi bảng ngân sách cảnh (§7).
2. **CI — kiểm tra import:** script Godot headless đọc asset đã import, chặn khi vượt §8.
3. **CI — dung lượng:** job `godot / size-check` chạy `scripts/godot/check-build-size.mjs` (ngưỡng đọc từ §11, đo Brotli cho tải đầu Web và gói vùng), thất bại khi vượt và đính báo cáo vào lần chạy (F133-AC-04).
4. **CI — cảnh benchmark headless:** mỗi zone có scene benchmark (camera bay theo path, spawn số người chơi giả theo §7). Chạy headless để đo **frame time CPU** (script, physics, animation) và đếm **draw call, tam giác, bộ nhớ** qua `RenderingServer.get_rendering_info()`/`Performance`; so với ngân sách, **chặn merge** khi vượt > 5%. (Frame time GPU chỉ đo được trên thiết bị thật.)
5. **Thiết bị thật mỗi milestone:** chạy bộ kịch bản hiệu năng (TC-PERF client trong [TEST_STRATEGY](../12-project/TEST_STRATEGY.md)) trên toàn bộ lab §2.1; ghi FPS p10, frame time GPU, RAM, nhiệt, pin; dùng Godot profiler + công cụ GPU của hãng.
6. **Telemetry thực tế:** client gửi FPS p10, renderer, preset, model thiết bị (không PII) qua `/game/telemetry`; dashboard theo hạng thiết bị trong [MONITORING](../11-operations/MONITORING.md).
7. **Báo cáo:** mỗi milestone có báo cáo hiệu năng (bảng thiết bị × cảnh × chỉ số), vượt ngân sách phải có kế hoạch xử lý trước khi qua milestone.
8. **Đo thời gian trên máy CI dùng chung** [Confirmed — owner "chốt hết" 2026-12-04]: test GdUnit đo thời gian một lần cập nhật UI (ví dụ `test_chat_list_perf`, `test_party_lobby_budget`) chạy `perf_timing_samples` ([CONFIG_DEFAULTS](../00-overview/CONFIG_DEFAULTS.md), 5 [Proposed]) lần cập nhật liên tiếp và so **lần nhanh nhất** (`tests/perf/perf_timing.gd`) với **ngưỡng giữ nguyên** — không nới ngưỡng để test xanh. Tải của tiến trình khác chỉ cộng thêm thời gian và đến thành đợt kéo dài nhiều mẫu (thử trung vị 5 mẫu vẫn lỗi: 14,5 ms với mẫu 9,4–27,2 ms), nên lần nhanh nhất là chi phí của chính code; code chậm thật thì mọi mẫu đều chậm và test vẫn lỗi. Một mẫu đơn lẻ phụ thuộc tiến trình khác trên máy (trước khi đổi: `test_chat_list_perf` 6,9 / 11,3 / 15,8 ms với ngưỡng 12,6 ms, `test_party_lobby_budget` 3,2–4,0 ms với ngưỡng 3,15 ms, cả trên main). Test đo cả một chuỗi thao tác dùng trần thô có ghi trong test (chuyển vùng theo ngân sách sản phẩm); mở bảng F069 (`test_f069_i18n_theme_perf`, trần 200 ms giữ nguyên) mở mỗi bảng `perf_timing_samples` lần, mỗi lần trên một instance mới, và so lần nhanh nhất (2026-12-07); khi một test như vậy lỗi do máy đang tải thì chạy lại riêng và ghi cả hai kết quả vào bằng chứng. **Âm thanh Hub** (`test_audio_hub_perf`, trần 50 ms mỗi lời gọi, F137-AC-30) đo lời gọi chậm nhất của cả một lượt (2 vòng × 5 vùng: đổi vùng, khung nhận track nạp ở luồng phụ, loạt 5 âm ngắn) nên chạy lại cả lượt `perf_timing_samples` lần, **mỗi lượt trên một `AudioDirector` mới** (track vùng nạp lại ở luồng phụ, âm ngắn nạp lại — không lấy từ cache của lượt trước; test kiểm mỗi lượt có nạp, có phát và nhạc/ambience đúng vùng) và so lượt tốt nhất với trần 50 ms giữ nguyên (2026-12-05: một lượt đơn lẻ 158,99 ms khi máy tải 6 luồng CPU, cùng máy lúc rảnh 16–21 ms trước và sau `7c69cfdd` — không phải hồi quy). Số thật của thiết bị tham chiếu là đo lab (bước 5). **Mỗi mẫu phải đo đúng việc cần đo** (2026-12-04, [Confirmed — owner "chốt hết"]): mẫu lặp dựng lại trạng thái trước mỗi lần đo để thông điệp không thành no-op — `test_battle_arena_budget` đẩy lại snapshot câu hỏi (đối thủ chưa trả lời) trước mỗi `battle.answer.recorded` và kiểm thông điệp có đổi trạng thái; `test_boss_arena_budget` (2026-12-07) đẩy `boss.encounter.updated` `perf_timing_samples` lần, mỗi lần `state_version` kế tiếp với năng lượng mới, kiểm store đã áp dụng và không hỏi REST; test đo **đỉnh của một loạt** (`test_chat_hub_perf`: 10 tin/giây × 60 s) chạy lại cả loạt `perf_timing_samples` lần với id tin mới (không bị loại trùng), lấy **lần nhanh nhất của từng tin** (tin thứ i của mọi loạt làm cùng việc) rồi so tin chậm nhất với trần giữ nguyên (2026-12-07: đỉnh của loạt tốt nhất vẫn đỏ vì loạt 600 tin nào cũng gặp một lần bị giành CPU — đỉnh 5 loạt 33–53 ms lúc máy rảnh, 55–90 ms khi tải 5 luồng CPU so với trần 32 ms, trong khi tin chậm nhất theo lần nhanh nhất là 11,5–13,7 ms ở cả hai), các điều kiện RAM/ảo hóa danh sách/badge kiểm ở mọi loạt.

## 16. Tiêu chí nghiệm thu

| ID | Tiêu chí |
|---|---|
| AC-PERF-001 | Trên DEV-AND-MID1 và DEV-AND-MID2, preset Trung bình, Hub với 40 người chơi: FPS p10 ≥ 27, không khung > 100 ms quá 1 lần/phút trong 10 phút |
| AC-PERF-002 | ~~Trên DEV-PC-MID (bản native), preset Trung bình: Hub ≥ 50 FPS p10; boss co-op ≥ 30 FPS p10~~ — **không làm** (ADR-0101, 2026-11-24: bỏ bản Windows; PC chạy bản Web theo AC-PERF-003); mã giữ để truy vết, không tái sử dụng |
| AC-PERF-003 | Trên DEV-WEB-MID (Chrome, Edge): Hub ≥ 27 FPS p10; tải đầu ≤ 40 MB; vào Hub ≤ 30 giây trên mạng 20 Mbps |
| AC-PERF-004 | Trên DEV-PC-MIN (bản Web, Chrome/Edge) và DEV-AND-MIN, preset Thấp: chơi hết luồng quest mẫu (đăng nhập → quest → activity → nhận thưởng) ≥ 30 FPS p10 ở Private instance và ≥ 24 FPS p10 ở Hub |
| AC-PERF-005 | Khởi động lạnh đến Hub ≤ 20 giây và chuyển vùng ≤ 5 giây trên DEV-AND-MID1 |
| AC-PERF-006 | RAM tiến trình không vượt §7 sau 60 phút chơi liên tục (không rò rỉ > 5%) |
| AC-PERF-007 | Tự phát hiện chọn đúng preset theo hạng cho toàn bộ lab §2.1 |
| AC-PERF-008 | Renderer Mobile lỗi khởi tạo → lần chạy sau tự dùng Compatibility và vẫn chơi được |
| AC-PERF-009 | Đồng bộ Hub 40 người ≤ 30 KB/s xuống trong 10 phút đo |
| AC-PERF-010 | Mọi zone trong bản build qua benchmark CI không vượt ngân sách §7 quá 5% |
| AC-PERF-011 | DEV-AND-MID1 chơi 30 phút: pin giảm ≤ 8%, không throttle mức severe |
| AC-PERF-012 | Phòng máy giả lập 40 client trên đường truyền 20 Mbps: với gói nội dung cài sẵn hoặc cache LAN, cả lớp vào Hub ≤ 2 phút; client kiểm tra SHA-256 và tự về CDN khi cache LAN lỗi [Confirmed] |
