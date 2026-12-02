# Báo cáo lab hiệu năng client — mẫu (F133 T027)

> Trạng thái: Template · Owner: QA Lead · Cập nhật: 2026-12-03 (F133 T027)
> Liên quan: [PERFORMANCE_BUDGET](../../08-game-client/PERFORMANCE_BUDGET.md) (nguồn duy nhất của ngưỡng) · [TEST_STRATEGY §4.1, §8.2](../TEST_STRATEGY.md) · [F133 spec](../../../specs/133-client-build-release/spec.md) (F133-AC-13, F133-AC-15) · [quickstart F133](../../../specs/133-client-build-release/quickstart.md) bước 13, 15 · [GAME_ANALYTICS `perf_sample`](../../11-operations/GAME_ANALYTICS.md)

**Cách dùng.** Mỗi release candidate chép file này thành `client-<YYYY-MM-DD>.md` cùng thư mục, điền mọi ô `—`, xóa phần hướng dẫn in nghiêng nếu muốn. Mẫu **không chứa con số ngưỡng**: cột "Ngưỡng" chỉ ghi mã AC-PERF và mục của PERFORMANCE_BUDGET; người chạy đọc số tại đó (R33). Đổi ngưỡng thì sửa PERFORMANCE_BUDGET, không sửa mẫu. Không ghi mật khẩu, token, username thật của học sinh ngoài tài khoản demo (R14).

Báo cáo thư mục này khác báo cáo tải server ([README](README.md), sinh bằng `render-report.mjs` trên staging): báo cáo client điền tay từ thiết bị lab, kèm file đo thô.

## 1. Thông tin lần chạy

| Mục | Giá trị |
|---|---|
| Release candidate (`client_version`, tag `client/vX.Y.Z-rc.N`, commit) | — |
| Artifact (APK/AAB, IPA, gói Web) + SHA-256 | — |
| Backend đích (staging/local compose, tag `backend/vX.Y.Z`) | — |
| Ngày, người chạy, người duyệt | — |
| Tài khoản | `hs.an.3a` (local) / `hs.qa.probe` (staging) — theo [quickstart F133 §1](../../../specs/133-client-build-release/quickstart.md) |
| Bot hub (cảnh 40 người) | `tests/load/hubbot` 39 bot, quy trình [lab_hub40_protocol](../../../src/game/tests/perf/lab_hub40_protocol.md) |
| Nhiệt độ phòng (°C) | — |

## 2. Thiết bị (lab [PERFORMANCE_BUDGET §2.1](../../08-game-client/PERFORMANCE_BUDGET.md#21-thiết-bị-kiểm-thử-tham-chiếu-lab-confirmed))

Phạm vi bắt buộc (F133-AC-13): **mọi** thiết bị hạng Tầm trung + ít nhất 1 thiết bị Tối thiểu mỗi nền tảng; PC phòng máy đo trên bản Web trong Chrome **và** Edge (ADR-0101).

| Mã | Model thật / SoC / RAM | OS / trình duyệt (phiên bản) | Hạng | Renderer mong đợi | Renderer + preset tự chọn (AC-PERF-007) | Pin đầu (%) | Có chạy |
|---|---|---|---|---|---|---|---|
| DEV-AND-MIN | — | — | Tối thiểu | Compatibility | — | — | ☐ |
| DEV-AND-MID1 | — | — | Tầm trung | Mobile (Vulkan) | — | — | ☐ |
| DEV-AND-MID2 | — | — | Tầm trung | Mobile (Vulkan) | — | — | ☐ |
| DEV-TAB-MID | — | — | Tầm trung | Mobile | — | — | ☐ |
| DEV-IOS-MID | — | — | Tầm trung | Mobile (Metal) | — | — | ☐ |
| DEV-PC-MIN (Web) | — | Chrome — / Edge — | Tối thiểu | Compatibility (WebGL 2) | — | n/a | ☐ |
| DEV-PC-MID → DEV-WEB-MID | — | Chrome — / Edge — | Tầm trung | Compatibility (WebGL 2) | — | n/a | ☐ |
| DEV-PC-AMD (Web) | — | Chrome — / Edge — | Tầm trung | Compatibility (WebGL 2) | — | n/a | ☐ |

*Danh sách mã theo PERFORMANCE_BUDGET §2.1; lab đổi thiết bị thì cập nhật tài liệu đó trước, không thêm dòng tự đặt ở đây.*

## 3. Hồ sơ mạng

