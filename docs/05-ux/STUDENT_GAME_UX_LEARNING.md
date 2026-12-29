# Student Game UX — Màn học tập

> Trạng thái: Draft · Phiên bản: 0.8 · Cập nhật 2026-12-08 (review lần 2: §3.3a chữ trên thẻ đáp án tối đa hai dòng, cần hơn thì lưới 2×2, ≤ 4 đáp án vừa bảng không "Xem thêm"; §4.3 `balance_scale` ở 640×360 — cân dưới thẻ đề, khay lưới gọn bên phải, cả cân thấy không cuộn) · 2026-12-08 (§3.3a đáp án dài chữ + công thức trên điện thoại — giữ một hàng, bề rộng theo chữ rồi san đều, chữ xuống dòng không bị cắt; §4.3 `balance_scale` bố cục bên trên điện thoại — cả cân thấy không cần cuộn, cột đề ≥ `component.question_card.side_min_width`; kiểm thêm điện thoại nhỏ nhất 640×360) · 2026-12-07 (§4.3 `balance_scale`: dòng trạng thái trên hình cân, cân vừa bảng 1280×720; §4.4 ô đáp án chỉ có một công thức vẽ to, không kèm chữ đọc; nét công thức đậm) · 2026-12-07 (§3.3a câu nối / sắp xếp / chọn nhiều trên điện thoại — dạng gọn, hai hàng thẻ trọn vẹn, "Xem thêm"; 5–6 đáp án thành hai hàng ba thẻ) · 2026-12-06 (F073 phone fix: §3.3a mini-game trên điện thoại — hai hàng thẻ trọn vẹn, "Xong"/"Xem thêm" bên phải, HUD thoáng, đồng hồ cát ở header khi nhúng) · 2026-12-06 (F149: §4.8 overlay ví dụ mẫu từng bước — đề bài + bước cộng dồn, "Tiếp"/"Đóng", "Em thử nghĩ:", trạng thái chưa xem được) · 2026-12-06 (§3.5: trò chơi nhỏ không có cho em → "chưa mở" chỉ "Quay lại"; review bị giữ → "kết quả công bố sau"; nút Gợi ý theo FeedbackTiming — chạy client nối stack) · 2026-12-05 (§ bài nghe: mở lại khi đã hết lượt nghe → câu chưa trả lời mở ngay, F066-AC-19) · 2026-11-28 (F137: §9.4 bài kiểm tra có giờ tắt nhạc/ambience — STUDENT_GAME_UX §8a) · 2026-11-26 (F113: game chỉ chơi ngang — bố cục bảng dọc của §3.3a chỉ còn là dự phòng, cửa sổ dọc hiện màn "Xoay ngang") · 2026-11-26 (F099: §4.1a bộ màu thẻ không xanh lá/cam + thẻ nghỉ sau khi chấm, §3.3a bố cục cân, §5/§6/§8 trình phát video/bài nghe/mô phỏng thân thiện) · 2026-11-26 (F098: §4.1b chạm là trả lời cho câu một bước khi FeedbackTiming hiệu lực là `immediate`, cài đặt "chạm hai lần" theo khối; §3.6 phím `1–6` = chạm; §4.5 trạng thái chấm/gửi lại) · 2026-11-26 (F097: §3.3a khung làm bài như trò chơi — bảng trên nền trời, đường tiến độ, Mây + bong bóng, nút nhất quán; §4.1a thẻ câu hỏi + thẻ đáp án; §4.8 phản hồi nền nhạt lời tử tế; §7 đề hiện một lần) · 2026-11-26 (F096: dải chúc mừng ở màn kết quả, icon thay emoji) (bỏ ghi âm/tự luận, thêm gợi ý, phản hồi theo phương án, hỗ trợ lớp 1–3 — ADR-0072) · Owner: UX/UI Designer + EdTech Specialist · Cập nhật: 2026-11-15
> Liên quan: [STUDENT_GAME_UX](STUDENT_GAME_UX.md) (quy ước chung, màn game) · [DESIGN_SYSTEM §5](DESIGN_SYSTEM.md#5-game-design-system-godot-3d) · [LEARNING_EXPERIENCE](../02-learning/LEARNING_EXPERIENCE.md) · [ACTIVITY_ENGINE](../02-learning/ACTIVITY_ENGINE.md) · [QUESTION_BANK](../02-learning/QUESTION_BANK.md) · [VIDEO_LEARNING](../02-learning/VIDEO_LEARNING.md) · [AUDIO_LANGUAGE_LEARNING](../02-learning/AUDIO_LANGUAGE_LEARNING.md) · [SIMULATION_ENGINE](../02-learning/SIMULATION_ENGINE.md) · [EXAM_ENGINE](../02-learning/EXAM_ENGINE.md) · [PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md) · [ADR-0055](../adr/ADR-0055-cong-thuc-toan-vat-ly-hoa-hoc-mathjax-4-hien-thi-mathlive-nh.md) · [ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md) · [ADR-0057](../adr/ADR-0057-chay-tren-may-tam-trung-hang-thiet-bi-va-ngan-sach-hieu-nang.md) · [ADR-0059](../adr/ADR-0059-hop-nhat-api-attempt-va-chua-lam-ai-giong-noi.md) · [ADR-0072](../adr/ADR-0072-bo-vai-tro-giao-vien-hoc-sinh-tu-hoc-kiem-duyet-tap-trung.md)

**Mục lục:** 1. Mục đích và phạm vi · 2. Quy ước áp dụng · 3. Learning activity player (khung chung) · 4. Exercise / question player · 5. Video player · 6. Bài nghe · 7. Hỗ trợ lớp 1–3 · 8. Mô phỏng · 9. Bài kiểm tra có giờ · 10. Kết quả học tập · 11. Khóa dịch đề xuất · 12. Acceptance criteria

## 1. Mục đích và phạm vi

Đặc tả **hành động được** (không chỉ mô tả hình ảnh) cho các màn học tập học sinh dùng trong game, mỗi màn có **bố cục Web/PC** và **bố cục Mobile**. Mọi hoạt động trong Release do server tự chấm; không có màn ghi âm bài nói, soạn tự luận hay dự án, và không có nhận xét của giáo viên (ngoài Release — ADR-0072). Tài liệu chỉ quy định UX; luật chấm, số lượt thử, cỡ chữ đề bài, quy tắc hoàn thành… do tài liệu nghiệp vụ sở hữu và được link tới, không chép lại giá trị.

Ngoài phạm vi: các màn game (Hub, world map, quest journal, inventory, party, chat, arena…) — xem [STUDENT_GAME_UX](STUDENT_GAME_UX.md); giao diện Admin Portal — xem [ADMIN_PORTAL](../04-admin-portal/ADMIN_PORTAL.md).

## 2. Quy ước áp dụng

Quy ước chung (nền tảng, hướng màn hình, vùng chạm, phím tắt, safe area, mật độ) do [STUDENT_GAME_UX](STUDENT_GAME_UX.md) sở hữu. Tóm tắt điểm dùng trong tài liệu này:

| Hạng mục | Quy ước |
|---|---|
| Hướng màn hình | Ngang trên mọi nền tảng; cửa sổ dọc (Web) hiện màn "Xoay ngang" — [STUDENT_GAME_UX §2](STUDENT_GAME_UX.md#2-nền-tảng-và-hướng-màn-hình) |
| Web/PC | ≥ 1280×720, tham chiếu 1920×1080; chuột + bàn phím + phím tắt |
| Mobile | Điện thoại ngang ≥ 6" (tham chiếu 2400×1080) và tablet ngang (tham chiếu 2160×1620); cảm ứng; tôn trọng safe area (tai thỏ, thanh điều hướng). Game trên trình duyệt di động không hỗ trợ trong Release 1.0 |
| Vùng chạm | ≥ 48 dp; lớp 1–3 ≥ 64 dp |
| Cỡ chữ đề bài | Theo [LEARNING_EXPERIENCE §8](../02-learning/LEARNING_EXPERIENCE.md#8-ux-học-tập-theo-grade-band) |
| Song ngữ | Mọi chuỗi UI qua khóa `ui.<screen>.<element>` (gettext, [ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md)); nội dung học tập hiển thị theo `content_language` của version; thiếu bản dịch khi học sinh chọn tiếng Anh → hiển thị bản gốc + nhãn `ui.learning.no_translation` ("Chưa có bản tiếng Anh" / "English version not available") |
| API | Một họ attempt duy nhất ([ADR-0059](../adr/ADR-0059-hop-nhat-api-attempt-va-chua-lam-ai-giong-noi.md)): start `POST /api/v1/learning/activities/{activity_id}/attempts`; sau đó `/api/v1/learning/activity-attempts/{attempt_id}` + `/responses`, `/items/{position}/hints:next`, `/review`, `/progress`, `/simulation-runs`, `:submit`. Bài kiểm tra có giờ dùng API của [EXAM_ENGINE §11](../02-learning/EXAM_ENGINE.md#11-api-tóm-tắt) |
| Hiệu năng | Ngân sách theo [PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md) và [ADR-0057](../adr/ADR-0057-chay-tren-may-tam-trung-hang-thiet-bi-va-ngan-sach-hieu-nang.md); quy tắc riêng cho màn học tập ở §2.1 |

### 2.1. Quy tắc hiệu năng chung cho màn học tập (máy tầm trung)

| # | Quy tắc |
|---|---|
| P-1 | Khi mở bất kỳ màn học tập toàn màn (§3–§10), thế giới 3D phía sau **dừng cập nhật vật lý/AI/animation không cần thiết** và render ở độ phân giải thấp (hoặc chụp một khung làm nền mờ tĩnh) để dành GPU/CPU cho UI và video. Người chơi khác trong instance vẫn được đồng bộ ở mức tối thiểu (không render) |
| P-2 | Công thức hiển thị bằng **SVG render sẵn** cache theo hash (`user://cache/media/<sha256>`); rasterize một lần theo DPI hiện tại, không rasterize lại mỗi frame ([ADR-0055](../adr/ADR-0055-cong-thuc-toan-vat-ly-hoa-hoc-mathjax-4-hien-thi-mathlive-nh.md)) |
| P-3 | Video Ogg Theora chọn độ phân giải theo preset chất lượng: Thấp/Web 480p, Trung bình/Cao 720p ([VIDEO_LEARNING §2](../02-learning/VIDEO_LEARNING.md#2-định-dạng-và-phát)) |
| P-4 | Preload media của câu hỏi kế tiếp trong lúc học sinh làm câu hiện tại; không tải cả bài một lúc trên mobile |
| P-5 | Hiệu ứng phản hồi (hạt sáng, NPC) dùng sprite/AnimatedSprite 2D, không thêm ánh sáng 3D; tổng thời lượng ≤ 1,5 s và tắt được |
| P-6 | Không quá một panel Control lớn được vẽ lại mỗi frame; đồng hồ chỉ cập nhật 1 lần/giây |

## 3. Learning activity player (khung chung)

**Mục đích.** Khung bao quanh mọi `activity_type` ([ACTIVITY_ENGINE §12](../02-learning/ACTIVITY_ENGINE.md#12-renderer-và-editor-registry)); renderer của từng loại vẽ vào vùng nội dung. Đảm bảo mọi hoạt động có cùng cách thoát, tạm dừng, xem tiến độ và nhận phản hồi.

**Người dùng & khối.** Mọi học sinh lớp 1–9.

**Điểm vào / ra.** Vào từ: bước quest do NPC giao, phase boss/challenge, mini-game trong khu học tập, Practice Zone, "Ôn câu sai", bài nhà trường giao (quest journal tab "Nhà trường giao" / Bưu tá Nhím). Ra: hoàn thành → màn Kết quả (§10) hoặc quay lại cảnh game với phản hồi NPC; thoát giữa chừng → về cảnh game, attempt `paused` (resume theo [ACTIVITY_ENGINE §6.3](../02-learning/ACTIVITY_ENGINE.md#63-resume)).

### 3.1. Bố cục Web/PC (1920×1080)

```text
┌──────────────────────────────────────────────────────────────────────────────────────┐
│ [◀ Thoát]  Giúp Ông Số sửa cầu · Toán lớp 3        ●●●○○ 3/5      ⏳ 04:12   [⏸] [⚙] │ header 72px
├──────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                      │
│                      VÙNG NỘI DUNG (renderer theo activity_type)                     │
│                      rộng tối đa 1280px, căn giữa                                    │
│                                                                                      │
│                                                                                      │
├────────────┬─────────────────────────────────────────────────────────────────────────┤
│ [NPC avatar]│ "Gần đúng rồi! Thử nhìn lại phép nhân nhé."   [💡 Gợi ý] [🔊 Đọc to]    │ dải phản hồi
├────────────┴─────────────────────────────────────────────────────────────────────────┤
│                                             [Bỏ qua*]          [ Kiểm tra / Tiếp ▶ ] │ action bar 88px
└──────────────────────────────────────────────────────────────────────────────────────┘
* chỉ hiện khi mode cho phép bỏ qua
```

### 3.2. Bố cục Mobile (điện thoại ngang 2400×1080)

```text
┌──────────────────────────────────────────────────────────────────────┐
│[◀] Sửa cầu · Toán 3          ●●●○○ 3/5    ⏳4:12   [⏸]              │ header 56dp (thu gọn tên)
├──────────────────────────────────────────────────────────┬───────────┤
│                                                          │ [💡]      │
│          VÙNG NỘI DUNG                                   │ [🔊]      │ cột công cụ phải
│          (cuộn dọc nếu dài)                              │           │ (ngón cái phải)
│                                                          │ [Kiểm tra]│ nút chính 64dp
│                                                          │           │
├──────────────────────────────────────────────────────────┴───────────┤
│ 🙂 "Gần đúng rồi! Thử nhìn lại phép nhân nhé."   (tự ẩn sau 4 s)      │ phản hồi trượt lên
└──────────────────────────────────────────────────────────────────────┘
```

Tablet ngang: dùng bố cục Web/PC thu tỉ lệ (vùng nội dung rộng tối đa 85% màn), nút chính ở dưới phải. Bàn phím ảo mở lên → vùng nội dung tự cuộn để ô nhập không bị che.

### 3.3. Thành phần

| Thành phần | Mô tả |
|---|---|
| Header | Nút thoát, tên hoạt động (song ngữ theo nội dung game), chỉ báo tiến độ (chấm/thanh theo khối), đồng hồ (dạng theo [LEARNING_EXPERIENCE §8](../02-learning/LEARNING_EXPERIENCE.md#8-ux-học-tập-theo-grade-band)), tạm dừng, cài đặt nhanh (âm lượng, đọc to, cỡ chữ) |
| Vùng nội dung | Scene renderer đăng ký trong registry; nhận render payload, phát tín hiệu `response_ready` |
| Dải phản hồi | NPC + lời nhắn theo [LEARNING_EXPERIENCE §4.1](../02-learning/LEARNING_EXPERIENCE.md#41-cấu-trúc-phản-hồi); sau khi chấm hiển thị **phản hồi theo phương án em đã chọn** (§4.8) và giải thích; nút **Gợi ý** nhiều cấp (§4.7), đọc to |
| Action bar | Nút chính một hành động duy nhất tại một thời điểm (Kiểm tra → Tiếp → Hoàn thành) |
| Hộp xác nhận thoát | "Em muốn tạm dừng? Tiến độ được giữ lại." — Tiếp tục / Tạm dừng |

### 3.3a. Khung làm bài như một trò chơi (F097) [Confirmed — owner "chốt hết", 2026-11-26]

| Phần | Hiển thị |
|---|---|
| Nền | Nền trời S01 (`SkyBackdrop`), bảng bo tròn (`ActivityBoard`) cách mép `component.activity_board.inset` — không còn khung biểu mẫu sát mép |
| Header | Trái: "Thoát" (icon cửa + chữ). Giữa: tên hoạt động. Phải: **đường tiến độ** (`ProgressTrail`): câu đã qua = ngôi sao đặc, câu hiện tại = vòng lớn, câu còn lại = chấm rỗng (hình khác nhau, không chỉ màu); > 15 câu = thanh bo tròn có ngôi sao ở vị trí hiện tại; bài 1 câu không vẽ đường; luôn kèm "n/N". Đồng hồ theo §3.7 |
| Mây đồng hành | Góc dưới trái: Mây bản nhỏ (`component.coach.size`) + bong bóng lời bên phải. Bong bóng chứa (theo thứ tự): câu động viên khi không có gì khác ("Em làm được mà!", có gợi ý: "… Cần giúp thì bấm Gợi ý nhé."), kết quả chấm (§4.8), nút Gợi ý + gợi ý đã mở (§4.7), lỗi gửi (§3.5). Nét mặt: bình thường ở câu mới, vui (mắt cười) khi đúng, động viên (mày nhướng, cười hiền) khi chưa đúng — không bao giờ buồn/giận |
| Nút | Thoát luôn trên trái; Gợi ý luôn trong bong bóng của Mây (ẩn sau khi chấm, trở lại ở câu sau); nút chính luôn dưới phải, icon theo hành động: ✓ Kiểm tra, → Tiếp/Hoàn thành. Câu "Chọn một đáp án" chỉ là hướng dẫn của câu (không lặp ở thanh dưới) |
| Hộp tạm dừng | Thẻ form có Mây, "Làm tiếp" (→) và "Tạm dừng" (⏸) |
| Bố cục cân (F099) [Confirmed] | Thẻ đáp án của câu chọn một, chọn nhiều, đúng/sai một mệnh đề cao lên chia đều khoảng trống: tối đa `component.answer_tile.grow_max` (1,5×) × cao tối thiểu của khối khi bảng ngang, `grow_max_tall` (4×) khi bảng dọc (cao hơn rộng); khối thẻ của câu ít hàng hơn câu bốn lựa chọn được cao bằng khối của câu bốn lựa chọn (tham chiếu 2 hàng ngang, 4 hàng dọc); không bao giờ thấp hơn cao tối thiểu, cỡ chữ giữ cỡ đề. Phần trống còn lại chia đều trên/dưới khối câu hỏi. Bảng dọc: lựa chọn (≤ 4) và hai thẻ đúng/sai xếp một cột, hàng Mây + bong bóng + nút chính đi liền dưới đáp án, cả cụm căn giữa dưới header. Nội dung cao hơn vùng làm bài: không căn giữa, cuộn như cũ. Bố cục bảng dọc chỉ là dự phòng vô hại: game chỉ chơi ngang và cửa sổ dọc bị màn "Xoay ngang" che (F113, [STUDENT_GAME_UX §2](STUDENT_GAME_UX.md#2-nền-tảng-và-hướng-màn-hình)). Kiểm (cửa sổ ngang): không dải trống dọc nào trong bảng cao hơn 25% khung nhìn ([DESIGN_SYSTEM §9](DESIGN_SYSTEM.md#9-đảm-bảo-chất-lượng)) |
| Mini-game trên điện thoại (F073 phone fix, review 2026-12-06) | Ở canvas `compact` (740×360, 844×390) câu hỏi của mini-game luôn hiện **ít nhất hai hàng thẻ trọn vẹn**: thẻ đề `QuestionCardCompact` (nửa khoảng cách khối trên/dưới đề), các hàng của câu (đề, hướng dẫn, đáp án) `AnswerBoxCompact`; "Xong" đứng ở góc dưới phải **bên cạnh** sân chơi thay vì một hàng riêng bên dưới; khi còn thẻ phía dưới, nút "Xem thêm" (mũi tên xuống, ngay trên "Xong", cao bằng vùng chạm của khối) cuộn sân chơi một trang và tự ẩn khi đã thấy hết. Câu không vừa sân chơi ở cửa sổ lớn (khi nhúng trong activity player) cũng chuyển sang dạng gọn trước khi cuộn. Thanh HUD (`HudBox`): "1/1", điểm, đồng hồ cách nhau trọn khoảng cách khối, không chữ nào bị cắt. Nhúng trong activity player (bước quest, bài giao): không vẽ khung thứ hai (`BarePanel`), không lặp tên trò chơi (header đã có), hàng Mây ẩn khi Mây không có lời nào (hết giờ, mất mạng vẫn hiện); đồng hồ duy nhất là header của ActivityHost — `g1_3` = "Có tính giờ" + thanh cát như HUD MiniGameHost ([MINIGAME_ENGINE §5](../08-game-client/MINIGAME_ENGINE.md#5-vòng-đời)). Kiểm: `test_minigame_phone_layout.gd`, ma trận khối `test_grade_band_matrix.gd` |
| Câu hỏi thường trên điện thoại (review 2026-12-07) | Cùng cách của mini-game cho câu hỏi trong activity player (`quiz`, `interactive_exercise`): ở canvas `compact` câu hỏi dùng `QuestionCardCompact` + mọi hộp hàng của câu (đề, hướng dẫn, đáp án, hai cột nối, danh sách sắp xếp) `AnswerBoxCompact`; thẻ đáp án **giữ chiều cao của khối** (vùng chạm). Câu nối và câu sắp xếp hiện **ít nhất hai hàng thẻ trọn vẹn** ở 740×360 / 844×390 với mọi khối; khi còn thẻ phía dưới, "Xem thêm" (mũi tên xuống, cao bằng vùng chạm) đứng ở cột bên phải câu hỏi, cuộn một trang và tự ẩn khi đã thấy thẻ cuối. Câu không vừa bảng ở cửa sổ lớn cũng chuyển dạng gọn trước khi cuộn. Khi bong bóng của Mây trống (không lời, không "Gợi ý"), Mây cao bằng nút "Kiểm tra" để hàng dưới nhường chỗ cho thẻ. Câu chọn nhiều: mọi đáp án hiện trọn. Kiểm: `test_question_phone_layout.gd` |
| Điện thoại — `compact` (F125) [Confirmed] | Canvas logic cao 540 ([STUDENT_GAME_UX §2](STUDENT_GAME_UX.md#2-nền-tảng-và-hướng-màn-hình)): câu chọn một / chọn nhiều có ≤ 4 đáp án xếp **một hàng** (`UiBuild.answer_columns`) để mọi đáp án hiện không cần cuộn, 5–6 đáp án **hai hàng ba thẻ** (không còn một cột sáu thẻ). **Đáp án dài (chữ + công thức, review 2026-12-08)** [Confirmed — owner "chốt hết", 2026-12-08]: hàng một vẫn giữ; thẻ có chữ không vừa phần chia đều trên một dòng ("Lấy 6 bốn lần: 6 × 4") được rộng bằng chữ của nó, các thẻ khác chia phần còn lại; hàng không đủ chỗ cho mọi thẻ một dòng thì bề rộng được san đều (cắt bớt ở thẻ muốn rộng nhất trước, không bao giờ hẹp hơn từ/công thức rộng nhất của thẻ hay cao tối thiểu của khối) và chữ xuống dòng — thẻ cao lên theo chữ, không bị cắt, không từ nào bị bẻ giữa dòng. **Tối đa hai dòng chữ một thẻ (review lần 2, 2026-12-08)** [Confirmed — owner "chốt hết", 2026-12-08]: bề rộng san đều không bao giờ hẹp hơn bề rộng mà chữ của thẻ nằm gọn trong hai dòng (công thức dính dấu câu tính là một khối không bẻ); hàng một (1×4) cần hơn hai dòng ở một thẻ nào đó thì thành **lưới 2×2**. Trên canvas compact, câu ≤ 4 đáp án phải hiện **cả lưới đáp án** (mọi hàng) phía trên thanh dưới, **không cần cuộn hay "Xem thêm"**: phần cao lấy lại từ thẻ đề (`QuestionCardCompact`, lề dọc nửa khoảng cách khối), dòng hướng dẫn (bỏ khi cần) và khoảng cách giữa các thẻ (biến thể Theme `AnswerGridCompact` = nửa khoảng cách khối, mọi lưới thẻ của câu dạng gọn); khi đặt lưới, cột "Xem thêm" không giữ bề rộng của nó nếu câu vừa bảng trên cả hàng (ước lượng chiều cao theo số dòng chữ ở bề rộng cả hàng — nếu không, cột "Xem thêm" làm thẻ hẹp, chữ thêm dòng và câu kẹt ở trạng thái cao hơn bảng; 640×360 lớp 1–3/4–5 nay hiện trọn 2×2 một dòng chữ). Thẻ chỉ một công thức nhường bề rộng trước: công thức vẽ to (§4.4) về cỡ chữ thường để thẻ có chữ được một dòng. Chiều cao tăng thêm của bố cục cân (F099) tính từ chiều cao chữ đã xuống dòng, nên khối thẻ không tự đẩy mình xuống dưới mép bảng; câu chọn một vẫn cao hơn bảng (chữ lớp 1–3 + đáp án dài trên máy nhỏ) thì bỏ dòng hướng dẫn "Chọn một đáp án" để nhường chỗ cho thẻ; chỉ nội dung dài hơn mọi cách trên (không xảy ra với ≤ 4 đáp án ở các cỡ đã kiểm) mới còn "Xem thêm". Kiểm ở 844×390, 740×360 và điện thoại nhỏ nhất 640×360 (máy 360×640 cầm ngang), mọi khối: không thẻ nào quá hai dòng chữ, mọi thẻ nằm trọn trong bảng, không cuộn, không "Xem thêm" — `test_choice_phone_row.gd`. Bong bóng của Mây bỏ câu cổ vũ chung ("Em làm được mà!…"), giữ Mây + "Gợi ý" và mọi lời chấm/gợi ý/"chạm lần nữa"; màn kết quả cuộn phần nội dung, nút "Về nhiệm vụ" ghim dưới. Chữ không bao giờ thu nhỏ dưới token khối. |
| Nội dung thật trên điện thoại (chạy thật 2026-12-08, lượt 3) [Confirmed — owner "chốt hết", 2026-12-08] | Các lỗi chỉ nội dung thật lộ ra (câu `devseed-pl-i1`, cân `devseed-pl-t7`): (1) **Bề rộng đo từ cửa sổ**: hàng câu hỏi của trình phát lấy bề rộng mà bảng cho (đo từ cửa sổ xuống qua lề các khung), không bao giờ đọc lại bề rộng mà nội dung đã nới — một câu rộng hơn bảng không còn đẩy cả trình phát ("Thoát", đề, "Hoàn thành") ra ngoài cửa sổ. (2) **Đề hai câu có công thức + ≤ 4 thẻ** ở câu chọn một trên canvas `compact`: đề đọc ở cỡ chữ thân của khối (`StemLabelPhone`, font heading — như đề trên cân ở 640×360), thẻ đề và khoảng cách dạng gọn, nên đề + mọi thẻ vừa bảng không "Xem thêm", câu đầu không để một chữ cuối rơi xuống dòng riêng. Đề vẫn dài hơn chỗ còn lại phía trên thẻ (sau khi bỏ dòng hướng dẫn) thì **thẻ đề tự cuộn** trong khung của nó (cao ít nhất một vùng chạm; đề thật hai câu với 4 thẻ cỡ lớp 1–5 ở 640×360 rơi vào trường hợp này) — **thẻ đáp án luôn trọn vẹn, không bao giờ cuộn đáp án**. (3) **Sau khi chấm** (bong bóng của Mây có kết luận, phản hồi theo phương án, giải thích): dòng hướng dẫn ẩn (không còn gì để chạm) và **trên canvas `compact` thẻ đề thu lại trọn** — quyết định một lần theo cửa sổ + trạng thái đã chấm, không theo kích thước đo được (review ảnh 2026-12-08, v4: đề cuộn dở để lại nửa dòng chữ sát nhãn kết luận) — không bao giờ còn một dòng đề hiện dở; ở cửa sổ lớn hơn thẻ đề vẫn giữ, trừ khi đã chấm mà câu hỏi (sau khi thu gọn) vẫn cao hơn bảng — khi đó thẻ đề thu lại một lần, một chiều (không hiện lại cho câu đó), để **mọi thẻ đáp án đứng trọn trong bảng ở mọi cửa sổ**, không thẻ nào bị cắt mép sau nút "Xem thêm" (review ảnh 2026-12-10, v5: thẻ thứ ba bị cắt ở 1280×720 lớp 1–3); nhãn "Đáp án đúng" / "Chưa đúng, không sao!" có chỗ riêng phía trên lưới thẻ và giữa các hàng thẻ, không đè chữ nào. Bong bóng vẫn để lại cho bảng ít hơn chiều cao của thẻ em đã chọn và thẻ đáp án đúng (khi server gửi) thì **phần giải thích tự cuộn trong chỗ của nó** (luôn thấy ít nhất một dòng), thẻ đề dài tự cuộn trong khung của nó như trên, và bảng cuộn tới hai thẻ đó — bong bóng không bao giờ che hai thẻ đó; cửa sổ lớn giữ nguyên giải thích. Chọn cách này (không ẩn đề, không vẽ lại thẻ thu nhỏ trong bong bóng) vì đơn giản và an toàn nhất: đề vẫn đọc được: thẻ thật vẫn mang nhãn "Chưa đúng, không sao!" / "Đáp án đúng" (§4.1b). (4) Bong bóng có chữ (gợi ý đã mở, kết luận, lỗi) trải hết hàng cạnh Mây và không hẹp hơn `component.speech_bubble.min_width` (280); chỉ bong bóng chỉ có nút "Gợi ý" mới ôm nút. Kiểm: `test_inline_math_phone_fit.gd` (4 cửa sổ × 4 khối, 3 và 4 đáp án), `test_balance_board_layout.gd::test_graded_balance_keeps_the_player_inside_the_window` |

### 3.4. Dữ liệu & API

| Hành động | API |
|---|---|
| Bắt đầu / resume | `POST /learning/activities/{activity_id}/attempts` (Idempotency-Key; gọi lại khi đã có attempt `in_progress` → trả attempt cũ) |
| Trạng thái, thời gian còn lại | `GET /learning/activity-attempts/{attempt_id}` (`server_time`, `deadline_at`) |
| Gửi phản hồi | `POST /learning/activity-attempts/{attempt_id}/responses` (kết quả chấm kèm `feedback` của phương án khi FeedbackTiming = `immediate`) |
| Xin gợi ý cấp tiếp theo | `POST /learning/activity-attempts/{attempt_id}/items/{position}/hints:next` (§4.7) |
| Tiến độ (video, mô phỏng) | `POST /learning/activity-attempts/{attempt_id}/progress` |
| Nộp | `POST /learning/activity-attempts/{attempt_id}:submit` (Idempotency-Key) |
| Xem lại sau nộp | `GET /learning/activity-attempts/{attempt_id}/review` |

### 3.5. Trạng thái

| Trạng thái | Hiển thị |
|---|---|
| Đang tải | Khung giữ nguyên header, vùng nội dung skeleton + NPC "Đang chuẩn bị…"; > 8 s hiện nút Thử lại |
| Lỗi tải nội dung | `ui.activity_player.error_load` + Thử lại / Quay lại; không mất tiến độ |
| Mất mạng | Banner vàng "Mất kết nối — câu trả lời sẽ được gửi khi có mạng"; nút Kiểm tra chuyển sang chờ; resume tự động khi có mạng (trong resume window) |
| Hết giờ (mode có deadline) | Khóa nhập, thông báo "Hết giờ rồi! Bài đã được nộp." → Kết quả |
| Câu đã hết lượt trả lời (chạy thật 2026-12-08) [Confirmed — owner "chốt hết", 2026-12-08] | Server từ chối lần trả lời thêm (`409 ANSWER_LIMIT_REACHED`, luyện tập giới hạn số lần trả lời một câu): bong bóng của Mây nói lời riêng `ui.error.ANSWER_LIMIT_REACHED` ("Câu này em đã trả lời đủ lượt rồi. Mình đi tiếp nhé!") — không phải lỗi chung "Có lỗi xảy ra…", không "Gửi lại"; câu khóa, nút chính thành "Tiếp" / "Hoàn thành"; lời này đi cùng câu đó (câu sau không còn). Kiểm: `test_activity_host.gd::test_answer_limit_reached_says_so_and_moves_on` |
| Đã nộp, kết quả công bố sau | (bài giao/đề có `result_release` ≠ `immediate`) "Bài đã nộp! Kết quả sẽ có khi nhà trường công bố" + phần thưởng hoàn thành (nếu có) → quay lại game. Attempt không mang `result_release` mà review trả 200 **không điểm, không câu nào** (server giữ kết quả) cũng là trạng thái này — không bao giờ hiện "Kết quả học tập" rỗng |
| Trò chơi nhỏ không có cho em | (`startMiniGame` → 404: chưa giao cho tenant/khối, đã gỡ — [MINIGAME_ENGINE §5](../08-game-client/MINIGAME_ENGINE.md)) "Trò chơi này chưa mở cho em. Em quay lại sau nhé!" + chỉ nút "Quay lại" (có focus); không "Thử lại" (hỏi lại vẫn 404), ẩn thanh điểm/"Thoát" vì chưa chơi |
| Hoạt động chưa hỗ trợ trên client | (renderer không có) "Cần cập nhật game để làm hoạt động này" + nút cập nhật |
| Thành công | Hiệu ứng ngắn → §10 hoặc quay lại cảnh game |

### 3.6. Tương tác & phản hồi

- Phím tắt PC: `Enter` = nút chính, `Esc` = mở hộp thoát, `H` = gợi ý cấp tiếp theo, `R` = đọc to, `1–6` = chọn đáp án (§4) — hành xử **đúng như chạm** thẻ số đó, kể cả khi chạm là trả lời (§4.1b), `Tab` duyệt phần tử; focus bàn phím luôn thấy (vòng focus của Theme).
- Mobile: nút chính luôn ở vùng ngón cái phải; vuốt xuống trên header không đóng màn (tránh thoát nhầm).
- Phản hồi đúng/sai, số lượt thử, gợi ý theo [LEARNING_EXPERIENCE §4](../02-learning/LEARNING_EXPERIENCE.md#4-phản-hồi-đúngsai-thân-thiện) và [ACTIVITY_ENGINE §8](../02-learning/ACTIVITY_ENGINE.md#8-phản-hồi-trong-game). Không bao giờ hiện đáp án, giải thích hay phản hồi theo phương án trước thời điểm FeedbackTiming cho phép (`after_submit`, `after_close`, `never` với bài giao và đề — [ACTIVITY_ENGINE](../02-learning/ACTIVITY_ENGINE.md)). Nút "Gợi ý" chỉ hiện khi attempt có FeedbackTiming `immediate` (hoặc không mang trường này — server vẫn quyết bằng `403 HINTS_NOT_ALLOWED`) và mode ngoài exam/diagnostic/competition, đúng quy tắc server ([ACTIVITY_ENGINE §8.3](../02-learning/ACTIVITY_ENGINE.md)).

### 3.7. Khác biệt grade band

| | `g1_3` | `g4_5` | `g6_7`, `g8_9` |
|---|---|---|---|
| Tiến độ | Chấm tròn to + nhân vật nhỏ chạy theo | Thanh + số câu | Số câu "3/10" |
| Đồng hồ | Ẩn hoặc "cát chảy" | Thanh thời gian | Phút / phút:giây |
| Đọc to / lồng tiếng | Lồng tiếng đề bài tự phát + phụ đề (§7) | Tùy chọn | Tùy chọn |
| Nút | ≥ 64 dp, có icon + chữ | ≥ 48 dp | ≥ 48 dp |

### 3.8. Trợ năng & an toàn

- Đọc to đề và lựa chọn (lồng tiếng ghi sẵn, TTS khi thiếu) cho lớp 1–3 (§7); điều chỉnh cỡ chữ +20%; chế độ tương phản cao; không dùng chỉ màu để báo đúng/sai (kèm icon và chữ).
- Không hiển thị tên thật hay điểm của học sinh khác trong màn học tập.

## 4. Exercise / question player

**Mục đích.** Renderer cho câu hỏi từ Question Bank (quiz, bài tập tương tác, question set, ôn câu sai, câu chèn video, câu trong boss/challenge). Template chung cho 11 dạng ([QUESTION_BANK](../02-learning/QUESTION_BANK.md)), skin theo grade band.

**Điểm vào / ra.** Bên trong khung §3 (hoặc khung trận/boss); ra khi trả lời xong câu cuối.

### 4.1. Bố cục Web/PC — câu chọn đáp án (single/multiple choice, đúng/sai, câu hình ảnh)

```text
┌──────────────────────────── vùng nội dung (≤ 1280px) ───────────────────────────────┐
│  Câu 3                                                         [🔊]                   │
│  Bạn Nam có 3 túi, mỗi túi 6 quả cam. Nam có tất cả bao nhiêu quả?                   │
│  ┌──────────── hình minh họa (tùy chọn, ≤ 40% chiều cao) ─────────────┐               │
│  └─────────────────────────────────────────────────────────────────────┘               │
│  ┌──────────────────────┐  ┌──────────────────────┐                                   │
│  │ (1)  9 quả           │  │ (2)  18 quả          │   lưới 2×2 (≤ 4 lựa chọn)         │
│  └──────────────────────┘  └──────────────────────┘   hoặc 1 cột (lựa chọn dài,      │
│  ┌──────────────────────┐  ┌──────────────────────┐    có công thức)                  │
│  │ (3)  12 quả          │  │ (4)  3 + 6           │                                   │
│  └──────────────────────┘  └──────────────────────┘                                   │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

### 4.2. Bố cục Mobile — câu chọn đáp án

```text
┌────────────── vùng nội dung ──────────────────┬───────────┐
│ Câu 3                                   [🔊]  │ [💡]      │
│ Bạn Nam có 3 túi, mỗi túi 6 quả cam…          │ [🔊]      │
│ [hình nhỏ – chạm để phóng to]                 │           │
│ ┌──────────────┐ ┌──────────────┐             │           │
│ │  9 quả       │ │  18 quả      │  thẻ ≥ 64dp │ [Kiểm tra]│
│ └──────────────┘ └──────────────┘             │           │
│ ┌──────────────┐ ┌──────────────┐             │           │
│ │  12 quả      │ │  3 + 6       │             │           │
│ └──────────────┘ └──────────────┘             │           │
└───────────────────────────────────────────────┴───────────┘
```

Đề dài vượt nửa chiều cao: đề thu gọn còn 3 dòng + "Xem đầy đủ" mở overlay; lựa chọn luôn hiển thị không cần cuộn.

### 4.1a. Thẻ câu hỏi và thẻ đáp án (F097) [Confirmed — owner "chốt hết", 2026-11-26]

- **Thẻ câu hỏi** (`QuestionCard`): thẻ trắng bo tròn có bóng mềm; đề bài bằng `StemLabel` (Baloo 2, cỡ đề bài của khối `density.<band>.font.stem`, theo [LEARNING_EXPERIENCE §8](../02-learning/LEARNING_EXPERIENCE.md#8-ux-học-tập-theo-grade-band)); nút "Đọc to" (icon loa + chữ) ở góc phải khi câu có bản ghi lồng tiếng. Hướng dẫn thao tác của dạng câu ("Chọn một đáp án", "Kéo hoặc chạm thẻ…") là `InstructionLabel` ngay dưới thẻ.
- **Thẻ đáp án** (`AnswerTile1…6`): mọi lựa chọn chọn một/nhiều, đúng/sai, cột trái ghép cặp, thẻ sắp xếp, thẻ kéo thả, nhãn ảnh. Sáu bộ màu luân phiên (F099: xanh dương, mận, hồng, xanh biển, tím, chàm — **không xanh lá, không cam** để không thẻ chưa chọn nào trông như thẻ đúng/chưa đúng; sắc độ mỗi màu nhấn cách màu trạng thái ≥ 30°): nền nhạt, viền màu nhấn, viền đáy dày (khối "kẹo", ADR-0103); **huy hiệu số** bên trái = phím `1–6` (sắp xếp: số thứ tự hiện tại); chữ đậm cỡ đề bài của khối; cao tối thiểu `density.<band>.answer.min_height` (88/80/72/64 px — luôn ≥ vùng chạm của khối). **Đang chọn** = nền màu nhấn, chữ trắng **và** huy hiệu thành dấu ✓ (hình, không chỉ màu). Sau khi chấm, thẻ không bị làm xám: thẻ đã chọn giữ dáng "đã chọn", chỉ không nhận chạm/nhấp/focus. Khi có trạng thái đúng/chưa đúng (§4.1b) mọi thẻ không phải thẻ đã chọn và không phải thẻ "Đáp án đúng" về **thẻ nghỉ** `AnswerTileRest` (F099): nền trắng, viền xám xanh nhạt, chữ màu chữ chính, giữ huy hiệu số trên đĩa mực — trung tính, không mờ, không "xám thất bại".
- **Vùng thả / cột phải ghép cặp** (`DropZone`): thẻ trắng bo tròn viền xanh nhạt, cùng cỡ chữ; hiện thẻ đã thả. Sắp xếp: nút "Lên/Xuống" có icon mũi tên kèm chữ. Nhập số: phím lớn viền (cao bằng thẻ đáp án). Khoảng cách giữa thẻ = khoảng cách cơ sở của khối (`AnswerGrid`, `AnswerBox`, `AnswerFlow`).

### 4.1b. Chạm là trả lời (F098) [Confirmed — owner duyệt 2026-11-26]

Quy tắc tương tác; **thời điểm** được hiện phản hồi vẫn do [ACTIVITY_ENGINE §8.1](../02-learning/ACTIVITY_ENGINE.md#81-feedbacktiming-và-resultrelease) sở hữu (không đổi).

| Hạng mục | Hành vi |
|---|---|
| Áp dụng khi | Câu **chọn một** (`single_choice`) hoặc **đúng/sai một mệnh đề** (`true_false` không có `statements[]`) **và** attempt có `feedback_timing = immediate`, `mode ∉ {exam, diagnostic, competition}`, `result_release` rỗng hoặc `immediate` (giá trị server trả trong `Attempt`). Thực tế: practice, quest, challenge, minigame, retry_wrong, bài giao `immediate`. Renderer từng câu của `quiz`/`interactive_exercise`; câu chèn video/bài nghe/mô phỏng, mini-game F073 và đề thi giữ luồng riêng |
| Một chạm (mặc định) | Chạm thẻ (hoặc phím `1–6`) gửi ngay `POST …/responses` — không có bước "Kiểm tra"; dòng hướng dẫn của câu là "Chạm vào đáp án em chọn"; nút chính ẩn khi đang trả lời |
| Đang chấm | Mọi thẻ khóa (không nhận chạm/phím/focus); thẻ vừa chạm có nhãn **"Đang chấm…"** + huy hiệu ba chấm; không gửi hai lần; mất mạng → câu trả lời vào hàng đợi, gửi lại **cùng `Idempotency-Key`**, thẻ giữ "Đang chấm…" + banner mất kết nối (§3.5) |
| Có kết quả | (F099) Mọi thẻ khác về thẻ nghỉ trung tính (§4.1a) — chỉ thẻ vừa chạm và thẻ "Đáp án đúng" mang màu trạng thái. Thẻ vừa chạm: **đúng** = nền xanh lá nhạt, viền xanh dày, huy hiệu ✓, nhãn "Đúng rồi!"; **chưa đúng** = nền cam ấm nhạt (không đỏ), huy hiệu ✗ mềm, nhãn "Chưa đúng, không sao!". Khi server gửi `correct_response` (chính sách cho phép) thẻ đó có nhãn **"Đáp án đúng"** + ✓; không gửi thì không đánh dấu thẻ nào khác. `is_correct` rỗng → không trạng thái đúng/sai (chỉ "Đã lưu câu trả lời."). Bong bóng của Mây hiện bảng kết quả + phản hồi theo phương án + giải thích (§4.8); nét mặt Mây vui/động viên; nút chính "Tiếp"/"Hoàn thành" |
| Bị từ chối (4xx) | Thẻ mở khóa, giữ lựa chọn, lỗi trong bong bóng (§3.5); nút chính **"Gửi lại"** (↻); chạm lại thẻ đang chọn cũng gửi lại |
| Chạm hai lần để chắc chắn (tùy chọn) | Theo khối, cấu hình client `tap_confirm_bands` ([CONFIG_DEFAULTS §13](../00-overview/CONFIG_DEFAULTS.md#13-học-tập); mặc định rỗng = một chạm ở mọi khối; không có chính sách backend). Khối bật: chạm 1 chọn thẻ (✓) + Mây "Chạm lần nữa để chắc chắn nhé!", hướng dẫn "Chạm hai lần vào đáp án em chọn"; chạm lại đúng thẻ đó (hoặc phím số đó, hoặc nút chính) mới gửi; chạm thẻ khác chỉ đổi lựa chọn |
| Không đổi | `exam`, `diagnostic`, `competition`, mọi attempt `feedback_timing ≠ immediate` hoặc `result_release ∉ {rỗng, immediate}`, và dạng nhiều bước (chọn nhiều, sắp xếp, kéo thả, điền khuyết, nhập số, ghép cặp, đúng/sai nhiều mệnh đề, câu hình ảnh, trả lời ngắn, tương tác): chạm chỉ chọn, nút "Kiểm tra" như §4.5 |
| Trợ năng | Trạng thái thẻ luôn có hình (huy hiệu ✓/✗/ba chấm) **và** chữ (nhãn ghim trên mép thẻ), không chỉ màu; nhãn dùng cỡ chữ nhỏ nhất của khối `density.<band>.font.small` |

### 4.3. Bố cục theo nhóm dạng câu hỏi

| Nhóm | Web/PC | Mobile | Nhập liệu |
|---|---|---|---|
| Chọn một / nhiều, đúng/sai, câu hình ảnh (chọn trên ảnh) | §4.1; nhiều đáp án có checkbox + nhãn "Chọn tất cả đáp án đúng"; đúng/sai là 2 nút lớn | §4.2; đúng/sai 2 nút chiếm toàn chiều rộng | Chuột/phím `1–6`; chạm |
| Điền khuyết (từ/số) | Câu văn với ô trống inline; ô đang chọn được tô viền | Câu văn ở trên, ô nhập ở dưới cùng + bàn phím; điền lần lượt từng ô | Bàn phím; mobile dùng bàn phím hệ thống (chữ) hoặc bàn phím số tùy biến (số) |
| Nhập số | Ô nhập lớn + đơn vị bên phải; bàn phím số tùy biến hiện ở dưới ô (có `,` thập phân, `−`, xóa) — hai hàng ngang theo thứ tự đọc `1 … 9 0` rồi dấu và Xóa, phím cao bằng thẻ đáp án của khối, nên vừa bảng 720/750 px mà không phải cuộn (F098) | Bàn phím số tùy biến chiếm nửa phải màn, đề bên trái | Bàn phím số tùy biến (không mở bàn phím hệ thống) |
| Ghép cặp | Hai cột thẻ; kéo thẻ trái sang phải hoặc chạm trái rồi chạm phải; nối bằng đường màu | Hai cột hẹp; chỉ chạm-chạm (kéo dễ nhầm trên màn nhỏ) | Chuột kéo / chạm |
| Sắp xếp | Danh sách thẻ dọc có tay nắm kéo; phím `↑ ↓` di chuyển thẻ đang chọn | Thẻ dọc; giữ để kéo; nút ▲▼ trên thẻ cho lớp 1–3 | Kéo / nút |
| Kéo thả (vào vùng/nhãn ảnh) | Ảnh hoặc sơ đồ ở giữa, khay thẻ ở dưới; vùng thả sáng lên khi kéo gần | Ảnh bên trái (phóng to được), khay thẻ cột phải | Kéo; mobile có "chạm thẻ → chạm vùng" thay thế |
| Trả lời ngắn (`short_answer`) | Một ô nhập một dòng, đếm ký tự theo giới hạn của câu; chấm tự động theo đáp án chấp nhận | Ô nhập ở dưới cùng + bàn phím hệ thống; đề ở trên | Bàn phím |
| Tương tác (widget riêng) | Widget đầy đủ trong vùng nội dung. `balance_scale` (F063): cân bên trái (đĩa trái giữ quả cân cố định màu xám, tên đĩa dưới mỗi đĩa), khay "Quả cân của em" bên phải (quả cân màu theo bộ màu thẻ đáp án, cao bằng thẻ đáp án của khối); chạm quả cân → lên đĩa phải, chạm lại (trên đĩa hoặc ô viền trong khay) → lấy xuống; "Còn N lượt", hết lượt thì quả cân đứng yên; cân nghiêng về đĩa nặng hơn kèm chữ "Đĩa trái/phải đang nặng hơn" / "Hai đĩa nặng bằng nhau" đứng **ngay trên hình cân** (hình + chữ, không chỉ màu; tắt chuyển động thì cân đổi tư thế ngay), không có đúng/sai trước khi server chấm. Cân vừa bảng trước khi phải cuộn (F099): quả cân (khay và đĩa) nhỏ dần từ cao thẻ đáp án tới vùng chạm của khối, rồi bỏ tên đĩa và tiêu đề khay, rồi rút ngắn đòn cân; chiều cao hình tính cho đĩa phải đầy mọi quả cân nên không nhảy khi em đặt cân. Dòng trạng thái luôn thấy không cần cuộn ở 1280×720, 844×390, 740×360, 640×360; ở 1280×720 cả cân vừa bảng mọi khối [Proposed] | Widget cùng logic; khung compact (F125) bỏ tiêu đề khay và tên đĩa. **Bố cục bên (review 2026-12-08)** [Confirmed — owner "chốt hết", 2026-12-08]: trên canvas compact thẻ câu hỏi + dòng hướng dẫn đứng thành cột bên trái, **cả cân** (dòng trạng thái, hai đĩa, khay, "Còn N lượt") bên phải từ mép trên bảng — không cần cuộn hay "Xem thêm"; đề trong cột hẹp dùng `StemLabelCompact` (font heading, cỡ giữa cỡ chữ thân và cỡ đề của khối); hình cân rộng vừa đĩa phải chứa mọi quả cân của khay trong hai hàng, khay bên cạnh có ít cột nhất vừa chiều cao; quả cân nhỏ dần từ cao thẻ đáp án tới vùng chạm compact (không bao giờ nhỏ hơn); đề quá dài cho cột thì dòng hướng dẫn nhường chỗ. Cột thẻ câu hỏi không bao giờ hẹp hơn `component.question_card.side_min_width` (280). **Bảng hẹp hơn — cân dưới thẻ (review lần 2, 2026-12-08)** [Confirmed — owner "chốt hết", 2026-12-08]: ở điện thoại nhỏ nhất 640×360 (khối 1–3, 4–5) **cả cân vẫn thấy không cần cuộn**: thẻ đề rộng hết hàng ở trên (đề `StemLabelPhone` — font heading, cỡ chữ thân của khối, tối đa hai dòng; bỏ dòng hướng dẫn), bên dưới là hình cân (dòng trạng thái ngay trên) thu theo chiều cao còn lại và khay quả cân thành lưới gọn bên phải hình (`AnswerFlowCompact`, nửa khoảng cách khối, ít cột nhất vừa chiều cao), "Còn N lượt" dưới khay. Quả cân trong khay giữ vùng chạm compact (không bao giờ nhỏ hơn); phần thu nhỏ là hình: đĩa rộng hơn (một hàng quả cân trên đĩa), đòn ngắn lại, rồi quả cân **vẽ trên đĩa** nhỏ dần nhưng không nhỏ hơn cỡ còn in số bằng cỡ chữ nhỏ nhất của khối (`WeightBlock.side_for_number`) — khi nhỏ hơn vùng chạm thì quả cân trên đĩa chỉ để nhìn (không nhận chạm), em lấy xuống bằng ô có dấu tích trong khay (lớp 1–3: quả cân trên đĩa 62 so với vùng chạm 64). **Sau khi chấm (chạy thật 2026-12-08)** [Confirmed — owner "chốt hết", 2026-12-08]: khay cạnh hình cân luôn là **lưới** (tối đa nửa số quả cân một hàng, không rộng hơn phần hàng còn lại khi hình ở cỡ nhỏ nhất) ở mọi trạng thái — trước/sau khi chấm, khi bong bóng giải thích chiếm chiều cao; không lưới nào vừa chiều cao thì câu cuộn xuống, cân không bao giờ rộng hơn hàng (trước đây khay thành một hàng năm quả cân và cả trình phát trượt ngang ra ngoài cửa sổ 640×360). **Khi đã chấm** (review ảnh 2026-12-08, v4) khay không nhận chạm nữa nên **thu lại** ở mọi cửa sổ, dòng hướng dẫn ẩn, và trên canvas `compact` thẻ đề thu lại (quyết định một lần theo cửa sổ + trạng thái đã chấm, không theo kích thước đo được): hình cân thăng bằng — đòn và hai đĩa, phần thưởng của em — đứng trọn trong bảng phía trên bong bóng của Mây, không quả cân hay dòng chữ nào bị cắt nửa. Kiểm: `test_balance_board_layout.gd` (cả cân + khay + "Còn N lượt" + thẻ đề trong bảng không cuộn ở mọi cửa sổ và mọi khối; ở 640×360: đề ≤ 2 dòng, khay bên phải hình, quả cân trong khay ≥ vùng chạm) | Theo widget; `balance_scale`: chạm (mọi thiết bị) |

### 4.4. Công thức

- Đề, lựa chọn, gợi ý, giải thích có công thức → SVG inline trong `RichTextLabel`, cao theo dòng, tô màu theo Theme game ([ADR-0055](../adr/ADR-0055-cong-thuc-toan-vat-ly-hoa-hoc-mathjax-4-hien-thi-mathlive-nh.md)); công thức block căn giữa — cả công thức `[[math-block:…]]` trong phản hồi, giải thích, gợi ý (dòng riêng, giữa bong bóng; chạy thật 2026-12-08) [Confirmed — owner "chốt hết", 2026-12-08] — cho chạm để phóng to trên mobile. Nét công thức đậm như chữ game (`component.math.stroke`); khối công thức cỡ và màu như đoạn quanh nó (ví dụ bước của overlay ví dụ mẫu). Thẻ đáp án mà cả đáp án là **một công thức** chỉ hiện công thức, vẽ to `component.answer_tile.formula_scale` × cỡ chữ thẻ (không nhỏ hơn chữ đáp án của khối), **không** kèm chữ đọc ("4 nhân 6") bên cạnh — chữ đọc là tên trợ năng và lời đọc to của thẻ; công thức giữa chữ giữ cỡ chữ [Proposed].
- Học sinh **không nhập** công thức: dạng trả lời dùng được ở [QUESTION_BANK §3.6.1](../02-learning/QUESTION_BANK.md#361-câu-hỏi-có-công-thức-adr-0055).
- Speech text của công thức dùng cho đọc to.

### 4.5. Dữ liệu & API, trạng thái

- Mỗi lần "Kiểm tra" (hoặc mỗi chạm khi chạm là trả lời, §4.1b) → `POST …/responses` `{position, response, client_elapsed_ms}`; phản hồi theo mode. Lượt thử lại theo [LEARNING_EXPERIENCE §4.2](../02-learning/LEARNING_EXPERIENCE.md#42-số-lượt-thử-confirmed).
- Trạng thái riêng: chưa chọn đáp án → nút chính mờ + gợi ý "Chọn một đáp án" (chạm là trả lời: không có nút chính, hướng dẫn "Chạm vào đáp án em chọn"); đang chấm → thẻ khóa + "Đang chấm…" (§4.1b); đã khóa câu (hết lượt) → hiển thị đáp án đúng + giải thích (khi mode cho phép); gửi lỗi → giữ lựa chọn, nút "Gửi lại".

### 4.6. Khác biệt grade band

`g1_3`: tối đa 3–4 lựa chọn có hình, ưu tiên chạm/kéo, không gõ chữ, đề bài có lồng tiếng (§7); `g4_5`: thêm điền khuyết, sắp xếp, nhập số với bàn phím số; `g6_9`: đủ 11 dạng, bàn phím đầy đủ ([LEARNING_EXPERIENCE §8](../02-learning/LEARNING_EXPERIENCE.md#8-ux-học-tập-theo-grade-band)).

### 4.7. Gợi ý nhiều cấp (PED-04)

Nghiệp vụ: `hints[]` trong question version ([QUESTION_BANK](../02-learning/QUESTION_BANK.md)), thứ tự gợi ý → thử lại → lời giải theo [LEARNING_EXPERIENCE §4.1](../02-learning/LEARNING_EXPERIENCE.md#41-cấu-trúc-phản-hồi); ảnh hưởng của gợi ý lên mastery (`hints_used`, trọng số) do [LEARNING_ANALYTICS](../02-learning/LEARNING_ANALYTICS.md) sở hữu.

| Hạng mục | Hành vi |
|---|---|
| Nút | `[💡 Gợi ý]` ở dải phản hồi (PC) hoặc cột công cụ phải (mobile); huy hiệu số cấp còn lại "1/2"; ẩn khi câu không có `hints[]` hoặc mode không cho gợi ý (`exam`, `competition`) |
| Mở gợi ý | Chạm → `POST …/items/{position}/hints:next` → hiện gợi ý cấp kế tiếp trong khung NPC (có công thức SVG, đọc to); gợi ý đã mở giữ lại khi xem tiếp câu đó. Trên điện thoại bong bóng có gợi ý trải hết hàng cạnh Mây, không hẹp hơn `component.speech_bubble.min_width` (chạy thật 2026-12-08, §3.3a "Nội dung thật trên điện thoại") [Confirmed — owner "chốt hết", 2026-12-08] |
| Thông điệp | Trung tính, không phạt: "Mây nhắc em một chút nhé" — không hiển thị "bị trừ điểm"; không cho biết ảnh hưởng mastery |
| Hết cấp | Nút mờ + "Em đã xem hết gợi ý"; lời giải đầy đủ chỉ hiện sau khi hết lượt thử và FeedbackTiming cho phép |
| Lỗi/mất mạng | Giữ câu trả lời đang chọn; toast "Chưa lấy được gợi ý, em thử lại nhé" |

### 4.8. Phản hồi theo phương án sau khi chấm (PED-04)

- Khi server trả kết quả chấm (`ActivityResponseResult.feedback`), dải phản hồi hiển thị lời giải thích **gắn với phương án em đã chọn** (ví dụ chọn "9 quả": "Em đã cộng 3 + 6. Đề hỏi 3 túi, mỗi túi 6 quả, nên cần nhân."), kèm giải thích chung của câu. Payload hiển thị câu hỏi **không** chứa phản hồi theo phương án (R6).
- Thời điểm hiện theo FeedbackTiming: `immediate` ngay sau "Kiểm tra"; `after_submit`/`after_close` trong màn "Xem lại câu sai" (§10); `never` không hiện.
- Câu có ví dụ mẫu (`worked_example`) hiện nút "Xem ví dụ giải từng bước" mở overlay chỉ đọc.
- **Overlay ví dụ mẫu từng bước (F149)** [Proposed]: bấm nút → một lần `getLesson` (không thử lại vòng lặp); overlay mở ví dụ có `id` = `feedback.worked_example_block_id`, không có/không khớp thì ví dụ đầu tiên ([CONTENT_MODEL §9.2](../02-learning/CONTENT_MODEL.md#92-khối-worked_example-confirmed)). Thẻ lớn trên nền mờ (câu hỏi vẫn thấy phía sau): tiêu đề ví dụ, thẻ **"Đề bài"** (chữ đề), thẻ **"Bước 1/N"**; nút chính **"Tiếp"** thêm bước kế tiếp **dưới** các bước đã xem (cộng dồn, cuộn tới bước mới), không có "Quay lại"/tua. Sau bước cuối "Tiếp" ẩn, hiện thẻ bong bóng **"Em thử nghĩ:"** + `self_explain_prompt` (không ô nhập) và "Đóng" thành nút chính; "Đóng" (và `Esc`) luôn có, đóng xong về câu hỏi như cũ; mở lại bắt đầu từ bước 1 (không lưu tiến độ, không gửi gì lên server). Công thức là SVG của `math_ref` tô theo màu chữ (§ công thức, ADR-0055), ảnh/âm thanh chỉ từ URL có chữ ký của `media[]`. `g1_3` (hoặc cài đặt tự đọc): tự đọc đề bài rồi bước 1, mỗi bước mới tự đọc bước đó (bước mới/đóng dừng tiếng cũ); mọi khối có nút "Đọc to" khi phần đang xem có audio; không có file hoặc tắt tiếng → chỉ chữ + icon loa tắt. Bài không có ví dụ → tiêu đề + tóm tắt trong thẻ nhỏ. `getLesson` bị từ chối/lỗi (ví dụ trỏ tài liệu học tập — Câu hỏi mở F149-1) → thẻ nhỏ có Mây động viên + "Ví dụ này chưa xem được. Em quay lại sau nhé!" và "Đóng"; câu hỏi đang làm không bị ảnh hưởng, nút dùng lại được.
- Phản hồi luôn có icon ✓/✗ và chữ, không chỉ dựa vào màu; `g1_3` có lồng tiếng hoặc phụ đề.
- **Dáng phản hồi (F097):** kết quả nằm trong bong bóng của Mây (§3.3a), là bảng nền nhạt có viền: đúng = xanh lá nhạt, icon ✓ trong đĩa xanh, "Đúng rồi! Em giỏi quá!" (`en`: "That's right! Great job!"); chưa đúng = **cam ấm nhạt** (không dùng nền đỏ đậm), icon ✗ mềm trong đĩa cam, "Chưa đúng rồi. Không sao, mình cùng xem lại nhé!" (`en`: "Not quite. That's okay, let's look at it together!"). Không từ "sai rồi", "trừ", "phạt". Phản hồi theo phương án và giải thích ngay dưới, nút "Xem ví dụ giải từng bước" bên cạnh. Mini-game dùng cùng bảng. Trên điện thoại bong bóng không bao giờ che thẻ em đã chọn và thẻ đáp án đúng: phần giải thích tự cuộn trong chỗ của nó khi cần (§3.3a "Nội dung thật trên điện thoại") [Confirmed — owner "chốt hết", 2026-12-08].

## 5. Video player

**Mục đích.** Phát bài học video có chương, phụ đề song ngữ, câu hỏi chèn; tính hoàn thành theo phần đã xem thật ([VIDEO_LEARNING](../02-learning/VIDEO_LEARNING.md)).

**Điểm vào / ra.** Vào từ bước quest "xem bài", bài giao, thư viện khu học tập. Ra khi hoàn thành (§10) hoặc thoát (resume vị trí đã xem).

### 5.1. Bố cục Web/PC

```text
┌──────────────────────────────────────────────────────────────────────────────────────┐
│ [◀ Thoát]  Phân số là gì? · Toán lớp 4                         Đã xem 62%   [⚙]     │
├────────────────────────────────────────────────────────────────┬─────────────────────┤
│                                                                │ Chương              │
│                     KHUNG VIDEO 16:9 (1280×720)                │ ✓ 1. Chia bánh      │
│                                                                │ ▶ 2. Tử và mẫu      │
│        ┌───────── phụ đề (2 dòng, nền mờ) ─────────┐           │ 🔒 3. So sánh       │
│        │ Mẫu số cho biết chia thành mấy phần bằng nhau│         │ (chưa xem: khóa tua)│
│        └──────────────────────────────────────────────┘        │                     │
├────────────────────────────────────────────────────────────────┤ Câu hỏi: ◆ ◆ ◇     │
│ [▶/⏸] [⟲10s]  ━━━━━━━━━●━━━━━━━━━━◆━━━━━━━  04:12 / 07:30     │                     │
│ thanh: phần đã xem tô đậm, ◆ = câu chèn          [CC vi|en|Tắt] [🔊] [⛶]             │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

### 5.2. Bố cục Mobile

```text
┌──────────────────────────────────────────────────────────────────────┐
│[◀] Phân số là gì?                                   62%   [≡ Chương] │ header tự ẩn khi phát
│                                                                      │
│                 VIDEO TOÀN CHIỀU NGANG (letterbox)                    │
│          phụ đề 2 dòng                                               │
│ [▶] [⟲10s] ━━━━━━●━━━━◆━━━━  4:12/7:30    [CC] [🔊]                    │ điều khiển tự ẩn sau 3 s
└──────────────────────────────────────────────────────────────────────┘
```

Danh sách chương mở dạng ngăn kéo từ phải. Tablet: như Web/PC, cột chương thu hẹp.

**Điều khiển thân thiện (F099) [Confirmed].** Hàng dưới khung: nút chính lớn (kiểu nút chính, icon + chữ) "Phát" ▶ / "Tạm dừng" ❚❚ / "Xem lại" ↻ (hết video, về đầu); "Lùi 10 giây" (icon + chữ, qua luật tua — lùi luôn được); nút phụ đề; nút "Chương" ghi tên chương đang phát. Khung video nền tối (`MediaStage`); khi dừng, giữa khung có nút lớn "Phát" (icon + chữ); chạm khung = phát/tạm dừng. Thanh tiến độ `MediaTrack` cao bằng vùng chạm của khối: phần đã phát màu nhấn, phần đã xem nhạt hơn, vạch đầu mỗi chương, đĩa câu hỏi "?" (chưa trả lời) / ✓ (đã trả lời) — hình, không chỉ màu; kéo/chạm/phím mũi tên để tua (luật `allow_seek` giữ nguyên). Bong bóng Mây (§3.3a) gợi ý theo trạng thái: chưa phát/đang dừng "Bấm Phát để xem video nhé!", đang phát "Xem kỹ nhé! Dấu ? trên thanh là chỗ có câu hỏi.", tua bị khóa "Em xem tới đây rồi mới tua tiếp được nhé!", hết video "Em xem hết rồi, giỏi quá!", điểm rẽ nhánh "Em muốn câu chuyện đi tiếp thế nào?" (lựa chọn nhánh là thẻ đáp án có số). Mọi nút cao ≥ vùng chạm của khối.

### 5.3. Câu hỏi chèn

Tới mốc `at_ms`: video tạm dừng, câu hỏi chiếm cả khung video trên nền bảng `ActivityBoard` (F099; thanh và hàng nút tạm ẩn), dùng renderer §4 — thẻ câu hỏi, thẻ đáp án theo khối, sau "Kiểm tra" thẻ đã chọn/đáp án đúng có trạng thái, thẻ khác nghỉ (§4.1a); `required` → không có nút bỏ qua; sau khi trả lời → phản hồi ngắn → tiếp tục phát (hoặc tua lại đoạn liên quan nếu sai và được cấu hình) theo [VIDEO_LEARNING §5](../02-learning/VIDEO_LEARNING.md#5-câu-hỏi-chèn-embedded-question). Mobile: overlay chiếm toàn màn, nút chính ở phải.

### 5.4. Dữ liệu & API, trạng thái

| Hành động | API |
|---|---|
| Bắt đầu | `POST /learning/activities/{activity_id}/attempts` → URL video, chương, danh sách cue (không có đáp án), phụ đề |
| Heartbeat tiến độ (10 s) | `POST …/progress` |
| Trả lời câu chèn | `POST …/responses` `{cue_id, response}` |
| Hoàn thành | `POST …:submit` |

| Trạng thái | Hiển thị |
|---|---|
| Video chưa sẵn sàng (`VIDEO_NOT_READY`) | "Video đang được chuẩn bị, em quay lại sau nhé" |
| Đệm/mạng chậm | Vòng tải trên khung; tự hạ 720p → 480p sau 2 lần đệm > 3 s |
| Tua vượt phần đã xem | Thanh không cho kéo qua vùng chưa xem; toast `ui.video.seek_locked` |
| Còn câu chèn bắt buộc khi hết video | Tự quay lại câu chưa trả lời |
| Hoàn thành | "Hoàn thành!" + điểm câu chèn → §10 |

### 5.5. Song ngữ, trợ năng, hiệu năng

- Phụ đề WebVTT `vi`/`en`; nút CC chọn vi/en/tắt; mặc định theo ngôn ngữ giao diện; môn Tiếng Anh mặc định phụ đề `en`, cho bật song song 2 dòng vi+en [Confirmed].
- Phụ đề trong **thẻ phụ đề** `CaptionCard` ở mép dưới khung video (F099, thay dải nền mờ): nền trắng, viền xanh nhạt, chữ đậm màu chữ chính cỡ đề của khối (`CaptionLabel`), tối đa 2 dòng; tên người nói của `<v …>` viết bằng chữ trước lời ("Cô: …"), không mã màu; nút phụ đề (icon CC + chữ) ghi trạng thái bằng chữ "Phụ đề · VI" / "Phụ đề · Tắt".
- Hiệu năng: P-1, P-3; dừng render thế giới 3D khi phát video; giải mã Theora trên thiết bị tầm trung ở 720p@30, 480p cho Web và preset Thấp.

## 6. Bài nghe (audio_lesson)

**Mục đích.** Học sinh nghe đoạn hội thoại/bài đọc (môn Tiếng Anh, Tiếng Việt, âm nhạc…) rồi trả lời câu hỏi nghe hiểu **tự chấm** bằng renderer §4 ([AUDIO_LANGUAGE_LEARNING](../02-learning/AUDIO_LANGUAGE_LEARNING.md)). Không có ghi âm hay bài nói trong Release (ADR-0072).

**Điểm vào / ra.** Vào từ bước quest (thường ở Rừng Ngôn Ngữ), bài nhà trường giao, thư viện khu học tập. Ra khi trả lời xong câu cuối (§10) hoặc thoát (resume đúng câu).

### 6.1. Bố cục Web/PC

```text
┌──────────────────────────── vùng nội dung ───────────────────────────────────────────┐
│  Nghe và chọn đáp án đúng:                                     Lượt nghe: 1/3        │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │  [▶/⏸]  ━━━━━━━━━━●━━━━━━━━━━━  00:12 / 00:30   [🐢 0.75×]  [CC vi|en|Tắt]   │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│  Phụ đề/transcript (khi được bật): "My name is Mai. I live in Da Nang…"              │
│                                                                                      │
│  Câu 1/4: Mai sống ở đâu?            (renderer §4: chọn đáp án, ghép cặp, điền từ…)  │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

### 6.2. Bố cục Mobile

```text
┌──────────────────────────────────────────────────┬───────────────┐
│ [▶] ━━━━━●━━━━━ 0:12/0:30  [🐢] [CC]             │ [💡]          │
│ Câu 1/4: Mai sống ở đâu?                         │ [🔊]          │
│ ┌──────────────┐ ┌──────────────┐                │               │
│ │  Hà Nội      │ │  Đà Nẵng     │                │ [Kiểm tra]    │
│ └──────────────┘ └──────────────┘                │               │
└──────────────────────────────────────────────────┴───────────────┘
```

### 6.3. Luồng và trạng thái

| Trạng thái | Hiển thị / hành vi |
|---|---|
| Sẵn sàng | Nút phát lớn; số lượt nghe còn lại theo cấu hình bài ([AUDIO_LANGUAGE_LEARNING](../02-learning/AUDIO_LANGUAGE_LEARNING.md)) |
| Đang phát | Thanh tiến độ, tốc độ 0.75×/1×; nhạc nền game tắt |
| Hết lượt nghe | Nút phát mờ + "Em đã nghe đủ số lượt"; vẫn trả lời được — mở lại bài khi đã hết lượt (đóng sau lượt cuối, hoặc dùng lượt ở thiết bị khác) thì câu chưa trả lời mở ngay như sau khi hết bài, không để học sinh đứng trước nút mờ |
| Audio chưa sẵn sàng / lỗi tải | "Bài nghe đang được chuẩn bị, em quay lại sau nhé" + Thử lại |
| Không có tai nghe ở phòng máy | Bật phụ đề/transcript (khi bài cho phép) — §7 |

**Điều khiển thân thiện (F099) [Confirmed].** Thẻ bài nghe giữa vùng nội dung (icon loa lớn + tên đoạn đang nghe); nút chính icon + chữ "Nghe" ▶ / "Tạm dừng" ❚❚ / "Nghe lại" ↻ (lượt mới vẫn xin server, hết lượt: mờ + "Em đã nghe đủ số lượt"); "Lùi 10 giây" trong lượt đang nghe (ẩn khi không có lượt đang nghe); thanh `MediaTrack` như §5 (vạch đoạn, đĩa câu hỏi có `at_ms`). Câu hỏi chiếm vùng nội dung trên nền `ActivityBoard`, thanh và nút tạm ẩn. Mây: "Bấm Nghe để bắt đầu nhé!", "Muốn nghe thêm thì bấm Nghe lại nhé!", "Nghe kỹ nhé!", "Em đã nghe đủ lượt rồi. Mình trả lời câu hỏi nhé!".

API: `POST /learning/activities/{id}/attempts` (URL audio, transcript nếu được bật, câu hỏi không kèm đáp án) → `POST …/progress` (lượt nghe) → `POST …/responses` → `POST …:submit`. Song ngữ: chỉ dẫn theo ngôn ngữ UI, audio và transcript theo `content_language`. Hiệu năng: audio Ogg Vorbis phát trực tiếp, preload câu hỏi kế tiếp (P-4).

## 7. Hỗ trợ lớp 1–3: lồng tiếng, phụ đề và icon

**Mục đích.** Học sinh lớp 1–3 chưa đọc thạo vẫn tự học được (PED-07, [EDU_FIT_REVIEW](../12-project/EDU_FIT_REVIEW.md)). Quy tắc bắt buộc lồng tiếng (điều kiện publish) do tài liệu nội dung sở hữu ([LEARNING_EXPERIENCE §8](../02-learning/LEARNING_EXPERIENCE.md#8-ux-học-tập-theo-grade-band), [CONTENT_MODEL](../02-learning/CONTENT_MODEL.md)); mục này chỉ quy định cách hiển thị.

| Thành phần | Hành vi `g1_3` |
|---|---|
| Lồng tiếng đề bài | Tự phát khi câu hỏi hiện (giọng tiếng Việt ghi sẵn); nút 🔊 lớn để nghe lại; lựa chọn có hình được đọc khi chạm giữ |
| Lồng tiếng hướng dẫn quest/NPC | Thoại NPC trong bước quest học tập phát kèm hộp thoại |
| Phụ đề + icon | Khung `VoiceCaption` (DESIGN_SYSTEM §5.1): chữ to theo cỡ đề bài của khối, icon người nói (NPC/loa) và biểu tượng hành động ("chạm", "kéo", "chọn") để làm được khi tắt tiếng hoặc không có tai nghe |
| Gợi ý | Gợi ý cấp 1 có lồng tiếng và hình minh họa; hiện sau lượt sai đầu tiên theo [LEARNING_EXPERIENCE §4.2](../02-learning/LEARNING_EXPERIENCE.md#42-số-lượt-thử-confirmed) |
| Thiếu file lồng tiếng (nội dung cũ) | Dùng TTS nếu có, kèm phụ đề; không chặn học sinh làm bài |

Cài đặt "Tự đọc đề bài" mặc định bật cho `g1_3`, tắt được trong S15. Tắt tiếng thiết bị → phụ đề luôn hiện.

**Đề hiện một lần (F097, chốt F096-3) [Confirmed].** Khi renderer vẽ đề bài trong thẻ câu hỏi (§4.1a), thẻ đề **chính là phụ đề** (chữ to theo cỡ đề của khối, đọc được khi tắt tiếng): `VoiceCaption` không hiện lại nội dung đề — kể cả khi tắt tiếng hay thiếu file lồng tiếng — và chỉ phát lồng tiếng (tự phát `g1_3`, phím `R`, nút "Đọc to" trên thẻ đề). Khung phụ đề riêng chỉ dùng cho lời không vẽ trên màn (vd. hướng dẫn S02). Hiệu năng: audio thoại nén Ogg Vorbis, tải trước cùng media câu kế tiếp (P-4).

## 8. Mô phỏng

**Mục đích.** Khung UI quanh scene mô phỏng (thí nghiệm khoa học, vật lý, hình học 3D, phòng thí nghiệm ảo) với bảng điều khiển tham số, mục tiêu và ghi kết quả ([SIMULATION_ENGINE](../02-learning/SIMULATION_ENGINE.md)).

### 8.1. Bố cục Web/PC

```text
┌──────────────────────────────────────────────────────────────────────────────────────┐
│ [◀] Phòng thí nghiệm: Nước sôi ở bao nhiêu độ? · Khoa học 5      Mục tiêu 1/2  [↺]   │
├─────────────────────────────────────────────────────────────┬────────────────────────┤
│                                                             │ Mục tiêu               │
│                 SCENE MÔ PHỎNG 3D/2D                        │ ☐ Đun nước tới khi sôi │
│                 (template PCK đã ký)                        │ ☐ Ghi nhiệt độ         │
│                                                             │ Điều khiển             │
│                                                             │ Lửa: [──●────] Vừa     │
│                                                             │ [▶ Bắt đầu] [⏸] [⏩x2] │
│                                                             │ Quan sát               │
│                                                             │ Nhiệt độ: 87 °C        │
├─────────────────────────────────────────────────────────────┴────────────────────────┤
│  Câu hỏi kết luận (renderer §4) mở sau khi đạt mục tiêu                [ Tiếp ▶ ]    │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

### 8.2. Bố cục Mobile

Scene chiếm toàn màn; bảng điều khiển là panel trượt từ phải (mở/đóng bằng nút ⚙ lớn), mục tiêu hiển thị dạng chip ở góc trên trái; điều khiển thanh trượt ≥ 64 dp; cử chỉ xoay/zoom camera bằng hai ngón (hình học 3D) với nút "Về góc nhìn mặc định".

**Khung thân thiện (F099) [Confirmed].** Cột bên là thẻ trắng: "Mục tiêu" — mỗi mục tiêu một hàng ô ✓/trống + chữ (chỉ đánh dấu khi server xác nhận, không làm mờ), "Các bước" đánh số 1, 2, 3…; "Thả" nút chính icon ▶ + chữ, "Làm lại" nút phụ icon ↺ + chữ, "Lượt thử: n/m" bằng chữ; câu hỏi kết luận trên nền `ActivityBoard`. Mây: "Làm theo các bước rồi bấm Thả nhé!", "Mây đang xem kết quả…", "Em làm được rồi!", "Chưa được, mình thử lại nhé!", "Hết lượt thử rồi. Mình trả lời câu hỏi nhé!".

### 8.3. Dữ liệu & API, trạng thái

`POST /learning/activities/{id}/attempts` (tham số, seed, mục tiêu) → học sinh thao tác (client ghi action log) → `POST …/simulation-runs` → hiển thị **kết quả đã kiểm chứng** từ server ("Đạt mục tiêu" chỉ hiện sau khi server xác nhận) → câu hỏi kết luận `POST …/responses` → `:submit`. Trạng thái: nạp template (thanh tiến độ, ≤ 3 s khi đã cache); log không hợp lệ (`SIMULATION_LOG_INVALID`) → "Thí nghiệm chưa ghi đúng, em làm lại nhé" + nút làm lại; thiết bị không đủ (Web/preset Thấp) → dùng bản giản lược của template.

Hiệu năng: scene mô phỏng thay thế render thế giới (không chạy song song); tuân thủ ngân sách template ([SIMULATION_ENGINE §6](../02-learning/SIMULATION_ENGINE.md#6-hiệu-năng)); tốc độ ×2 tắt trên preset Thấp nếu FPS < 30.

## 9. Bài kiểm tra có giờ

**Mục đích.** Làm đề kiểm tra/thi thử có đồng hồ theo server, danh sách câu, đánh dấu câu, nộp và tự nộp khi hết giờ ([EXAM_ENGINE](../02-learning/EXAM_ENGINE.md), [LEARNING_EXPERIENCE §9](../02-learning/LEARNING_EXPERIENCE.md#9-exam-experience)). Không có phản hồi đúng/sai khi đang làm.

### 9.1. Màn quy chế (trước khi bắt đầu)

Số câu, thời gian, có quay lại câu trước không, khi nào xem kết quả, "Thời gian vẫn chạy nếu mất mạng"; nút "Bắt đầu" (gọi `POST /api/v1/exams/sessions/{id}/attempts`).

### 9.2. Bố cục Web/PC

```text
┌──────────────────────────────────────────────────────────────────────────────────────┐
│ Kiểm tra giữa kỳ · Toán 7                      ⏱ 23:41 còn lại            [Nộp bài]   │
├──────────────────┬───────────────────────────────────────────────────────────────────┤
│ Danh sách câu    │ Câu 7 / 20                                       [🚩 Đánh dấu]    │
│ ① ② ③ ④ ⑤        │                                                                   │
│ ⑥ ⑦ ⑧ ⑨ ⑩        │   (renderer §4, không phản hồi đúng/sai)                          │
│ …                │                                                                   │
│ ● đã làm         │                                                                   │
│ ○ chưa làm       │                                                                   │
│ 🚩 đánh dấu      │                                     [◀ Câu trước]  [Câu sau ▶]    │
└──────────────────┴───────────────────────────────────────────────────────────────────┘
```

Lưới câu: câu đang làm là nút màu chính (chỉ hiện lá cờ trắng khi đã đánh dấu), các câu khác là nút sáng với dấu tích/lá cờ màu chính — icon luôn tương phản với nền nút. Đồng hồ cát lớp 1–3 là thanh cao `component.progress.height` cạnh icon đồng hồ, không phải một vạch mảnh (F064 T029, 2026-12-06).

### 9.3. Bố cục Mobile

Header: đồng hồ + nút "Danh sách" (mở lưới câu dạng ngăn kéo) + Nộp; câu hỏi toàn màn; nút ◀ ▶ ở hai cạnh dưới; đánh dấu trong menu ⋯.

### 9.4. Trạng thái

| Trạng thái | Hiển thị |
|---|---|
| Âm thanh (F137) | Nhạc nền và ambience tắt suốt bài; chỉ âm thanh UI tối thiểu; không tiếng tích tắc/cảnh báo ([STUDENT_GAME_UX §8a](STUDENT_GAME_UX.md#8a-âm-thanh-trong-game), [LEARNING_EXPERIENCE §9.1](../02-learning/LEARNING_EXPERIENCE.md#91-âm-thanh-khi-học-và-khi-kiểm-tra)) |
| Còn 5 phút / 1 phút | Đồng hồ chuyển màu cảnh báo nhẹ + toast một lần (không nhấp nháy liên tục, không âm thanh) |
| Mất mạng | Banner "Đang mất kết nối — câu trả lời được lưu tạm trên máy"; thời gian vẫn chạy; đồng bộ khi có mạng ([EXAM_ENGINE §6](../02-learning/EXAM_ENGINE.md#6-làm-bài--deadline-server)) |
| Nộp bài | Hộp xác nhận liệt kê câu chưa làm/đánh dấu; `POST /api/v1/exams/attempts/{id}:submit` (Idempotency-Key) |
| Hết giờ | Khóa nhập, "Hết giờ — bài đã được nộp tự động" → màn chờ kết quả |
| Kết quả chưa công bố | "Nhà trường sẽ công bố kết quả sau" (`result_release` = `after_close`/`manual`) |

Lưu câu trả lời: `PUT /api/v1/exams/attempts/{id}/answers/{position}` mỗi lần đổi đáp án. Đồng hồ tính từ `deadline_at` và `server_time`. Khác biệt khối: lớp 1–3 không có bài kiểm tra có giờ dạng số giây; đồng hồ "cát chảy". Hiệu năng: không hiệu ứng, không NPC, chỉ khung + renderer.

## 10. Kết quả học tập

**Mục đích.** Tổng kết sau hoạt động: kết quả học tập, LO cần ôn, gợi ý tiếp theo, mức mastery theo cách hiển thị của khối, và **phần thưởng game tách bạch với điểm** (5 loại số liệu không trộn lẫn, [PROGRESSION_SYSTEM](../01-game-design/PROGRESSION_SYSTEM.md)).

### 10.1. Bố cục Web/PC

```text
┌──────────────────────────────────────────────────────────────────────────────────────┐
│                         🎉 Hoàn thành! Cầu đã được sửa xong                          │
├───────────────────────────────────────┬──────────────────────────────────────────────┤
│ KẾT QUẢ HỌC TẬP                       │ PHẦN THƯỞNG TRONG GAME                        │
│ Đúng 7/8 câu                          │ +40 XP   [thanh XP ━━━━●━━ Lv 6]              │
│ Mức "Phép nhân trong bảng 6":          │ +10 Xu                                        │
│   🌳 Đang tiến bộ → Thành thạo         │ 🏅 Huy hiệu "Thợ sửa cầu"                     │
│ Cần ôn: Nhân với 7 (1 câu sai)         │                                              │
│ [Xem lại câu sai]                      │                                              │
├───────────────────────────────────────┴──────────────────────────────────────────────┤
│ Mây gợi ý: "Vì lần trước em còn nhầm phép nhân 7" → [Luyện 3 câu nhân 7]  [Về quest ▶]│
└──────────────────────────────────────────────────────────────────────────────────────┘
```

### 10.2. Bố cục Mobile

Hai thẻ xếp ngang có thể vuốt (Kết quả học tập | Phần thưởng); gợi ý của Mây ở dải dưới; nút "Về quest" bên phải.

### 10.3. Quy tắc nội dung

- Cách hiển thị mastery và điểm theo [LEARNING_EXPERIENCE §7](../02-learning/LEARNING_EXPERIENCE.md#7-hiển-thị-tiến-bộ-cho-học-sinh) (lớp 1–3: sao/hình ảnh, không thang 10).
- Phần thưởng chỉ lấy từ sự kiện server đã xác nhận (`progression.xp.updated`, phần thưởng quest); XP không hiển thị như điểm học tập.
- Gợi ý tiếp theo theo thứ tự ưu tiên [LEARNING_EXPERIENCE §6.2](../02-learning/LEARNING_EXPERIENCE.md#62-recommendation-release-10-rule-based).
- Bài kiểm tra: kết quả chỉ hiện khi được công bố; không có XP theo điểm.
- Bài giao/đề chưa công bố kết quả: thẻ học tập ghi "Kết quả sẽ có khi nhà trường công bố"; vẫn hiện phần thưởng hoàn thành.
- Không có nhận xét của giáo viên. Phần học tập chỉ gồm kết quả tự chấm, LO cần ôn, phản hồi theo phương án (trong "Xem lại câu sai", khi FeedbackTiming cho phép) và gợi ý ôn tập tự động của Mây.
- Không so sánh với bạn khác trên màn này.
- Số thập phân theo ngôn ngữ: tiếng Việt dùng dấu phẩy và bỏ số 0 thừa ("8,5"), điểm tròn không có phần thập phân. Không dùng thuật ngữ "LO" trên nút cho học sinh: nút luyện theo mục tiêu ghi "Ôn lại mục tiêu này" (F064, 2026-12-06).

- **Dải chúc mừng (F096):** trên cùng màn là Mây cạnh bong bóng "Hoàn thành!" (icon chúc mừng) + "Em làm xong rồi, giỏi quá!"; với `g1_3` thêm một **ngôi sao icon cho mỗi câu đúng** (tối đa 10; không có sao cho khối lớn hơn). Luôn tích cực: không đếm ngược, không chuỗi ngày, không "quay lại ngày mai", không so sánh, không thông điệp mất mát (NFR-SAFE-003). Phần thưởng liệt kê kèm icon (sao cho XP, huy hiệu, quà) — không emoji (bản Web không có font emoji, [DESIGN_SYSTEM §5.1](DESIGN_SYSTEM.md#51-token-ui)). Header không còn vị trí câu ("1/11").

Hiệu năng: hiệu ứng chúc mừng ≤ 1,5 s (sao bật lên lần lượt, Mây nhún một lần), chạy một lần, tắt khi "Giảm chuyển động"; thế giới 3D vẫn ở trạng thái P-1 cho đến khi rời màn.

## 11. Khóa dịch đề xuất

Khóa theo mẫu `ui.<screen>.<element>`; giá trị vi/en trong `src/game/locale/vi.po` và `en.po` ([ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md)). Danh sách khởi đầu:

| Khóa | vi | en |
|---|---|---|
| `ui.activity_player.exit` | Thoát | Exit |
| `ui.activity_player.pause_confirm` | Em muốn tạm dừng? Tiến độ được giữ lại. | Take a break? Your progress is saved. |
| `ui.activity_player.check` / `.next` / `.finish` | Kiểm tra / Tiếp / Hoàn thành | Check / Next / Finish |
| `ui.activity_player.hint` / `.read_aloud` | Gợi ý / Đọc to | Hint / Read aloud |
| `ui.activity_player.hint_level` | Gợi ý {n}/{total} | Hint {n}/{total} |
| `ui.activity_player.hint_intro` | Mây nhắc em một chút nhé. | Here's a little hint from Mây. |
| `ui.activity_player.hints_exhausted` | Em đã xem hết gợi ý. | You've seen all the hints. |
| `ui.activity_player.hint_error` | Chưa lấy được gợi ý, em thử lại nhé. | Couldn't get a hint. Please try again. |
| `ui.feedback.worked_example` | Xem ví dụ giải từng bước | See a step-by-step example |
| `ui.worked_example.problem` / `.step` / `.think` | Đề bài / Bước {n}/{total} / Em thử nghĩ: | Problem / Step {n}/{total} / Have a think: |
| `ui.worked_example.unavailable` | Ví dụ này chưa xem được. Em quay lại sau nhé! | This example is not ready yet. Please come back later! |
| `ui.listening.plays_left` / `.no_plays_left` | Lượt nghe: {n}/{total} / Em đã nghe đủ số lượt | Plays: {n}/{total} / No more plays left |
| `ui.voice.auto_read` | Tự đọc đề bài | Read questions aloud automatically |
| `ui.activity_player.error_load` | Chưa tải được bài, em thử lại nhé. | Couldn't load the activity. Please try again. |
| `ui.activity_player.offline` | Mất kết nối — câu trả lời sẽ được gửi khi có mạng. | Offline — your answers will be sent when you're back online. |
| `ui.activity_player.time_up` | Hết giờ rồi! Bài đã được nộp. | Time's up! Your work has been submitted. |
| `ui.activity_player.results_later` | Bài đã nộp! Kết quả sẽ có khi nhà trường công bố. | Submitted! Results will appear when your school releases them. |
| `ui.activity_player.update_required` | Cần cập nhật game để làm hoạt động này. | Please update the game to play this activity. |
| `ui.question.select_answer` | Chọn một đáp án | Choose an answer |
| `ui.question.select_all` | Chọn tất cả đáp án đúng | Choose all correct answers |
| `ui.question.tap_answer` / `.tap_answer_twice` (F098) | Chạm vào đáp án em chọn / Chạm hai lần vào đáp án em chọn | Tap the answer you choose / Tap the answer you choose twice |
| `ui.question.grading` / `.tile_correct` / `.tile_try` / `.tile_answer` (F098) | Đang chấm… / Đúng rồi! / Chưa đúng, không sao! / Đáp án đúng | Checking… / That's right! / Not quite, that's okay! / Right answer |
| `ui.activity_player.tap_again` / `.resend` (F098) | Chạm lần nữa để chắc chắn nhé! / Gửi lại | Tap it again to be sure! / Send again |
| `ui.error.ANSWER_LIMIT_REACHED` (§3.5) | Câu này em đã trả lời đủ lượt rồi. Mình đi tiếp nhé! | You have used all the tries for this question. Let's keep going! |
| `ui.learning.no_translation` | Chưa có bản tiếng Anh | English version not available |
| `ui.video.seek_locked` | Em xem hết phần này trước nhé. | Watch this part first. |
| `ui.video.not_ready` | Video đang được chuẩn bị, em quay lại sau nhé. | The video is still being prepared. Please come back later. |
| `ui.video.subtitles` | Phụ đề | Subtitles |

| `ui.simulation.goal_reached` | Đạt mục tiêu! | Goal reached! |
| `ui.simulation.log_invalid` | Thí nghiệm chưa ghi đúng, em làm lại nhé. | The experiment wasn't recorded correctly. Let's try again. |
| `ui.exam.rules_start` | Bắt đầu làm bài | Start test |
| `ui.exam.flag` | Đánh dấu | Flag |
| `ui.exam.time_left` | còn lại | left |
| `ui.exam.auto_submitted` | Hết giờ — bài đã được nộp tự động. | Time's up — your test was submitted automatically. |
| `ui.exam.results_pending` | Nhà trường sẽ công bố kết quả sau. | Your school will release the results later. |
| `ui.result.learning` / `.rewards` | Kết quả học tập / Phần thưởng trong game | Learning results / Game rewards |
| `ui.result.review_wrong` | Xem lại câu sai | Review mistakes |
| `ui.result.back_to_quest` | Về nhiệm vụ | Back to quest |

## 12. Acceptance criteria

| ID | Tiêu chí |
|---|---|
| AC-UX-201 | Mọi `activity_type` mở trong cùng khung §3: có nút thoát, tạm dừng, tiến độ, nút chính duy nhất; thoát giữa chừng giữ tiến độ và resume đúng câu (trong resume window) |
| AC-UX-202 | Trên điện thoại ngang 2400×1080, mọi màn §3–§10 (trừ §7 là quy tắc hiển thị) dùng được hoàn toàn bằng cảm ứng; vùng chạm ≥ 48 dp (lớp 1–3 ≥ 64 dp); không phần tử nào nằm trong vùng không an toàn (safe area) |
| AC-UX-203 | Trên PC, mọi thao tác chính dùng được bằng bàn phím (`Enter`, `Esc`, `1–6`, `H`, `R`, `Tab`) |
| AC-UX-204 | 11 dạng câu hỏi hiển thị và trả lời được trên cả Web/PC và Mobile theo §4.3; ghép cặp và kéo thả có phương án chạm-chạm trên mobile |
| AC-UX-205 | Công thức hiển thị bằng SVG đúng màu Theme ở cả hai ngôn ngữ; không có ô nhập công thức trong game |
| AC-UX-206 | Đổi ngôn ngữ vi ↔ en trong Cài đặt cập nhật toàn bộ chuỗi UI của các màn này ngay, không khởi động lại; nội dung chưa có bản tiếng Anh hiển thị bản gốc kèm nhãn `ui.learning.no_translation` |
| AC-UX-207 | Video: không tua được qua phần chưa xem lần đầu; câu chèn bắt buộc tạm dừng video; phụ đề chọn vi/en/tắt; tự hạ 480p khi đệm lặp lại |
| AC-UX-208 | (đổi — ADR-0072) Gợi ý: nút Gợi ý mở lần lượt từng cấp qua `hints:next`, hiện số cấp còn lại; ẩn ở `exam`/`competition` và câu không có `hints[]`; không có thông điệp trừ điểm |
| AC-UX-209 | (đổi — ADR-0072) Phản hồi theo phương án chỉ hiện sau khi server chấm và đúng thời điểm FeedbackTiming; render payload câu hỏi không chứa `options[].feedback` |
| AC-UX-210 | Mô phỏng: "Đạt mục tiêu" chỉ hiển thị sau khi server kiểm chứng `simulation-runs` |
| AC-UX-211 | Bài kiểm tra: đồng hồ khớp `deadline_at` của server (sai lệch ≤ 1 s sau khi bù `server_time`); hết giờ tự khóa và nộp; không hiện đúng/sai khi đang làm |
| AC-UX-212 | Màn Kết quả tách hai vùng "Kết quả học tập" và "Phần thưởng trong game"; mastery hiển thị theo khối ([LEARNING_EXPERIENCE §7](../02-learning/LEARNING_EXPERIENCE.md#7-hiển-thị-tiến-bộ-cho-học-sinh)) |
| AC-UX-213 | Trên thiết bị tầm trung tham chiếu ([ADR-0057](../adr/ADR-0057-chay-tren-may-tam-trung-hang-thiet-bi-va-ngan-sach-hieu-nang.md)), các màn §3–§10 giữ ≥ 30 FPS trên mobile/web và ≥ 60 FPS trên PC (trừ khi phát video: ổn định theo FPS video); mở activity player áp dụng P-1 |
| AC-UX-214 | Mất mạng giữa chừng ở mọi màn không làm mất câu trả lời đã nhập; giao diện báo rõ trạng thái và tự đồng bộ khi có mạng |
| AC-UX-215 | `g1_3`: đề bài và hướng dẫn bước quest học tập tự phát lồng tiếng; khi tắt tiếng thiết bị, phụ đề + icon luôn hiện và học sinh vẫn hoàn thành được câu |
| AC-UX-216 | Bài nghe: tuân thủ số lượt nghe cấu hình; câu hỏi nghe hiểu chấm tự động; không có nút ghi âm ở bất kỳ màn học tập nào |
| AC-UX-217 | Màn kết quả và mọi màn học tập không có thành phần nhận xét/rubric của giáo viên; bài chưa công bố kết quả hiển thị "Kết quả sẽ có khi nhà trường công bố" |
