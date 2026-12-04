# Quickstart: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F105, F106, F107, F074 (và F077, F108, F123, F079 cho phần điểm mùa, Ranking Rules, hộp thông báo, khung workspace A).
- Lệnh: `make up`, `make migrate`, `make seed`, `make run-core-api`, `make run-worker PROFILE=events`, `make run-worker PROFILE=jobs`, `pnpm --filter portal dev` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); workspace A qua gateway nội bộ local.
- Tài khoản demo: `sa.admin`, `sa.admin2` (System Admin — hai người cho four-eyes), `ad.truong.a` (School Admin), `ad.donvi` (Tenant Admin), `sm.antoan` (Safety Moderator), học sinh `hs.an.3a`, `hs.binh.3a` (giải khối 3). Không thêm seed `hs.em.7a` [Confirmed — owner 2026-12-04]: chỉ dùng tài khoản có sẵn. Hai học sinh của một trận 1v1 ranked phải ghép được (H1: cùng khối, hoặc ±1 khối trong cùng dải 6–7 / 8–9 sau `grade_window_g6_9` — `hs.dung.7a` ghép được với `hs.giang.6a`, **không** với `hs.khanh.8a` vì khác dải) và môn/khối phải có câu thi đấu đã phát hành. Seed local chỉ có câu Toán khối 3 (trận khối 6–9 kết thúc `plan_failure`), nên lượt chạy thật dùng **bot tổng hợp** tenant `common` `lb.f142.001`–`003` (khối 3, System Admin tạo qua `createCommonTenantStudents`, mật khẩu đặt lại mỗi lượt, giữ trong RAM — R17): vô hiệu trận không hoàn tác được, không bao giờ vô hiệu trận thuộc lịch sử seed. Trong bảng dưới, "học sinh A/B" là hai người chơi của trận đó.
- Đồng hồ giả (`EW_CLOCK_FAKE=1` trong test integration) để dựng chuỗi trận nhiều tuần.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Trận 1v1 ranked học sinh A – học sinh B; bot test của A gửi câu trả lời cho câu chưa được phát | `integrity_signals` có dòng; một mục `open` cho trận; rating/points/XP như trận thường | F142-AC-01 |
| 2 | Thêm tín hiệu thứ hai cho cùng trận; chạy lại `RecordResult` (replay) | Vẫn một mục, `signal_count = 2` | F142-AC-01 |
| 3 | `sa.admin` gọi `listIntegrityReviews` không `tenant_ids`, rồi với `tenant_ids` = tenant A | Thấy mục; audit `cross_tenant.accessed`; chỉ nickname + id | F142-AC-03 |
| 4 | `sa.admin` gọi `getIntegrityReview` | Dòng thời gian (giờ server, đúng/sai, latency), tín hiệu tóm tắt; không câu trả lời thô/chat/tên thật | F142-AC-04 |
| 5 | `sa.admin` mở mục thủ công cho một trận khác; đóng mục đó với ghi chú 9 ký tự rồi 20 ký tự; đóng lại lần nữa | `201`; `422 VALIDATION_FAILED`; `200 dismissed` + audit; `422 INVALID_STATE_TRANSITION` | F142-AC-05 |
| 6 | `sa.admin` `createMatchVoid` cho trận ở bước 1 (`answer_timing`, ghi chú); gọi lại cùng key + body; cùng key khác body; `sa.admin` tạo đề xuất thứ hai khác key | `202 pending_approval`; replay `Idempotent-Replayed: true`; `409 IDEMPOTENCY_KEY_REUSED`; `409 MATCH_VOID_EXISTS` | F142-AC-06, F142-AC-10 |
| 7 | Đề xuất cho trận bot, trận friend duel, trận `cancelled`; cho trận 31 ngày trước (đồng hồ giả); cho trận của mùa đã kết thúc | `422 MATCH_NOT_VOIDABLE` ×3; `422 MATCH_VOID_WINDOW_CLOSED` ×2 | F142-AC-07 |
| 8 | `sa.admin` tự duyệt / tự từ chối đề xuất của mình | `403 PERMISSION_DENIED` | F142-AC-08, F142-AC-09 |
| 9 | `sa.admin2` duyệt (hai request song song khác key) | Một `200 approved`, một `422 INVALID_STATE_TRANSITION`; một `match.voided` trong outbox; metric `eduworld_matches_voided_total{mode="battle_1v1"}` +1 | F142-AC-08, F142-AC-10, F142-AC-13 |
| 10 | Trận khác: `sa.admin` đề xuất, `sa.admin2` từ chối với ghi chú | `rejected`; mục về `open`; không bút toán, không event; metric không đổi | F142-AC-09, F142-AC-13 |
| 11 | `ad.truong.a`, `ad.donvi`, `sm.antoan`, tài khoản `competition_admin` gọi từng operation; gọi qua gateway public; token game của `hs.an.3a` | `403 PERMISSION_DENIED` + `authz.denied`; `404` tại APISIX; `403` | F142-AC-11 |
| 12 | Tạo role tenant tùy biến chứa `competition.match.void` | `422 PERMISSION_NOT_ALLOWED_FOR_SCOPE` | F142-AC-11 |
| 13 | `sa.admin2` duyệt với `X-Tenant-Id` = tenant B cho đề xuất của tenant A; repository đọc thẳng `match_voids` với tenant B | `404`; RLS trả 0 dòng | F142-AC-12 |
| 14 | Dựng chuỗi 5 trận rated cho học sinh B (có 2 tuần không chơi), vô hiệu trận 2 | Rating/RD/volatility khớp Glicko-2 chạy lại không có trận 2 (< 0.01); `games_played` −1; `rating_changes` gốc không đổi; `rating.recomputed` một lần | F142-AC-14, F142-AC-15, F142-AC-17 |
| 15 | Trong lúc tính lại (chặn ở điểm test), học sinh B kết thúc trận mới | Trận mới áp lên giá trị đã tính lại; không mất cập nhật | F142-AC-15 |
| 16 | Đối thủ của trận 3–5 | Rating không đổi | F142-AC-16 |
| 17 | Học sinh B online trong Đấu trường | Nhận `competition.tier.updated` (chỉ tier) | F142-AC-17 |
| 18 | Giao lại `match.voided` cho consumer; job `rating-recompute-retry` chạy; vô hiệu thêm trận 4 của cùng chuỗi | Không thêm bước; chuỗi bỏ cả trận 2 và 4; trận giải → `not_applicable` | F142-AC-18 |
| 19 | Trận cho mỗi người +30 Points; duyệt vô hiệu | Ledger có `match_void` −30; tổng mùa giảm 30 (không âm); `competition_points.awarded` `source_type = match_void` | F142-AC-19 |
| 20 | Trận của tuần trước (kỳ tuần đã đóng), mùa còn mở; duyệt | Snapshot tuần trước không đổi; bảng mùa giảm; `FLUSHALL` Valkey → dựng lại cho cùng giá trị | F142-AC-20 |
| 21 | Module game: trận đã cộng điểm season track cho hai học sinh; duyệt | Bút toán bù điểm mùa, bậc đã đạt giữ nguyên, phần thưởng đã nhận còn; giao lại event không ghi thêm | F142-AC-21 |
| 22 | So dữ liệu learning của trận (attempt, evidence, mastery) trước và sau | Giống hệt | F142-AC-22 |
| 23 | `sa.admin` mở `getMatchVoid` (facade game trả `done`); tắt module game giả lập lỗi facade | `game_compensation.status = done`; rồi `unavailable`, phần còn lại vẫn trả | F142-AC-23, F142-AC-30 |
| 24 | Giải khối 3 của `hs.an.3a` đã `rewarded`; vô hiệu trận bán kết | `bracket_nodes`, `tournament_results`, thưởng không đổi; portal thấy ghi chú; `hs.an.3a` đọc bracket không có ghi chú | F142-AC-24, F142-AC-25 |
| 25 | Hộp thông báo của học sinh A và B | Mỗi người đúng một thông báo `match_result_adjusted` giống nhau, không tên/lý do; lịch sử trận `result_adjusted = true` | F142-AC-26, F142-AC-27 |
| 26 | `sa.admin` mở `/game-ops/integrity`: lọc, "Tải thêm", dropdown tenant tìm kiếm; đề xuất; `sa.admin2` duyệt trên UI; `ad.truong.a` mở đường dẫn | Bảng, ngăn chi tiết, form có bộ đếm; nút duyệt ẩn với người đề xuất; trạng thái hệ quả; trang 403 không tải chunk | F142-AC-28, F142-AC-29, F142-AC-30 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=competition && make gen-check MOD=game
make test MOD=competition            # ranking.Replay unit + property test, domain integrity
make test-integration MOD=competition # TestF142* (PostgreSQL + NATS + Valkey, đồng hồ giả)
make test-integration MOD=game        # TestF142MatchVoidCompensation
make test-integration MOD=chat        # TestF142NotifyMatchVoid
make test-contract                    # facade getMatchVoidCompensation (bên gọi + bên nhận)
make arch-check                       # chỉ ApproveMatchVoid ghi hệ quả; không import chéo
make specs-lint
make web-test                         # portal game-ops/integrity (MOCK backend test-only)
make godot-test                       # khóa dịch + nhãn result_adjusted
```

## 4. Bằng chứng cần nộp

- Số test pass/fail cho từng lệnh trên; bảng AC → test trong [tasks.md](tasks.md).
- `trace_id` của kịch bản 9 và 14; ảnh màn hình kịch bản 25 (hộp thông báo trong game) và 26 (portal).
- Kết quả property test 200 chuỗi (SC-002) và đo thời gian tính lại p95 (SC-003).