| Hồ sơ | Dùng cho | Định nghĩa (không chép số) | Cách tạo |
|---|---|---|---|
| `lab-wifi` | Mặc định mọi TC | Wi-Fi lab ổn định | AP riêng của lab; ghi RTT tới gateway đo bằng ping trước khi chạy |
| `school-20m` | AC-PERF-003 (vào Hub trên đường truyền phòng máy) | `classroom_reference_bandwidth` — [PERFORMANCE_BUDGET §10.1](../../08-game-client/PERFORMANCE_BUDGET.md#101-ngân-sách-phòng-máy-classroom-budget-confirmed) | Giới hạn băng thông trên router/AP lab (QoS); Web: có thể thêm Chrome DevTools → Network throttling (profile tùy chỉnh) |
| `min-playable` | Kiểm chỉ báo mạng yếu, không chặn release | "Mạng tối thiểu chơi được" — [PERFORMANCE_BUDGET §10](../../08-game-client/PERFORMANCE_BUDGET.md#10-ngân-sách-mạng) | Router/AP lab (băng thông + trễ); máy dev headless dùng Toxiproxy ([LOCAL_DEVELOPMENT §6.6](../../11-operations/LOCAL_DEVELOPMENT.md#66-giả-lập-lỗi-mạng-bằng-toxiproxy-profile-chaos)) — Toxiproxy chỉ bind loopback, thiết bị lab không đi qua được |

Ghi hồ sơ đã dùng vào cột "Mạng" của từng dòng kết quả.

## 4. Cách đo và ghi

| Chỉ số | Android | iOS | Web (Chrome/Edge) |
|---|---|---|---|
| FPS p10, frame time p95, khung > 100 ms | Telemetry `perf_sample` (`fps_p10`, `frame_ms_p95`, 1 mẫu/60 s) + Godot Profiler/Monitors qua remote debug của build lab | Như Android; Xcode Instruments (Game Performance) cho frame time GPU | `perf_sample` + DevTools Performance (đếm khung dài) |
| RAM tiến trình | `adb shell dumpsys meminfo <package>` (TOTAL PSS) đầu/giữa/cuối; `perf_sample.mem_mb` | Xcode → Debug Navigator / Instruments Allocations | Task Manager của trình duyệt (Shift+Esc) cột Memory của tab; ghi heap wasm theo [§14](../../08-game-client/PERFORMANCE_BUDGET.md#14-web-export) |
| Thời gian tải (lạnh → Hub, chuyển vùng, mở activity) | Đồng hồ bấm + log `load_time` (telemetry), 3 lần, ghi trung vị | Như Android | Như Android; tải đầu: DevTools Network (transferred, đã nén) |
| Nhiệt | `adb shell dumpsys thermalservice` (Thermal Status, ghi mức cao nhất trong phiên) | Xcode Energy/Thermal State (Instruments) | n/a |
| Pin | `adb shell dumpsys battery` (level) đầu/cuối phiên, máy rút sạc, độ sáng cố định 50 % | Mức pin đầu/cuối (Cài đặt → Pin) | n/a |
| Băng thông Hub | `AppState.net_stats` (bytes in/out) theo [lab_hub40_protocol §2](../../../src/game/tests/perf/lab_hub40_protocol.md) | Như Android | Như Android + DevTools Network (WS frames) |

Quy ước: build release candidate (không phải debug), preset để tự phát hiện trừ khi TC ghi preset; tắt thông báo và ứng dụng nền; mỗi phép đo tối thiểu như thời lượng ghi trong AC-PERF tương ứng. File đo thô (trace, CSV `perf_sample`, ảnh màn hình) đặt ngoài repo, ghi đường dẫn/link ở cột "Bằng chứng".

## 5. Checklist F133-AC-13 — bộ TC-PERF client

| TC | Nội dung ([TEST_STRATEGY §8.2](../TEST_STRATEGY.md)) | Thiết bị bắt buộc | Ngưỡng (đọc tại PERFORMANCE_BUDGET) |
|---|---|---|---|
| TC-PERF-009 | FPS Hub 40 avatar | DEV-AND-MID1, DEV-AND-MID2, DEV-IOS-MID, DEV-WEB-MID (Chrome + Edge) | AC-PERF-001, AC-PERF-003 ([§3](../../08-game-client/PERFORMANCE_BUDGET.md#3-mục-tiêu-khung-hình), [§16](../../08-game-client/PERFORMANCE_BUDGET.md#16-tiêu-chí-nghiệm-thu)) |
| TC-PERF-019 | Luồng quest mẫu (đăng nhập → quest → activity → nhận thưởng), preset Thấp | DEV-AND-MIN, DEV-PC-MIN (Web) | AC-PERF-004 |
| TC-PERF-020 | Khởi động lạnh, chuyển vùng, mở activity player | DEV-AND-MID1 (+ mọi Tầm trung, ghi tham khảo) | AC-PERF-005, [§11](../../08-game-client/PERFORMANCE_BUDGET.md#11-thời-gian-tải-và-dung-lượng) |
| TC-PERF-021 | Soak 60 phút: RAM, rò rỉ | Mọi Tầm trung | AC-PERF-006, [§7](../../08-game-client/PERFORMANCE_BUDGET.md#7-ngân-sách-theo-cảnh) |
| TC-PERF-022 | Tự chọn preset; Mobile renderer lỗi → lần sau Compatibility | Toàn bộ lab §2.1 | AC-PERF-007, AC-PERF-008 |
| TC-PERF-023 | Băng thông đồng bộ Hub 40 người | DEV-AND-MID1, DEV-WEB-MID | AC-PERF-009, [§10](../../08-game-client/PERFORMANCE_BUDGET.md#10-ngân-sách-mạng) |
| TC-PERF-024 | Pin/nhiệt 30 phút | DEV-AND-MID1 | AC-PERF-011, [§12](../../08-game-client/PERFORMANCE_BUDGET.md#12-pin-và-nhiệt) |

AC-PERF-010 (benchmark CI) và AC-PERF-012 (phòng giả lập 40 client) không đo trong lab thiết bị: ghi link lần chạy CI/kết quả phòng giả lập ở §8.

## 6. Kết quả (thiết bị × cảnh × chỉ số)

*Một dòng cho mỗi (TC, thiết bị, trình duyệt nếu Web). "Đạt" = mọi chỉ số của AC-PERF tương ứng đạt ngưỡng tại PERFORMANCE_BUDGET.*

| TC | Thiết bị | Trình duyệt | Cảnh | Preset / renderer | Mạng | FPS p10 | Frame p95 (ms) | Khung > 100 ms / phút | RAM đầu → cuối (MB) | Tải (s) | Nhiệt cao nhất | Pin (%/phiên) | KB/s xuống / lên | AC-PERF | Đạt | Bằng chứng |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| TC-PERF-009 | DEV-AND-MID1 | — | Hub đông | — | lab-wifi | — | — | — | — | — | — | — | — | 001 | ☐ | — |
| TC-PERF-009 | DEV-WEB-MID | Chrome | Hub đông | — | school-20m | — | — | — | — | — | — | n/a | — | 003 | ☐ | — |
| TC-PERF-009 | DEV-WEB-MID | Edge | Hub đông | — | school-20m | — | — | — | — | — | — | n/a | — | 003 | ☐ | — |
| TC-PERF-019 | DEV-AND-MIN | — | Quest mẫu (Private instance + Hub) | Thấp / — | lab-wifi | — | — | — | — | — | — | — | — | 004 | ☐ | — |
| TC-PERF-019 | DEV-PC-MIN | Chrome | Quest mẫu (Private instance + Hub) | Thấp / — | lab-wifi | — | — | — | — | — | n/a | n/a | — | 004 | ☐ | — |
| TC-PERF-020 | DEV-AND-MID1 | — | Khởi động lạnh / chuyển vùng / activity | — | lab-wifi | — | — | — | — | — / — / — | — | — | — | 005 | ☐ | — |
| TC-PERF-021 | — | — | Soak 60 phút | — | lab-wifi | — | — | — | — | — | — | — | — | 006 | ☐ | — |
| TC-PERF-022 | — | — | Tự phát hiện / ép lỗi Mobile renderer | — | lab-wifi | — | — | — | — | — | — | — | — | 007 / 008 | ☐ | — |
| TC-PERF-023 | DEV-AND-MID1 | — | Hub đông 10 phút | — | lab-wifi | — | — | — | — | — | — | — | — / — | 009 | ☐ | — |
| TC-PERF-024 | DEV-AND-MID1 | — | Chơi 30 phút | Trung bình / — | lab-wifi | — | — | — | — | — | — | — | — | 011 | ☐ | — |

*Thêm dòng cho mọi thiết bị Tầm trung còn lại (DEV-AND-MID2, DEV-TAB-MID, DEV-IOS-MID, DEV-PC-AMD) ở TC-PERF-009/020/021.*

## 7. Checklist F133-AC-15 — đăng nhập form trên 3 nền tảng

| TC | Bước (quickstart F133 bước 15) | Android | iOS | Web (PC phòng máy) | Bằng chứng |
|---|---|---|---|---|---|
| TC-AUTH-001 | Đăng nhập bằng form trong game (Android/iOS: bàn phím ảo; Web: bàn phím vật lý), không mở trình duyệt/WebView; vào Hub | ☐ | ☐ | ☐ | — |
| TC-AUTH-082 | Thoát, mở lại khi phiên còn hạn → "Tiếp tục là <nickname>?" → Hub, không hiện form | ☐ | ☐ | n/a | — |
| TC-AUTH-084 | Web: tải lại tab / mở lại → luôn hiện form; không có refresh token trong storage của trình duyệt | n/a | n/a | ☐ | — |
| — | `certificate_pinning` bật (Android/iOS: request tới host ngoài CA bundle bị từ chối); Web dựa vào HSTS | ☐ | ☐ | ☐ (HSTS header) | — |

## 8. Kết luận

| Mục | Giá trị |
|---|---|
| Số dòng §6 đạt / tổng | — / — |
| AC-PERF-001…011 (trừ 002 — ADR-0101) | ☐ tất cả đạt · ☐ có dòng không đạt |
| Benchmark CI (AC-PERF-010) — link lần chạy | — |
| Phòng giả lập 40 client (AC-PERF-012) — link kết quả | — |
| F133-AC-15 | ☐ đạt trên Android · ☐ iOS · ☐ Web |
| Quyết định | ☐ Cho phát hành · ☐ **Chặn phát hành** · ☐ Phát hành với phương án giảm chất lượng đã duyệt (ghi người duyệt; **không** loại thiết bị Tầm trung — F133-AC-13) |
| Dòng không đạt → kế hoạch xử lý (issue, owner, hạn) | — |
