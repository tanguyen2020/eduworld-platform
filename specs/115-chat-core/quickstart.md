# Quickstart: F115 — module chat lõi: channel, policy deny-by-default, JetStream, `chat-persister`, gửi/nhận

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F090 (realtime), F095 (skeleton module chat, projection `ref.*`), F116 nối `ContentValidator` thật (hoặc chạy `make test` với test double có nhãn).
- Lệnh: `make up`, `make seed`, `make up-app EXCEPT=core-api`, `make run-core-api`, `make run-worker PROFILE=chat`; kiểm `make seed-check`, `nats stream info CHAT_MESSAGES` trong `nats-box` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản: vai An/Bình/Chi là học sinh tổng hợp tenant `common` `lb.qs.001`/`lb.qs.002`/`lb.qs.003` (`go -C src/backend run ./tools/loadbot/cmd/localbots -count 3 -prefix lb.qs.`, mật khẩu đặt lại mỗi lượt qua `resetStudentPassword`, chỉ trong bộ nhớ); `hs.dung.7a` (tenant khác), `ad.truong.a`, `sm.antoan` là tài khoản demo — đăng nhập đúng một lần, mật khẩu từ `EW_SEED_PASSWORD` ([Clarifications 2026-11-29](spec.md#session-2026-11-29-t038-quickstart-trên-compose-t036-harness-bot--confirmed--owner-chốt-hết)).
- Channel thử: `EW_ENV=local go -C src/backend run ./modules/chat/cmd/devtool open-channel --type=party --tenant=common --members=lb.qs.001,lb.qs.002` (use case `command.Gameplay.ApplyParty` của F117 như consumer `chat.gameplay_channels`; chỉ `EW_ENV=local`; đóng bằng `close-channel`) — biến môi trường ở [LOCAL_DEVELOPMENT §5.3](../../docs/11-operations/LOCAL_DEVELOPMENT.md#53-channel-chat-thử-và-bot-tải-chat-f115-t036-t038).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `hs.an.3a` và `hs.binh.3a` mở WS, `chat.channel.join`; An gửi `chat.message.send` text | An nhận `chat.message.acked` có `seq`; Bình nhận `chat.message.created`; `nats stream view CHAT_MESSAGES` có envelope `Nats-Msg-Id = message_id` | F115-AC-01, F115-AC-02 |
| 2 | An gửi lại cùng `client_message_id` | Cùng `message_id`/`seq`; PG chỉ một dòng | F115-AC-04 |
| 3 | `POST /chat/channels/{id}/messages` không `Idempotency-Key` | `428 IDEMPOTENCY_KEY_REQUIRED` | F115-AC-05 |
| 4 | `docker compose stop nats`; An gửi | `CHAT_TEMPORARILY_UNAVAILABLE`; Bình không nhận | F115-AC-03 |
| 5 | Gửi tin dài hơn `max_text_length` của policy; gửi dồn quá rate | `VALIDATION_FAILED`; `CHAT_RATE_LIMITED` | F115-AC-07 |
| 6 | `hs.chi.3b` (không member) gọi `listChannelMessages` và `chat.channel.join` channel trên | `404`, WS `NOT_FOUND` | F115-AC-10 |
| 7 | `hs.dung.7a` (tenant khác) gọi cùng channel; gửi `X-Tenant-Id` của `th-demo-a` | `404`; `403 TENANT_MISMATCH` | F115-AC-11, F115-AC-12 |
| 8 | Token portal `ad.truong.a`, `sm.antoan` gọi `listMyChannels` | `403 GAME_ACCESS_STUDENT_ONLY` (role platform không có membership tenant: `403 TENANT_MISMATCH` trước `game_player`) | F115-AC-13 |
| 9 | Xóa rule `party` platform trong DB test (fixture), gửi tin | `CHAT_NOT_ALLOWED` | F115-AC-08 |
| 10 | `docker compose stop postgres` 10 phút, gửi 200 tin, bật lại | Chat vẫn chạy; sau đó lịch sử đủ 200 tin, không trùng `seq` | F115-AC-15, F115-AC-16 |
| 11 | Xóa `ew:chat:seq:<channel_id>` trong Valkey, gửi tiếp | `seq` tiếp nối, không trùng | F115-AC-20 |
| 12 | Client bỏ qua 3 `chat.message.created` rồi gửi `chat.channel.sync` | Nhận đủ 3 tin qua `chat.history.loaded` | F115-AC-18, F115-AC-19 |
| 13 | Clock giả 21:31: An gửi tin `party` qua WS và `direct` qua REST | `CURFEW_ACTIVE` (WS `system.command.failed`), không `seq` | F115-AC-22 |
| 14 | Trường TH Demo A chọn preset `quick_message_emote_only`; An gửi `text`, `sticker`, rồi `quick`, `emoji` ở `party` | `text`/`sticker` → `CHAT_KIND_NOT_ALLOWED`; `quick`/`emoji` gửi được | F115-AC-23 |

## 3. Lệnh test tự động

```bash
make test MOD=chat
make test-integration MOD=chat      # testcontainers PG + NATS + Valkey
go -C src/backend test ./modules/chat/tests/chaos/... -tags chaos
go -C src/backend test ./modules/chat/tests/static/... # không grade_*, không DELETE FROM
```

## 4. Bằng chứng cần nộp

- Kết quả test (pass/fail), trace_id kịch bản 1 (gateway → module chat → JetStream), số liệu TC-PERF-010 (send/delivery/persist p95), ảnh `nats consumer info CHAT_MESSAGES persister` sau kịch bản 10.

## 5. Bằng chứng

**Stack compose thật, 2026-11-29 12:31–12:59 ICT** (T038, T036 — quyết định ở [Clarifications 2026-11-29](spec.md)). Gateway `http://localhost:9080/api/v1`, realtime `ws://localhost:9080/realtime/v1`; `core-api` tạo lại (cùng image, chỉ thêm `EW_REALTIME_PUBLIC_URL` — thiếu biến này `createRealtimeTicket` trả `503`, nay có trong `docker-compose.app.yml`). Tenant `common` (`0193a000-…-000000000001`), channel party `648a77e2-dffd-5f8e-9d21-4a324e07a4e8` mở bằng `devtool open-channel --type=party --tenant=common --members=lb.qs.001,lb.qs.002` (2 lần `chat.command.ApplyPartyChange`, 90 ms + 32 ms).

Tài khoản: An = `lb.qs.001`, Bình = `lb.qs.002`, Chi (không member) = `lb.qs.003` — học sinh tổng hợp tenant `common`, mật khẩu đặt lại mỗi lượt qua `resetStudentPassword` (chỉ trong bộ nhớ); demo: `hs.dung.7a` (một lần đăng nhập, kịch bản 7), `ad.truong.a`, `sm.antoan` (kịch bản 8), `sa.admin` (tạo/đặt lại bot, tra cứu). Không lần đăng nhập nào sai mật khẩu.

| # | Kết quả quan sát | Đạt |
|---|---|---|
| 1 | Hai `chat.channel.join` acked (45 ms, 4 ms); An gửi text → `system.command.acked` sau 67 ms, `message_id 01a225ce-9b30-73b3-b742-02682c913504`, `seq 1`, `allowed`; Bình nhận `chat.message.created` cùng `message_id`/`seq`; JetStream `CHAT_MESSAGES` subject `ew.chat.<tenant>.msg.<channel>`, `Nats-Msg-Id` = `message_id` (stream seq 1). trace_id `561c4b989cb78fccfaa00379673ec5dd` (`chat.command.SendMessage` 63 ms trong log `core-api`) | ✅ F115-AC-01, AC-02 |
| 2 | Gửi lại cùng `client_message_id` → cùng `message_id`, `seq 1`; PostgreSQL `chat.gameplay_messages` 1 dòng cho `message_id` | ✅ AC-04 |
| 3 | `POST /chat/channels/{id}/messages` có key → `201`; không `Idempotency-Key` → `428 IDEMPOTENCY_KEY_REQUIRED` | ✅ AC-05 |
| 4 | Không chạy trên stack dùng chung (dừng NATS làm gián đoạn agent khác) — `TestNATSDown` (dừng container NATS thật); chạy ở staging cùng T036 | ⏳ staging |
| 5 | 201 ký tự (> `max_text_length` 200 của `party`) → `VALIDATION_FAILED`; Bình gửi dồn 8 tin → 3 acked (burst 3) rồi 5 × `CHAT_RATE_LIMITED` | ✅ AC-07 |
| 6 | Chi: `listChannelMessages` → `404`; `chat.channel.join` → `NOT_FOUND` | ✅ AC-10 |
| 7 | `hs.dung.7a` (tenant `pgd-demo`): lịch sử → `404`, join → `NOT_FOUND`; token của An + `X-Tenant-Id` của `th-demo-a` → `403 TENANT_MISMATCH` | ✅ AC-11, AC-12 |
| 8 | `ad.truong.a` + `X-Tenant-Id` TH Demo A → `403 GAME_ACCESS_STUDENT_ONLY`; `sm.antoan` (role platform, không membership tenant) → `403 TENANT_MISMATCH` (tenant middleware chạy trước `game_player`) | ✅ AC-13 |
| 9 | Chỉ trong DB test (xóa rule là ghi tay — cấm trên stack) — `TestPolicyIntersect` | ✅ test |
| 10 | Không dừng PostgreSQL 10 phút trên stack dùng chung — `TestPGDown` (TEST DOUBLE); chạy ở staging cùng T036. Trên stack: sau kịch bản 12, channel có 9 dòng / 9 `seq` khác nhau / `max(seq)` 9; consumer `persister` `num_pending` 0, `num_ack_pending` ≤ 2 trong mọi lượt tải bên dưới | ⏳ staging |
| 11 | `channels.last_seq` = 5; `DEL ew:chat:seq:<channel>` (1 khóa) → tin tiếp theo `seq 6` (không trùng) | ✅ AC-20 |
| 12 | Bình `chat.channel.leave` (bỏ qua created), An gửi `seq` 7, 8, 9; Bình `chat.channel.sync {channel: 6}` → `chat.history.loaded` `seqs [7 8 9]`, `has_more false` | ✅ AC-18, AC-19 |
| 13 | Clock giả không có trên stack; đổi giới nghiêm chặn cả game của trường — `TestSendCurfew` | ✅ test |
| 14 | Preset tạo version chính sách cấp trường trên stack dùng chung — `TestSendPresetAndSameRulesForEveryGrade` | ✅ test |

**Harness TC-PERF-010/011 cỡ nhỏ (T036, local — không phải số nghiệm thu):** 40 bot `lb.chat2.001…040`, 10 party × 4 (`devtool open-channel --members-file --party-size=4`), `GOMAXPROCS=6`, cùng máy với stack; số thật (1× CCU, 200 channel nóng × 20 tin/s) chỉ đo ở staging.

| Lượt | Tải | Send ack (bot) p50/p95/p99 | Delivery tới member khác p50/p95/p99 | Server send / persist lag p95 | Toàn vẹn |
|---|---|---|---|---|---|
| `-scenario chat` (TC-PERF-010), 12:50:27–12:53:57 | 6 tin/phút/bot + typing + receipt, ramp 30 s, 3 phút | 608 acked, 0 lỗi: 30 / 73 / 124 ms | 1632 mẫu: 29 / 69 / 121 ms | 37 ms / 146 ms (609 quan sát) | 0 seq trùng, 0 thiếu, 0 nhận đôi; lịch sử 609 tin, 0 thiếu, 0 trùng; `persister` pending max 0 |
| `-scenario chat_burst -chat-interval 5500ms` (TC-PERF-011), 12:56:42–12:59:22 | ~11 tin/phút/bot (dưới rate `party` 12/phút), ramp 40 s, 2 phút | 761 acked, 1 lỗi: 37 / 87 / 112 ms | 2067 mẫu: 35 / 86 / 113 ms | 35 ms / 145 ms (762 quan sát) | 0 seq trùng, 0 thiếu, 0 nhận đôi; lịch sử 762 tin, 0 thiếu, 0 trùng; `persister` pending max 0, ack pending max 2 |

Đăng nhập bot (`gameLogin` → ticket) p50 191–211 ms. Ghi nhận khi chạy: (1) lượt đầu với bộ `lb.chat.*`, một câu chào tạm biệt trong danh sách câu của loadbot F132 bị bước grooming giữ lại (`hold_for_review`, 26 tin) và mỗi người gửi bị `mute` hệ thống chờ case — pipeline làm đúng; câu đó đã bỏ khỏi danh sách, tin `held` được tính riêng (không tính là mất tin). 26 case P1 của bot tổng hợp đó còn mở trên stack local (agent không được phép tự đóng case kiểm duyệt). (2) `hub.instance.join` trả `INTERNAL` cho bot tenant `common` (module competition, ngoài phạm vi F115). (3) Một lượt burst với ramp 10 s: 31/40 `resetStudentPassword` → `503` (Keycloak Admin quá tải trên máy dùng chung) — chạy lại với ramp 40 s thì 40/40. (4) 2026-12-03 (image `f77ef015`): (2) hết — `localbots` đặt nickname cho bot (`lb.chat2.001…002`), `-scenario hub` 2 bot: `hub.instance.join` 2/2 acked, 0 `CONFLICT`; `hub.Walk` nay snap về vị trí của `hub.player.corrected` (279/576 → 3/603 move bị sửa). (3) còn một dạng: lần đặt lại đầu tiên sau đêm nhàn rỗi `503` vì Keycloak nguội băm lâu hơn timeout 2 s → timeout riêng `keycloak_password_write_timeout`; 18 lần song song một bot sau đó 18/18 `200` ([LOCAL_DEVELOPMENT §5.3](../../docs/11-operations/LOCAL_DEVELOPMENT.md#53-channel-chat-thử-và-bot-tải-chat-f115-t036-t038)).

Dọn sau khi chạy: `devtool close-channel --opened-file=…` đóng cả 21 party thử (`party.disbanded` → `status = closed`, `purge_after` 2026-12-06 theo `gameplay_chat_retention_days` 7, job `gameplay-chat-purge` xóa sau hạn — ADR-0033).
