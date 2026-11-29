# Feature Specification: F119 — Giao diện chat trong Godot: panel, quick message, tab, tắt tiếng, báo cáo

**Feature Branch**: `119-godot-chat-ui` · **Created**: 2026-11-16 · **Status**: In progress · **Module**: `src/game/` · **Mốc**: M4b · **Phụ thuộc**: F092, F117
**Input**: Giao diện chat của học sinh trong game Godot cho channel gameplay (party lobby, trận 1v1, trận đội, boss): panel luôn có (thu gọn được, không tắt), hàng quick message một chạm, tab "Đội"/"Cả trận", menu Tắt tiếng/Chặn/Báo cáo trên từng tin và từ màn hình kết quả trận, bảng emoji/sticker/GIF, menu thao tác tin (trả lời, trích dẫn, chuyển tiếp, sao chép, ghim, sửa, thu hồi, cảm xúc), trạng thái gửi/nhận/xem, phản hồi kiểm duyệt thân thiện. FR nguồn: FR-CHAT-003, FR-CHAT-010, FR-CHAT-014.

## Clarifications

### Session 2026-11-16

- Q: `createReport` do F121 (M5) làm, F119 ở M4b? → A: F119 gọi `createReport` theo contract có sẵn; trước khi F121 Done chạy trên Prism mock gắn nhãn MOCK (CODE_PLAN §2, R17); F119 chỉ `Done` khi chạy với backend thật.
- Q: Panel chat ngoài trận (HUD, tab Khu vực/Club/Bạn bè, tìm kiếm — tab "Lớp" cũ bỏ theo ADR-0095)? → A: Các channel bền vững và tìm kiếm thuộc F120; F119 dựng thành phần dùng chung (`ChatPanel`, `ChatStore`, `ChatService`) và áp cho channel gameplay; tab channel bền vững bật khi F120 Done.
- Q: STUDENT_GAME_UX_SOCIAL §7 vẽ tin ghim "Nhà trường: …" trong chat? → A: Không làm: nhân sự không là thành viên channel (ADR-0072, CHAT_SYSTEM §2); thông báo nhà trường đi qua bảng tin trường và hộp thông báo (ADR-0095 bỏ "bảng tin lớp"). Cần sửa wireframe.
- Q: Client có ẩn/che tin theo danh mục không? → A: Không. Mọi quyết định kiểm duyệt ở server; client chỉ hiển thị kết quả (CHILD_SAFETY §6).

### Session 2026-11-17

- Q: Tên khóa idempotency tin nhắn (RB-508)? → A: `client_message_id` (một tên cho REST, realtime, DB) thay `client_msg_id`.

### Session 2026-11-21 (ADR-0095 — [Confirmed])

- Q: `ChatDock` còn tab "Lớp"/"Nhóm học tập"? → A: Không. Channel `class`/`study_group` bị bỏ, không có kênh theo khối ([ADR-0095 §5](../../docs/adr/ADR-0095-bo-khai-niem-lop-hoc-sinh-theo-khoi.md)); tab kênh lấy từ `listMyChannels` nên chỉ có `world`, `area`, `match`, `party`, `team` (trận hoặc club), `direct`. Nếu server cũ còn trả `channel_type` lạ, client bỏ qua channel đó. Wireframe STUDENT_GAME_UX_SOCIAL §7 đã đổi tab "Lớp" thành "Club" (WP-S). Không đổi tiêu chí F119-AC-*.

### Session 2026-11-27 (triển khai client — quyết định trong phạm vi spec)

