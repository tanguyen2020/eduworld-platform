# Quickstart: F023 — Question Bank nâng cao: short_answer, image_based, interactive, câu tham số hóa

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F022 (F027 để ảnh `image_based` qua pipeline media; trước đó dùng `asset_id` fixture trong integration test).
- Lệnh: `make up`, `make migrate`, `make seed`, `make run-core-api`.
- Tài khoản demo: `cm.noidung` (content_admin), `ad.truong.a` (school_admin `th-demo-a`), `ad.truong.b` (`pgd-demo`).
- Fixture: `src/backend/modules/learning/tests/integration/question/advanced/fixtures/` (ví dụ QUESTION_BANK §3.5, §3.10, §3.11, §5).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `ad.truong.a` tạo câu `short_answer` ("con mèo"/"mèo"), rồi bản thiếu `accepted` | `201`; bản lỗi `422` | F023-AC-01 |
| 2 | Tạo câu môn Tiếng Việt bật fuzzy | `422 FUZZY_NOT_ALLOWED_FOR_SUBJECT` | F023-AC-03 |
| 3 | `make test MOD=learning` gói `types` (`short_answer`) | "Mèo", " con  mèo. " đúng; "con meo" sai khi `allow_diacritics_missing=false`; câu `en` không bỏ dấu | F023-AC-02, F023-AC-04 |
| 4 | Tạo câu hotspot có vùng ngoài ảnh; polygon 2 đỉnh | `422` | F023-AC-05 |
| 5 | `make test-contract` (render `image_based`, `interactive`, tham số hóa) | Không `regions`, `placements`, `params`, biểu thức trong DTO | F023-AC-06, F023-AC-18 |
| 6 | Bảng chấm hotspot/label và response 11 điểm | Đúng/sai theo vùng; 11 điểm → `INVALID_RESPONSE` | F023-AC-07, F023-AC-08 |
| 7 | Tạo câu `interactive` widget `abc@1.0` | `422` | F023-AC-09 |
| 8 | `GET /api/v1/cms/learning/question-widgets` | Có `balance_scale` `1.0`, validator `balance_scale.equal` | F023-AC-13 |
| 9 | Test replay: log hợp lệ; log giả (state không tái tạo được); log 501 thao tác | Đúng / điểm 0 + `integrity_mismatch` / `INVALID_RESPONSE`; không có đường thực thi script | F023-AC-10, F023-AC-11, F023-AC-12 |
| 10 | Tạo câu `numeric` `{{a}} × {{b}}` với ràng buộc `a != b`; biểu thức `os.exit(1)`; ràng buộc không thể thỏa `a > 9` với `a ≤ 9` | `201` / `422` / `422` | F023-AC-14, F023-AC-15 |
| 11 | Test sinh 1.000 seed + chấm theo `presentation.params` | Thỏa ràng buộc, tái lập, đề đã thay số, chấm đúng | F023-AC-16, F023-AC-17 |
| 12 | `ad.truong.b` GET câu `interactive` của `th-demo-a`; polygon 65 đỉnh | `404` / `422` | F023-AC-19, F023-AC-20 |

## 3. Lệnh test tự động

```bash
make test MOD=learning
go -C src/backend test -fuzz=FuzzEval -fuzztime=60s ./modules/learning/internal/domain/question/expr/
make test-integration MOD=learning
make test-contract
```

## 4. Bằng chứng cần nộp

- Kết quả test theo mã F023-AC-*, log fuzz (số input, 0 crash), báo cáo contract test DTO.

## 5. Bằng chứng (2026-11-19, local, worktree `f027-learning`)

