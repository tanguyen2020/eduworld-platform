# Feature Specification: F120 — Channel bền vững (world, area, team, DM), club, chính sách theo cấp, tìm kiếm, retention

**Feature Branch**: `120-persistent-channels-clubs` · **Created**: 2026-11-16 · **Status**: Done · **Module**: module `chat` · **Mốc**: M5 · **Phụ thuộc**: F118 (và F095 bạn bè/block)
**Input**: Bổ sung các channel ngoài gameplay (world, area, team cố định của club, direct — không có channel lớp, nhóm học tập hay kênh theo khối, ADR-0095), club do học sinh/nhà trường tạo, chính sách chat 3 cấp `platform → tenant → school`, tìm kiếm full-text tiếng Việt, retention ẩn danh hóa cho channel bền vững; không có voice. FR nguồn: FR-CHAT-001, FR-CHAT-004, FR-CHAT-006, FR-CHAT-007, FR-CHAT-016, FR-MOD-004, FR-SOC-004.

## Clarifications

### Session 2026-11-16

- Q: Channel `study_group` lấy thành viên từ đâu? → A: Theo [ADR-0084](../../docs/adr/ADR-0084-nhom-hoc-tap-thuoc-learning-service.md): module chat tiêu thụ `study_group.created/updated/member_changed/deleted` của module learning (F040), chỉ giữ bản chiếu thành viên trong `chat.channel_members`; không gọi đồng bộ module learning, không có bảng `social.study_group_members`. **Thay bởi Session 2026-11-21 (ADR-0095): không còn channel `study_group`.**
- Q: Study group còn là một `club_type`? → A: Không (ADR-0084 mục 4; ADR-0095 bỏ hẳn nhóm học tập LMS). `ClubType` bỏ `study_group` (delta contract); SOCIAL_SYSTEM §6.1, DATABASE_DESIGN §2.11, CHAT_SYSTEM §4 cần sửa theo (báo cáo).
- Q: Club dùng `channel_type` nào? → A: [Confirmed] `team` cố định, `scope_ref = {club_id}`, `is_gameplay = false`, không purge — khớp CHAT_SYSTEM §2 ("team cố định") và CHECK `is_gameplay` của DATABASE_DESIGN §2.12.
- Q: Ai sửa chính sách chat từng cấp? → A: Platform: System Admin; tenant: `tenant.settings.write`; trường: `school.settings.write` (School Admin trường mình) — [ADMIN_PORTAL §2.2](../../docs/04-admin-portal/ADMIN_PORTAL.md). Contract chưa có → delta. (Cấp lớp bỏ theo Session 2026-11-21, ADR-0095.)
- Q: Thời hạn lưu channel bền vững? → A: Mặc định 180 ngày theo CHAT_SYSTEM §2, FR-CHAT-006; tên tham số chưa đăng ký CONFIG_DEFAULTS → đề xuất `persistent_chat_retention_days` (Assumptions).

### Session 2026-11-17