- Q: Panel nhúng ở đâu khi F109 (arena) và F110 (boss) chưa có màn? → A: `ChatDock` (`scenes/chat/ChatDock.tscn`) là điểm nhúng duy nhất: đã gắn vào `PartyLobby` (slot `EmbeddedChat` của F102 — PC dưới thẻ hoạt động, nay là cột phải cao hết cửa sổ theo phiên sửa bố cục bên dưới; điện thoại nút "Chat nhóm" + panel trượt phải 45%); F109/F110 gọi `show_match(match_id, chat_channel_ids…)` và phát `EventBus.question_shown/question_hidden`. Nút "Báo cáo người chơi"/"Chặn" của màn kết quả là thành phần `ChatPlayerSafety` (đã có, có test) để F109 nhúng vào `BattleResult`; trong lúc chờ, dock có nút "Người chơi cùng em" mở cùng danh sách. [Confirmed]
- Q: N ngày lưu (AC-07) khi `Channel` không có trường số ngày? → A: N = số ngày còn lại tới `purge_after` của channel đã đóng (dữ liệu server), làm tròn lên, ≥ 1; channel đang mở không hiện số. [Confirmed]
- Q: `features` và `max_text_length` khi `listMyChannels` không trả? → A: client đọc nếu có; channel gameplay thiếu `features` dùng các mục "✓ luôn" của CHAT_SYSTEM §7.1 (chuyển tiếp, ghim ẩn tới khi server liệt kê), thiếu `max_text_length` dùng giới hạn hợp đồng `MessageCreate.body` (300); server luôn kiểm lại. Câu hỏi mở cho backend (thêm hai trường vào `Channel` của `listMyChannels`). [Confirmed — owner "chốt hết" 2026-11-29: đã có trên main — `Channel.features`/`max_text_length`/`sendable_kinds` (delta 2026-11-27 bên dưới), client đọc ở `scripts/chat/models/chat_channel_model.gd`; mặc định trên chỉ còn cho server cũ]
- Q: Thời hạn sửa/thu hồi (AC-19) khi client không có giá trị cấu hình? → A: mục Sửa/Thu hồi hiện cho tin của mình khi channel cho phép; quá hạn server trả `CHAT_EDIT_WINDOW_EXPIRED`/`CHAT_RECALL_WINDOW_EXPIRED` → câu thân thiện; không có hằng số thời hạn ở client (R33). [Confirmed — owner "chốt hết" 2026-11-29, phương án an toàn nhất: `features.edit_window_minutes`/`recall_window_hours` đã có trên main (delta 2026-11-27); client không giữ hằng số và không tự ẩn mục theo thời hạn — server là nguồn, quá hạn trả mã lỗi như trên]
- Q: Bảng emoji/reaction khi không có API danh sách? → A: emoji vẽ bằng SVG theo mã của bộ platform (`emoji_sets.json`), hàng 6 cảm xúc nhanh là tập con bộ reaction; server từ chối mã ngoài bộ. GIF hiện ảnh tĩnh `preview_url` (Godot không giải mã GIF) với hiệu ứng nhún nhẹ trong giới hạn 3 ảnh động. [Confirmed — owner "chốt hết" 2026-11-29, phương án an toàn nhất: giữ bộ platform đóng gói (`emoji_sets.json`, CHAT_SYSTEM §7.5); **không** thêm API danh sách emoji/reaction trong feature này (backlog, cần feature spec mới); server vẫn từ chối mã ngoài bộ]
- Q: `g1_3` "bảng emoji mở mặc định" mà panel vẫn vừa màn ngang? → A: bảng mặt cười và hàng gõ chữ thay phiên nhau ("Gõ chữ" trên bảng, nút mặt cười cạnh ô nhập); `g1_3` mở bảng sẵn, khối khác mở hàng gõ chữ. [Confirmed]
- Q: `createReport` dùng Prism mock? → A: Không cần — F121 đã Done; client gọi backend thật, không tạo mock (T006/T031). [Confirmed]

### Session 2026-11-27 (sửa bố cục — chỗ cho tin nhắn; [Confirmed] bởi orchestrator theo "chốt hết" của owner)

