# ADR-0111 — Công thức viết trong văn bản: giao cho học sinh bằng chỗ giữ chỗ tại đúng vị trí

> **Trạng thái:** Accepted · bổ sung ADR-0055 mục 5 · **Ngày:** 2026-12-07 · **OQ:** — · **Tài liệu:** [CONTENT_MODEL §9.1](../02-learning/CONTENT_MODEL.md#91-công-thức-toán-lý-hóa-adr-0055) · [GODOT_ARCHITECTURE](../08-game-client/GODOT_ARCHITECTURE.md) · [Chỉ mục ADR](README.md)

## Bối cảnh

ADR-0055 mục 1 lưu công thức bằng LaTeX: khối `math` (công thức riêng dòng) **hoặc** viết ngay trong văn bản với `\( … \)` (trong dòng) và `\[ … \]` (riêng dòng). Editor của portal và import docx/CSV đều lưu kiểu thứ hai cho công thức trong câu (`docximport` ghi `\(…\)` vào `paragraph.text`, chỉ công thức riêng dòng thành khối `math`); `math_assets` của version có SVG + speech text cho **mọi** công thức, khóa theo LaTeX. ADR-0055 mục 5 chỉ nói payload học sinh thay LaTeX bằng tham chiếu SVG, nhưng bước biến đổi chỉ làm với khối `math`: công thức viết trong đề, phương án, gợi ý, đoạn giải thích đến học sinh nguyên LaTeX, `HintResult.math_assets` chưa bao giờ có giá trị, phản hồi theo phương án mất vị trí công thức (công thức bị đưa ra sau phần chữ), và phản hồi của lần thử trong preview vẫn có LaTeX.

Không được sửa version đã publish (ADR-0043, R11), nên chuyển đổi lúc lưu không chữa được nội dung đã phát hành; cần một dạng giao hàng giữ đúng vị trí công thức mà game hiển thị được (Godot `RichTextLabel.add_image`).

## Quyết định

1. **Lưu trữ không đổi** (ADR-0055 mục 1): `\( … \)` / `\[ … \]` trong văn bản và khối `math` cùng hợp lệ; không có bước chuyển đổi lúc lưu/import, không migration, không đổi version đã publish.
2. **Chỗ giữ chỗ khi giao.** Mọi nơi nội dung học tập rời server tới học sinh hoặc tới preview của portal (render payload câu hỏi — đề, phương án, nhãn —, gợi ý, giải thích, phản hồi theo phương án, ví dụ mẫu, tiêu đề/hướng dẫn activity), mỗi công thức viết trong một chuỗi văn bản được thay **tại đúng vị trí** bằng `[[math:<sha256>]]` (`\( … \)`) hoặc `[[math-block:<sha256>]]` (`\[ … \]`), `<sha256>` là `sha256` của SVG đã lưu (= `math_id` của `MathAssetRef`). Áp dụng cho từng chuỗi, kể cả từng bản dịch `{vi, en}`. Không có LaTeX nào rời server trong dạng này.
3. **Bảng công thức đi kèm.** Mỗi chỗ giữ chỗ trỏ tới một `MathAssetRef` (`math_id`, `sha256`, `svg_url` CDN công khai, `speech_text`; không `display`) có trong cùng response:
   - richContent (`DisplayRichContent`, đề `QuestionRender.stem`, nội dung phương án, giải thích của review/kết quả đề, ví dụ mẫu): khóa `math_assets` của chính richContent đó; chuỗi nằm ngoài mọi richContent trong render payload dùng `math_assets` ở gốc render payload;
   - văn bản thuần: `AnswerFeedback.text` + `math_assets`, `HintResult.hint.text` + `math_assets`, `ActivityResponseResult.explanation` + `explanation_math_assets`, phản hồi phương án của preview `{text, math_assets}`, `ActivityRender.title`/`instructions` + `ActivityRender.math_assets`. Khi một richContent được làm phẳng thành văn bản thuần (gợi ý, giải thích phản hồi ngay), khối `math` thành `[[math-block:<sha256>]]` tại chỗ của nó. Ở preview, gợi ý/giải thích (richContent theo `question.schema.json`) được dịch theo ngôn ngữ hiển thị trước khi biến đổi; phòng khi gặp dạng chữ (chuỗi hoặc `{vi, en}`), nó được bọc thành richContent một đoạn để công thức có bảng và trường vẫn là object.
   - Mỗi công thức một lần trong bảng, theo thứ tự đọc; giới hạn số mục giữ như contract (20 cho phản hồi/gợi ý, 50 cho giải thích, 100 cho richContent). Chỗ giữ chỗ không có mục trong bảng (vượt giới hạn, công thức chưa render, cắt độ dài) bị bỏ khỏi văn bản; cắt văn bản không bao giờ để lại nửa chỗ giữ chỗ.
4. **Kênh không có bảng** (facade `revealPlanItem` cho xem lại trận): công thức đọc bằng `speech_text`, không bao giờ LaTeX.
5. **Client.** Godot thay chỗ giữ chỗ bằng SVG (`MathInline.append_to`) đúng vị trí trong `RichTextLabel`; nơi chỉ hiện chữ (nút, nhãn ngắn) dùng `speech_text`; chỗ giữ chỗ không tra được thì bỏ. Portal preview hiển thị SVG theo `svg_url` (không gọi MathJax với nội dung server đã biến đổi). Công thức lỗi tải vẫn hiện `speech_text` (ADR-0055 mục 8).
6. **Biến đổi một chỗ:** `mathx.Transform` (payload/richContent), `mathx.Placehold` (văn bản ngắn), `attemptview.StudentText` (làm phẳng); mọi đường giao (attempt start/get/answer/hint/review, đề thi, preview, ví dụ mẫu) đi qua các hàm này.

Các lựa chọn trên do owner giao chốt ("chốt hết", 2026-12-07) theo phương án an toàn nhất.

## Hệ quả

(+) Không còn LaTeX tới học sinh ở mọi đường giao, kể cả version đã publish trước đây; công thức giữ đúng vị trí trong câu; `HintResult.math_assets` có giá trị; preview theo cùng quy tắc. Thay đổi contract là bổ sung (trường tùy chọn, mô tả), không phá client cũ về an toàn: client cũ thấy chuỗi chỗ giữ chỗ thay vì LaTeX.
(−) Client phải phân tích chỗ giữ chỗ ở mọi nơi hiển thị văn bản nội dung; chuỗi dài hơn LaTeX gốc một ít (≤ 77 ký tự mỗi công thức) nên văn bản thuần được cắt an toàn theo `maxLength` của contract.

## Phương án đã loại

- **Chuyển `\( … \)` thành nút `math` inline lúc lưu/import:** không chữa được version đã publish (R11), tạo hai dạng lưu song song, và vẫn cần lưới an toàn khi giao.
- **Tách đoạn văn thành nhiều khối (chữ / `math` / chữ):** vỡ khi văn bản có bản dịch `{vi, en}` với vị trí công thức khác nhau; client cũ hiển thị mỗi mảnh một dòng.
- **Ký tự U+FFFC + danh sách theo thứ tự:** thứ tự khác nhau giữa các bản dịch và giữa các chuỗi của cùng richContent; không tự mô tả trong/ngoài dòng.
- **Đưa công thức ra sau phần chữ (cách cũ của phản hồi theo phương án):** mất vị trí, đọc sai nghĩa câu.

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-12-07 | Tạo ADR (Accepted — owner "chốt hết") | Owner, Solution Architect |
