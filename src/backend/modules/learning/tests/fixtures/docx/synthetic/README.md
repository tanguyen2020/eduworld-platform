# Bộ mẫu Word TỰ TẠO (SYNTHETIC) — F028-AC-16

> **SYNTHETIC — dữ liệu tự tạo.** Không có câu nào lấy từ sách giáo khoa, đề thi hay file của EdTech. Đây là bộ đo tạm theo quyết định owner [Confirmed — owner 2026-12-03: dữ liệu tự tạo]; trước khi phát hành store phải đo lại bằng bộ file Word thật (quickstart F028 §2.6).

Bộ mẫu đo tiêu chí F028-AC-16 (≥ 95% công thức Office Math chuyển đúng nghĩa và render được, 0 câu nhập sai đáp án) trên Toán, Vật lý, Hóa học lớp 1–9 theo kiểu chương trình Việt Nam. Quy tắc mẫu và tách câu: [CONTENT_PRODUCTION_PLAN §8](../../../../../../../../docs/02-learning/CONTENT_PRODUCTION_PLAN.md#8-import-wordmathtype-confirmed); feature: [specs/028-docx-math-import](../../../../../../../../specs/028-docx-math-import/spec.md).

## Thành phần

| File | Nội dung |
|---|---|
| `src/*.md` | Nguồn Markdown do người soạn viết: khối đầu, "Câu n.", phương án, đáp án in đậm hoặc dòng "Đáp án:", gợi ý, giải thích, LO, độ khó; công thức viết LaTeX `$…$` (inline) và `$$…$$` (một dòng); ảnh viết dạng tham chiếu `![alt][img-x]` + dòng `[img-x]: synthetic:x.png`, generator thay bằng ảnh tự vẽ |
| `*.docx` | File Word sinh từ nguồn: Pandoc 3.6.4 (image `eduworld/media-tools`) viết đoạn văn, chữ đậm và công thức **OMML thật** từ LaTeX; generator thêm đối tượng MathType OLE (run kiểu chữ `EwOLE`), phần macro, ảnh tự vẽ (PNG/JPEG/GIF), và cố định ngày trong zip |
| `*.golden.json` | Kết quả mong đợi từng câu: số thứ tự, nhãn, trạng thái, loại câu, mã vấn đề, đáp án, danh sách công thức (`source` = LaTeX của người soạn, `display`, `origin: text_script` cho chỉ số gõ bằng định dạng chữ — không phải OMML, không tính vào tỉ lệ) |
| `manifest.json` | Danh sách file và chương trình/chủ đề/LO tự tạo (`SYN_TOAN`, `SYN_VATLY`, `SYN_HOA`) mà test dựng trước khi import |

| File | Môn | Khối | Số câu | Ghi chú |
|---|---|---|---|---|
| `toan_tieuhoc` | Toán | 1–5 | 12 | cộng/trừ/nhân/chia, ô trống, phân số, hỗn số, số thập phân, phần trăm, đơn vị diện tích, ảnh có alt |
| `toan_thcs` | Toán | 6–9 | 18 | lũy thừa, tập hợp, phương trình, căn bậc hai/ba, góc, hằng đẳng thức, phân thức, hệ phương trình (khối), công thức nghiệm (khối trong gợi ý), lượng giác, giá trị tuyệt đối, chọn nhiều đáp án |
| `vatly_thcs` | Vật lý | 6–9 | 19 | đơn vị và đổi đơn vị, vector lực, khối lượng riêng, áp suất, công/công suất, nhiệt lượng, định luật Ôm, điện trở song song (khối), thấu kính, sơ đồ mạch (ảnh), một câu có bảng (bị từ chối đúng quy tắc) |
| `hoahoc_thcs` | Hóa học | 7–9 | 18 | công thức hóa học, phương trình có điều kiện `\xrightarrow{t^\circ}`, mũi tên khí/kết tủa, thuận nghịch `\rightleftharpoons`, ion, muối ngậm nước, mol/nồng độ, chỉ số gõ bằng định dạng chữ (cảnh báo), ảnh JPEG |
| `bien_cau_truc` | Toán | 6 | 24 | trường hợp biên của spec: tiêu đề trước khối đầu, "Câu 1:"/"A)"/"Đáp án đúng:"/"Lời giải:"/"Lớp:", công thức lặp, MathType OLE, thiếu/mâu thuẫn/trỏ sai đáp án, thiếu LO, độ khó sai, câu tự luận, ảnh thiếu alt, ảnh GIF, đoạn > 1000 ký tự, > 5 gợi ý, > 50 công thức, liên kết ngoài + chú thích, danh sách tự đánh số, chỉ số định dạng chữ, sai thứ tự phương án, chọn nhiều chỉ 2 phương án, đề rỗng, mã chủ đề không có, đáp án lặp, phương án là công thức một dòng, phương án đánh số tự động của Word |
| `bien_macro` | Toán | 6 | 1 | file có `vbaProject.bin` → job `failed` `MACRO_NOT_ALLOWED` |

## Cách đo (test)

`TestDocxImportSyntheticSet` (`src/backend/modules/learning/tests/integration/content_import_docx_synthetic_test.go`) chạy đường thật: upload → `createContentImport` `lessons_docx` → job worker với Pandoc → `listContentImportItems` → `createDraftFromImportItem` cho mọi câu nhập được, rồi so với golden: ranh giới câu, nhãn, trạng thái, mã vấn đề, đáp án (cả bản phân tích và Draft đã lưu) và từng công thức. Một công thức OMML **đúng** khi cờ inline/khối khớp, LaTeX qua allowlist `mathx` (câu không có `MATH_NOT_ALLOWED`) và `CanonLatex(import) = CanonLatex(source)` — dạng so sánh bỏ khác biệt chỉ về trình bày (khoảng trắng, `\,`, `\left/\right`, ngoặc nhọn không phải đối số, căn cột của `array`, từ đồng nghĩa `\to`/`\rightarrow`, `\overset{X}{\rightarrow}`/`\xrightarrow{X}`, `cases`/`\left\{ matrix \right.`) — hoặc bằng đúng chuỗi `pandoc` đã được người review ghi lý do (`review`). Tỉ lệ = công thức OMML đúng / mọi công thức OMML của golden (câu quá 50 công thức chỉ tính 50 công thức được lưu). Render MathJax 4 của mọi công thức golden kiểm ở `pandocLatex.test.ts` (portal).

```bash
# sinh lại .docx từ nguồn (golden không sinh tự động: sửa tay và review)
EW_DOCX_SYNTHETIC_WRITE=1 EW_PANDOC_CMD="docker run --rm -i --network none eduworld/media-tools:local pandoc" \
  go test -run TestWriteSyntheticSet ./modules/learning/internal/infrastructure/docximport/docxfixture/
# đo AC-16 (testcontainers + Pandoc thật)
EW_PANDOC_CMD="docker run --rm -i --network none eduworld/media-tools:local pandoc" \
  go test -tags integration -run TestDocxImportSyntheticSet ./modules/learning/tests/integration/
```

## Giới hạn của bộ tự tạo

- OMML do Pandoc/texmath viết từ LaTeX, không do Word/MathType viết; file thật có thể có cấu trúc OMML khác (run tách nhỏ, ký tự Unicode thay lệnh). Vì vậy kết quả đo ở đây không thay cho lần đo bằng file thật trước phát hành.
- MathType OLE và macro được giả lập bằng phần zip tối thiểu (đủ để bộ quét nhận diện), không phải đối tượng MathType thật.