- Q: Ảnh F119 cho thấy panel chat màn Nhóm chỉ thấy **một** tin (hàng tab bảng "Cảm xúc / Nhãn dán / Ảnh động" xuống 2 dòng, ô soạn chiếm gần hết chiều cao) — danh sách tin phải giữ bao nhiêu chỗ? → A: Quy tắc "≥ 3 tin" do [STUDENT_GAME_UX_SOCIAL §7](../../docs/05-ux/STUDENT_GAME_UX_SOCIAL.md#7-chat) sở hữu (CONFIG_DEFAULTS `chat_list_min_visible`): khi panel mở với ô soạn mặc định (`g1_3` bảng mở sẵn — giữ AC-08), phần nhìn thấy của danh sách ≥ 3 tin chữ điển hình hoặc ≥ 45% chiều cao nội dung panel (lấy lớn hơn), mọi khối × 1280×720 / 1024×600 / 844×390 × `vi`/`en`/pseudo, mọi chỗ đặt panel (thu gọn và dải 2 dòng không áp). Không đổi tiêu chí F119-AC-*, không đổi gửi tin/kiểm duyệt (R15, R25), không thêm tùy chọn tắt chat. [Confirmed]
- Q: Giữ chỗ bằng cách nào? → A: (1) tab bảng là chip một dòng icon + chữ (biến thể Theme mới `ChatTabButton`/`ChatTabButtonSelected` — kiểu tab Cài đặt, nửa lề ngang; không thêm token), quá dài thì cuộn ngang bằng mũi tên; panel đủ rộng thì "Gõ chữ" · tab · hình một hàng; gợi ý bộ nhãn dán khóa chạy dưới cả bảng; (2) bong bóng của bạn khác để giờ cạnh tên; (3) trận đội đặt tab "Đội"/"Cả trận" lên dòng tiêu đề thay biểu tượng + "CHAT TRẬN"; (4) màn Nhóm PC: chat là cột phải cao hết cửa sổ (thành viên, hoạt động, thanh Sẵn sàng/Bắt đầu ở cột trái; lý do của "Bắt đầu" một dòng riêng phía trên; cửa sổ gần kín màn, các nút thanh tiêu đề giữ một dòng, biểu tượng nhóm nhường chỗ khi tên sẽ xuống dòng) — thay "PC dưới thẻ hoạt động" của phiên trước; (5) điện thoại: panel trượt phải vẫn 45% (F102-AC-18) nhưng từ đỉnh thanh tiêu đề tới thanh Sẵn sàng/Bắt đầu; (6) `ChipScroller` (dùng chung) sửa lỗi giữ mũi tên khi hàng đã vừa. Kiểm tự động: `ChatSpaceProbe` + `test_chat_list_shows_three_messages_in_every_band` (4 khối × 3 cửa sổ × 3 ngôn ngữ × màn Nhóm/trận đội = 72 lần dựng) và test âm `test_chat_space_probe_flags_the_old_thin_message_list` trong `test_grade_band_matrix.gd`. [Confirmed]

### Session 2026-11-27 (delta backend cho câu hỏi mở — [Confirmed — orchestrator 2026-11-27, lệnh "chốt hết": chỉ thêm trường, không phá vỡ])

- Q: `Channel` của `listMyChannels` có `features` và `max_text_length`? → A: Có. `Channel` (cả `openDirectChannel`) trả `max_text_length` của chat policy hiệu lực, `features` (`ChatFeatures` đã có trong contract — giữ kiểu object để không phá vỡ, thay cho mảng enum đề xuất ban đầu) thêm `edit_window_minutes`, `recall_window_hours`, và `sendable_kinds` = `allowed_kinds` thu hẹp theo sanction đang hiệu lực của người gọi. `features` là những gì người gọi dùng được lúc này (preset `quick_message_emote_only` tắt sticker/GIF/sửa/mention; bị tắt tiếng thì không còn tính năng tạo nội dung). Quy tắc ở [CHAT_SYSTEM §7.1](../../docs/03-social-multiplayer/CHAT_SYSTEM.md#71-ma-trận-tính-năng--loại-channel-mặc-định-platform). Client dùng các trường này khi có, giữ mặc định cũ cho server cũ (Clarification 2026-11-27 phía trên); việc client đọc trường mới là việc tiếp theo của F119. [Confirmed]
- Q: Thời hạn sửa/thu hồi cho client? → A: `features.edit_window_minutes`/`recall_window_hours` (từ policy, CHAT_SYSTEM §7.2–7.3). Danh sách emoji/reaction qua API: không thêm (chốt 2026-11-29, xem phiên 2026-11-27 phía trên). [Confirmed]

### Session 2026-11-28 (telemetry `chat_seq_gap` — metric `eduworld_chat_seq_gaps_total{channel_type}`)

- Q: Server đã nhận telemetry `chat_seq_gap` (GAME_ANALYTICS §3.2, MONITORING §3), client báo khi nào và gửi gì? → A: [Confirmed — owner "chốt hết" 2026-11-29; đã làm ở T034] Mỗi lần `ChatStore.gap_detected` (seq vượt con trỏ liên tục + 1, một lần cho mỗi khoảng trống — F119-AC-04), `ChatService` gọi `TelemetryService.queue_chat_seq_gap(channel_type, count)`: chỉ `channel_type` (một trong 6 `ChannelType`, loại lạ thì bỏ) và `gap_count` kẹp 1–1.000. Không gửi channel id (kể cả DM), user id, biệt danh, seq hay nội dung tin (R14).
- Q: Mạng chập chờn sinh nhiều khoảng trống — có gửi dồn dập không? → A: [Confirmed — owner "chốt hết" 2026-11-29; đã làm ở T034] Không: khoảng trống cùng `channel_type` được cộng vào event còn chờ lô kế tiếp (tối đa một event mỗi loại channel mỗi lần flush, ≥ 30 s theo MONITORING §10; chạm 1.000 thì mở event mới; event đã nằm trong lô đang gửi không bị sửa). Theo luật lô/hàng đợi offline của `TelemetryService` (F062), không lọc bởi cờ telemetry sản phẩm (metric vận hành). Test: `tests/unit/networking/test_chat_seq_gap_telemetry.gd`, `tests/contract/test_telemetry_fixtures.gd`.

### Session 2026-11-29 (chốt các mục [Proposed] — [Confirmed — owner "chốt hết"], đối chiếu main)

- Q: Mục nào đã có trên main? → A: `Channel.features`/`max_text_length`/`sendable_kinds` và `features.edit_window_minutes`/`recall_window_hours` (delta 2026-11-27, client đọc ở `chat_channel_model.gd`); `chat_channel_ids` trong `matchmaking.match.assigned` và `battle.state.snapshot` (AsyncAPI, F109 Clarifications 2026-11-27, client đọc ở `matchmaking_service.gd`/`battle_client.gd`/`chat_dock.gd`); telemetry `chat_seq_gap` (T034). Các câu tương ứng đổi nhãn [Confirmed — owner "chốt hết"] tại chỗ.
- Q: Mục chưa có? → A: API danh sách emoji/reaction — chốt phương án an toàn nhất: không thêm, client giữ bộ platform đóng gói, server kiểm mã; ghi backlog. Không đổi tiêu chí F119-AC-*.

### Session 2026-11-29 (giao diện chat mềm — [Confirmed — owner 2026-11-29])

- Q: Owner thấy giao diện chat "thô kệch" (viền mực dày trên mọi bong bóng/ô/nút, khung trong khung, bong bóng to nhiều khoảng trống, tin của em và bạn khó phân biệt, tên + giờ + "Đã gửi" + "đã chỉnh sửa" trên mọi tin, ký tự "(" lạc ở trích dẫn, mũi tên ◀ ▶ to ở hàng tab và tin nhanh, tab bị cắt, không có chuyển động) — trình bày thế nào? → A: Theo [STUDENT_GAME_UX_SOCIAL §7 "Giao diện chat mềm"](../../docs/05-ux/STUDENT_GAME_UX_SOCIAL.md#7-chat) (tài liệu sở hữu) và [DESIGN_SYSTEM §5.1](../../docs/05-ux/DESIGN_SYSTEM.md#51-token-ui) (`tokens@0.24.0`): bong bóng không viền, bóng mềm, rộng theo chữ (≤ 70% danh sách); tin của em bên phải xanh thương hiệu chữ trắng, bạn khác bên trái nền trắng + chip chân dung; gộp nhóm tin cùng người trong `chat_group_window` (3 phút — tên + chân dung một lần, giờ nhỏ ở cuối nhóm, chạm/rê để xem giờ từng tin); "Đã gửi" thành dấu ✓ nhỏ (chữ ở tooltip + tên trợ năng), "đã chỉnh sửa" nhãn nhỏ cạnh giờ; trích dẫn sau vạch màu thẳng (một dòng thường gặp, dịch dài thì xuống dòng, không cắt); tab và tin nhanh là viên/chip trong hàng cuộn ngang (vuốt, con lăn, tiêu điểm) không mũi tên trên điện thoại/màn cảm ứng, số chưa đọc là chấm đỏ, tên dài mới "…" (đầy đủ ở tooltip); ô gõ + nút gửi + nút 😊 trong một thanh bo tròn, bộ đếm chỉ từ 80% giới hạn; tin mới trượt vào 150 ms, cuộn mượt, viên "↓ Tin mới" khi đang đọc tin cũ, cửa sổ Chat HUD trượt vào/ra — tắt hết khi "Giảm chuyển động". Thay các điểm trình bày cũ của spec này ("giờ cạnh tên", trạng thái "biểu tượng **và** chữ" trên bong bóng, tab vàng trên thanh tiêu đề, cuộn bằng mũi tên). Giữ mọi tính năng và quy tắc: chặn/báo cáo, cảm xúc, sửa/thu hồi, nhắc tên, che `***`, khóa/đóng băng, tô sáng tìm kiếm, "≥ 3 tin", "✕ Đóng" đỏ, sàn chữ/vùng chạm `compact`, ngân sách hiệu năng; không đổi gửi tin, kiểm duyệt, contract hay quy tắc chat (ADR-0020, R15). [Confirmed — owner 2026-11-29]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Panel chat luôn có trong party và trận (Priority: P1)

Vào party lobby hay trận đấu, học sinh thấy ngay khung chat; có thể thu gọn để tập trung vào câu hỏi nhưng không tắt được; trận đội có tab Đội và Cả trận; mất mạng thì tin chờ gửi lại.

**Why this priority**: FR-CHAT-010 và ADR-0020 mục 6 (chat gameplay luôn có) — mọi tương tác chat trong M4b đi qua panel này.

**Independent Test**: Chạy Godot với backend thật (hoặc Prism mock có nhãn) cho 2 client: tạo party → panel có ngay; thu gọn → tin mới hiện badge; team battle → 2 tab; ngắt mạng client A, gửi tin → biểu tượng đồng hồ, có mạng lại tự gửi đúng một lần.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F119-AC-01 | KHI vào party lobby, trận 1v1, trận đội hoặc boss co-op, game client PHẢI hiển thị panel chat của channel gameplay tương ứng; người chơi PHẢI thu gọn/ẩn được panel nhưng không có tùy chọn tắt chat, và tin mới khi thu gọn PHẢI hiện badge | FR-CHAT-010 · AC-CHAT-008 · [CHAT_SYSTEM §4.2](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | TC-CHAT-017 |
| F119-AC-02 | KHI ở trận đội, game client PHẢI có hai tab "Đội" (channel `team` của mình) và "Cả trận" (channel `match`) với badge chưa đọc riêng | FR-CHAT-010 · [STUDENT_GAME_UX_SOCIAL §7](../../docs/05-ux/STUDENT_GAME_UX_SOCIAL.md) | TC-CHAT-017 |
| F119-AC-03 | TRONG KHI câu hỏi đang hiển thị ở Knowledge Battle hoặc boss, game client PHẢI tự thu nhỏ panel để không che vùng câu hỏi/đáp án (mobile: dải 2 dòng), vẫn nhận và lưu tin | FR-CHAT-010 · AC-UX-108 | — |
| F119-AC-04 | game client PHẢI sắp tin theo `seq`, hiển thị trạng thái tin của mình chờ gửi → đã gửi (chỉ khi nhận `chat.message.acked`) → đã nhận/đã xem; KHI phát hiện khoảng trống `seq` PHẢI gửi `chat.channel.sync`, quá `chat_recent_buffer` tin thì tải lịch sử REST, và khoảng trống không bù được PHẢI chỉ thử một lần | FR-CHAT-003 · [GODOT_ARCHITECTURE §6.1](../../docs/08-game-client/GODOT_ARCHITECTURE.md) | TC-CHAT-028 |
| F119-AC-05 | NẾU mất kết nối hoặc nhận `CHAT_TEMPORARILY_UNAVAILABLE`, THÌ game client PHẢI giữ tin ở trạng thái chờ (biểu tượng đồng hồ), hiện "Đang kết nối lại chat…", và gửi lại với cùng `client_message_id` theo `client_reconnect_backoff` mà không tạo tin trùng | FR-CHAT-003 · AC-CHAT-011 | TC-CHAT-026 |
| F119-AC-06 | KHI channel gameplay chưa sẵn sàng ngay sau khi trận/party bắt đầu (`NOT_FOUND` khi join), game client PHẢI thử join lại theo `client_reconnect_backoff`; KHI channel đã đóng (`CHAT_CHANNEL_CLOSED`) PHẢI khóa ô nhập và hiện thông báo thời hạn lưu tính từ `purge_after` | FR-CHAT-003 · FR-CHAT-010 | TC-CHAT-020 |
| F119-AC-07 | KHI xem lịch sử trận/party, game client PHẢI hiển thị "Tin nhắn trong trận được giữ {N} ngày" với N lấy từ dữ liệu server, không hardcode | FR-CHAT-010 · [CHAT_SYSTEM §4.2](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | TC-CHAT-021 |

---

### User Story 2 — Quick message một chạm và phản hồi kiểm duyệt thân thiện (Priority: P1)

Học sinh lớp 2 chạm "Chúc may mắn!" mà không cần gõ; bạn chọn tiếng Anh thấy câu tiếng Anh. Tin bị chặn hiện lời nhắc dễ hiểu, không nói từ nào sai.

**Why this priority**: US-CHAT-001; trẻ nhỏ chat chủ yếu bằng quick message; phản hồi giáo dục là yêu cầu an toàn.

**Independent Test**: Hàng quick message luôn hiển thị trên ô nhập; chạm → gửi `kind = quick`; đổi locale người nhận `en` → hiển thị bản `en`; server trả `CHAT_CONTENT_BLOCKED` (pii) → hiện thông điệp khóa `ui.chat.feedback.pii_blocked`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F119-AC-08 | game client PHẢI luôn hiển thị hàng quick message (dữ liệu từ `listQuickMessages`) phía trên ô nhập, gửi bằng một chạm với `quick_message_id`, và hiển thị câu theo ngôn ngữ của người xem (`text.vi`/`text.en`); với `g1_3` hàng quick message PHẢI to hơn và bảng emoji mở mặc định | FR-CHAT-003 · FR-CHAT-010 · US-CHAT-001 · ADR-0056 | TC-I18N-008 |
| F119-AC-09 | game client PHẢI đếm ký tự theo `max_text_length` của channel, `Enter` gửi và `Shift+Enter` xuống dòng trên PC, giữ `client_message_id` cho mỗi tin | FR-CHAT-003 · [STUDENT_GAME_UX_SOCIAL §7](../../docs/05-ux/STUDENT_GAME_UX_SOCIAL.md) | — |
| F119-AC-10 | KHI nhận quyết định kiểm duyệt (`masked`, `CHAT_CONTENT_BLOCKED` theo `category_code`, `chat.message.held`, `CHAT_RATE_LIMITED`), game client PHẢI hiển thị đúng thông điệp của bảng CHAT_SYSTEM §4.3 qua khóa `ui.chat.feedback.*`, và PHẢI không hiển thị từ đã khớp hay vị trí khớp | FR-CHAT-010 · AC-UX-106 · AGENTS R15 | TC-CHAT-015 |
| F119-AC-11 | KHI nhận `chat.sanction.applied` hoặc `CHAT_MUTED`, game client PHẢI khóa ô nhập kèm thời điểm mở lại, vẫn cho đọc tin và vẫn ở trong trận/party | FR-CHAT-010 · [CHAT_SYSTEM §4.1](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) | TC-CHAT-019 |

---

### User Story 3 — Tắt tiếng, chặn, báo cáo trong ≤ 2 chạm (Priority: P1)

Bị nói khó nghe trong trận, học sinh nhấn giữ tin → Báo cáo → chọn lý do bằng biểu tượng; hoặc chặn ngay. Sau trận vẫn báo cáo được từ màn hình kết quả.

**Why this priority**: Biện pháp an toàn thay thế cho việc không tắt được chat gameplay (CHILD_SAFETY §3.2b); US-CHAT-002.

**Independent Test**: Trên tin của người khác: nhấn giữ (mobile)/chuột phải (PC) → menu có Tắt tiếng, Chặn, Báo cáo; Báo cáo → chọn lý do → gửi `createReport` có `match_id`; đếm thao tác ≤ 2 tới khi mở hộp báo cáo.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F119-AC-12 | game client PHẢI cho mọi tin của người khác có menu Tắt tiếng · Chặn · Báo cáo mở được trong ≤ 2 thao tác (nhấn giữ trên mobile, chuột phải hoặc nút ⋯ trên PC); tin của chính mình PHẢI không có ba mục này | FR-CHAT-010 · AC-MOD-023 · AC-UX-106 | TC-CHAT-019 |
| F119-AC-13 | KHI học sinh gửi báo cáo, game client PHẢI cho chọn `reason` bằng biểu tượng (`rude_language`, `bullying`, `asked_personal_info`, `spam`, `inappropriate_content`, `cheating`, `other`), gọi `createReport` với `Idempotency-Key` và ngữ cảnh `match_id`/`party_id`, rồi hiện lời cảm ơn kèm gợi ý Chặn | FR-CHAT-010 · US-CHAT-002 · [MODERATION §5](../../docs/03-social-multiplayer/MODERATION.md) | TC-CHAT-006 |
| F119-AC-14 | KHI ở màn hình kết quả trận hoặc lịch sử party (trong thời hạn lưu), game client PHẢI có nút "Báo cáo người chơi" và "Chặn" đối thủ/thành viên | FR-CHAT-010 · AC-UX-110 | TC-CHAT-019 |
| F119-AC-15 | KHI học sinh chặn hoặc tắt tiếng một người, game client PHẢI gọi `blockUser`/`muteUser` và ẩn ngay tin của người đó trong panel (server vẫn là nơi thực thi) | FR-CHAT-010 · AC-CHAT-005 | TC-SOC-003 |

---

### User Story 4 — Emoji, sticker, GIF và thao tác trên tin (Priority: P2)

Học sinh mở bảng mặt cười chọn emoji/sticker/GIF, thả cảm xúc, trả lời, trích dẫn, chuyển tiếp, sao chép, ghim, sửa, thu hồi — mục nào hiện theo quyền và loại channel.

**Why this priority**: FR-CHAT-014 và bộ tính năng ADR-0034 trên client; không ảnh hưởng an toàn nếu chậm hơn US1–US3.

**Independent Test**: Picker 3 tab: pack khóa hiện ổ khóa; GIF chỉ tìm theo chủ đề trong thư viện nội bộ; thu hồi luôn hỏi lại; sao chép một tin đã che → clipboard chỉ có bản đã che.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F119-AC-16 | game client PHẢI có bảng 3 tab Emoji/Sticker/GIF: sticker theo `listStickerPacks` (pack khóa hiện ổ khóa + gợi ý cách mở), GIF theo chủ đề từ `listGifs`, và PHẢI không có ô tìm kiếm Internet hay URL ngoài CDN EduWorld | FR-CHAT-014 · AC-CHAT-013 | TC-CHAT-033 |
| F119-AC-17 | game client PHẢI phát tối đa 3 ảnh động cùng lúc, chỉ khi trong khung nhìn, và cache asset theo version | FR-CHAT-014 · [STUDENT_GAME_UX_SOCIAL §7](../../docs/05-ux/STUDENT_GAME_UX_SOCIAL.md) | TC-PERF-019 |
| F119-AC-18 | game client PHẢI hiển thị hàng 6 emoji cảm xúc nhanh, gửi `chat.reaction.toggle`, hiển thị số đếm từ `chat.reaction.updated` và báo lỗi thân thiện khi vượt giới hạn | FR-CHAT-014 · FR-CHAT-003 | TC-CHAT-034 |
| F119-AC-19 | game client PHẢI hiển thị các mục Trả lời, Trích dẫn, Chuyển tiếp, Sao chép, Ghim, Sửa, Thu hồi theo `Channel.features` và quyền (sửa/thu hồi chỉ tin của mình trong thời hạn); Thu hồi PHẢI hỏi xác nhận; Sao chép PHẢI chép nội dung đang hiển thị (bản đã che hoặc placeholder) | FR-CHAT-010 · FR-CHAT-014 · AC-CHAT-012 | TC-CHAT-041 |
| F119-AC-20 | game client PHẢI hiển thị nhãn "đã chỉnh sửa", "Đã chuyển tiếp từ {nickname}", placeholder thu hồi, "Tin nhắn gốc không còn" cho reply/quote, typing tối đa 3 nickname và ✓/✓✓/✓✓ xanh theo `chat.receipt.updated` | FR-CHAT-003 · AC-CHAT-014 | TC-CHAT-038 |

---

### User Story 5 — Hiệu năng, song ngữ, theme và ranh giới an toàn của client (Priority: P2)

Chat chạy mượt trên máy tầm trung, đủ tiếng Việt/Anh, không chứa logic kiểm duyệt hay kết nối hạ tầng nội bộ.

**Why this priority**: Ràng buộc chung (R1, R25, R32) cho mọi màn chat.

**Independent Test**: Gửi 500 tin vào một channel → FPS trong ngân sách thiết bị tầm trung; pseudo-locale không tràn chữ; quét mã không có kết nối NATS/Valkey, không chuỗi hardcode.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F119-AC-21 | game client PHẢI ảo hóa danh sách tin (chỉ tạo bubble trong khung nhìn), giữ tối đa `chat_recent_buffer` tin trong bộ nhớ mỗi channel, gộp cập nhật typing/receipt ≤ 1 lần/giây, và giữ FPS trong ngân sách thiết bị tầm trung khi chat trong trận | FR-CHAT-003 · [PERFORMANCE_BUDGET](../../docs/08-game-client/PERFORMANCE_BUDGET.md) | TC-PERF-009 |
| F119-AC-22 | game client PHẢI lấy mọi chuỗi UI chat từ khóa dịch `ui.chat.*` (vi/en), mọi màu/cỡ chữ từ Theme sinh từ `design/game-tokens/`, không ghép câu bằng code | FR-CHAT-010 · AGENTS R32 · NFR-I18N-004 | TC-I18N-006 |
| F119-AC-23 | game client PHẢI chỉ dùng WebSocket `/realtime/v1` và REST `/api/v1/chat/*`, không kết nối NATS/Valkey, không chứa danh mục hay logic kiểm duyệt, và không có tùy chọn tắt chat gameplay | FR-CHAT-010 · AGENTS R1 · AGENTS R25 | — |

### Edge Cases

- NẾU người chơi đổi thiết bị giữa trận (takeover), THÌ client mới join lại channel và `chat.channel.sync` từ `last_seen_seq` = 0 tải lịch sử.
- NẾU tin của người bị chặn nằm trong reply/quote, THÌ hiển thị placeholder thay nội dung.
- NẾU asset sticker/GIF tải lỗi, THÌ hiển thị `alt_text` theo locale.
- NẾU bàn phím ảo mobile mở, THÌ panel đẩy lên, không che hàng quick message.
- NẾU locale đổi khi đang chat, THÌ quick message/tin hệ thống đổi ngôn ngữ ngay; tin tự do giữ nguyên văn.

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CHAT-003 | Hiển thị text, emoji, reaction, quick message, lịch sử, unread, trạng thái tin trong channel gameplay | [CHAT_SYSTEM §4.3, §8](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |
| FR-CHAT-010 | Panel thu gọn không tắt, quick message một chạm, tab Đội/Cả trận, menu Tắt tiếng/Chặn/Báo cáo, báo cáo từ màn kết quả | [CHAT_SYSTEM §4.2](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) · [STUDENT_GAME_UX_SOCIAL §7](../../docs/05-ux/STUDENT_GAME_UX_SOCIAL.md) |
| FR-CHAT-014 | Bảng emoji/sticker/GIF, reaction trên client | [CHAT_SYSTEM §7.5–§7.6](../../docs/03-social-multiplayer/CHAT_SYSTEM.md) |

### Key Entities

- **ChatStore**: trạng thái chat trong RAM theo channel (tin sắp theo `seq`, tin chờ gửi, con trỏ, unread, mention).
- **ChatPanel**: khung chat gắn với ngữ cảnh party/trận, có tab và trạng thái thu gọn.
- **QuickMessageCatalog**: danh mục câu soạn sẵn song ngữ tải từ server.
- **ChatAssetCache**: cache sticker/GIF theo version.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `client_reconnect_backoff` | Thử join/gửi lại khi mất kết nối |
| `client_command_timeout` | Hết thời gian chờ phản hồi lệnh WS |
| `chat_recent_buffer` | Số tin tối đa giữ trong bộ nhớ/bù qua `chat.channel.sync` |
| `supported_locales` | Ngôn ngữ hiển thị quick message/tin hệ thống |
| `chat_reactions_per_user` | Hiển thị lỗi khi vượt giới hạn reaction |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Không business logic kiểm duyệt trong scene/script UI | AGENTS R1 · CHILD_SAFETY §6 |
| Client không kết nối NATS/Valkey | AGENTS R25 |
| Theme/token từ `design/game-tokens/`, chuỗi qua gettext | AGENTS R32 · ADR-0047 · ADR-0056 |
| GDScript static typing, test GdUnit4 | AGENTS §7 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: Học sinh mở được hộp báo cáo/chặn từ một tin trong ≤ 2 thao tác ở 100% màn có chat gameplay.
- **SC-002**: Học sinh lớp 1–3 gửi được quick message trong ≤ 1 chạm trong test khả dụng với 5 học sinh.
- **SC-003**: 0 tin trùng sau 20 lần ngắt/nối mạng khi đang gửi.
- **SC-004**: FPS khi chat trong trận đạt ngân sách thiết bị tầm trung tham chiếu (PERFORMANCE_BUDGET).

## Ngoài phạm vi

- Backend gửi/nhận, kiểm duyệt, channel gameplay, tính năng tin → F115–F118; xử lý báo cáo/case → F121.
- Tab channel bền vững (Khu vực, Club, Bạn bè, DM), tìm kiếm, cài đặt thông báo channel → F120 (+ UI phần đó khi F120 Done).
- Hộp thông báo trong game → F123; UI party lobby/arena (khung chứa panel) → F102, F109; `RealtimeClient` → F092.

## Assumptions

- `RealtimeClient` (F092) cung cấp gửi lệnh có `id`, nhận `system.command.failed`, resume với `last_seq`; F119 chỉ dùng API của nó.
- Trước khi F121 Done, `createReport` dùng Prism mock gắn nhãn MOCK trong build debug; build phát hành không có mock (R17).
- Thời điểm thu nhỏ panel lấy từ sự kiện của màn câu hỏi (F063/F109) qua `EventBus`, không từ logic chat [Confirmed].
