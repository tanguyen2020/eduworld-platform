# Research: F137 — Âm thanh game: kế hoạch nguồn asset CC0/MIT

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Quy tắc: [ADR-0106](../../docs/adr/ADR-0106-am-thanh-game-phu-hop-giao-duc-va-nguon-cc0-mit.md), [WORLD_RENDERING §8.4](../../docs/08-game-client/WORLD_RENDERING.md#84-âm-thanh-nguồn-manifest-lint-f137)

> **Nguồn được phép tải.** Từ 2026-11-29 agent được tải asset âm thanh, **chỉ** từ các nguồn trong file này ([ADR-0106 mục 5](../../docs/adr/ADR-0106-am-thanh-game-phu-hop-giao-duc-va-nguon-cc0-mit.md), owner chọn phương án "a"). License phải được kiểm **trên trang của từng file/pack lúc tải** và ghi vào `audio_manifest.json`; mục trong bảng R1–R2 chỉ là nơi tìm, không mục nào được coi là đạt CC0/MIT chỉ vì có trong danh sách. Kết quả lượt tải đầu: [R5](#r5-kết-quả-lượt-tải-2026-11-29).

## R1. Âm thanh UI, phản hồi học tập, stinger

| Ứng viên | Nơi tìm | License cần thấy | Dùng cho | Ghi chú |
|---|---|---|---|---|
| Kenney — "Interface Sounds", "UI Audio" | `https://kenney.nl/assets` (lọc Audio) | CC0-1.0 (ghi trên trang pack và `License.txt` trong gói) | `ui_tap`, `ui_open`, `ui_close`, `ui_tab`, `ui_error`, `ui_success`, `ui_notify` | Chọn tiếng mềm; bỏ tiếng "buzz"/còi |
| Kenney — "Digital Audio", "Impact Sounds" | như trên | CC0-1.0 | `boss_hit` (tiếng "bụp" mềm), `saved`, `xp_tick` | Bỏ tiếng va chạm mạnh, tiếng vũ khí |
| Kenney — "Music Jingles" | như trên | CC0-1.0 | `quest_complete`, `reward`, `level_up`, `match_win`, `match_lose_gentle`, `streak` | Chọn jingle ≤ 3 s, giọng điệu vui/nhẹ; không dùng các pack chủ đề casino |
| Tự tổng hợp (first-party) | Công thức trong `src/game/tools/audio/synth/` (giống `minigame_feedback_sfx.gd`) | MIT | Dự phòng cho mọi tiếng UI/phản hồi | Tái lập, không phụ thuộc nguồn ngoài |

## R2. Nhạc nền không lời và ambience

| Ứng viên | Nơi tìm | License cần thấy | Dùng cho | Ghi chú |
|---|---|---|---|---|
| OpenGameArt — Music, lọc license CC0 | `https://opengameart.org/art-search-advanced` (Art Type = Music, License = CC0) | CC0-1.0 trên trang của **từng** bài | `menu`, `hub`, `zone.*`, `arena`, `boss`, `learning` | Chọn bài 70–100 BPM, nhạc cụ mộc, không lời, có điểm lặp; nhiều tác giả trên OGA dùng CC-BY → loại |
| OpenGameArt — Sound Effects/ambience, lọc CC0 | như trên (Art Type = Sound Effect) | CC0-1.0 | Ambience vùng (lá, suối, sóng, gió, chim, chợ xa, chuông xa) | Ưu tiên bản ghi dài ≥ 30 s lặp được |
| Freesound — chỉ mục gắn "Creative Commons 0" | `https://freesound.org` (bộ lọc License = Creative Commons 0) | CC0-1.0 | Ambience, bước chân | Mục "Attribution"/"Noncommercial" → loại |
| Kenney — "RPG Audio" | `https://kenney.nl/assets` | CC0-1.0 | Bước chân (đất, gỗ, cỏ), sột soạt khi mặc đồ | |
| Tự sáng tác/tổng hợp | Công cụ do người được giao chọn; file xuất phát hành MIT | MIT | Bù khi thiếu bài CC0 phù hợp | Ghi `author: EduWorld`, `source_url: first-party` |

## R3. Nguồn đã loại

| Nguồn | Lý do loại |
|---|---|
| Nhạc/âm thanh CC-BY (gồm nhiều bài phổ biến cho game indie) | ADR-0106 chỉ CC0-1.0/MIT |
| Thư viện "royalty-free"/license riêng của nền tảng (không phải CC0) | Không thuộc danh sách; thường cấm phân phối lại file |
| Bundle tặng kèm sự kiện (license độc quyền) | Pack trả phí/EULA bị cấm (ADR-0102 mục 2) |
| Bản ghi "public domain" không có văn bản CC0 | ADR-0106 mục 4 |

## R4. Kỹ thuật

- **Ogg Vorbis cho mọi file**: Godot 4 phát `AudioStreamOggVorbis` stream trên Web/Android/iOS; một định dạng giúp lint và ngân sách đơn giản. SFX ngắn import với `loop = false`, nhạc/ambience `loop = true` có `loop_offset` từ catalog.
- **Loudness**: ffmpeg `loudnorm` hai lượt (đo → áp), đo lại `ebur128`; mục tiêu theo loại (`audio_loudness_targets`): nhạc thấp hơn SFX để tiếng phản hồi nghe rõ, ambience thấp nhất.
- **Ngân sách** (ước lượng, kiểm ở T040): nhạc 96 kbps ≈ 0,72 MB/phút; `menu` + `hub` mỗi bài ~2 phút ≈ 3 MB; 25 tiếng UI/phản hồi/stinger mono ≈ 0,5–1 MB → lõi ≈ 4 MB < `audio_core_budget` (6 MB). Mỗi vùng: một bài 2–3 phút (≈ 2 MB) + ambience 1 phút (≈ 0,7 MB) ≪ `audio_zone_budget` (8 MB).
- **Web**: AudioContext chỉ mở sau tương tác đầu tiên; shell F133 đã khởi động engine sau tương tác nên không cần nút bật âm thanh riêng.

## R5. Kết quả lượt tải 2026-11-29

Agent tải theo ADR-0106 mục 5 (owner 2026-11-29). Bản ghi từng file (URL nguồn, file trong pack, tác giả, câu chữ license trên trang, sha256 bản gốc và bản trong repo, loudness đo được, tham số `normalize.sh`) ở [`src/game/assets/audio/audio_manifest.json`](../../src/game/assets/audio/audio_manifest.json); id → file ở [`src/game/resources/audio/audio_catalog.json`](../../src/game/resources/audio/audio_catalog.json).

| Nguồn | License kiểm trên trang | Dùng cho |
|---|---|---|
| Kenney — Interface Sounds, Music Jingles, Impact Sounds, RPG Audio (`kenney.nl/assets/<pack>`) | "License: Creative Commons CC0" trên trang pack + `License.txt` trong zip (lưu ở `assets/audio/licenses/`) | Toàn bộ âm thanh UI, đúng/sai (trừ `correct`), đã lưu, XP, boss trúng đòn, Xu, party, cổng, mặc đồ, bước chân, mọi stinger |
| OpenGameArt — trang từng bài có "License(s): CC0" | CC0 (không nhận trang chỉ có CC-BY/OGA-BY; trang nhiều license chỉ nhận khi có CC0) | 14 bài nhạc (menu, hub, learning, boss, arena, 9 vùng), 9 ambience, `correct` (Fupi), `ui_notify` (Spring Spring) |
| Freesound | — | Không dùng lượt này (tải bản gốc cần đăng nhập) |
| Tự tổng hợp MIT | — | Không cần lượt này; `MiniGameFeedbackSfx` (F073) vẫn là dự phòng |

Đã loại khi sàng lọc: Kenney "Casino Audio" (R19), "Digital Audio"/"Sci-fi Sounds" (laser/zap), jingle "Hit"/"8-Bit"; nhạc "battle/boss" kiểu metal/epic (đáng sợ), bài gắn thẻ sad/melancholy/horror, "LaDaDa Guitar" (tên gợi giọng hát); ambience "Crowd Shouting" (la hét), "windy ambient noise" (gắn thẻ horror), "Mild Wind" (gió mạnh dần). Thiếu so với bảng [STUDENT_GAME_UX §8a](../../docs/05-ux/STUDENT_GAME_UX.md#8a-âm-thanh-trong-game): chưa có ambience CC0 "chuông chùa xa" (Vương quốc Lịch Sử dùng gió nhẹ), "nước cọn, chợ xa" (Vương quốc Số dùng tiếng suối), "sóng ngầm" (Đại dương dùng bong bóng); `boss` 118 BPM và `arena` (hành khúc) nhanh hơn khoảng 70–100 BPM. Agent không nghe được: mọi lựa chọn chờ owner nghe duyệt (T047).
