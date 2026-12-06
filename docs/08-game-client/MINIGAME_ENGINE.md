# Mini-game Engine (client Godot)

> Trạng thái: Active (F073 triển khai 2026-11-23) · Phiên bản: 0.3 · Owner: Senior Godot Developer + EdTech Specialist · Cập nhật: 2026-12-06 (§5: đồng hồ cát ở header ActivityHost khi nhúng; bố cục điện thoại) · 2026-12-06 (§5: `startMiniGame` 404 → trạng thái "chưa mở") · 2026-11-23
> Liên quan: [ADR-0015, ADR-0016](../adr/README.md) · [QUEST_SYSTEM](../01-game-design/QUEST_SYSTEM.md) · [QUESTION_BANK](../02-learning/QUESTION_BANK.md) · [EXERCISE_ENGINE](../02-learning/ACTIVITY_ENGINE.md) · [minigame-config.schema.json](../../specs/schemas/minigame-config.schema.json) · [Ví dụ matching Toán lớp 3](../../specs/examples/minigame.math-g3-matching.json)

**Mục đích & phạm vi.** Kiến trúc phía Godot cho renderer `activity_type = minigame`: interface plugin, registry biến thể, vòng đời trên client. Định nghĩa activity, attempt, chấm điểm và evidence thuộc [ACTIVITY_ENGINE](../02-learning/ACTIVITY_ENGINE.md); renderer registry chung của client ở [GODOT_ARCHITECTURE §6.2](GODOT_ARCHITECTURE.md#62-activity-renderers-adr-0048). `MiniGameRegistry` dưới đây là registry con mà renderer `minigame` dùng để chọn scene theo `minigame_type`.

**Yêu cầu (mã PRD):** [PRODUCT_REQUIREMENTS](../00-overview/PRODUCT_REQUIREMENTS.md) FR-MG-001 (danh mục loại mini-game), FR-MG-002 (không có ngân hàng câu hỏi riêng), FR-MG-003 (cấu hình độ khó, thời gian, số câu, điểm, phản hồi, hoàn thành, reward), FR-MG-004 (scene Godot tái sử dụng nhận `MiniGameConfig` + render payload).

## 1. Nguyên tắc

| # | Nguyên tắc | Nhãn |
|---|---|---|
| M-1 | Mini-game **không có ngân hàng câu hỏi riêng**; câu hỏi lấy từ Question Bank qua `question_source` | [Confirmed] (§3.5) |
| M-2 | Mỗi lượt chơi là một **Attempt** (`mode = minigame`; ngữ cảnh quest/assignment/challenge ghi ở `context_ref`), chấm ở module learning | [Confirmed] (ADR-0016) |
| M-3 | Mini-game là **lớp trình bày** (presentation) trên câu hỏi: cùng một câu hỏi có thể hiện dạng thẻ, bóng bay, xe đua... Ưu tiên mini-game mà thao tác chơi chính là khái niệm học, theo [LEARNING_MECHANICS](../01-game-design/LEARNING_MECHANICS.md) | [Confirmed] |
| M-4 | Cấu hình hoàn toàn data-driven, phiên bản hóa (`MiniGameConfig` → `MiniGameConfigVersion`) | [Confirmed] |
| M-5 | Hai loại điểm tách biệt: **learning score** (attempt, theo scoring rule câu hỏi) và **game score** (điểm vui, thưởng tốc độ/chuỗi). Cả hai do server tính; game score không ảnh hưởng mastery | [Confirmed] (DOMAIN_MODEL §10) |
| M-6 | Mini-game là một `activity_type = minigame` trong [Activity Registry](../02-learning/ACTIVITY_ENGINE.md) (ADR-0048): quest/assignment/challenge tham chiếu activity, không gọi riêng mini-game engine; plugin `minigame` dùng Exercise Engine làm lõi chấm | [Confirmed] |

## 2. Loại mini-game và tương thích câu hỏi

| `minigame_type` | Mô tả trải nghiệm (gợi ý) | Question types chấp nhận | Phản hồi mặc định |
|---|---|---|---|
| `multiple_choice` | Chọn cổng/bóng bay/thẻ đúng | `single_choice`, `multiple_choice`, `image_based` | immediate |
| `true_false` | Chạy sang bên Đúng/Sai, giơ biển | `true_false` | immediate |
| `fill_in_blank` | Điền ô trống bằng bàn phím/khối chữ | `fill_in_blank`, `short_answer` | immediate |
| `drag_and_drop` | Kéo vật phẩm vào vùng đích | `drag_drop`, `image_based` | immediate |
| `matching` | Lật/ghép cặp thẻ | `matching` | per-pair hoặc end |
| `ordering` | Xếp toa tàu/bậc thang theo thứ tự | `ordering` | immediate |
| `calculation` | Bàn tính/máy tính vui, nhập số | `numeric` | immediate |
| `puzzle` | Mỗi câu đúng mở một mảnh ghép tranh | mọi loại có chấm tự động | immediate |
| `word_game` | Ô chữ, tìm từ, ghép chữ thành từ | `fill_in_blank`, `short_answer`, `ordering` (ký tự) | end_of_round |
| `science_simulation` | Mô phỏng (mạch điện, cân, gieo hạt) — học sinh thao tác rồi nộp trạng thái | `interactive` | immediate |
| `timed_challenge` | Trả lời nhiều nhất trong thời gian | `single_choice`, `true_false`, `numeric` | immediate (nhanh) |

Server từ chối publish config nếu `question_source` có thể trả về loại câu hỏi không tương thích (validate ở CMS + lúc chọn câu).

`science_simulation`: mô phỏng chạy trên client chỉ là **công cụ thao tác**; client nộp trạng thái cuối (vd. `{ "switch_a": true, "bulb_count": 2 }`) như response của câu `interactive`, server so với answer key/luật trong question version.

## 3. Cấu hình (`MiniGameConfigVersion`)

**Phát hành và ghim version (ADR-0043):** cấu hình mini-game có Draft/Publish/rollback trong Game Studio như mọi nội dung game. Khi học sinh bắt đầu mini-game, `attempts.source_version_id` ghim version cấu hình theo con trỏ; nếu `question_source` là question set, version question set cũng được ghim lúc start (theo con trỏ của question set, hoặc version cố định nếu cấu hình chỉ định `version`). Publish/rollback giữa lượt không đổi câu hỏi hay luật chơi của lượt đang chạy.

Schema chuẩn: [specs/schemas/minigame-config.schema.json](../../specs/schemas/minigame-config.schema.json).

| Nhóm (§3.5) | Trường | Ví dụ |
|---|---|---|
| Loại | `minigame_type` | `matching` |
| Nguồn câu hỏi | `question_source` | `{ kind: "question_set", question_set_id, version }` hoặc `{ kind: "selection_rule", rule: { grade_levels, subject_id, topic_ids, objective_ids, difficulty_min, difficulty_max, question_types } }` |
| Độ khó | `difficulty` | `1–5` hoặc `adaptive` [Confirmed — chọn theo mastery, Phase 3] |
| Thời gian | `time_limit_seconds`, `per_item_time_seconds` | 180 / null |
| Số câu hỏi | `question_count` | 6 |
| Điểm số | `scoring` | `points_per_correct`, `time_bonus`, `streak_bonus`, `wrong_penalty` (≥ 0, mặc định 0 cho lớp 1–5) |
| Cách tính kết quả | `result_calculation` | `learning_score: sum_question_scores`, `game_score: points_plus_bonus` |
| Phản hồi đúng/sai | `feedback` | `{ timing: immediate|after_submit|after_close|never, feedback_display: end_of_round|end_of_game, show_explanation, show_correct_answer }` — `timing` theo enum FeedbackTiming ([ACTIVITY_ENGINE §8.1](../02-learning/ACTIVITY_ENGINE.md)) |
| Cơ chế hoàn thành | `completion_rule` | `{ type: min_correct_ratio, threshold: 0.7 }` |
| Phần thưởng | `reward_rule_id` | tham chiếu [reward-rule](../../specs/schemas/reward-rule.schema.json) |
| Trình bày | `presentation` | `{ scene_variant, theme, background_music_id, mascot_npc_id }` |
| Giới hạn | `limits` | `max_plays_per_day`, `retry_policy` |

## 4. Kiến trúc client (Godot plugin)

```mermaid
flowchart TB
  Host[MiniGameHost.tscn\nminigame_host.gd] --> Reg[MiniGameRegistry]
  Reg -->|minigame_type| Scene["types/<type>/<Type>.tscn\nextends MiniGameBase"]
  Host --> LS[LearningService]
  LS --> API[ApiClient → /api/v1/learning/activity-attempts, /api/v1/game/minigames]
  Scene -- response_prepared(item_id, response) --> Host
  Host -- present_item / show_feedback / finish --> Scene
  Scene --> QR["QuestionRendererRegistry\n(dùng lại renderer câu hỏi)"]
```

### 4.1. Interface chung

```gdscript
# scripts/learning/minigame_base.gd
class_name MiniGameBase
extends Control  # hoặc Node3D cho mini-game 3D, cùng hợp đồng

signal setup_completed
signal response_prepared(item_id: String, response: Dictionary)   # response đúng format QuestionBank; item_id = position
signal hint_requested(item_id: String)
signal quit_requested

## Gọi một lần sau khi instance hóa.
func setup(config: MiniGameConfigModel, session: MiniGameSessionModel) -> void: pass
## Hiển thị một item (render payload, không có đáp án).
func present_item(item: AttemptItemModel) -> void: pass
## Kết quả server cho một câu (khi feedback immediate).
func show_feedback(result: AnswerResultModel) -> void: pass
## Cập nhật đồng hồ theo thời gian server (deadline_at đã quy đổi offset).
func update_timer(remaining_ms: int) -> void: pass
## Kết thúc: hiển thị tổng kết do server trả.
func finish(summary: MiniGameSummaryModel) -> void: pass
## Hủy dọn tài nguyên.
func teardown() -> void: pass
```

Hợp đồng:
- Scene mini-game **không gọi mạng**, không tự tính đúng/sai, không tự cộng điểm — chỉ phát `response_ready`.
- Response phải đúng định dạng của question type (vd. matching: `{ "pairs": [["l1","r3"], ...] }`) để dùng chung chấm điểm với Exercise Engine.
- Hiệu ứng "đúng/sai" chỉ chạy sau `show_feedback` (hoặc ở cuối với `end_of_game`).
- Hỗ trợ cả input chuột, cảm ứng, bàn phím; phần tử chạm ≥ 64px cho lớp 1–5.

### 4.2. Registry

```gdscript
# scripts/learning/minigame_registry.gd
const TYPES := {
	"matching":        { "scene": "res://scenes/minigames/types/matching/Matching.tscn",      "question_types": ["matching"] },
	"timed_challenge": { "scene": "res://scenes/minigames/types/timed_challenge/TimedChallenge.tscn", "question_types": ["single_choice", "true_false", "numeric"] },
	# ...
}
```

`scene_variant` trong `presentation` chọn biến thể hình ảnh của cùng loại (vd. `matching.card_flip`, `matching.fishing_pond`) — biến thể nằm trong client hoặc bundle PCK (không chứa script mới).

## 5. Vòng đời

```mermaid
sequenceDiagram
  autonumber
  participant H as MiniGameHost
  participant S as MiniGame scene
  participant API as module game (gọi facade attempts của module learning)
  H->>API: lấy config version (ContentCache)
  alt Trong quest
    H->>API: POST /game/quests/{q}/steps/{s}/activities:start
  else Tự chơi / luyện tập
    H->>API: POST /game/minigames/{config_id}:start (Idempotency-Key)
  else Bài nhà trường giao
    H->>API: startActivityAttempt của module learning (context assignment)
  end
  API-->>H: MiniGameSession { attempt, minigame_type, minigame_config_version_id, config (hiển thị), deadline_at, server_time }
  H->>API: GET /learning/activity-attempts/{id} (items[render payload], render.render_payload)
  H->>S: setup(config, session) → setup_completed
  loop mỗi item
    H->>S: present_item(item)
    S-->>H: response_prepared(item_id, response)
    H->>API: POST /learning/activity-attempts/{id}/responses (Idempotency-Key)
    API-->>H: { is_correct, explanation?, game_points, streak } (nếu immediate)
    H->>S: show_feedback(result)
  end
  H->>API: POST /learning/activity-attempts/{id}:submit
  API-->>H: Attempt { evaluation: { score (learning score), game_score, completion_met } }
  H->>S: finish(summary)
  H-->>H: teardown, trở về world
```

| Tình huống | Xử lý |
|---|---|
| Hết giờ (`deadline_at` server) | Câu trả lời đến sau `deadline_at` + `deadline_grace` → `422 ATTEMPT_DEADLINE_PASSED` (status theo catalog ProblemCode); worker vòng đời attempt tự đóng `expired` và chấm phần đã trả lời (có `activity.graded` khối `minigame`); client nhận khi đọc lại attempt |
| Thoát giữa chừng | Attempt `in_progress`, resume trong `attempt_resume_window` ([ACTIVITY_ENGINE §6.3](../02-learning/ACTIVITY_ENGINE.md#63-resume)); `timed_challenge` và cấu hình `limits.resumable = false` không resume (`config.resumable = false`, hết giờ đóng lượt) |
| Mất mạng | Hàng đợi answers gửi lại cùng `Idempotency-Key`; đồng hồ hiển thị dựa server time, không "dừng giờ" trên client |
| Đồng hồ có giờ (`deadline_at`) | **Một** đồng hồ duy nhất trên thanh HUD của MiniGameHost (nhúng trong activity player thì là header của ActivityHost); scene mini-game không vẽ đồng hồ riêng, chỉ nhận `update_timer` để biết thời gian còn lại. Dạng theo khối của [LEARNING_EXPERIENCE §8](../02-learning/LEARNING_EXPERIENCE.md#8-ux-học-tập-theo-grade-band): `g1_3` = chữ "Có tính giờ" + thanh cát chảy (cao `component.progress.height`, rút từ `started_at` của attempt tới `deadline_at`, không số giây); khối khác = `mm:ss`. Header ActivityHost dùng đúng cách hiển thị đó (thanh cát rút theo đồng hồ của LearningService từ `started_at` tới `deadline_at`) cho mọi hoạt động có giờ. Chỉ hiển thị: hết giờ do server quyết (AGENTS R5) |
| Bố cục trên điện thoại | Scene mini-game ghép sân chơi và hàng nút trong một hàng `Play`; ở canvas `compact` "Xong" (và "Xem thêm" khi còn thẻ phía dưới) thành cột bên phải sân chơi, câu hỏi dạng gọn (`QuestionRendererBase.set_compact`). Quy tắc hiển thị (≥ 2 hàng thẻ trọn vẹn ở 740×360) do [STUDENT_GAME_UX_LEARNING §3.3a](../05-ux/STUDENT_GAME_UX_LEARNING.md#33a-khung-làm-bài-như-một-trò-chơi-f097-confirmed--owner-chốt-hết-2026-11-26) sở hữu |
| Trò chơi không có cho em | `startMiniGame` → `404` (chưa giao cho tenant/khối, đã gỡ): MiniGameHost hiện trạng thái "chưa mở" chỉ có "Quay lại", không vòng "Thử lại" — câu chữ và bố cục do [STUDENT_GAME_UX_LEARNING §3.5](../05-ux/STUDENT_GAME_UX_LEARNING.md#35-trạng-thái) sở hữu |
| Prefetch | `timed_challenge` nhận sẵn batch items (render payload) để không chờ mạng giữa các câu; kết quả chấm vẫn từ server |

## 6. Chấm điểm phía server

1. Exercise Engine chấm từng answer theo `scoring_rule` của `question_version` → `AttemptAnswer.is_correct/score`.
2. Minigame scorer (module `minigame`) tính **game score** từ chuỗi answers: `points_per_correct`, `time_bonus` dựa `answered_at` server − thời điểm item được phát, `streak_bonus`. Không dùng `client_elapsed_ms` để tính điểm.
3. `completion_rule` đánh giá trên learning score → báo cho quest (nếu có context quest).
4. module learning phát `activity.graded` (gồm phần `minigame`: `learning_score`, `game_score`, `completion_met`); module game tiêu thụ, ghi lượt chơi và phát `minigame.completed` đúng một lần → Reward Engine áp `reward_rule_id` với cap/diminishing returns. module learning **không** tiêu thụ `minigame.completed` (evidence học tập đã có từ `activity.*` của chính nó, tránh trùng).
5. Anti-cheat: thời gian trả lời nhỏ hơn ngưỡng tối thiểu hợp lý theo loại câu (vd. < 300 ms cho câu cần đọc) bị gắn cờ `suspicious_timing` để phân tích, không tự động phạt học sinh [Confirmed] (xem ANTI_CHEAT).

### 6.1. Triển khai (F073)

| Phần | Nơi | Quy tắc |
|---|---|---|
| Cấu hình | module `game`: item `minigame_config` trên lõi phát hành F071 (`game.minigame_configs`, `game.minigame_config_versions`) | Publish kiểm: song ngữ (`TRANSLATION_INCOMPLETE`) → JSON Schema (`VALIDATION_FAILED`) → `difficulty` 1–5 (`adaptive` sau Release) → nguồn câu qua facade `validateMinigameQuestionSource` của module learning (`ACTIVITY_CONFIG_INVALID` kèm lý do) |
| Bảng tương thích §2 | module `learning`, plugin `minigame` (`compat.go`, test đối chiếu từng dòng bảng §2) | Bản duy nhất ở backend; module game không giữ bản sao |
| Projection | `ref.minigame_config_versions` (learning) từ `content.published` khối `minigame_config` | Bất biến; event lặp không đổi dòng; version chưa tới projection → `createAttempt` `409` → `startMiniGame` `503` + `Retry-After` |
| Bắt đầu | `startMiniGame` (tự chơi, `free_play`/`quest_step` nhãn ngữ cảnh), `startQuestActivity` (bước quest `minigame`, mode `quest`), `startActivityAttempt` (activity `minigame` bọc cấu hình, bài nhà trường giao) | Ghim version cấu hình theo con trỏ (attempt `minigame_config_version_id`); `assignment` ở `startMiniGame` → `422`; chưa gán tenant/sai khối → `404` |
| Điểm vui | plugin `minigame` (`MinigameScorer`) | Mỗi câu chấm điểm (scored): đúng → `points_per_correct`; `time_bonus` = `max_bonus` khi khoảng giờ server (câu trước hoặc lúc bắt đầu → lúc nhận) ≤ `full_bonus_within_ms`, rồi giảm tuyến tính về 0 ở mốc `per_item_time_seconds` (hoặc `time_limit_seconds`/`question_count`, hoặc 2 × `full_bonus_within_ms`); `streak_bonus` mỗi `every_n_correct` câu đúng liên tiếp; sai → trừ `wrong_penalty`; `game_score` ≥ 0; `points_only` bỏ mọi thưởng. Khối 1–5 (hoặc chưa biết khối): `time_bonus = 0`, `wrong_penalty = 0`. Không dùng `client_elapsed_ms` hay trường điểm do client gửi |
| Hoàn thành | plugin `minigame` | `complete_all` = mọi câu đã trả lời; `min_correct_ratio` = đúng/tổng ≥ ngưỡng; `min_learning_score` = điểm học tập ≥ ngưỡng (tuyệt đối). `learning_score`: `sum_question_scores` (Σ điểm câu) hoặc `correct_ratio` (số câu đúng / số câu) |
| Lượt chơi, tín hiệu thưởng | module `game`: `game.minigame_plays`, consumer `game.minigame_on_activity_graded` | Một `minigame.completed` mỗi lượt; `rewards_eligible` = `completion_met` ∧ lượt trong ngày ICT ≤ `limits.max_plays_per_day`; Reward Engine (F074) áp đúng `reward_rule_id` của cấu hình; `activity.graded` mode `minigame` không tự cộng XP (tránh thưởng hai lần) |


## 7. Thêm một mini-game mới — checklist

1. Đề xuất (Game Director + EdTech): mục tiêu học tập, question types tương thích, lứa tuổi.
2. Nếu cần question type mới → cập nhật Question Bank trước (schema, chấm điểm server, renderer) — **không** để mini-game tự chấm.
3. Thêm giá trị `minigame_type` vào [minigame-config.schema.json](../../specs/schemas/minigame-config.schema.json) và bảng tương thích ở backend.
4. Tạo `scenes/minigames/types/<type>/` kế thừa `MiniGameBase`, đăng ký trong `MiniGameRegistry`.
5. Viết test GdUnit4: nhận fixture render payload → phát response đúng format; xử lý feedback; teardown không rò node.
6. Kiểm tra accessibility (cỡ chạm, màu không là tín hiệu duy nhất, có âm thanh + biểu tượng).
7. Thêm template cấu hình trong **Game Operations Console** (workspace A của Admin Portal, `/api/v1/game-admin/minigame-configs` — platform-only, ADR-0027) + preview (Godot Web embed, Phase 3). Tenant chỉ chọn mini-game config đã publish và được gán để giao bài.
8. Cập nhật tài liệu này và CHANGELOG.

## 8. Kiểm thử bắt buộc

| ID | Kịch bản |
|---|---|
| AC-MG-001 | Render payload gửi tới client không chứa `answer_key`/`correct` (contract test) |
| AC-MG-002 | Client gửi `game_score` hoặc `is_correct` trong body → bị bỏ qua/422 |
| AC-MG-003 | `timed_challenge` hết `deadline_at` → câu trả lời đến muộn bị từ chối `ATTEMPT_DEADLINE_PASSED` |
| AC-MG-004 | Config với `question_source` trả về loại câu không tương thích → không publish được |
| AC-MG-005 | Chơi lại cùng config lần thứ N vượt `max_plays_per_day` → vẫn chơi được (luyện tập) nhưng XP = 0 theo reward rule |
| AC-MG-006 | Learning score và game score lưu riêng; mastery chỉ dùng answers, không dùng game score |
