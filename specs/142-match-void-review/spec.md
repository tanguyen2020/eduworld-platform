# Feature Specification: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Feature Branch**: `142-match-void-review` · **Created**: 2026-12-03 · **Status**: Ready · **Module**: module `competition` + module `game` + module `chat` + `src/cms/frontend/apps/portal` · **Mốc**: M4b · **Phụ thuộc**: F105, F106, F107, F074
**Input**: Đóng OQ-26 theo phương án mặc định ([ADR-0109](../../docs/adr/ADR-0109-vo-hieu-tran-thu-cong-tinh-lai-chuoi-rating-but-toan-bu.md), [Confirmed — owner "chốt hết", 2026-12-03]). Tín hiệu gian lận thi đấu chỉ mở hàng đợi xem xét; System Admin đề xuất vô hiệu một trận, System Admin thứ hai duyệt; hệ quả: tính lại chuỗi Game Rating, bút toán bù Competition Points/XP/điểm mùa, cập nhật bảng xếp hạng kỳ còn mở, ghi chú bracket, thông báo trung tính cho học sinh; màn xem xét trong Game Operations Console. FR nguồn: FR-CMP-007, FR-CMP-008, FR-CMP-009.

## Clarifications

### Session 2026-12-03 (OQ-26 — [Confirmed — owner "chốt hết", 2026-12-03])

