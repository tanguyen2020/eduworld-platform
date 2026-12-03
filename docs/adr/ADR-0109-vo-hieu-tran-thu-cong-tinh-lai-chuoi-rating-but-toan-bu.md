# ADR-0109 — Vô hiệu kết quả trận do gian lận: chỉ thủ công, tính lại chuỗi rating, bút toán bù

> **Trạng thái:** Accepted · **Ngày:** 2026-12-03 · **OQ:** OQ-26 ([Confirmed — owner "chốt hết", 2026-12-03]) · **Bổ sung:** [ADR-0018](ADR-0018-glicko-2-cho-game-rating-tach-biet-learning-mastery.md) (cách hoàn tác Game Rating), áp [ADR-0049](ADR-0049-so-cai-phan-thuong-va-tien-te-trong-game-reward-currency-led.md) (bút toán bù) · **Tài liệu:** [ANTI_CHEAT §9](../10-security/ANTI_CHEAT.md#9-xử-lý-vi-phạm-thân-thiện-với-trẻ) · [COMPETITION_SYSTEM §7.5](../01-game-design/COMPETITION_SYSTEM.md#75-trận-bị-vô-hiệu-tính-lại-chuỗi-rating-adr-0109) · [F142](../../specs/142-match-void-review/spec.md) · [Chỉ mục ADR](README.md)

## Bối cảnh

ANTI_CHEAT §9 mức 2 cho phép "vô hiệu kết quả thi đấu" khi có bằng chứng gian lận mạnh nhưng ghi người quyết định là "Tự động", mâu thuẫn §6 ("không tự động phạt"). Học sinh 6–15 tuổi hay dùng chung máy phòng tin và chung IP NAT, nên tín hiệu tự động có tỉ lệ dương tính giả đáng kể; phạt sai một đứa trẻ gây hại lớn hơn để sót một trận.

ADR-0018 chọn Glicko-2 theo `(student, mode, subject, season)`, mỗi trận là một rating period, nhưng không nói cách hoàn tác. Trừ lại `rating_delta` của trận bị vô hiệu là sai khi người chơi đã có trận sau: Glicko-2 phi tuyến (RD và volatility sau trận bị vô hiệu đã làm đổi mọi lần cập nhật sau). Competition Points, XP và điểm mùa là sổ cái append-only (ADR-0028, ADR-0049), không được sửa dòng cũ. Bracket giải đã đẩy người thắng sang vòng sau và có thể đã trao thưởng.

PRD chưa có FR và chưa feature nào sở hữu việc này (OQ-26). Owner chốt theo phương án mặc định ngày 2026-12-03.

## Quyết định

1. **Chỉ vô hiệu thủ công.** Không consumer, job hay use case nào vô hiệu trận, đổi kết quả, rating, điểm, XP hay bracket từ tín hiệu tự động. Tín hiệu (`competition.integrity_signals`, ANTI_CHEAT §6) chỉ mở **mục hàng đợi xem xét** (`integrity_review`, một mục mở cho mỗi trận) theo ngưỡng `integrity_review_min_score`; System Admin cũng mở mục thủ công được (ví dụ khi nhà trường báo).
2. **Ai quyết định.** Vận hành platform qua route `/api/v1/game-admin/*` (chỉ gateway nội bộ, `azp = eduworld-portal`, role platform — R20). Permission mới `competition.integrity.read` (xem hàng đợi) và `competition.match.void` (đề xuất, duyệt, từ chối vô hiệu, đóng mục) là **platform-only** (thêm vào `platformOnlyCodes` của catalog, role tenant không bao giờ có). Dữ liệu trận là dữ liệu tenant, nên chỉ `system_admin` (role platform duy nhất đọc liên tenant, R8/R20) giữ hai quyền này: danh sách đọc liên tenant bằng `CrossTenantScope` lý do `system_admin_cross_tenant` (có audit), mọi thao tác ghi gửi `X-Tenant-Id` = tenant của trận. Không thêm reason bypass mới (ADR-0089).
3. **Hai người duyệt (four-eyes, theo ADR-0049).** Người thứ nhất đề xuất với `reason_code` (danh sách đóng) và ghi chú 10–1000 ký tự → `pending_approval`; người thứ hai (khác người đề xuất) duyệt hoặc từ chối. Mọi lệnh ghi bắt buộc `Idempotency-Key` và ghi audit (R10). Chỉ trận đã có kết quả và đáng giá trị thi đấu (ranked hoặc trận giải) mới vô hiệu được; mỗi trận tối đa một lần vô hiệu được duyệt.
4. **Cửa sổ.** Chỉ vô hiệu được khi `now ≤ ended_at + match_void_window_days` **và** mùa của trận còn `active`. Ngoài cửa sổ, mục chỉ đóng được kèm ghi chú: lịch sử mùa đã chốt (`season_results`, thưởng cuối mùa) không bao giờ bị mở lại.
5. **Game Rating — tính lại chuỗi, không trừ delta.** Khi duyệt vô hiệu một trận `rated`, với mỗi người tham gia và khóa rating của trận: lấy trạng thái `before` của trận bị vô hiệu sớm nhất trong chuỗi của khóa đó, rồi phát lại (replay) theo thứ tự `ended_at` mọi trận rated sau đó của người đó trong cùng khóa, **bỏ qua mọi trận đã vô hiệu**. Mỗi bước dùng đúng hàm `glicko2.Update` hiện hành, tham số Ranking Rules version đã ghim của trận đó, tham số đối thủ **đã ghi tại thời điểm trận** (đối thủ ảo của Team Battle tính lại từ giá trị đã ghi), kết quả trận đã ghi, và số bước "no games" RD hằng tuần nằm giữa hai trận (đếm theo lịch job RD, áp cùng hàm). Sau trận cuối, các bước "no games" tới hiện tại cũng áp lại. `games_played`, provisional, tier (có hysteresis) và `peak_tier_code` tính lại theo chuỗi mới.
   - **Không lan truyền sang đối thủ** của các trận sau: rating của người không tham gia trận bị vô hiệu giữ nguyên, vì kết quả các trận đó vẫn hợp lệ và lan truyền sẽ không có điểm dừng.
   - `rating_changes` gốc không sửa, không xóa; các bước tính lại ghi vào bảng append-only riêng; `ratings` (read model) đổi trong **một transaction có khóa dòng** của khóa rating, nên `match.completed` đến cùng lúc được áp lên giá trị mới (không mất cập nhật). Tính lại idempotent theo `(void_id, khóa rating)` và cho cùng kết quả khi chạy lại. Phát `rating.recomputed`; học sinh chỉ nhận tier (FR-RNK-003).
6. **Competition Points — bút toán bù.** Trong transaction duyệt, mỗi người tham gia nhận một bút toán `source_type = match_void` bằng âm tổng bút toán của trận đó; tổng mùa không xuống dưới 0; không hoàn lại trần ngày; không sửa dòng cũ.
7. **Leaderboard.** Bút toán bù tính vào **các kỳ của trận gốc** (ngày của trận): kỳ còn mở cập nhật ngay (Valkey) và khi dựng lại từ ledger; kỳ đã đóng giữ nguyên snapshot (lịch sử không sửa). Bảng XP bạn bè áp bút toán bù XP theo cùng quy tắc.
8. **XP, điểm mùa và điểm sự kiện (module game).** Module game tiêu thụ `match.voided` và ghi bút toán bù (`reason_code = adjustment`, `source_type = match_void`) cho mọi bút toán XP, điểm season track, điểm sự kiện có nguồn là trận đó, idempotent theo `(void_id, bút toán gốc)`. Không cần duyệt lại ở module game vì đã qua hai người duyệt ở bước 3. Không giảm level, bậc season track, mốc sự kiện đã đạt; không thu hồi phần thưởng đã nhận; không đưa số dư xuống âm. Xu và vật phẩm không có nguồn trực tiếp từ trận trong Release 1.0; nếu sau này có, thu hồi qua bút toán bù có duyệt của module game.
9. **Bracket giải.** Không đổi người thắng, trạng thái, nút kế tiếp của vòng đã qua, không đổi `tournament_result` hay thưởng giải; chỉ thêm **ghi chú** append-only vào nút (thấy trong portal). Sửa kết quả nút vẫn chỉ qua `override` của người tổ chức trong cửa sổ khiếu nại (COMPETITION_SYSTEM §10.7).
10. **Learning record không đổi.** Module learning không tiêu thụ `match.voided`; attempt, evidence, mastery của trận giữ nguyên (ADR-0018: học tập tách khỏi thi đấu).
11. **Thông báo không bêu tên.** Mọi người tham gia trận (cả người không vi phạm) nhận cùng một thông báo trung tính trong hộp thông báo của game: kết quả trận đã được kiểm tra lại và điều chỉnh; không có từ "gian lận", không nêu ai, không nêu lý do; không push ngoài game. Lịch sử trận của học sinh chỉ có cờ "đã điều chỉnh".
12. **Quan sát.** `eduworld_matches_voided_total{mode}` tăng đúng một lần mỗi lần duyệt vô hiệu (không tăng khi đề xuất, từ chối hay replay idempotent).

## Hệ quả

(+) Không đứa trẻ nào bị phạt bởi thuật toán; mọi vô hiệu có hai người chịu trách nhiệm, lý do và audit.
(+) Rating sau vô hiệu bằng đúng rating khi trận đó chưa từng diễn ra (với đối thủ giữ nguyên), không sai số tích lũy của cách trừ delta.
(+) Sổ cái và lịch sử (rating_changes, snapshot kỳ đã đóng, bracket, season_results) không bị sửa; mọi điều chỉnh truy vết được.
(−) Phải lưu đủ dữ liệu để phát lại (giá trị `before` của đối thủ, version Ranking Rules của từng trận, lịch job RD) và chạy tính lại bất đồng bộ; trong vài giây sau khi duyệt, rating chưa phản ánh vô hiệu.
(−) Đối thủ ở các trận sau không được tính lại nên chuỗi của họ hơi lệch so với "thế giới không có trận gian lận" — chấp nhận để giới hạn phạm vi ảnh hưởng.
(−) Hai quyền mới chỉ System Admin giữ; cần hai System Admin cho mỗi vô hiệu.

## Phương án đã loại

- **Trừ `rating_delta` của trận bị vô hiệu:** sai khi đã có trận sau (RD, volatility, kỳ vọng thắng đã đổi), có thể đưa RD ra ngoài [RD min, RD max].
- **Tính lại lan truyền cho mọi người chơi bị ảnh hưởng gián tiếp:** không có điểm dừng, đổi rating của trẻ không liên quan, chi phí không giới hạn.
- **Vô hiệu tự động khi đủ tín hiệu:** dương tính giả cao ở môi trường dùng chung máy, trái nguyên tắc không phạt bằng thuật toán (ANTI_CHEAT §6).
- **Sửa hoặc xóa `rating_changes`, dòng ledger, snapshot:** trái ADR-0028, ADR-0049; mất truy vết.
- **Đổi kết quả bracket đã qua:** giải có thể đã trao thưởng và vòng sau đã đấu; đảo ngược làm hỏng trải nghiệm của nhiều trẻ khác.
- **Cho `competition_admin` (role platform không có membership tenant) vô hiệu:** cần lý do bypass mới để đọc dữ liệu tenant, trái R20 và ADR-0089.

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-12-03 | Tạo ADR (Accepted) | OQ-26, [Confirmed — owner "chốt hết", 2026-12-03] |
