# Quickstart: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F024, F027, F030, F031 Done; F063 (nút + overlay) đã merge.
- Worktree riêng; `npm ci --prefix scripts` (không junction `node_modules`); Go: `GOCACHE` riêng trên D:, `GOMAXPROCS=6`, `go clean -cache` sau khi chạy; integration qua `bash /d/game/tc-lock.sh run <owner> -- …` (một tiến trình testcontainers trên máy).
- Stack local theo [LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) (`core-api`, `worker` build từ nhánh), seed: `make seed-content` (gồm `seed/content/player_g3.dev.json`) — seed hội tụ: chạy lại tạo version lesson mới cho "worked-mul7".
- Tài khoản demo: học sinh `hs.an.3a` (khối 3, `th-demo-a`), `hs.dung.7a` (khối 7); nhân sự `cm.noidung` (để kiểm từ chối). Godot 4.7.2, `--import` hai lần ở worktree mới.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Đếm câu hỏi có `worked_example_ref` trỏ learning material (SQL chỉ đọc trên `eduworld_learning`, có `deleted_at IS NULL`) | Ghi số vào §4; > 0 thì nhắc Câu hỏi mở F149-1 | — |
| 2 | `hs.an.3a` gọi `GET /api/v1/learning/lessons/{worked-mul7}` | `200`; `worked_examples[0].id = we_mul7_add`, đề bài + 3 bước đúng thứ tự; bước có công thức là `{type: math, math_ref, speech_text}`; không `latex`, `answer_key`, `objective_ids` trong khối | F149-AC-01, AC-02, AC-04 |
| 3 | Học sinh tenant B, `cm.noidung` gọi cùng URL | Tenant B `404`; nhân sự bị từ chối như hiện nay | F149-AC-04 |
| 4 | Làm quiz `formula-quiz`, chọn 54 ở câu 1 | `feedback.worked_example_ref` = id lesson, `worked_example_block_id = we_mul7_add` | F149-AC-06 |
| 5 | Client Godot: bấm "Xem ví dụ giải từng bước" | Overlay: đề bài, "Bước 1/3"; "Tiếp" ×2 → 3 bước cộng dồn; "Em thử nghĩ:" nếu có; "Đóng" về câu hỏi; không request ngoài `getLesson` (log FakeHttp/console) | F149-AC-08, AC-09, AC-10, AC-16 |
| 6 | Bật âm thanh, khối `g1_3` | Audio bước (nếu seed có) tự phát, nút loa nghe lại; tắt tiếng → chỉ chữ + icon | F149-AC-11 |
| 7 | Sửa tạm `worked_example_ref` của fixture client trỏ id không tồn tại (GdUnit) | Overlay "chưa xem được" + "Đóng", không lặp request | F149-AC-12 |
| 8 | Chạy lại `make seed-content` hai lần | Lần 1: đúng một version lesson mới; lần 2: 0 ghi | F149-AC-14 |
| 9 | Chụp ảnh overlay (bước 1, bước cuối, chưa xem được) ở 844×390, 1280×720 × `g1_3`/`g6_7`/`g8_9` × `vi`/`en`/`xx_PS` và tự xem | Chữ không tràn, công thức rõ, nút ≥ vùng chạm theo token | F149-AC-13, AC-15 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=learning
make test MOD=learning                     # domain lesson, query Lessons, attemptview
make test-integration MOD=learning         # TestStudentLessonWorkedExamples, TestDevSeedContent, TestDevSeedConverges
make specs-lint && make specs-breaking
node src/game/tools/gen_fixtures.mjs --check
make godot-lint && make godot-test         # test_worked_example*.gd, F063 suite
```

## 4. Bằng chứng cần nộp

- Kết quả test (số pass/fail), số câu hỏi trỏ learning material (bước 1), trace_id bước 2 và 4, ảnh chọn lọc trong `specs/149-worked-example-steps/screenshots/` (tự duyệt).

| Bước | Kết quả | Ghi chú |
|---|---|---|
| — | (điền khi triển khai) | — |
