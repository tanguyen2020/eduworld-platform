# Quickstart: F065 — Bài học video: plugin `video_lesson` và renderer Godot

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F030, F027, F031, F063.
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app EXCEPT=core-api`, `make gen MOD=learning`, `make run-core-api`, `make run-worker PROFILE=events` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) §6); Godot `-- --env=local`.
- Tài khoản demo (mật khẩu `Demo@12345`): `hs.an.3a`, `hs.binh.3a` (th-demo-a), `hs.dung.7a` (pgd-demo), `qlcm.truong.a`, `ad.truong.a`.
- Dữ liệu: video mẫu 7:30 đã transcode Theora 480p/720p (F027), phụ đề vi/en, câu chèn bắt buộc tại 01:30, chương 3; một bản có 2 nhánh; `ad.truong.a` giao activity cho 3A.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Lưu activity với `at_ms` > `duration_ms` qua `updateCmsActivityDraft` | `422 ACTIVITY_CONFIG_INVALID` | F065-AC-01 |
| 2 | Start khi video đang transcode | `422 VIDEO_NOT_READY`; Godot hiện `ui.video.not_ready` | F065-AC-04, F065-AC-22 |
| 3 | `hs.an.3a` start trong Godot | Payload có biến thể, phụ đề, cue không đáp án; video 720p (PC Trung bình) | F065-AC-02, F065-AC-03, F065-AC-15 |
| 4 | Bật phụ đề vi → en → tắt | Phụ đề đúng thời điểm, theo Theme | F065-AC-16 |
| 5 | Kéo thanh tua tới cuối | Không qua được mép đã xem, toast | F065-AC-17 |
| 6 | Gửi heartbeat giả nhảy tới cuối (Postman) | Phần vượt bị cắt, integrity signal; position vượt mép → `422 VIDEO_SEEK_NOT_ALLOWED` | F065-AC-05, F065-AC-06 |
| 7 | Xem tới 01:30 | Video dừng, câu hỏi hiện, không bỏ qua; trả lời → chấm server, phát tiếp | F065-AC-18, F065-AC-08 |
| 8 | Thoát ở 03:12, mở lại | "Xem tiếp từ 03:12?" → tiếp tục | F065-AC-12, F065-AC-20 |
| 9 | Submit khi chưa trả lời cue bắt buộc (API) | `422 CUE_ANSWER_REQUIRED` | F065-AC-10 |
| 10 | Xem hết + trả lời cue → hết video | Submit; màn "Hoàn thành!"; `activity.completed`; `video.progressed` 4 lần | F065-AC-21, F065-AC-10, F065-AC-07 |
| 11 | Submit lại cùng key / khác key | Cùng kết quả / `409 ATTEMPT_ALREADY_SUBMITTED` | F065-AC-11 |
| 12 | `hs.dung.7a` gọi progress cho attempt của `hs.an.3a` | `404` | F065-AC-13 |
| 13 | Video nhánh: chọn "vào nước" | Phát đoạn đúng; `video_branch_choices` có 1 dòng; hoàn thành ở `is_ending` | F065-AC-24, F065-AC-25 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=learning
make lint MOD=learning
make test MOD=learning
make test-integration MOD=learning
make migrate-lint MOD=learning
make godot-test
```

## 4. Bằng chứng cần nộp

- Kết quả test Go + GdUnit4 (pass/fail), output `atlas migrate lint`, trace_id kịch bản 3, 7, 10, ảnh phụ đề vi/en trong Godot, đo FPS 720p trên DEV-AND-MID1.

## 5. Bằng chứng

**2026-11-29 — stack compose (`http://localhost:9080/api/v1`), headless Godot 4.7.2, một lần đăng nhập `hs.binh.3a`** (`tests/integration/video/test_video_flow.gd`, T030: 1/1 PASSED, 3 phút 25 s; activity `01a2207c-9a2f-7093-80ca-03d73caf2300` "[DEV] Video bảng nhân (3:20)"; mật khẩu chỉ qua env, không ghi log):

| # | Kết quả | Bằng chứng |
|---|---|---|
| 3 | ✅ phần API: start `201`, payload có biến thể + phụ đề + cue không đáp án; ⏳ chọn 720p trên PC Trung bình và hình ảnh cần người xem | start `201`; attempt `01a22084-450c-72a9-a2b0-85aa1299e1d9` |
| 6 | ✅ vị trí vượt mép đã xem → `422 VIDEO_SEEK_NOT_ALLOWED`, tiến độ không đổi; heartbeat thời gian thực 21 × `200` | trace `1893b75512b401d1a16cc6e075ca00e6` |
| 7 | ✅ phần API: `cue_answer` chấm server `200`, learning event `video.cue_answered` + `question.answered`; ⏳ video dừng/hiện câu trên màn hình cần người xem | trace `671d1f6854bd27f7af9e006fa35fddd1` |
| 8 | ✅ phần API: start lại trả cùng attempt `in_progress` với `resume_position_ms` đã lưu (F065-AC-12); ⏳ hộp "Xem tiếp từ…" cần người xem | — |
| 9 | ✅ nộp khi chưa trả lời cue bắt buộc → `422 CUE_ANSWER_REQUIRED` | trace `433ce97fb9942ffeacd1e0e02306f546` |
| 10 | ✅ phần API: submit `200` (điểm 1/1), learning event `activity.completed` 1, `video.progressed` **4** (25/50/75/100 %); ⏳ màn "Hoàn thành!" cần người xem | trace `cbc54e8ab4971584f2c9d4214f76daf5` |
| 11 | ✅ cùng key → `200` cùng trạng thái; key khác → `409 ATTEMPT_ALREADY_SUBMITTED` | trace `f2e10c439db08d251ed6081c481f9636` |
| 1, 2 | ⏳ không chạy: cần nhân sự CMS sửa draft / một video đang transcode — đã có bằng chứng ở integration testcontainers của module learning | — |
| 4, 5 | ⏳ cần người (phụ đề vi/en đúng thời điểm, thanh tua + toast) — logic đã có test scene `tests/{unit,scene}/video` | — |
| 12 | ⏳ không chạy: cần đăng nhập `hs.dung.7a` (phiên này chỉ được dùng `hs.binh.3a`) — `404` có bằng chứng ở integration testcontainers | — |
| 13 | ⏳ seed không có video 2 nhánh (LOCAL_DEVELOPMENT §5.2) | — |

Còn lại cho Done: kịch bản 1, 2, 4, 5, 12, 13 và phần hình ảnh của 3, 7, 8, 10 (người xem trên PC/thiết bị), đo 720p@30 trên DEV-AND-MID1 (T038), Postman (T039).