| Lệnh | Kết quả |
|---|---|
| `go test ./modules/learning/...` | ok — `TestShortAnswer`, `TestImageBased`, `TestInteractive`, `TestParameterized`, `TestEvaluator`, `FuzzEvaluator` (corpus), `TestParse`, `TestSampleProperty` (1.000 seed), `TestExpand`, `TestRenderAdvancedHasNoAnswerData`, hồi quy F022 (`TestRenderDTOHasNoAnswerData`…) |
| `go test -tags integration -run 'TestQuestionAdvancedTypes|TestParameterizedDelivery'` | 2/2 PASS |
| Hồi quy toàn bộ `go test -tags integration ./modules/learning/tests/integration/` | ok (1465 s) |
| `routematrix check` · `archgen --check` · `tenancyguard` · `entlint` · `ewlint` · golangci-lint | 0 lỗi |
| `check-maxlength` · `check-enums` · `validate-schemas` · `check-portal-catalog` · `check-features` · `check-cross-features` | 0 lỗi |

Ánh xạ: AC-01/02/04 `TestShortAnswer`; AC-03 `TestQuestionAdvancedTypes`; AC-05/07/08 `TestImageBased`; AC-06/18 `TestRenderAdvancedHasNoAnswerData`; AC-09/10/11/12 `TestInteractive` + `FuzzEvaluator`; AC-13/19/20 `TestQuestionAdvancedTypes`; AC-14/15 `TestParse`, `TestEvaluator`, `TestParameterized`; AC-16/17 `TestSampleProperty`, `TestParameterized`, `TestParameterizedDelivery`.

Chưa làm: scene Godot của widget (F063).

## 6. Benchmark T031 (2026-12-07, local, worktree `lrnflags`)

`go test -run '^$' -bench . -benchmem -count 3 -cpu 1 ./modules/learning/internal/domain/question/widget/` (`replay_bench_test.go`, fixture tổng hợp R17: `balance_scale@1.0` ở giới hạn schema 10 + 10 quả cân, `max_moves` 50; câu tham số hóa của `TestSampleProperty`). Máy dev i7-1165G7, Windows, **CPU 100 % do agent khác chạy song song** — số dưới là cận trên; `p99-ns` đo từng lần gọi (2.000 lần) nên bị lát cắt lập lịch ~1 ms của Windows chi phối.

| Benchmark | ns/op (3 lần) | p99 | B/op · allocs/op | Mục tiêu plan |
|---|---|---|---|---|
| `BenchmarkBalanceScaleReplay` (replay 50 thao tác + `Same`) | 46.155 – 78.275 | ≈ 1,0 ms | 2.200 · 40 | — |
| `BenchmarkInteractiveGrade/log=10` (`Registry.Grade`, `require_action_log`) | 213.026 – 258.056 | 1,5 – 2,1 ms | 10.777 · 151 | < 5 ms p99 ✅ |
| `BenchmarkInteractiveGrade/log=50` (log dài nhất widget chấp nhận) | 558.248 – 673.629 | 12,4 – 17,5 ms | 36.763 · 396 | < 5 ms p99 — trung bình đạt, p99 chưa kết luận được trên máy bận |
| `BenchmarkInteractiveGradeMaxLog` (log 500 thao tác = `MaxActionLog`, giải mã rồi bị từ chối vì quá `max_moves`) | 4,2 – 13,8 ms | 29 – 57 ms | 296.511 · 3.045 | < 5 ms p99 — **chưa đạt trên máy bận** (chi phí giải mã JSON chặt 500 thao tác) |
| `BenchmarkParamsSample` (sinh tham số, seed mới mỗi lần) | 61.671 – 68.226 | ≈ 1,0 ms | 5.910 · 245 | < 2 ms p99 ✅ |
| `BenchmarkParamsExpand` (thế giá trị vào đề) | 51.896 – 68.552 | 1,0 – 1,5 ms | 1.620 · 47 | — |

Kết luận: chấm `interactive` thường gặp và sinh tham số đạt mục tiêu ngay cả trên máy bận; đường log 500 thao tác (đầu vào xấu nhất API nhận) cần đo lại p99 trên máy đo tải F132 (OQ F023-7 "chạy cùng đợt đo tải F132"). Nếu vẫn vượt 5 ms: kiểm số thao tác so với `max_moves` của widget trước khi giải mã `args` (việc tiếp theo, chưa làm).