- Q: Ai quyết định vô hiệu, có tự động không? → A: Chỉ thủ công (ADR-0109 mục 1–3). Tín hiệu tự động chỉ mở mục hàng đợi; System Admin đề xuất, System Admin thứ hai duyệt (four-eyes như bút toán bù ADR-0049). [ANTI_CHEAT §9](../../docs/10-security/ANTI_CHEAT.md#9-xử-lý-vi-phạm-thân-thiện-với-trẻ) mức 2 đã sửa khớp §6.
- Q: Vì sao chỉ `system_admin`, không phải `competition_admin`? → A: Trận, rating, ledger là dữ liệu tenant; chỉ `system_admin` đọc liên tenant (R8, R20). Quyền mới `competition.integrity.read`, `competition.match.void` là platform-only (`platformOnlyCodes`), không thêm reason bypass (ADR-0089). Thao tác ghi gửi `X-Tenant-Id` = tenant của trận.
- Q: Hoàn tác rating khi đã có trận sau? → A: Tính lại chuỗi từ trận bị vô hiệu, đối thủ giữ giá trị đã ghi, không lan truyền ([COMPETITION_SYSTEM §7.5](../../docs/01-game-design/COMPETITION_SYSTEM.md#75-trận-bị-vô-hiệu-tính-lại-chuỗi-rating-adr-0109), ADR-0109 mục 5).
- Q: Trận nào vô hiệu được? → A: Trận đã có kết quả (`status = completed`) và `ranked = true` hoặc là trận giải; trong `match_void_window_days` kể từ `ended_at` và khi mùa của trận còn `active`. Trận bot, unranked không phải giải, friend duel, trận `cancelled`/`aborted` → `422 MATCH_NOT_VOIDABLE`.
- Q: XP, Xu, vật phẩm, thưởng? → A: Module game bù XP, điểm season track, điểm sự kiện có nguồn là trận; không giảm level/bậc/mốc đã đạt, không thu hồi thưởng đã nhận, không đưa số dư âm. Trận không cấp Xu/vật phẩm trực tiếp trong Release 1.0 (ADR-0109 mục 8). Đóng góp mục tiêu cộng đồng của sự kiện không thu hồi (tập thể, không phải điểm cá nhân).
- Q: Thông báo cho học sinh nói gì? → A: Mọi người tham gia nhận cùng một thông báo trung tính (`kind = match_result_adjusted`), câu ở [ANTI_CHEAT §9.1](../../docs/10-security/ANTI_CHEAT.md#91-quy-trình-vô-hiệu-kết-quả-trận-confirmed--owner-chốt-hết-2026-12-03); không có từ "gian lận", không nêu ai, không nêu lý do. Nhà trường không nhận thông báo vụ việc cho vô hiệu thi đấu.
- Q: Bracket hiển thị gì? → A: Ghi chú chỉ trong portal (người tổ chức, System Admin); bracket của học sinh không đổi (không bêu tên).

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Tín hiệu tự động chỉ mở hàng đợi xem xét (Priority: P1) 🎯 MVP

Trong một trận 1v1 ranked giữa `hs.dung.7a` và `hs.em.7a`, server ghi tín hiệu `answer_before_shown` cho `hs.em.7a`. Hệ thống mở một mục xem xét cho trận, không đổi gì của trận. System Admin `sa.admin` mở màn "Vi phạm thi đấu", thấy mục, xem tóm tắt bằng chứng, rồi đóng mục vì là trường hợp phòng máy dùng chung.

**Why this priority**: FR-CMP-007 — không đứa trẻ nào bị phạt bởi thuật toán; hàng đợi là đầu vào của mọi quyết định thủ công.

**Independent Test**: Ghi tín hiệu cho một trận ranked → có đúng một mục `open`, rating/points/XP/bracket của trận không đổi; `sa.admin` liệt kê, xem chi tiết, đóng mục có ghi chú → audit `integrity_review.dismissed`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-01 | KHI tín hiệu của một trận đã có kết quả, ranked hoặc trận giải, làm tổng `score` của trận đạt `integrity_review_min_score`, HỆ THỐNG PHẢI mở đúng một mục xem xét `open` cho trận (tín hiệu sau gắn vào mục đang mở, chạy lặp không tạo mục thứ hai) và PHẢI không đổi kết quả, rating, Competition Points, XP hay bracket của trận | FR-CMP-007 · [ANTI_CHEAT §9.1](../../docs/10-security/ANTI_CHEAT.md#91-quy-trình-vô-hiệu-kết-quả-trận-confirmed--owner-chốt-hết-2026-12-03) | — |
| F142-AC-02 | HỆ THỐNG PHẢI chỉ áp hệ quả vô hiệu trong use case duyệt của người thứ hai: không consumer, job hay use case nào khác ghi `match_voids` trạng thái `approved`, bút toán `match_void` hay tính lại rating (test kiến trúc theo import và theo đường ghi) | FR-CMP-007 · ADR-0109 mục 1 | — |
| F142-AC-03 | KHI System Admin có `competition.integrity.read` gọi `listIntegrityReviews` (lọc `status`, `mode`, `tenant_ids`, trang keyset), HỆ THỐNG PHẢI trả mục mới nhất trước với tóm tắt trận, số tín hiệu theo loại, `voidable_until`, chỉ `student_id` + nickname + `school_id` của người tham gia; vắng `tenant_ids` PHẢI đọc liên tenant qua `CrossTenantScope` lý do `system_admin_cross_tenant` có audit | FR-CMP-007 · AGENTS R8, R20 · ADR-0109 mục 2 | — |
| F142-AC-04 | KHI System Admin gọi `getIntegrityReview`, HỆ THỐNG PHẢI trả dòng thời gian trận (câu, thời điểm phát/trả lời theo đồng hồ server, đúng/sai) và tín hiệu kèm `evidence` đã tóm tắt, và PHẢI không chứa câu trả lời thô, đáp án, nội dung chat hay tên thật (R14, R6) | FR-CMP-007 · AGENTS R6, R14 | — |
| F142-AC-05 | KHI System Admin có `competition.match.void` gọi `createIntegrityReview` cho một trận chưa có mục mở, HỆ THỐNG PHẢI mở mục `source = manual`; KHI gọi `dismissIntegrityReview` với ghi chú 10–1000 ký tự, HỆ THỐNG PHẢI đóng mục `dismissed`, ghi audit, không hệ quả lên trận; mục đã đóng PHẢI trả `422 INVALID_STATE_TRANSITION` | FR-CMP-007 · ANTI_CHEAT §9.1 | — |

---

### User Story 2 — Vô hiệu trận thủ công, hai người duyệt (Priority: P1)

`sa.admin` mở mục của trận, chọn "Đề xuất vô hiệu", chọn lý do `answer_timing`, ghi chú bằng chứng. `sa.admin` không duyệt được đề xuất của chính mình; `sa.admin2` xem và duyệt. Hệ quả áp ngay; đề xuất trùng hay gửi lại không áp hai lần.

**Why this priority**: FR-CMP-008 — quyết định có hai người chịu trách nhiệm, có lý do, idempotent, audit (R10, R20).

**Independent Test**: `sa.admin` tạo đề xuất (202 `pending_approval`) → `sa.admin` duyệt bị 403 → `sa.admin2` duyệt (200 `approved`) → trận có một `match_voids` approved, outbox một `match.voided`, metric tăng 1; vai trò tenant và role platform khác bị 403/404.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-06 | KHI System Admin có `competition.match.void` gọi `createMatchVoid` (`match_id`, `review_id?`, `reason_code` thuộc danh sách đóng, `reason_note` 10–1000 ký tự, `Idempotency-Key`, `X-Tenant-Id` = tenant của trận), HỆ THỐNG PHẢI tạo đề xuất `pending_approval`, chuyển mục xem xét sang `void_requested`, ghi audit `match_void.requested` và trả `202`; trận đã có đề xuất `pending_approval` hoặc vô hiệu `approved` PHẢI trả `409 MATCH_VOID_EXISTS` | FR-CMP-008 · ADR-0109 mục 3 · AGENTS R10 | — |
| F142-AC-07 | NẾU trận chưa có kết quả, `cancelled`/`aborted`, là trận bot, friend duel hoặc unranked không phải trận giải, THÌ HỆ THỐNG PHẢI trả `422 MATCH_NOT_VOIDABLE`; NẾU `now > ended_at + match_void_window_days` hoặc mùa của trận không còn `active` (lúc đề xuất hoặc lúc duyệt), THÌ HỆ THỐNG PHẢI trả `422 MATCH_VOID_WINDOW_CLOSED` | FR-CMP-008 · ANTI_CHEAT §9.1 · ADR-0109 mục 4 | — |
| F142-AC-08 | KHI một System Admin khác người đề xuất gọi `approveMatchVoid` (`Idempotency-Key`), HỆ THỐNG PHẢI trong **một transaction**: chuyển đề xuất sang `approved`, mục xem xét sang `voided`, ghi bút toán bù Competition Points, tạo việc tính lại rating cho mỗi khóa rating bị ảnh hưởng, ghi ghi chú bracket (nếu là trận giải), ghi outbox `match.voided` và audit `match_void.approved`; NẾU người duyệt là người đề xuất THÌ PHẢI trả `403 PERMISSION_DENIED`; đề xuất đã xử lý PHẢI trả `422 INVALID_STATE_TRANSITION` | FR-CMP-008 · ADR-0109 mục 3, 6 · ADR-0049 | — |
| F142-AC-09 | KHI người thứ hai gọi `rejectMatchVoid` với ghi chú 10–1000 ký tự, HỆ THỐNG PHẢI chuyển đề xuất sang `rejected`, mục xem xét về `open`, ghi audit `match_void.rejected`, không ghi bút toán, không phát `match.voided`; người đề xuất tự từ chối PHẢI trả `403 PERMISSION_DENIED` | FR-CMP-008 · ADR-0109 mục 3 | — |
| F142-AC-10 | KHI cùng `Idempotency-Key` và cùng body gửi lại `createMatchVoid`/`approveMatchVoid`/`rejectMatchVoid`/`dismissIntegrityReview`, HỆ THỐNG PHẢI trả lại phản hồi đã lưu kèm `Idempotent-Replayed: true` và không áp hệ quả lần hai; cùng key khác body PHẢI trả `409 IDEMPOTENCY_KEY_REUSED`; hai lần duyệt song song khác key PHẢI chỉ một lần thành công (ràng buộc một vô hiệu `approved` mỗi trận) | FR-CMP-008 · AGENTS R10 · ADR-0010 | — |
| F142-AC-11 | HỆ THỐNG PHẢI từ chối mọi operation `/api/v1/game-admin/integrity-reviews*`, `/match-voids*`: qua gateway public → `404`; token game (`eduworld-game-backend`) hoặc học sinh → `403`; role tenant (`tenant_admin`, `school_admin`, `academic_manager`, `tenant_content_editor`, `tenant_content_reviewer`) và role platform không có quyền (`competition_admin`, `liveops`, `safety_moderator`) → `403 PERMISSION_DENIED` + audit `authz.denied`; và PHẢI không bao giờ cho role tenant giữ `competition.integrity.read`/`competition.match.void` (catalog kiểm lúc khởi động, `422 PERMISSION_NOT_ALLOWED_FOR_SCOPE` khi lưu role, trigger DB) | FR-CMP-008 · AGENTS R7, R20 · ADR-0027 | — |
| F142-AC-12 | NẾU `X-Tenant-Id` của thao tác ghi khác tenant của trận/đề xuất/mục, THÌ HỆ THỐNG PHẢI trả `404 NOT_FOUND` (không lộ tồn tại); RLS PHẢI chặn đọc chéo tenant khi bỏ qua tầng ứng dụng (test repository trực tiếp) | AGENTS R8 · NFR-SEC-006 · ADR-0005 | — |
| F142-AC-13 | KHI một vô hiệu được duyệt, HỆ THỐNG PHẢI tăng `eduworld_matches_voided_total{mode}` đúng 1 và PHẢI không tăng khi đề xuất, từ chối hay replay idempotent | FR-CMP-008 · [ANTI_CHEAT §10](../../docs/10-security/ANTI_CHEAT.md#10-audit--quan-sát) | — |

---

### User Story 3 — Tính lại chuỗi Game Rating (Priority: P1)

`hs.em.7a` đã chơi thêm 3 trận ranked sau trận bị vô hiệu. Sau khi duyệt, rating của `hs.em.7a` và `hs.dung.7a` được tính lại như thể trận đó chưa từng có; đối thủ của 3 trận sau giữ nguyên rating.

**Why this priority**: FR-CMP-009 — đúng toán học của Glicko-2 (ADR-0109 mục 5, bổ sung ADR-0018); trừ delta sẽ sai.

**Independent Test**: Dựng chuỗi 5 trận rated cho một học sinh (đồng hồ giả, có tuần không chơi), vô hiệu trận 2 → rating/RD/volatility sau tính lại bằng Glicko-2 chạy lại từ đầu trên chuỗi không có trận 2 (sai số < 0.01); rating đối thủ trận 3–5 không đổi; `rating_changes` gốc không đổi.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-14 | KHI một vô hiệu được duyệt cho trận `rated`, HỆ THỐNG PHẢI với mỗi người tham gia và khóa rating của trận phát lại chuỗi từ trạng thái `before` của trận bị vô hiệu sớm nhất, bỏ mọi trận đã vô hiệu, dùng Ranking Rules version đã ghim của từng trận, tham số đối thủ đã ghi lúc trận và các bước "no games" RD hằng tuần giữa hai trận; kết quả PHẢI bằng Glicko-2 chạy lại trên chuỗi không có trận bị vô hiệu với sai số < 0.01 cho rating, RD, volatility | FR-CMP-009 · ADR-0109 mục 5 · [COMPETITION_SYSTEM §7.5](../../docs/01-game-design/COMPETITION_SYSTEM.md#75-trận-bị-vô-hiệu-tính-lại-chuỗi-rating-adr-0109) · AC-RNK-007 | — |
| F142-AC-15 | HỆ THỐNG PHẢI không sửa hay xóa `rating_changes` gốc; mỗi bước tính lại PHẢI ghi vào sổ append-only riêng; `ratings` PHẢI đổi trong một transaction có khóa dòng của khóa rating, và một `match.completed` của cùng học sinh đến trong lúc tính lại PHẢI được áp lên giá trị đã tính lại (test race, không mất cập nhật) | FR-CMP-009 · ADR-0109 mục 5 · AGENTS R21 | — |
| F142-AC-16 | HỆ THỐNG PHẢI không đổi rating, RD, volatility, `games_played` của người không tham gia trận bị vô hiệu (đối thủ của các trận sau), kể cả khi họ là đối thủ trong chuỗi được phát lại | FR-CMP-009 · ADR-0109 mục 5 | — |
| F142-AC-17 | KHI một khóa rating tính lại xong, HỆ THỐNG PHẢI cập nhật `games_played` (bỏ trận bị vô hiệu), provisional, tier (có hysteresis) và `peak_tier_code` theo chuỗi mới, phát `rating.recomputed` một lần mỗi `(void_id, khóa rating)`, và học sinh online PHẢI chỉ nhận `competition.tier.updated` (tier, không số rating — FR-RNK-003) | FR-CMP-009 · FR-RNK-003 · COMPETITION_SYSTEM §7.4, §8.2 | — |
| F142-AC-18 | KHI việc tính lại chạy lại (consumer giao lại, job quét lại việc `pending`/`failed`), HỆ THỐNG PHẢI cho cùng kết quả và không ghi thêm bước; NẾU chuỗi có nhiều trận đã vô hiệu, THÌ HỆ THỐNG PHẢI bỏ qua tất cả và bắt đầu từ trận vô hiệu sớm nhất; NẾU trận không `rated` (trận giải, unranked), THÌ việc tính lại PHẢI ghi `not_applicable` và rating không đổi | FR-CMP-009 · ADR-0109 mục 5 | — |

---

### User Story 4 — Bút toán bù điểm, XP và bảng xếp hạng (Priority: P2)

Sau khi duyệt, điểm thi đấu mùa của hai học sinh giảm đúng phần điểm của trận; bảng tuần đang mở cập nhật, bảng tuần trước (đã đóng) giữ nguyên; điểm season track từ trận được bù mà bậc đã đạt giữ nguyên; bài làm trong trận vẫn tính cho học tập.

**Why this priority**: FR-CMP-009 — sổ cái append-only (ADR-0049, ADR-0028), lịch sử không sửa, học tập tách khỏi thi đấu (ADR-0018).

**Independent Test**: Trận cho mỗi người +30 Points và điểm season track → duyệt vô hiệu → ledger có bút toán `match_void` −30, tổng mùa giảm 30 (không âm), Valkey kỳ mở giảm, snapshot kỳ đóng không đổi, module game có bút toán bù điểm mùa và `xp.awarded` âm (nếu có XP), level/bậc không đổi, dữ liệu learning của trận không đổi.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-19 | KHI một vô hiệu được duyệt, HỆ THỐNG PHẢI ghi cho mỗi người tham gia một bút toán Competition Points `source_type = match_void` (`source_id = void_id`) bằng âm tổng bút toán của trận đó, PHẢI không đưa tổng mùa dưới 0, không hoàn lại trần ngày, không sửa dòng cũ, và phát `competition_points.awarded` với `source_type = match_void` | FR-CMP-009 · [COMPETITION_SYSTEM §8.3](../../docs/01-game-design/COMPETITION_SYSTEM.md#83-competition-points-confirmed) · ADR-0049 | — |
| F142-AC-20 | KHI bút toán bù Competition Points hoặc XP được ghi, HỆ THỐNG PHẢI tính nó vào các kỳ (ngày, tuần, tháng, mùa) của ngày trận gốc: kỳ còn mở PHẢI đổi ngay và job rebuild từ ledger PHẢI cho cùng giá trị; kỳ đã đóng PHẢI giữ nguyên `leaderboard_snapshots` | FR-CMP-009 · FR-LDB-002 · [COMPETITION_SYSTEM §9.3](../../docs/01-game-design/COMPETITION_SYSTEM.md#93-kiến-trúc-dữ-liệu) · AC-LDB-008 | — |
| F142-AC-21 | KHI module game nhận `match.voided`, HỆ THỐNG PHẢI ghi bút toán bù (`reason_code = adjustment`, `source_type = match_void`) cho mọi bút toán XP, điểm season track, điểm sự kiện có nguồn là trận, idempotent theo `(void_id, bút toán gốc)`; PHẢI không giảm level, bậc season track, mốc sự kiện đã đạt, không thu hồi thưởng đã nhận, không đưa số dư dưới 0; mỗi bút toán bù XP PHẢI phát `xp.awarded` (âm, `source_type = match_void`) | FR-CMP-009 · ADR-0109 mục 8 · [PROGRESSION_SYSTEM §3.3](../../docs/01-game-design/PROGRESSION_SYSTEM.md#33-sổ-cái-xp-adr-0049) · ADR-0049 | — |
| F142-AC-22 | HỆ THỐNG PHẢI không đổi attempt, câu trả lời, learning evidence, mastery của trận bị vô hiệu (module learning không tiêu thụ `match.voided`; test so sánh dữ liệu learning của trận trước và sau) | FR-CMP-009 · FR-CMP-004 · ADR-0018 · ADR-0109 mục 10 | — |
| F142-AC-23 | KHI module competition gọi facade `game.getMatchVoidCompensation(void_id)` (`x-allowed-callers: [competition]`), HỆ THỐNG PHẢI trả trạng thái và số bút toán bù XP/điểm mùa/điểm sự kiện đã ghi cho lần vô hiệu đó trong tenant của request; module khác gọi PHẢI bị `403 CALLER_NOT_ALLOWED`; facade test hai phía theo ví dụ trong spec internal | FR-CMP-009 · AGENTS R29 · ADR-0074 | — |

---

### User Story 5 — Bracket giữ nguyên, chỉ ghi chú (Priority: P2)

Trận bán kết của giải khối bị vô hiệu sau khi chung kết đã đấu. Bracket, thứ hạng cuối và thưởng giải giữ nguyên; người tổ chức thấy ghi chú trên nút trong portal.

**Why this priority**: FR-CMP-009 — không đảo ngược vòng đã qua (ADR-0109 mục 9).

**Independent Test**: Giải 4 entry đã `completed`/`rewarded` → vô hiệu trận bán kết → `bracket_nodes`, `tournament_results`, `tournament_rewards` không đổi; `getTournamentBracket` của người tổ chức có ghi chú; của học sinh không có.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-24 | KHI một vô hiệu được duyệt cho trận giải, HỆ THỐNG PHẢI không đổi người thắng, trạng thái, nút kế tiếp của các nút đã qua, `tournament_result` và thưởng giải, và PHẢI thêm một ghi chú append-only cho nút (`void_id`, `reason_code`, thời điểm) | FR-CMP-009 · FR-TRN-003 · [COMPETITION_SYSTEM §10.7](../../docs/01-game-design/COMPETITION_SYSTEM.md#107-no-show-disconnect-forfeit-kết-quả-confirmed) · AC-TRN-009 | — |
| F142-AC-25 | KHI người tổ chức giải hoặc System Admin đọc bracket trong portal, HỆ THỐNG PHẢI trả ghi chú của nút; KHI học sinh đọc bracket (`getTournamentBracket` qua `game_player`), HỆ THỐNG PHẢI không trả ghi chú hay dấu hiệu nào của vô hiệu | FR-CMP-009 · AGENTS R16 · ADR-0109 mục 9, 11 | — |

---

### User Story 6 — Thông báo cho học sinh, không bêu tên (Priority: P2)

`hs.dung.7a` và `hs.em.7a` đều nhận trong hộp thông báo của game cùng một câu nhẹ nhàng rằng kết quả trận đã được kiểm tra lại và điều chỉnh; lịch sử trận có nhãn "Đã điều chỉnh".

**Why this priority**: An toàn trẻ em và giáo dục (ANTI_CHEAT §1, §9): không tạo môi trường nghi ngờ trẻ, không bêu tên.

**Independent Test**: Duyệt vô hiệu → mỗi người tham gia có đúng một `social.notifications` `kind = match_result_adjusted` giống hệt nhau (không tham số tên, không lý do); `listMyMatches`/`getMatch` trả `result_adjusted = true`; không có push ngoài game.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-26 | KHI module chat nhận `match.voided`, HỆ THỐNG PHẢI tạo đúng một thông báo `kind = match_result_adjusted` cho mỗi người tham gia (idempotent theo `(void_id, student_id)`), cùng `message_code` cho mọi người, `params` không chứa nickname người khác, lý do hay từ "gian lận", deep link `open_match_history` tới trận, và PHẢI không gửi push ngoài game | FR-CMP-009 · FR-NTF-001 · [ANTI_CHEAT §9.1](../../docs/10-security/ANTI_CHEAT.md#91-quy-trình-vô-hiệu-kết-quả-trận-confirmed--owner-chốt-hết-2026-12-03) · [SOCIAL_SYSTEM §8](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md#8-thông-báo-xã-hội) | — |
| F142-AC-27 | KHI học sinh tham gia trận bị vô hiệu gọi `listMyMatches`/`getMatch`, HỆ THỐNG PHẢI trả `result_adjusted = true` và PHẢI không trả lý do, người đề xuất/duyệt hay người bị nghi; văn bản tiếng Việt và tiếng Anh của thông báo/nhãn PHẢI nằm trong file dịch của client (không hardcode trong scene) | FR-CMP-009 · AGENTS R14, R16 · ADR-0056 | — |

---

### User Story 7 — Màn "Vi phạm thi đấu" trong Game Operations Console (Priority: P3)

`sa.admin` mở workspace A → "Vi phạm thi đấu": bảng mục chờ (lọc trạng thái, chế độ, tenant), ngăn chi tiết có dòng thời gian trận và tín hiệu, nút "Đề xuất vô hiệu", "Đóng không xử lý"; tab "Đề xuất vô hiệu" cho người thứ hai duyệt/từ chối và xem trạng thái hệ quả.

**Why this priority**: FR-CMP-008 có màn trong Game Operations Console; backend dùng được qua API trước khi có UI.

**Independent Test**: Vitest dựng portal với MOCK backend test-only (gắn nhãn, R17) và Playwright trên backend thật khi có compose: `sa.admin` đề xuất, `sa.admin2` duyệt, ngăn chi tiết hiện trạng thái tính lại rating và bút toán bù; `ad.truong.a` không thấy menu.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F142-AC-28 | KHI người dùng có `competition.integrity.read` mở `/game-ops/integrity`, HỆ THỐNG PHẢI hiển thị bảng mục xem xét phân trang keyset ("Tải thêm"), bộ lọc trạng thái/chế độ/tenant (dropdown tenant tải đủ mọi trang và tìm được), ngăn chi tiết dòng thời gian + tín hiệu, cột "Còn vô hiệu được tới"; người không có quyền PHẢI nhận trang 403 và không tải chunk của màn | FR-CMP-008 · [ADMIN_PORTAL §1.6](../../docs/04-admin-portal/ADMIN_PORTAL.md#16-danh-sách-bảng-và-dropdown-quy-tắc-phân-trang), §2.7 · ADR-0090 | — |
| F142-AC-29 | KHI người dùng có `competition.match.void` thao tác, HỆ THỐNG PHẢI cung cấp form đề xuất (chọn `reason_code`, ghi chú 10–1000 ký tự có bộ đếm, xác nhận), duyệt/từ chối (ẩn với chính người đề xuất), đóng mục; mỗi lệnh gửi `Idempotency-Key` sinh một lần cho mỗi lần bấm; lỗi server (`409`, `422`, `403`) PHẢI hiện thông điệp theo mã kèm `trace_id`; chặn quyền thật PHẢI ở backend (ẩn nút chỉ là UI — ADR-0027 mục 7) | FR-CMP-008 · AGENTS R10, R20 · ADR-0027 | — |
| F142-AC-30 | KHI System Admin mở chi tiết một vô hiệu đã duyệt, HỆ THỐNG PHẢI hiển thị trạng thái từng hệ quả (bút toán Points, tính lại rating theo khóa: `pending`/`done`/`not_applicable`/`failed`, bút toán bù module game qua facade, `match.voided` đã phát (thông báo do module chat tạo từ event), ghi chú bracket); màn PHẢI dùng Ant Design + token Admin/Ops (không hardcode màu/cỡ chữ), chuỗi qua file dịch vi/en, và đạt kiểm tra axe không lỗi nghiêm trọng | FR-CMP-008 · AGENTS R1, R32 · ADR-0047 | — |

### Edge Cases

- NẾU hai System Admin đề xuất cùng một trận đồng thời, THÌ chỉ một đề xuất được tạo, người kia nhận `409 MATCH_VOID_EXISTS` (F142-AC-06, ràng buộc unique một đề xuất mở mỗi trận).
- NẾU đề xuất còn `pending_approval` khi cửa sổ đóng hoặc mùa kết thúc, THÌ duyệt trả `422 MATCH_VOID_WINDOW_CLOSED`; người thứ hai chỉ còn từ chối được (F142-AC-07).
- NẾU học sinh đã bị dọn (soft-delete, ADR-0032) hoặc ẩn danh hóa, THÌ vẫn tính lại rating và ghi bút toán theo `student_id`; thông báo chỉ tạo cho học sinh còn hoạt động.
- NẾU tính lại một khóa rating lỗi (ví dụ thiếu Ranking Rules version), THÌ việc đó `failed` với `last_error` (không PII), job quét lại theo lùi dần, các khóa khác và hệ quả khác vẫn hoàn tất; chi tiết vô hiệu hiện `failed` (F142-AC-30) và cảnh báo `CompetitionRatingRecomputeFailed`.
- NẾU trận Team Battle có học sinh ở hai tenant (giải platform), THÌ `X-Tenant-Id` là tenant của trận (`matches.tenant_id`), bút toán và tính lại ghi trong `TenantScope` của từng người tham gia bởi consumer (một tenant mỗi transaction).
- NẾU tổng mùa nhỏ hơn phần điểm của trận (đã có bút toán bỏ trận âm), THÌ bút toán bù chỉ đưa tổng về 0 (F142-AC-19).
- NẾU kỳ ngày/tuần của trận đã đóng nhưng mùa còn mở, THÌ chỉ bảng mùa (và tháng nếu còn mở) đổi (F142-AC-20).
- NẾU người tham gia đang trong trận khác khi nhận `competition.tier.updated`, THÌ client chỉ cập nhật tier ở màn Đấu trường sau trận (không ngắt trận).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CMP-007 | Hàng đợi xem xét mở từ tín hiệu, mở thủ công, đóng không xử lý; không đường tự phạt | [ANTI_CHEAT §6, §9.1](../../docs/10-security/ANTI_CHEAT.md#91-quy-trình-vô-hiệu-kết-quả-trận-confirmed--owner-chốt-hết-2026-12-03) |
| FR-CMP-008 | Đề xuất/duyệt/từ chối vô hiệu (four-eyes, idempotent, audit, cửa sổ), quyền platform-only, metric, màn portal | ANTI_CHEAT §9.1 · ADR-0109 · [ADMIN_PORTAL §3.4](../../docs/04-admin-portal/ADMIN_PORTAL.md#34-competition-management-84--workspace-a-platform-only-adr-0027) |
| FR-CMP-009 | Tính lại chuỗi rating, bút toán bù Points/XP/điểm mùa/sự kiện, leaderboard kỳ mở, ghi chú bracket, learning không đổi, thông báo trung tính | [COMPETITION_SYSTEM §7.5](../../docs/01-game-design/COMPETITION_SYSTEM.md#75-trận-bị-vô-hiệu-tính-lại-chuỗi-rating-adr-0109), §8.3, §9.3, §10.7 · ADR-0109 |

### Key Entities

- **Mục xem xét (integrity review)**: một trận cần người xem; nguồn (tín hiệu/thủ công), trạng thái (`open` → `void_requested` → `voided` | `dismissed`), tóm tắt tín hiệu, hạn còn vô hiệu được; thuộc tenant của trận.
- **Vô hiệu trận (match void)**: đề xuất và quyết định trên một trận; lý do (mã + ghi chú), người đề xuất, người duyệt/từ chối, trạng thái (`pending_approval` → `approved` | `rejected`), trạng thái hệ quả; tối đa một vô hiệu `approved` mỗi trận.
- **Việc tính lại rating (rating recompute)**: một khóa rating của một người tham gia trong một vô hiệu; trạng thái, trận bắt đầu phát lại, số trận phát lại, giá trị trước/sau; các bước phát lại (append-only).
- **Ghi chú bracket**: ghi chú append-only trên nút bracket, chỉ hiện trong portal.
- **Bút toán bù**: dòng ledger mới (Competition Points ở module competition; XP, điểm season track, điểm sự kiện ở module game) trỏ về lần vô hiệu; không sửa dòng gốc.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `integrity_review_min_score` | Ngưỡng tổng `score` tín hiệu của một trận để mở mục xem xét |
| `match_void_window_days` | Cửa sổ vô hiệu tính từ `ended_at` (cùng điều kiện mùa còn `active`) |
| `glicko2_params`, `rating_provisional`, `tiers` | Hàm và ngưỡng dùng khi phát lại chuỗi (theo version đã ghim của từng trận) |
| `competition_points_daily_cap` | Không hoàn lại trần ngày khi bù |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Route chỉ gateway nội bộ, `azp = eduworld-portal`, role platform; authorization `authz.Require` đầu mỗi use case | AGENTS R7, R20 · ADR-0027 · ADR-0094 |
| Mọi truy vấn qua `TenantScope`; liên tenant chỉ `CrossTenantScope` `system_admin_cross_tenant` có audit + metric | AGENTS R8, R27 · ADR-0089 |
| Lệnh ghi idempotent + audit | AGENTS R10 · NFR-SEC-004 |
| Không sửa/xóa ledger, `rating_changes`, snapshot, bracket; chỉ append | AGENTS R21 · ADR-0028 · ADR-0049 |
| Không log ghi chú tự do, câu trả lời, nội dung chat ở INFO | AGENTS R14 |
| Mọi string trong contract và ent có `maxLength`/`MaxLen` | AGENTS R28 · ADR-0041 |
| Hệ quả liên module qua event (`match.voided`), đọc trạng thái qua facade có kiểu | AGENTS R29 · ADR-0042 · ADR-0074 |
| Không bêu tên, không push ngoài game | AGENTS R16 · ANTI_CHEAT §9 · SOCIAL_SYSTEM §8 |
| Duyệt trả về ≤ 400 ms p95; mọi khóa rating của một vô hiệu tính lại xong ≤ 60 s p95 sau commit | [SYSTEM_ARCHITECTURE §7](../../docs/06-architecture/SYSTEM_ARCHITECTURE.md#7-non-functional-baseline) (REST ghi p95) · [MONITORING §6](../../docs/11-operations/MONITORING.md) |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 0 trận bị vô hiệu, 0 thay đổi rating/điểm/XP/bracket phát sinh từ tín hiệu tự động trong test 1.000 tín hiệu ngẫu nhiên.
- **SC-002**: Với 200 chuỗi ngẫu nhiên (3–40 trận, 1–3 trận vô hiệu, có tuần không chơi), rating sau tính lại khớp Glicko-2 chạy lại từ đầu với sai số < 0.01 ở 100% chuỗi.
- **SC-003**: Mọi khóa rating của một vô hiệu tính lại xong ≤ 60 s p95 sau khi duyệt; 100% học sinh tham gia nhận thông báo trong ≤ 60 s.
- **SC-004**: 100% vô hiệu được duyệt có đủ hai người khác nhau, lý do, audit; 0 bút toán hay rating bị áp hai lần dưới replay và duyệt song song.
- **SC-005**: 0 dòng `rating_changes`, ledger, `leaderboard_snapshots` của kỳ đã đóng, `bracket_nodes`, dữ liệu learning bị sửa sau vô hiệu (so checksum trước/sau).

## Ngoài phạm vi

- Sanction "tạm loại khỏi ranked/tournament 7 ngày" (ANTI_CHEAT §9 mức 4) và nhắc nhở mức 1 — quy trình riêng, không thuộc feature này.
- Gian lận ở assignment/exam do nhà trường giao (ANTI_CHEAT §9 mức 3) — module learning, School Learning Dashboard.
- Vô hiệu trận của mùa đã kết thúc, sửa `season_results`/thưởng cuối mùa, tính lại lan truyền cho đối thủ của các trận sau (ADR-0109 đã loại).
- Thu hồi Xu, vật phẩm, huy hiệu, thưởng giải đã nhận; đóng góp mục tiêu cộng đồng của sự kiện; điều chỉnh khác dùng bút toán bù có duyệt của F075 (`createEconomyAdjustment`).
- Giao diện Godot mới: client hiện thông báo qua hộp thông báo sẵn có (F123/F111) và nhãn "Đã điều chỉnh" ở lịch sử trận qua trường mới — phần Godot chỉ thêm khóa dịch và đọc trường, làm trong task của feature này; không có màn mới.
- Phát hiện tín hiệu mới (win trading, device sharing, sandbagging) — chỉ dùng tín hiệu đã có trong `competition.integrity_signals`.

## Assumptions

- Seed local có hai System Admin (`sa.admin`, `sa.admin2`) để kiểm four-eyes.
- `rating_changes.before`/`after` của F106 đủ để lấy tham số đối thủ lúc trận; nếu một dòng cũ thiếu dữ liệu, bước đó dùng `ratings` đã ghi ở `rating_changes` của đối thủ cùng trận (cùng `match_id`) — xác nhận khi làm T010.
- Lịch job RD hằng tuần của F106 cố định (một lần mỗi tuần ICT), nên đếm được số bước "no games" giữa hai trận; nếu job từng lỡ chạy, bước tính theo lần chạy thực tế ghi trong `job_runs`.
- Module game hiện chưa cấp XP trực tiếp từ trận (Reward Engine chưa có trigger `match`); consumer bù XP vẫn được hiện thực và test với bút toán XP giả lập trong test, không có mock trong đường chạy thật (R17).