- Q: Mã AC cục bộ của CHAT_SYSTEM và mã lỗi tắt tạo club sau đối soát? → A: Tham chiếu tiêu chí chi tiết CHAT_SYSTEM §13 dùng `AC-CHS-NNN` (RB-505), mã PRD giữ `AC-CHAT-NNN`. Trường tắt tạo club → `403 PERMISSION_DENIED`; `SOCIAL_SCOPE_VIOLATION` chỉ cho vi phạm phạm vi (RB-626). `student_club_creation` = `disabled`/`requires_approval`/`auto` (RB-511).
- Q: Ghi preset cấp trường, giới hạn `allowed_hours` theo giờ giới nghiêm, mặc định tenant `common` (ADR-0078) chưa có tiêu chí — owner nào? → A: Bổ sung theo [CODE_PLAN §4.1](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md#41-phụ-thuộc-ẩn-và-đề-xuất-xử-lý) (lát cắt M-P1); tham số theo tên CONFIG_DEFAULTS, mã lỗi theo [API_DESIGN §4.1](../../docs/07-backend/API_DESIGN.md).

### Session 2026-11-20 (owner chốt — OQ-09)

- Khung giờ chat và phạm vi World (OQ-09 đã trả lời) → **Chốt:** chat policy mặc định cấp platform có `allowed_hours` 06:30–21:30 ICT cho channel bền vững (`direct`, club, `world`/`area`; `class`/`study_group` bỏ theo Session 2026-11-21), giá trị đọc từ `chat_allowed_hours` (CONFIG_DEFAULTS), luôn nằm ngoài `platform_curfew`, tenant/trường chỉ thu hẹp (F120-AC-27); `match`/`team`/`party` không có khung giờ riêng. World theo trường (`world_scope = school`), chỉ tenant `unit` bật được `tenant`; không có phạm vi organization/liên tenant; tenant `common` tắt World (F120-AC-12, F120-AC-28 đã đúng).

### Session 2026-11-21 (owner bỏ MFA — [Confirmed])

- Q: Owner bỏ MFA/TOTP cho đăng nhập Admin Portal với mọi tài khoản, kể cả role platform (2026-11-21, [ADR-0094](../../docs/adr/ADR-0094-bo-mfa-totp-cho-dang-nhap-admin-portal.md)) — phần nào của feature này đổi? → A: Chỉ plan nhắc MFA của route platform; đọc là gateway nội bộ + role platform. Thay thế chung: route platform (`/admin/*`, `/game-admin/*`) chỉ còn gateway nội bộ + `azp = eduworld-portal` + `user_type = staff` + role platform (guard `platform_role`, thiếu → `403 PERMISSION_DENIED` + `authz.denied`); `CrossTenantScope` giữ `platform.cross_tenant.read` + client portal + `reason` + audit; phiên `platform_staff` bị từ chối `refreshPortalToken` sau 8 giờ từ lúc nhập mật khẩu (`EW_OIDC_PLATFORM_MAX_AUTH_AGE`, `401 REFRESH_TOKEN_INVALID`).

### Session 2026-11-21 (ADR-0095 — [Confirmed])

- Q: Channel `class` và `study_group` còn không? Có thay bằng kênh theo khối? → A: Không còn cả hai, và **không** tạo kênh khối (kênh khối gồm hàng trăm học sinh không quen trong trường — rủi ro an toàn trẻ em) — [ADR-0095 §5](../../docs/adr/ADR-0095-bo-khai-niem-lop-hoc-sinh-theo-khoi.md), FR-CHAT-001, AC-CHAT-001. Loại channel còn lại: `world`, `area`, `match`, `party`, `team`, `direct`; F120 phụ trách `world`, `area`, `team` cố định (club) và `direct`. F120-AC-01, F120-AC-02, F120-AC-03 → **Removed (ADR-0095)**; User Story 1 viết lại thành "thành viên channel bền vững đúng và cô lập" (F120-AC-04 nhận phần "rời thì mất quyền đọc" của AC-02 cũ, áp cho club).
- Q: Module chat còn tiêu thụ `class.synced`, `class.created`, `enrollment.changed`, `study_group.*`? Có cần `student.placement_changed`? → A: Không tiêu thụ các event lớp/nhóm học tập (Deprecated trong [EVENT_DESIGN](../../docs/07-backend/EVENT_DESIGN.md), xóa cùng code — ADR-0095 §7). F120 không cần thông tin trường/khối từ event riêng: quyền World kiểm động theo projection `ref.students` (lõi chat F115 duy trì, nguồn `student.placement_changed`), thành viên club do chính module chat quản lý. F120 không thêm consumer `student.placement_changed`.
- Q: Chính sách chat còn mấy cấp? → A: 3 cấp `platform → tenant → school` (FR-MOD-004, ADR-0095 §5); bỏ `scope_type = class`, tham số `class_id` của effective policy và mọi rule/preset dưới cấp trường. R15 không đổi: không điều kiện theo khối (F120-AC-08). F120-AC-06, F120-AC-10, F120-AC-26, F120-AC-27 viết lại theo 3 cấp.
- Q: Club còn liên quan lớp/nhóm học tập? → A: Không. `ClubType` không có `study_group`; club do nhà trường lập không còn tùy chọn "thêm cả lớp" (`ClubCreate.class_id`, `add_whole_class` bỏ). Delta `ChannelType`, `ClubType`, `ClubCreate`, mô tả receipts trong `chat.v1` do WP-C1 áp trong OpenAPI bundle (contracts §6, **chờ áp**). F120-AC-17 viết lại.
- Q: Danh sách retention và `allowed_hours` của channel bền vững? → A: Chỉ còn `team` cố định (club), `direct` và `world`/`area` (ephemeral, purge ở F117). F120-AC-24 viết lại; trạng thái channel `archived` (chỉ dùng khi study group bị xóa) bỏ khỏi F120 [Proposed — WP-S, không còn nguồn dùng].

### Session 2026-11-22 (ADR-0094 — [Confirmed])

- Q: Văn bản còn mô tả MFA/`MFA_REQUIRED`/step-up như hành vi hiện hành? → A: [Confirmed] Viết lại theo [ADR-0094](../../docs/adr/ADR-0094-bo-mfa-totp-cho-dang-nhap-admin-portal.md), giữ nguyên mã AC: plan (route nhân sự). Route platform chỉ còn gateway nội bộ + `azp = eduworld-portal` + `user_type = staff` + role platform; thiếu → `403 PERMISSION_DENIED` + `authz.denied`; không còn `403 MFA_REQUIRED` hay hộp đăng nhập lại (step-up). Câu trả lời Clarifications cũ nhắc MFA là lịch sử.

### Session 2026-11-23 (triển khai — Confirmed)

Owner chốt theo lệnh "chốt hết" — [Confirmed] 2026-11-23, trừ fan-out World/Area đã được siết lại (xem mục tương ứng, task T061). Các nhãn [Proposed] bên dưới giữ để truy vết.

Quyết định khi triển khai F120 trong module chat (không mở rộng phạm vi; mỗi mục ghi rõ chỗ spec thiếu hoặc mâu thuẫn):

- Q: Client lấy channel `direct` của một cặp ở đâu (contract chưa có cách mở DM)? → A: [Proposed] Thêm `openDirectChannel` (`POST /chat/direct-channels {user_id}`, `game_player`): channel tạo ở lần mở đầu tiên khi hai người là bạn bè, không block và policy cho phép (`201`), mở lại trả cùng channel (`200`, id tất định theo cặp). Không là bạn bè/block/policy tắt (kể cả tenant `common`) → `403 CHAT_NOT_ALLOWED`; khác tenant → `404`. Hai người là bạn bè trở lại sau khi unblock → mở lại (`open`).
- Q: Id và thời điểm tạo channel `world`/`area`? → A: [Proposed] Id tất định (UUIDv5, namespace riêng của channel bền vững): `world` theo trường (hoặc theo tenant khi tenant `unit` đặt `world_scope = tenant` ở cấp tenant), `area` theo `room_id`. `listMyChannels` liệt kê World (khi policy cho phép) và Area (khi biết phòng); hàng `chat.channels` tạo lười ở lần `chat.channel.join` hoặc gửi đầu tiên.
- Q: "`room_id` do realtime gắn" lấy từ đâu khi lệnh gửi không mang header phòng? → A: [Proposed] Từ tín hiệu presence của gateway (`ew.rt.presence.*`, trường `room_id`): module chat giữ phòng hiện tại của học sinh ở Valkey (`ew:chat:room:<tenant>:<user>`, TTL `presence_ttl`, offline thì xóa) và chỉ chấp nhận tin Area khi phòng đó trùng `room_id` của channel.
- Q: Lịch sử và fan-out của World/Area? → A: [Proposed] `chat.ephemeral_messages` không có `seq` nên không là nguồn lịch sử: lịch sử World/Area chỉ từ bộ đệm gần nhất (`chat_recent_buffer`); tin phát tới mọi kết nối đã `chat.channel.join` (đã qua kiểm quyền), ẩn tin của người bị block/mute do client làm (không có danh sách người nhận). Tin vẫn qua pipeline và chỉ phát sau JetStream ack (R15, R25). **Orchestrator chốt 2026-11-23 (an toàn trẻ em, CHILD_SAFETY: server là nguồn quyết định):** không để client tự ẩn — realtime/chat PHẢI lọc phía server, không giao tin World/Area tới kết nối của người đã block (hoặc bị block bởi) người gửi, và không giao tin của người gửi đang bị mute; lịch sử từ bộ đệm cũng lọc như vậy. Việc này là T061 — **đã làm 2026-11-23**: fan-out mang `target.exclude_user_ids` (block hai chiều, người đã tắt tiếng người gửi; gateway không giao), lịch sử bộ đệm lọc theo quan hệ của người xem, đọc quan hệ lỗi thì không phát (fail closed). "Đang bị mute" hiểu là người nhận đã tắt tiếng người gửi (mute cá nhân, một chiều); mute hệ thống (sanction) đã chặn ngay ở bước gửi (`CHAT_MUTED`).
- Q: `student_club_creation` trong `school.updated` là boolean (F015) nhưng SOCIAL_SYSTEM dùng 3 giá trị? → A: [Proposed] Đọc cả hai từ `ref.schools.settings_subset` (đã chiếu, không thêm cột `student_club_creation`): `true` → `requires_approval`, `false`/vắng → `disabled`; chuỗi `requires_approval`/`auto`/`disabled` dùng nguyên (RB-511, owner F015 đổi schema event sau).
- Q: Route nào của club cho cả học sinh và nhân sự? → A: [Proposed] `listClubs`, `getClub`, `archiveClub` (có `x-portal-action`) nhận cả học sinh (game client) và nhân sự (portal, `social.club.approve` trong trường của club); `approveClub` chỉ portal staff; mọi route club khác `game_player`. Nhân sự không bao giờ là thành viên club/channel. Câu hỏi mở: club do nhân sự tạo chưa có operation portal (`createClub` là route người chơi, `ClubCreate` không có `school_id`) — chưa làm, chờ F122/owner.
- Q: Giới hạn lớp 4–9 khi học sinh tạo club? → A: [Proposed] Không kiểm phía server (SOCIAL_SYSTEM: khác biệt theo khối chỉ ở UX, AC-SOC-006); server chỉ kiểm `student_club_creation` và loại club học sinh được tạo (`competition_team`, `interest_group`).
- Q: Lời mời club hết hạn trả mã gì, TTL bao lâu? → A: [Proposed] `410 PARTY_INVITATION_EXPIRED` (mã Gone hiện có của contract; chưa có mã riêng cho club) và tham số mới `club_invitation_ttl` = 7 ngày (`EW_CHAT_CLUB_INVITATION_TTL`, CONFIG_DEFAULTS).
- Q: Metric club goal chưa có nguồn event? → A: [Proposed] `minutes_learning` (chờ `activity.graded.duration_seconds`, F031) và `boss_defeated` (chưa có schema `boss.encounter_completed`, F103) → `422 VALIDATION_FAILED` khi tạo goal; consumer chỉ đăng ký `activity.graded` (EVT_LEARNING) và `quest.completed`, `world.discovery_found` (EVT_GAME).
- Q: Bật lại DM/World/Area tự do cho tenant `common` ghi ở đâu? → A: [Proposed] Bảng `chat.common_tenant_social_overrides` + `getCommonTenantSocialOverride`/`putCommonTenantSocialOverride` (`/admin/chat/common-tenant-social`, `x-internal`, System Admin, `reason`, audit). Mặc định `common_tenant_social_defaults` là một cấp dựng sẵn trong code (giữa platform và tenant, role tenant không gỡ được), không phải dòng seed `deploy/seed/chat/common_tenant_policy.json`. Kết bạn của tenant `common` vẫn theo cài đặt identity (F095).
- Q: Preset cấp trường có command riêng (`SetSchoolChatPreset`)? → A: [Proposed] Không: `chat_policy_preset` là trường của tài liệu cấp trường, ghi qua `putChatPolicy` (scope `school`); ở cấp khác → `422 VALIDATION_FAILED`. Body `ChatPolicyPut` = `rules` (mảng rule v5) + `global_rate`, `world_scope`, `chat_policy_preset` tùy chọn + `reason`; lần đầu `If-Match: "0"`.
- Q: T060 mong `CHAT_NOT_ALLOWED` lúc 21:45 nhưng giờ giới nghiêm platform (21:30–06:30) được kiểm trước (F115-AC-22)? → A: [Proposed] 21:45 trả `CURFEW_ACTIVE` (giới nghiêm thắng); `allowed_hours` hẹp hơn ngoài giờ giới nghiêm trả `CHAT_NOT_ALLOWED` (test 20:31 với khung trường 07:00–20:00).
- Q: Vô hiệu cache effective policy khi `chat_policy.updated`? → A: [Proposed] Bộ đếm thế hệ trong Valkey (`ew:chat:policygen:platform`, `ew:chat:policygen:<tenant>`) tăng sau commit; khóa cache effective policy chứa thế hệ nên mọi instance áp dụng ngay (≤ 60 s), TTL `chat_policy_cache` vẫn chặn trên.
- Q: Ẩn danh hóa revision khi `chat.message_revisions` append-only? → A: [Proposed] Trigger `chat.f_revisions_guard` thay `chat.f_append_only` trên bảng này: chỉ cho phép UPDATE đặt `body`/`body_display` = NULL, mọi cột khác giữ nguyên; `chat_app` có quyền UPDATE đúng hai cột đó.
- Q: Tìm kiếm có gồm channel gameplay? → A: [Proposed] Không: chỉ channel bền vững `team` cố định (club) và `direct` mà người gọi là thành viên (từ `joined_at`); World/Area không tìm.

### Session 2026-11-28 (delta server cho câu hỏi mở F112-1…F112-9 — [Confirmed], owner "chốt hết": phương án an toàn nhất)

Các câu hỏi mở phía server của client F112 ([contracts §6](../112-godot-persistent-chat-club-tools/contracts/README.md#6-delta-cần-thực-hiện)); contract additive (oasdiff 0 breaking), riêng F112-1/F112-2/F112-3 là **thay đổi hành vi** (siết quyền) ghi ở CHANGELOG.

- Q (F112-1): `officer` được sửa club, tạo mục tiêu/sự kiện, gỡ `member` (server F120) trong khi [SOCIAL_SYSTEM §6.2](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md#62-thành-viên--vai-trò) chỉ cho duyệt yêu cầu + mời? → A: [Confirmed] Server theo tài liệu sở hữu: `updateClub`, `createClubGoal`, `createClubEvent`, `updateClubMemberRole` chỉ `owner` (`officer`/`member` → `403 PERMISSION_DENIED` + `authz.denied`); `listClubJoinRequests`, duyệt/từ chối yêu cầu, `inviteToClub` cho `owner` và `officer`. Test mỗi vai trò: `TestF112ClubRoles`.
- Q (F112-2): Học sinh là chủ club có gỡ thành viên, lưu trữ club trong game không? → A: [Confirmed] Không — chỉ nhân sự trường ở portal (`removeSchoolClubMember` có lý do + audit, `archiveClub` với `social.club.approve`), [CHILD_SAFETY §3.4](../../docs/10-security/CHILD_SAFETY.md#34-quan-hệ-xã-hội). `removeClubMember` (route `game_player`) luôn `403 PERMISSION_DENIED` cho thành viên (kể cả owner/officer), `404` cho người không thấy club, không đọc người bị gỡ, không ghi gì; `archiveClub` từ học sinh → `403`. Thay F120-AC-20 phần "owner gỡ/lưu trữ". Chủ club không rời được (`409`, nhà trường lưu trữ).
- Q (F112-3): Không có operation học sinh liệt kê template giải nội bộ? → A: [Confirmed] `internal_tournament` không mở cho học sinh: `createClubEvent` với `event_kind = internal_tournament` hoặc có `tournament_template_id` → `422 VALIDATION_FAILED` (`errors[0] = {field: event_kind, code: VALUE_NOT_AVAILABLE}`); `event_kind` ngoài enum → `422 INVALID` (trước đây không kiểm). Liệt kê template cho học sinh thuộc F107 (chưa làm).
- Q (F112-4): Danh sách `metric` server chấp nhận? → A: [Confirmed] Schema `ClubGoalAcceptedMetric` = `activities_completed`, `quests_completed`, `discoveries_found` (= `club.AcceptedMetrics`, test contract so khớp) và `listClubGoals.accepted_metrics` (additive); giá trị khác của `ClubGoalCreate.metric` → `422` `VALUE_NOT_AVAILABLE` (trước đây `INVALID`). Không thu hẹp enum request (sẽ là breaking).
- Q (F112-5): `Channel` loại `direct` thiếu thẻ người kia? → A: [Confirmed] `peer` (`PlayerCard`: `user_id`, `nickname`, `level`, `avatar_config`; không `presence`, không tên thật/trường/khối — R16) trong `listMyChannels` và `openDirectChannel`, lấy từ thẻ thành viên của channel facts (cache); vắng khi người kia chưa có hồ sơ.
- Q (F112-6): `CHAT_NOT_ALLOWED` ngoài `allowed_hours` mang thời điểm mở lại? → A: [Confirmed] Có: `reopen_at` = phút đầu tiên giao khung giờ các cấp mở lại và không nằm trong giờ giới nghiêm của học sinh (quét tối đa 7 ngày; không có → vắng), giờ server UTC — REST: trường `reopen_at` của Problem (cùng chỗ với `CURFEW_ACTIVE`); WS: `system.command.failed.details.reopen_at` (RFC 3339). `CURFEW_ACTIVE` trên WS cũng mang `details.reopen_at`. Lý do khác của `CHAT_NOT_ALLOWED` không có `reopen_at`. Ghi cả ở F115.
- Q (F112-7): Identity điền `policies.chat.direct_message_enabled`? → A: [Confirmed] `chat_policy.updated` thêm `direct_message_enabled` (cấp đó có để `direct` bật không — `policy.DirectMessageEnabled`), event mới `chat_policy.common_tenant_social_updated` khi System Admin lưu override tenant `common`; module identity chiếu vào bảng riêng và điền bootstrap (F013 Clarifications 2026-11-28).
- Q (F112-8): Định dạng `MessageSearchHit.highlight`? → A: [Confirmed] Văn bản thuần (nội dung đã che, NFC, không thẻ) + `highlight_ranges` `[{start, length}]` theo điểm mã của `highlight` (additive), khớp tiền tố từng từ của `q` không phân biệt hoa thường/dấu — [CHAT_SYSTEM §8.4](../../docs/03-social-multiplayer/CHAT_SYSTEM.md#84-tìm-kiếm). Không bao giờ trả từ của danh mục kiểm duyệt (R15).
- Q (F112-9): Operation đặt `notification_level`/tắt tiếng channel? → A: [Confirmed] `updateChannelMembership` (`PATCH /chat/channels/{channel_id}/membership`, `game_player`, `Idempotency-Key`, tenant-scoped): chỉ của người gọi ở channel đang là thành viên; World/Area → `422`, không phải thành viên/khác tenant → `404`; audit `chat.channel_membership.updated` khi giá trị đổi; `Channel.notification_level` + `muted` (= `none`) trong `listMyChannels`. Không ảnh hưởng pipeline kiểm duyệt, báo cáo, chặn (R15). Cột `chat.channel_members.notification_level` đã có (F115), không migration.

### Session 2026-11-28 (delta server cho client F111 — [Confirmed], owner "chốt hết": phương án an toàn nhất)

Theo [F111 contracts §6](../111-godot-clubs-events-social/contracts/README.md#6-delta-cần-thực-hiện); tôn trọng các quyết định F112-1…F112-3 ở trên (công cụ chủ club chỉ owner; học sinh không gỡ thành viên/lưu trữ; `internal_tournament` không mở cho học sinh). Contract additive.

- Q: Học sinh xem lời mời club của mình ở đâu? → A: [Confirmed] `listMyClubInvitations` (`GET /social/club-invitations`, `game_player`): chỉ lời mời có `invitee_id` = người gọi trong tenant phiên; `status` mặc định `pending` (còn hạn, club `active`), `expired` gồm cả `pending` đã quá `expires_at` (trả `expired`), các giá trị khác theo bản ghi; mới nhất trước, keyset `(created_at, invitation_id)`. `ClubInvitation` thêm `club_name` (maxLength 64, tên đã qua kiểm duyệt) và `inviter_nickname` (maxLength 32) — không tên thật (R16).
- Q: `createClub`/`updateClub` khai báo `451 CHAT_CONTENT_BLOCKED`, `ClubType` bỏ `study_group`? → A: Đã có trên main (F120 2026-11-23, WP-C1 ADR-0095); không đổi.
- Q: Nguồn của thông báo club (F123)? → A: [Confirmed] Event mới `club.invitation_sent` (lời mời **mới**: không phát khi đã có lời mời chờ hoặc đã là thành viên; kèm audit `club.invitation_sent` — R10) và `club.join_requested` (yêu cầu **mới**), chỉ mã định danh; thông báo do consumer `chat.notify_club` (F123) tạo. `club.approved` có sẵn; chỉ báo chủ club khi có `approver_id` khác chủ (nhân sự duyệt club `pending_approval`), club tạo `active` ngay không báo. Test: `TestF120MyClubInvitations`, `TestF111ClubNotifications` (integration), `TestNotificationSourcesContract` (contract).

### Session 2026-11-28 (quyết định owner — mặc định xã hội tenant `common` bật, [Confirmed — owner 2026-11-28])

- Q: Tenant `common` có tắt mặc định kết bạn, DM và World chat nữa không? → A: **Không.** Owner (2026-11-28, cùng F135): học sinh tự đăng ký vào tenant `common` phải có đủ tính năng, "không được phép lược bỏ phần nào", nên kết bạn, DM và World chat của tenant `common` **bật mặc định** cho mọi học sinh của tenant (không có nhánh theo nguồn tài khoản, R15). ADR-0078 mục 3 bị thay một phần ([ADR-0104](../../docs/adr/ADR-0104-hoc-sinh-tu-dang-ky-trong-game-vao-tenant-chung.md) mục 10; [CHILD_SAFETY §3.6](../../docs/10-security/CHILD_SAFETY.md#36-tenant-common-adr-0078)). Area vẫn chỉ `quick` + `emoji`; mọi tin vẫn qua pipeline kiểm duyệt, bước PII/grooming luôn chạy, giờ giới nghiêm platform, chặn/tắt tiếng/báo cáo không đổi. [Confirmed — owner 2026-11-28]
- Q: Công tắc của System Admin còn không, lưu thế nào? → A: Còn, thành **công tắc sự cố**: `putCommonTenantSocialOverride` đặt `direct_enabled`, `world_enabled`, `friends_enabled` (mới, tùy chọn trong body — bỏ trống giữ giá trị đang lưu), `area_free_text_enabled`, `reason` bắt buộc, audit, event `chat_policy.common_tenant_social_updated` (thêm `friends_enabled`). Mỗi cờ là trạng thái hiệu lực; chưa có dòng = mặc định (`getCommonTenantSocialOverride` trả mặc định với `version = 0`). Dòng đã lưu giữ nguyên nghĩa: migration expand `chat/20270204000001_f135_common_social_defaults` chỉ thêm cột `friends_enabled` (mặc định `true`) và đổi DEFAULT của `direct_enabled`/`world_enabled` thành `true`, không sửa/xóa dòng nào (R12, R21). Kết bạn của tenant `common` đọc `friends_enabled` của override (module chat), không còn đọc khóa `common_social_enabled` của cài đặt identity; bootstrap `social.friends_enabled` mặc định `true` mọi tenant (dòng feature flag của System Admin vẫn quyết định khi có). [Confirmed — owner 2026-11-28]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Thành viên channel bền vững đúng và cô lập (Priority: P1) 🎯 MVP

`hs.em.4a` được nhận vào club "Nhà thám hiểm" của TH Demo C → thấy channel club, chỉ đọc tin từ lúc vào; rời club thì mất quyền đọc; nhân sự, học sinh trường khác và tenant khác không đọc được channel đó. (Không có channel lớp hay nhóm học tập — ADR-0095.)

**Why this priority**: Channel bền vững cốt lõi của M5; mọi tính năng khác (tìm kiếm, retention) cần channel có thành viên đúng.

**Independent Test**: `hs.em.4a` vào club (F120-AC-20) → `listMyChannels` có channel `team` cố định của club, `listChannelMessages` chỉ trả tin từ `joined_at`; `leaveClub` → lịch sử `404`; `ad.truong.b` (nhân sự) và `hs.dung.7a` (trường khác, tenant chưa bật liên trường) gọi `listChannelMessages` → `404`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F120-AC-01 | **Removed (ADR-0095)** — không còn thực thể lớp và channel `class` (ADR-0095 §5). Chỉ giữ kiểm âm: HỆ THỐNG PHẢI không tạo channel `class` (yêu cầu loại này → `422 VALIDATION_FAILED`) và module chat PHẢI không tiêu thụ `class.synced`/`class.created` | FR-CHAT-001 · AC-CHAT-001 · ADR-0095 | — |
| F120-AC-02 | **Removed (ADR-0095)** — không còn enrollment và channel lớp; quy tắc "rời thì mất quyền đọc lịch sử" chuyển vào F120-AC-04 cho channel club. Chỉ giữ kiểm âm: module chat PHẢI không tiêu thụ `enrollment.changed` | FR-CHAT-001 · ADR-0095 | — |
| F120-AC-03 | **Removed (ADR-0095)** — không còn nhóm học tập LMS (ADR-0084 bị thay toàn phần) và channel `study_group`. Chỉ giữ kiểm âm: HỆ THỐNG PHẢI không tạo channel `study_group` (→ `422 VALIDATION_FAILED`) và module chat PHẢI không tiêu thụ `study_group.*` | FR-SOC-004 · AC-CHAT-001 · ADR-0095 | — |
| F120-AC-04 | KHI thành viên channel bền vững thay đổi (vào/rời/bị gỡ khỏi club — F120-AC-20; mở channel `direct` — F120-AC-14), module chat PHẢI ghi `joined_at`/`left_at` đúng một lần cho mỗi thay đổi (`Idempotency-Key` cho lệnh, `processed_events` cho event `user.blocked`/`user.unblocked`), không bao giờ thêm nhân sự (`user_type = staff`) làm thành viên channel, và chỉ cho thành viên xem tin từ `joined_at`; sau `left_at` học sinh PHẢI không đọc được lịch sử channel đó (`404`) | [CHAT_SYSTEM §2, §8.3](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) · ADR-0072 · ADR-0095 | TC-SVC-003 |
| F120-AC-05 | NẾU người không phải thành viên (kể cả cùng tenant, nhân sự hoặc học sinh trường khác) gọi `listChannelMessages`/`sendChannelMessage` trên channel bền vững, THÌ module chat PHẢI trả `404` không lộ tồn tại; RLS PHẢI chặn khi repository bỏ điều kiện tenant | AC-CHS-008 · AC-CHS-009 · AGENTS R8 | TC-CHAT-009 |

---

### User Story 2 — Chính sách chat theo cấp platform → tenant → trường (Priority: P1)

`ad.truong.a` thu hẹp giờ chat của trường, tắt DM cho trường; thử nới rate limit vượt platform, gắn rule cho riêng một khối hoặc tắt chat `match` → bị từ chối. (Không có cấp lớp — ADR-0095.)

**Why this priority**: Không có rule = deny (FR-CHAT-002); channel bền vững chỉ chạy khi có effective policy.

**Independent Test**: `putChatPolicy` cấp `school` hợp lệ → học sinh nhắn ngoài giờ bị `CHAT_NOT_ALLOWED`; gửi rule nới lỏng / có `grade_band` / tắt `party` / `scope_type = class` → 422 đúng `code`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F120-AC-06 | KHI người có quyền đúng cấp (platform: `platform.settings.write`; tenant: `tenant.settings.write`; trường: `school.settings.write` trong trường mình) gọi `putChatPolicy` với `If-Match` và `reason` ở một trong ba cấp `platform`/`tenant`/`school` (cấp khác, kể cả `class` cũ → `422 VALIDATION_FAILED`), module chat PHẢI validate theo `chat-policy.schema.json` v5, lưu version mới, ghi audit before/after và phát `chat_policy.updated` | FR-MOD-004 · [CHAT_SYSTEM §3](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) · [MODERATION §9](../../docs/03-social-multiplayer/MODERATION.md) · ADR-0095 | TC-CHAT-001 |
| F120-AC-07 | NẾU rule cấp dưới nới lỏng hơn cấp trên (không có `allow_override_relax`), THÌ module chat PHẢI trả `422 CHAT_POLICY_RELAX_NOT_ALLOWED` | FR-MOD-004 · AC-CHS-011 | — |
| F120-AC-08 | NẾU rule chứa `grade_band`/`grade_level` hoặc điều kiện theo khối, THÌ module chat PHẢI trả `422 VALIDATION_FAILED`; HỆ THỐNG PHẢI không có nhánh code chat nào đọc khối lớp | FR-CHAT-004 · AC-CHS-012 · AGENTS R15 | TC-CHAT-010 |
| F120-AC-09 | NẾU rule cho `match`/`team` theo trận/`party` đặt `enabled:false`, bỏ `text`/`emoji`/`quick`/`sticker`/`gif`, có `allowed_hours` hoặc `slow_mode_seconds` > 10, THÌ module chat PHẢI trả `422 CHAT_POLICY_ALWAYS_ON` | ADR-0020 · AC-CHS-020 | TC-CHAT-018 |
| F120-AC-10 | HỆ THỐNG PHẢI tính effective policy theo phép giao `platform ∩ tenant ∩ school ∩ sanction ∩ quan hệ` (không có cấp lớp — ADR-0095), không có rule ở cấp nào = deny, cache theo `chat_policy_cache` và vô hiệu khi nhận `chat_policy.updated` | FR-MOD-004 · FR-CHAT-002 · [CHAT_SYSTEM §3](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | — |
| F120-AC-11 | NẾU người dùng tenant gọi `putChatPolicy` cho tenant/trường khác hoặc cấp `platform`, THÌ module chat PHẢI trả `403 PERMISSION_DENIED`/`404` và audit `authz.denied` | AGENTS R7, R20 · ADR-0027 | TC-TEN-003 |
| F120-AC-26 | KHI School Admin (trường mình) đặt `chat_policy_preset` (`standard` hoặc `quick_message_emote_only`) với `reason`, module chat PHẢI lưu ở cấp trường, ghi audit, phát `chat_policy.updated`, hiệu lực trên mọi instance ≤ 60 giây qua `chat_policy_cache`; preset PHẢI áp cho cả trường, NẾU request gắn preset theo khối hoặc phạm vi nhỏ hơn trường, THÌ PHẢI trả `422 VALIDATION_FAILED` | FR-CHAT-004 · FR-ORG-007 · AC-CHAT-015 · [CHILD_SAFETY §3.5](../../docs/10-security/CHILD_SAFETY.md#35-preset-chỉ-quick-message--emote-adr-0078) · AGENTS R15 | TC-CHAT-048 |
| F120-AC-27 | NẾU rule cấp tenant/trường đặt `allowed_hours` của channel bền vững vượt ra ngoài khoảng ngoài giới nghiêm hiệu lực (ví dụ mở tới 22:00 khi `platform_curfew` bắt đầu 21:30), THÌ module chat PHẢI trả `422 CHAT_POLICY_RELAX_NOT_ALLOWED` | FR-MOD-004 · AC-CHAT-015 · [CHILD_SAFETY §4.1](../../docs/10-security/CHILD_SAFETY.md#41-giờ-giới-nghiêm-cấp-platform-adr-0078) · ADR-0078 | TC-CHAT-046 |

---

### User Story 3 — World, Area và tin nhắn riêng (DM) (Priority: P2)

Học sinh trong Main Hub chat ở kênh Area của instance, kênh World của trường; nhắn riêng với bạn bè; bị block thì DM đóng băng.

**Why this priority**: Đủ các loại channel theo FR-CHAT-001/004 (6 loại, cùng channel club); sau thành viên và chính sách vì cần effective policy.

**Independent Test**: `hs.an.3a` gửi World → `hs.binh.3a` nhận, `hs.dung.7a` (tenant khác) không; DM với người chưa là bạn → `CHAT_NOT_ALLOWED`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F120-AC-12 | KHI học sinh gửi tin World, module chat PHẢI dùng channel `world` theo trường (`scope_ref.school_id`) hoặc theo tenant khi policy `world_scope = tenant` (chỉ tenant `unit`); kiểm quyền động theo `ref.students`, không lưu `channel_members`; lưu ở `chat.ephemeral_messages` | FR-CHAT-004 · [CHAT_SYSTEM §2](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) · ADR-0054 | TC-CHAT-002 |
| F120-AC-13 | KHI học sinh gửi tin Area, module chat PHẢI chỉ chấp nhận khi `room_id` do realtime gắn vào lệnh trùng instance hiện tại của kết nối; channel `area` tạo lười theo `room_id` | FR-CHAT-001 · [CHAT_SYSTEM §4](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | TC-CHAT-008 |
| F120-AC-14 | KHI gửi tin `direct` đầu tiên giữa hai học sinh là bạn bè và không block nhau, module chat PHẢI tạo channel `direct` cho cặp đã chuẩn hóa thứ tự; NẾU không là bạn bè hoặc có block, THÌ PHẢI trả `403 CHAT_NOT_ALLOWED` | FR-CHAT-004 · AC-CHS-013 | TC-CHAT-005 |
| F120-AC-15 | KHI nhận `user.blocked`, module chat PHẢI đặt channel `direct` của cặp đó `frozen` (gửi → `CHAT_NOT_ALLOWED`); người ngoài trường ở World mở rộng/club liên trường PHẢI chỉ thấy nickname và avatar | FR-CHAT-004 · AGENTS R16 · [CHAT_SYSTEM §2](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | TC-SOC-006 |
| F120-AC-16 | HỆ THỐNG PHẢI không có endpoint, lệnh realtime hay quyền voice nào; `capabilities.voice` luôn `false` và rule `voice` luôn deny | FR-CHAT-007 · ADR-0070 | TC-AUD-004 |
| F120-AC-28 | TRONG KHI tenant là `common` và System Admin chưa lưu công tắc (`common_tenant_social_defaults`, owner 2026-11-28), module chat PHẢI cho mở/gửi channel `direct` và `world` như tenant trường, và channel `area` PHẢI chỉ nhận `quick` + `emoji` (`403 CHAT_KIND_NOT_ALLOWED`); KHI System Admin tắt `direct`/`world` cho một tenant `common` cụ thể với `reason`, module chat PHẢI từ chối mở DM mới và gửi tin `direct`/`world` bằng `403 CHAT_NOT_ALLOWED`, PHẢI ghi audit và hiệu lực ≤ 60 giây; role tenant PHẢI không đổi được công tắc (`403 PERMISSION_DENIED`) | FR-CHAT-004 · AC-CHAT-015 · [CHILD_SAFETY §3.6](../../docs/10-security/CHILD_SAFETY.md#36-tenant-common-adr-0078) · ADR-0078 | TC-CHAT-047 |

---

### User Story 4 — Club của học sinh và nhà trường (Priority: P2)

School Admin tạo CLB Toán cho trường; khi trường đặt `student_club_creation = requires_approval`, học sinh lớp 4–9 đề xuất club "Nhà thám hiểm", School Admin duyệt, club có channel chat.

**Why this priority**: FR-SOC-004 (Team/club theo policy); phụ thuộc channel bền vững.

**Independent Test**: `hs.em.4a` gọi `createClub` → `pending_approval`; mời trước khi duyệt → `CLUB_NOT_APPROVED`; `approveClub` → `active` + channel `team` cố định.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F120-AC-17 | KHI gọi `createClub` với `Idempotency-Key`, module chat PHẢI cho học sinh tạo chỉ khi chính sách trường `student_club_creation` cho phép (không → `403 PERMISSION_DENIED`), đặt `pending_approval` hoặc `active` theo chính sách, chạy tên/mô tả qua pipeline kiểm duyệt (`block` → `451 CHAT_CONTENT_BLOCKED`, không echo nội dung) và từ chối `club_type` ngoài 4 loại của SOCIAL_SYSTEM §6.1 (kể cả giá trị cũ `study_group`) bằng `422 VALIDATION_FAILED`; club do nhân sự trường tạo PHẢI không có tùy chọn thêm cả lớp (`class_id`/`add_whole_class` không được nhận → `422 VALIDATION_FAILED`) | FR-SOC-004 · [SOCIAL_SYSTEM §6.1](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md) · ADR-0095 | TC-SOC-004 |
| F120-AC-18 | KHI người có `social.club.approve` (School Admin trường của club) gọi `approveClub`, module chat PHẢI chuyển `active`, tạo channel `team` cố định gắn `chat_channel_id`, phát `club.approved`; thao tác club trước khi duyệt PHẢI trả `409 CLUB_NOT_APPROVED` | FR-SOC-004 · [SOCIAL_SYSTEM §6.2](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md) | TC-SOC-004 |
| F120-AC-19 | NẾU club đã đạt `club_max_members` hoặc học sinh đã ở `clubs_per_student_max` club active, THÌ module chat PHẢI trả `409 CLUB_FULL`/`409 CLUB_LIMIT_REACHED` (kiểm trong transaction); mời/xin vào người khác tenant hoặc đã block PHẢI trả `403 SOCIAL_SCOPE_VIOLATION` | FR-SOC-004 · FR-SOC-002 | TC-SOC-005 |
| F120-AC-20 | KHI thành viên tham gia/rời/bị gỡ (`acceptClubJoinRequest`, `acceptClubInvitation`, `leaveClub`, `removeSchoolClubMember` của nhân sự — học sinh không gỡ ai qua `removeClubMember`, `403`, delta F112-2), module chat PHẢI cập nhật thành viên channel club trong cùng transaction và phát `club.member_joined`/`club.member_left`; `archiveClub` (chỉ nhân sự, F112-2)/khóa club PHẢI chuyển channel `read_only` | FR-SOC-004 · [SOCIAL_SYSTEM §6.5](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md) | TC-SOC-008 |
| F120-AC-21 | KHI nhận event học tập/game đã kiểm chứng (`activity.graded`, `quest.completed`, `boss.encounter_completed`, `world.discovery_found`), module chat PHẢI cộng `club_goal_progress` của thành viên club active theo `metric`, idempotent theo `event_id`, không lưu điểm/mastery; đạt `target` → `club.goal_completed` | FR-SOC-004 · [SOCIAL_SYSTEM §6.3](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md) | TC-SOC-007 |

---

### User Story 5 — Tìm kiếm lịch sử chat (Priority: P2)

Học sinh gõ "nhan vat" tìm tin "nhân vật" trong channel club và DM của mình.

**Why this priority**: FR-CHAT-016 (tìm kiếm P5); cần channel bền vững có dữ liệu.

**Independent Test**: Tìm từ khóa không dấu; tin thu hồi/bị chặn/channel khác/tenant khác không xuất hiện.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F120-AC-22 | KHI học sinh gọi `searchMessages` (`q` theo `maxLength` schema), module chat PHẢI chỉ trả tin trong channel người gọi đang là thành viên, lọc `tenant_id`, `deleted_at IS NULL`, `recalled_at IS NULL`, `moderation_state IN ('allowed','masked','unchecked')`, khớp có/không dấu trên `body_display`, phân trang cursor | FR-CHAT-016 · AC-CHS-042 · [CHAT_SYSTEM §8.4](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | TC-CHAT-040 |
| F120-AC-23 | HỆ THỐNG PHẢI không khớp nội dung gốc bị che, không tìm trong `world`/`area`, không trả tin đã ẩn danh hóa và không có tham số tìm liên tenant/toàn hệ thống | FR-MOD-005 · AC-MOD-007 | TC-CHAT-040 |

---

### User Story 6 — Retention channel bền vững (Priority: P2)

Sau 180 ngày, nội dung tin channel club và DM được ẩn danh hóa; tin liên quan case đang mở được giữ làm bằng chứng.

**Why this priority**: FR-CHAT-006, tối thiểu hóa dữ liệu trẻ em; không chặn chức năng chat.

**Independent Test**: Seed tin `created_at` quá hạn → chạy job → `body`/`body_display`/revision bị ghi đè, metadata còn, API không trả; tin thuộc case mở được sao vào `moderation_evidence` trước.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F120-AC-24 | KHI job `persistent-chat-retention` chạy, module chat PHẢI ẩn danh hóa (ghi đè `body`, `body_display`, `message_revisions.body*`, đặt `anonymized_at`) tin `team` cố định (club)/`direct` quá `retention_days` của channel, theo lô, không `DELETE`, không gỡ partition, ghi audit tổng hợp không nội dung | FR-CHAT-006 · ADR-0028 · ADR-0070 · AGENTS R21 | TC-CHAT-024 |
| F120-AC-25 | NẾU tin quá hạn thuộc report/moderation case chưa hết hạn lưu, THÌ job PHẢI sao sang `chat.moderation_evidence` trước khi ẩn danh hóa; API người dùng PHẢI không trả tin `anonymized_at IS NOT NULL` | FR-CHAT-006 · [MODERATION §10](../../docs/03-social-multiplayer/MODERATION.md) | TC-CHAT-022 |

### Edge Cases

- NẾU học sinh rời club rồi được nhận lại, THÌ chỉ xem tin từ `joined_at` mới, không thấy tin trong khoảng đã rời (F120-AC-04).
- NẾU client cũ gửi `channel_type` `class`/`study_group` hoặc `scope_type = class`, THÌ trả `422 VALIDATION_FAILED`, không tạo channel/policy (ADR-0095).
- NẾU trường tắt `direct` bằng policy, THÌ channel còn đó nhưng gửi trả `CHAT_NOT_ALLOWED`, lịch sử vẫn đọc được trong retention.
- NẾU học sinh vừa unblock, THÌ channel `direct` mở lại (`open`) khi nhận `user.unblocked` và cả hai vẫn là bạn bè.
- NẾU tên club trùng trong trường, THÌ cho phép (không unique) nhưng tên phải qua kiểm duyệt (F120-AC-17).
- NẾU policy cấp trường bị đặt cho trường đã ngừng hoạt động hoặc không thuộc tenant của người gọi, THÌ trả `404`.

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CHAT-001 | Channel `world`, `area`, `team` cố định (club), `direct` (gameplay: F117); không channel `class`/`study_group`/khối (ADR-0095) | [CHAT_SYSTEM §2, §4](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-CHAT-004 | Một bộ quy tắc cho mọi khối (lớp 1–9); World cùng trường; DM chỉ bạn bè không block | [CHAT_SYSTEM §1, §3.1](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-CHAT-006 | Lịch sử theo quyền + retention ẩn danh hóa channel bền vững | [CHAT_SYSTEM §6](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-CHAT-007 | Không voice (ràng buộc) | [CHAT_SYSTEM §11](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) · ADR-0070 |
| FR-CHAT-016 | Tìm kiếm full-text có/không dấu (phần P5) | [CHAT_SYSTEM §8.4](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-MOD-004 | Chính sách 3 cấp platform → tenant → school, cấp dưới chỉ siết chặt | [CHAT_SYSTEM §3](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-SOC-004 | Club/team học sinh theo policy và channel club (nhóm học tập LMS đã bỏ — ADR-0095) | [SOCIAL_SYSTEM §6](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md) |
| FR-CHAT-002 | Deny-by-default cho channel mới (lõi ở F115) | [CHAT_SYSTEM §3](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-SOC-002 | Phạm vi club cùng trường, liên trường khi tenant `unit` bật | [SOCIAL_SYSTEM §7](../../docs/03-social-multiplayer/SOCIAL_SYSTEM.md) |

### Key Entities

- **Channel** (bền vững): loại, phạm vi (club, trường/tenant, instance, cặp DM), trạng thái `open`/`read_only`/`frozen`, thời hạn lưu.
- **ChannelMember**: học sinh thuộc channel, thời điểm vào/rời, con trỏ đọc, mức thông báo.
- **ChatPolicy**: rule theo `channel_type` ở một cấp (platform/tenant/trường), version, người sửa, lý do.
- **Club**: nhóm bền vững, loại, trạng thái duyệt, owner, giới hạn thành viên, channel chat; **ClubMember**, **ClubJoinRequest**, **ClubInvitation**, **ClubGoal**, **ClubEvent**.
- **RetentionRun**: lần chạy ẩn danh hóa (số tin, số channel, số bằng chứng sao chép).

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `chat_max_length` | Độ dài tối đa theo loại channel |
| `chat_rate_per_user` | Trần tổng tin/phút mỗi người |
| `chat_policy_cache` | TTL cache effective policy |
| `club_max_members` / `clubs_per_student_max` | Giới hạn club |
| `student_club_creation` | Chính sách tạo club của học sinh (đọc từ cài đặt trường) |
| `ephemeral_chat_retention` | Lưu World/Area (purge do F117) |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Mọi tin (kể cả tên club, mô tả) qua pipeline phía server trước khi phát; không nhánh theo khối | AGENTS R15 · NFR-SAFE-001 · ADR-0020 |
| Tin chỉ phát sau JetStream ack; chỉ `chat-persister` ghi PostgreSQL | AGENTS R25 · ADR-0035 |
| Chỉ soft-delete/ẩn danh hóa; không xóa vật lý channel bền vững | AGENTS R21 · ADR-0028 · ADR-0070 |
| Thành viên channel chỉ từ club (cùng module) và quan hệ bạn bè/chặn; không đọc DB và không gọi đồng bộ module khác | AGENTS R13, R29 · ADR-0095 |
| Không log nội dung chat/PII ở INFO | AGENTS R14 |
| Tìm kiếm p95 theo [PERFORMANCE_BUDGET](../../docs/08-game-client/PERFORMANCE_BUDGET.md); pipeline p95 theo `moderation_pipeline_latency` | NFR-SAFE-002 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% học sinh vào club thấy channel club ngay sau khi tham gia và mất quyền đọc ngay sau khi rời (cùng transaction) trong bộ test thành viên.
- **SC-002**: 0 tin nhắn đọc được bởi người ngoài channel trong bộ test cô lập (học sinh, nhân sự, tenant khác).
- **SC-003**: 100% rule chứa điều kiện khối hoặc tắt chat gameplay bị từ chối.
- **SC-004**: Tìm kiếm trả kết quả đúng cho truy vấn có/không dấu trong ≥ 99% mẫu bộ test tiếng Việt.
- **SC-005**: 0 tin bền vững còn nội dung sau hạn lưu (trừ bằng chứng case), 0 dòng bị xóa vật lý.

## Ngoài phạm vi

- Channel/purge gameplay `match`/`team` theo trận/`party`, purge World/Area: F117. Tính năng sửa/thu hồi/reply/sticker…: F118. Lõi channel, JetStream, persister: F115. Pipeline + danh mục: F116.
- Báo cáo, case, sanction, thông báo trường: F121. UI portal chính sách chat trường, duyệt club: F122. UI chat Godot: F119.
- Channel lớp, nhóm học tập, kênh theo khối: không có (ADR-0095). Bạn bè/block: F095. Party từ club: F100.
- Voice chat: ngoài Release (ADR-0070).

## Assumptions

- [Confirmed] Club dùng channel `team` cố định (Clarifications); CHAT_SYSTEM §2 cần ghi rõ.
- [Confirmed] ADR-0095: không channel `class`/`study_group`/khối, policy 3 cấp, club không "thêm cả lớp"; delta `chat.v1` (`ChannelType`, `ClubType`, `ClubCreate`, mô tả receipts) do WP-C1 áp (contracts §6).
- [Confirmed] Thời hạn lưu channel bền vững đọc từ `platform.platform_settings` khóa `chat_retention.persistent_days` (mặc định 180, CHAT_SYSTEM §2); đề xuất đăng ký tên `persistent_chat_retention_days` trong CONFIG_DEFAULTS (task Polish).
- [Confirmed] `student_club_creation` đọc từ projection `ref.schools` (event `school.updated` của identity, F015); giá trị theo SOCIAL_SYSTEM `disabled`/`requires_approval`/`auto` (RB-511 đã chốt theo SOCIAL_SYSTEM).
- [Confirmed] Metric `minutes_learning` của club goal chỉ tính khi `activity.graded` có `duration_seconds` (delta, owner F031); trước đó tạo goal metric này trả `422 VALIDATION_FAILED`.
- [Proposed] Club do nhân sự trường tạo (`school_club`, `subject_club`, `competition_team` của nhà trường — câu hỏi mở ở Clarifications 2026-11-23): chưa có FR/tiêu chí và chưa có operation; theo dõi ở [OQ-28](../../docs/12-project/OPEN_QUESTIONS.md), mặc định giữ quyết định F122 (không có đường tạo trong Release 1). User Story 4 chỉ nghiệm thu với club do học sinh đề xuất.
- OQ-09 (đã trả lời 2026-11-20): `chat_allowed_hours` 06:30–21:30 ICT cho channel bền vững, trường chỉ thu hẹp; `world_chat_scope` = `school` (CONFIG_DEFAULTS, CHAT_SYSTEM §3.1).
