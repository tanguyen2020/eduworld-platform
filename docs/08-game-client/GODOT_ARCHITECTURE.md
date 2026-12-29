# Godot Client Architecture

> Trạng thái: Draft · Phiên bản: 0.6 · Owner: Senior Godot Developer · Cập nhật: 2026-12-08 (§6.3: lần vẽ công thức cũ không chèn vào nhãn đã vẽ lại) · 2026-12-07 (§6.3: ô đáp án chỉ có một công thức vẽ to, không kèm chữ đọc; khối công thức theo cỡ đoạn; nét đậm `component.math.stroke`) · 2026-12-07 (§6.3: công thức viết trong văn bản vẽ đúng vị trí — MathText, MathTileLabel, ADR-0111) · 2026-12-06 (F149: §6.2 `WorkedExampleOverlay` từng bước, model `WorkedExample`) · 2026-12-05 (F111: `HubSync.enter_area` khi join đang chờ không bị bỏ) · 2026-12-03 (F141 client: §10.1 `TenantWording` cho tenant `common`, `SchoolAssignmentsGate`) · 2026-11-29 (F137 client: §10.3 hiện thực AudioDirector — API, lớp thuần, nạp luồng phụ, allowlist, bước chân, trang Giấy phép) · 2026-11-28 (F111: `scenes/liveops/` Event center 4 tab + `scripts/liveops/` `LiveEventService`/`SeasonTrackService` + store + model, tab Club trong Bạn bè (`ClubService`/`ClubStore`, `FriendsClubs`), nhóm "Vừa chơi cùng", `JoinFriendService` + `HubSync.follow`/`follow_user_id`, `SceneRouter.request_area(…, args)`, `KeyedWriteService`, `AppState.social_policy`, màn `event_center`, nút lịch HUD, bảng tin sự kiện Quảng trường) · 2026-11-28 (F137 spec Ready: §10.3 `AudioDirector` — nhạc theo vùng/màn, crossfade, giảm dưới giọng, tắt khi kiểm tra, SFX pool, `AudioCatalog`; ADR-0106) · 2026-11-28 (F110: `scenes/challenge/boss/` màn boss 2D + thẻ boss, `scenes/quest/` bước `interdependent` + `PartyProgressStrip`, `scenes/social/` màn Bạn bè, `BossClient`/`BossStore`, `CoopQuestService`/`CoopQuestStore`, `SocialService` đủ bạn bè + `FriendsStore`, `PresenceService` nhận `presence.friend.updated` + ẩn trạng thái, `SceneRouter.enter_boss_encounter`, `EventBus.friend_request_received`, màn `boss_info`/`boss_arena`/`coop_step`/`friends`, phím `F`) · 2026-11-27 (F109: `scenes/competition/` Đấu trường + màn trận + bảng xếp hạng + giải đấu, `MatchmakingService`/`BattleClient`/`LeaderboardService`/`TournamentService`/`MatchHistoryService` + model, `ArenaHud`, màn `arena`/`leaderboard`/`battle` trong `UiScreenRegistry`, phím `K`) · 2026-11-27 (F119: `scenes/chat/` ChatDock + thành phần, `ChatService`/`ChatStore`, `SocialService`, `ReportService`, `EventBus.question_shown`/`question_hidden`) · 2026-11-27 (F102: `scenes/social/` màn Nhóm, `PartyHud`, `PartyService`/`PartyStore` + model, `AppState.party`, `EventBus.party_invitation_received`, màn `party` trong `UiScreenRegistry`, `SceneRouter.enter_party_session`) · 2026-11-26 (F113: §4 autoload #14 `OrientationGuard`, §10.2 hiển thị/stretch/hướng màn hình — sensor landscape cho Android/iOS, màn "Xoay ngang" khi cửa sổ dọc, §11 lời nhắc xoay của shell Web) · 2026-11-26 (F069: thư mục progression/inventory/achievement/challenge, `AppState.blocking_activity`, `GameApiService`) · 2026-11-26 (F096: boot splash, icon ứng dụng và màn chờ Web mang nhận diện EduWorld, không còn logo/icon Godot; trang Giấy phép trong Cài đặt) · 2026-11-24 (ADR-0101: bỏ Windows, client chỉ Web/Android/iOS) · 2026-11-17 (máy dùng chung, màn "Tiếp tục là…" khi Resume, giờ giới nghiêm ADR-0078, CI GitHub Actions, nền tảng từ pilot theo ADR-0013/ADR-0073) · 2026-11-16 (ADR-0083: tạo game session sau đăng nhập; gỡ dấu vết OIDC game theo ADR-0068; ADR-0086: lưu refresh token bằng SecureStorage, tự vào lại khi phiên còn hạn)
> Liên quan: [ADR-0007, ADR-0011, ADR-0013, ADR-0014, ADR-0016](../adr/README.md) · [ADR-0068](../adr/ADR-0068-dang-nhap-game-bang-form-trong-game-qua-backend.md) · [ADR-0083](../adr/ADR-0083-dang-nhap-game-va-tao-game-session-tach-biet.md) · [ADR-0086](../adr/ADR-0086-giu-phien-game-bang-refresh-token.md) · [GAME_NETWORKING](GAME_NETWORKING.md) · [WORLD_RENDERING](WORLD_RENDERING.md) · [QUEST_SYSTEM](../01-game-design/QUEST_SYSTEM.md) · [MINIGAME_ENGINE](MINIGAME_ENGINE.md) · [REALTIME_ARCHITECTURE](../06-architecture/REALTIME_ARCHITECTURE.md)

**Mục đích & phạm vi.** Điểm vào kiến trúc client Godot: cấu trúc dự án, autoload, vòng đời ứng dụng, tách UI/gameplay/service, renderer hoạt động học tập, nạp nội dung theo manifest, xử lý lỗi, build/export, kiểm thử. Mạng ở GAME_NETWORKING; thế giới 3D ở WORLD_RENDERING; mini-game ở MINIGAME_ENGINE.

## 1. Nguyên tắc

| # | Nguyên tắc | Nhãn |
|---|---|---|
| G-1 | Godot là **client hiển thị và xử lý tương tác**. Không quyết định điểm, kết quả trận, mastery, reward, quyền truy cập (Master Prompt §13.1, ADR-0016) | [Confirmed] |
| G-2 | Không hardcode nội dung học tập trong scene. Quest, mini-game, NPC dialogue, câu hỏi tải từ backend (data-driven) | [Confirmed] |
| G-3 | Godot 4.x (bản stable mới nhất tại thời điểm Phase 1, khóa phiên bản minor trong `project.godot` và CI), GDScript **static typing bắt buộc** | [Confirmed] ADR-0014 |
| G-4 | Tách 3 lớp: **Service** (logic thuần, `RefCounted`, test được) ← **Gameplay** (Node 3D, controller) ← **UI** (Control). UI và gameplay không gọi HTTP trực tiếp | [Confirmed] |
| G-5 | Scene không phụ thuộc chặt vào scene khác: giao tiếp qua signal, `EventBus`, hoặc dữ liệu inject khi khởi tạo | [Confirmed] (§21) |
| G-6 | Không giữ answer key, không tự tính XP/reward. Mọi số liệu nghiệp vụ hiển thị lấy từ response server | [Confirmed] |
| G-7 | Không hiển thị thông tin cá nhân nhạy cảm của người chơi khác: chỉ `nickname` + avatar (DOMAIN_MODEL §2) | [Confirmed] |

## 2. Kiến trúc tổng quan

```mermaid
flowchart TB
  subgraph UI[UI layer — Control scenes]
    HUD[World HUD] --- QP[Quest Panel] --- EX[Exercise UI] --- CH[Chat Panel] --- PL[Party Lobby]
  end
  subgraph Gameplay[Gameplay layer — Node3D]
    PC[PlayerController] --- RP[RemotePlayer] --- NPC[NPC] --- IO[Interactable] --- MG[MiniGame host]
  end
  subgraph Services[Service layer — Autoload + RefCounted]
    AS[AuthService] --> API[ApiClient]
    RTC[RealtimeClient]
    CC[ContentCache]
    QS[QuestService] --> API
    LS[LearningService] --> API
    PS[PartyService] --> RTC
    CS[ChatService] --> RTC
    ST[AppState store]
    EB[EventBus]
    SR[SceneRouter]
  end
  UI -- đọc state / gọi intent --> Services
  Gameplay -- intent / signal --> Services
  Services -- signal / EventBus --> UI
  Services -- signal / EventBus --> Gameplay
  API -- HTTPS --> GW[(APISIX /api/v1)]
  RTC -- WSS --> RT[(/realtime/v1)]
  CC -- HTTPS --> CDN[(CDN asset/PCK)]
```

Luồng dữ liệu một chiều: **UI/Gameplay phát intent → Service gọi backend → Service cập nhật `AppState` → phát signal → UI/Gameplay render lại.** Không có đường tắt UI → HTTP.

## 3. Cấu trúc thư mục `src/game/`

```text
src/game/
├── project.godot
├── export_presets.cfg              # không chứa keystore password (inject từ CI)
├── addons/
│   ├── gdUnit4/                    # test framework
│   └── eduworld_platform/          # plugin native: SecureStorage theo nền tảng (Android Keystore, iOS Keychain — ADR-0086, ADR-0101), certificate pinning, thông tin thiết bị; không còn deep link/Custom Tabs cho đăng nhập (ADR-0068)
├── scenes/
│   ├── bootstrap/   Boot.tscn, Splash.tscn, VersionCheck.tscn
│   ├── auth/        Login.tscn, LoginWaiting.tscn, TenantChoice.tscn, AccountNotProvisioned.tscn
│   ├── world/       zones/{main_hub,learning_zone_math,...}/Zone.tscn, WorldRoot.tscn, AreaPortal.tscn
│   ├── character/   Player.tscn, RemotePlayer.tscn, AvatarRig.tscn, CustomizationStudio.tscn
│   ├── npc/         NPC.tscn, DialogueBubble.tscn
│   ├── quest/       QuestTracker.tscn, QuestJournal.tscn, QuestMarker3D.tscn, AssignmentRow.tscn,
│   │                co-op (F110): InterdependentStepPanel.tscn + clue_card.gd, shared_clue_board.gd, role_assign_dialog.gd (lớp dựng bằng code), party_progress_strip.gd (gắn vào QuestTracker)
│   ├── progression/ JourneyScreen.tscn, LevelUpModal.tscn
│   ├── inventory/   InventoryShopScreen.tscn (F069: tab Tủ đồ/Cửa hàng/Lịch sử, một AvatarPreview3D, hộp xác nhận mua dựng trong màn)
│   ├── achievement/ AchievementCollectionScreen.tscn (F069: thành tựu, bộ sưu tập, huy hiệu trưng bày)
│   ├── challenge/   ChallengeBoard.tscn, ChallengeHud.tscn (dải trên cùng khi chạy), ChallengeResult.tscn (F069), boss/ (F110: BossInfoCard.tscn thẻ boss của cổng/NPC, BossArena.tscn màn boss 2D trên thế giới tạm dừng — boss_energy_bar.gd, phase_timer.gd, contribution_list.gd (PartyReadyList/ContributionList), question_panel_host.gd (renderer F063), boss_figure.gd (boss 3D trong một SubViewport `AvatarPreview3D`, dự phòng vẽ vector, tia sáng CPUParticles2D theo preset), boss_result.gd)
│   ├── liveops/     EventCenterScreen.tscn (F111: event_center_screen.gd 4 tab — quest_day_tab.gd Hôm nay/Tuần này, event_card.gd, event_detail_panel.gd + community_goal_bar.gd, season_tab.gd + season_track_view.gd ảo hóa)
│   ├── learning/    LessonViewer.tscn, ExerciseHost.tscn, ActivityHost.tscn, questions/{SingleChoice,FillBlank,...}.tscn,
│   │                activity_renderers/{quiz,interactive_exercise,minigame,video_lesson,audio_lesson,simulation}/<Type>Renderer.tscn,
│   │                HintPanel.tscn (nút "Gợi ý" nhiều cấp), VoiceOverPlayer.tscn (lồng tiếng đề bài g1_3 + phụ đề/icon),
│   │                WorkedExampleOverlay.tscn (F149: ví dụ mẫu từng bước, đọc `getLesson.worked_examples`),
│   │                video/VideoLessonPlayer.tscn (VideoStreamPlayer Theora + SubtitleLayer + CueOverlay),
│   │                audio/AudioLessonPlayer.tscn,
│   │                simulation/SimulationHost.tscn (nạp template PCK đã ký), math/MathInline.tscn
│   ├── practice/    PracticeBoard.tscn
│   ├── exam/        ExamLobby.tscn, ExamRunner.tscn, ExamResult.tscn
│   ├── competition/ MatchmakingPanel.tscn, ReadyCheck.tscn, BattleArena.tscn, Leaderboard.tscn
│   ├── minigames/   MiniGameHost.tscn, types/{matching,ordering,drag_drop,...}/
│   ├── chat/        ChatDock.tscn (điểm nhúng duy nhất — F119) + chat_dock.gd, chat_message_list.gd (danh sách ảo hóa), chat_bubble.gd,
│   │                chat_composer.gd (quick message, ô nhập, nhắc tên), chat_picker.gd (Emoji/Nhãn dán/Ảnh động), chat_sheet.gd +
│   │                chat_dialogs.gd (menu tin, báo cáo, chuyển tiếp, ai đã xem, thu hồi), chat_player_safety.gd (Báo cáo/Chặn người chơi);
│   │                F112: ChatHub.tscn + chat_hub.gd (khung chat HUD channel bền vững, mỗi tab một ChatDock.show_channel),
│   │                chat_hub_button.gd (nút HUD + badge), chat_friends_list.gd (tab Bạn bè), chat_search_panel.gd (tìm kiếm);
│   │                ChatSearch, tab channel bền vững → F112
│   ├── social/      FriendsScreen.tscn (F110: friend_list_view.gd ảo hóa + friend_row.gd, friend_profile_panel.gd, friend_request_list.gd, find_friends_tab.gd, friend_code_widget.gd, block_list.gd, friends_ui.gd; F111: nút "Tham gia bạn" trong friend_profile_panel.gd, suggestion_group.gd "Vừa chơi cùng", tab Club friends_clubs.gd → club_tab.gd, club_card.gd, club_page.gd (thành viên/mục tiêu/lịch/yêu cầu), club_create_dialog.gd, club_invite_picker.gd — dựng bằng code; F112: club_manage.gd "Quản lý club" của chủ club, nút "Nhắn tin" trong friend_profile_panel.gd),
│   │                PartyLobby.tscn, PartyMemberCard.tscn, ActivitySelector.tscn, InviteFriendPicker.tscn, InvitationToast.tscn
│   │                + party_dialog.gd (hộp xác nhận), party_forms.gd (dòng lời mời, chip cài đặt nhóm) (F102)
│   └── ui/          components/{Button,Card,Dialog,Toast,ProgressBar,...}.tscn, hud/{MainHud,PartyHud,NetworkBanner,BreakReminderDialog,GameMenu,NotificationBell,ToastStack}.tscn + xp_bar.gd, currency_chip.gd (F069), notifications/{NotificationInbox,NotificationToast}.tscn (F123),
│                    components/{virtual_item_grid,item_thumb,rarity_mark,reward_row,filter_chips,ui_build}.gd (F069),
│                    settings/, debug/UiGallery.tscn
├── scripts/
│   ├── core/            app_state.gd, event_bus.gd, scene_router.gd, service_locator.gd, config.gd, logger.gd, result.gd, play_time_service.gd,
│   │                    settings.gd, audio_director.gd, theme_service.gd, l10n.gd, locale_format.gd, models/{api_problem,client_config}.gd,
│   │                    version_check.gd, device_identity.gd, lifecycle_watcher.gd, game_state_machine.gd, uuid.gd (F061),
│   │                    ui_tokens.gd (class_name UiTokens — SINH TỪ design/game-tokens)
│   ├── networking/      api_client.gd, api_request.gd, api_result.gd, http_transport.gd, http_request_pool.gd, client_clock.gd, trace_context.gd,
│   │                    backoff.gd, realtime_client.gd, ws_envelope.gd
│   ├── authentication/  auth_service.gd, game_session_service.gd (game session, takeover, heartbeat — ADR-0083), login_form.gd,
│   │                    token_store.gd, session_store.gd (SecureStorage `eduworld.game.session`), password_buffer.gd
│   ├── services/        curfew_watcher.gd (cảnh báo giờ giới nghiêm từ bootstrap, ADR-0078), game_api_service.gd (F069: lớp gốc REST — access_denied, client_bug, offline)
│   ├── platform/        secure_storage.gd (interface), secure_storage_factory.gd, adapters/{file_cipher,android_keystore,ios_keychain,memory_only}_secure_storage.gd (ADR-0086; không có adapter DPAPI — ADR-0101)
│   ├── player/          player_controller.gd, camera_rig.gd, avatar_builder.gd, anim_driver.gd
│   ├── world/           zone_loader.gd, spawn_point.gd, interactable.gd, area_portal.gd, remote_player_sync.gd
│   ├── learning/        learning_service.gd, question_renderer_registry.gd, activity_renderer_registry.gd,
│   │                    answer_models/*.gd, video_progress_reporter.gd, vtt_parser.gd, audio_play_tracker.gd,
│   │                    simulation_action_log.gd, simulation_template_loader.gd, math_svg_cache.gd (không có ghi âm — ADR-0072)
│   ├── quest/           quest_service.gd (QuestService: quest.* từ REST và realtime), quest_tracker.gd, coop_quest_service.gd + coop_quest_store.gd + models/{party_quest_progress_model,role_assignment_model,clue_card_model}.gd (F110)
│   ├── progression/     progression_service.gd, progression_store.gd, level_up_queue.gd, models/ (F069)
│   ├── achievement/     achievement_service.gd, models/ (F069)
│   ├── challenge/       challenge_client.gd, challenge_store.gd, models/ (F069), boss_client.gd, boss_store.gd, models/{boss_summary,boss_encounter_model,boss_member_model,boss_question_model}.gd (F110)
│   ├── liveops/         live_event_service.gd + live_event_store.gd, season_track_service.gd + season_track_store.gd, liveops_time.gd (số ngày, ngày ICT), models/{live_event_model,event_milestone_model,community_goal_model,season_track_model,season_tier_model,season_history_item_model}.gd (F111)
│   ├── social/          social_service.gd (chặn, tắt tiếng — tạo ở F119; bạn bè thêm ở F110, dùng lại ở club), friends_store.gd, models/{friend_model,friend_request_model,friend_code_model,relation_model}.gd (F110), club_service.gd + club_store.gd + club_form.gd, club_manage_service.gd + club_form_options.gd (F112), join_availability.gd, models/{friend_suggestion_model,social_policy_model,club_model,club_member_model,club_goal_model,club_event_model,club_invitation_model,club_join_request_model}.gd (F111)
│   ├── multiplayer/     party_service.gd, party_store.gd, models/{party_model,party_member_model,invitation_model,eligible_activity_model}.gd (F102), presence_service.gd, hub_sync.gd, matchmaking_service.gd, battle_client.gd (F109)
│   ├── competition/     leaderboard_service.gd, tournament_service.gd, match_history_service.gd, competition_text.gd, competition_player.gd, models/ (arena mode, tier, ticket, proposal, battle view/player, evaluation, match summary/record, leaderboard, tournament, bracket, grade challenge, duel) (F109)
│   ├── competition/     leaderboard_service.gd
│   ├── chat/            chat_service.gd, chat_store.gd (seq/gap/unread/receipts), chat_feedback_mapper.gd, quick_message_catalog.gd,
│   │                    chat_asset_cache.gd (sticker/GIF, chỉ CDN EduWorld), chat_animation_budget.gd (≤ 3 ảnh động), chat_text.gd,
│   │                    report_service.gd, models/{chat_channel_model,chat_message_model,receipt_state_model}.gd (F119);
│   │                    F112: chat_hub_state.gd (tab thuần), chat_hub_service.gd (tab/DM/badge), direct_peer_map.gd (RAM),
│   │                    chat_search_service.gd, highlight_text.gd (văn bản thuần), models/persistent_channel_tab.gd
│   ├── inventory/       inventory_service.gd, wallet_store.gd
│   └── notifications/   notification_service.gd (F123: hộp thông báo REST + realtime `notification.*`, số chưa đọc, toast, mark_read WS/REST),
│                        models/notification_model.gd (`Notification` REST / payload WS, chữ theo `ui.notification.<message_code>`)
├── resources/
│   ├── ui/theme/     eduworld_theme.tres + biến thể density g1_3/g4_5/g6_7/g8_9 — SINH TỪ design/game-tokens, không sửa tay
│   ├── art/generated/ preset toon mat_toon*.tres (bảng màu art.palette), Environment theo zone, Gradient VFX, Art3dTokens — SINH TỪ design/game-tokens/art3d.json
│   ├── art/shaders/  toon.gdshader, toon_outline.gdshader (viết tay, MIT — ADR-0102)
│   ├── characters/   body_types/*.tres, CharacterCatalog.tres
│   ├── items/        ItemVisual.tres theo item_id (chỉ mô tả hiển thị, không giá trị nghiệp vụ)
│   ├── animations/   AnimationLibrary *.res
│   ├── materials/    toon/*.tres
│   ├── environments/ zone_env/*.tres (WorldEnvironment)
│   └── audio/        bus_layout.tres, audio_catalog.json (id → file, F137)
├── assets/           LICENSES.md (mỗi file asset một dòng, ADR-0102)
│   ├── models/<category>/ mesh .res tự làm bake từ tools/art (F067) hoặc .glb; textures/ icons/
│   ├── audio/{music,ambience,sfx,ui}/ .ogg + audio_manifest.json (license + sha256 từng file, ADR-0106, F137)
├── config/env/       local.json, dev.json, staging.json, production.json, mock.json (§4; không secret, không OIDC)
├── locale/           messages.pot (sinh), vi.po, en.po (gettext), xx_PS.po (pseudo-locale sinh, chỉ build debug)
├── tools/            lint_theme_overrides.gd, lint_layers.gd, lint_physics_layers.gd (F148), lint_signals.gd, check_typed.gd, extract_pot.gd, pseudo_locale.gd,
│                     screenshot_gallery.gd, gen_fixtures.mjs, scan_artifact.sh, check_no_admin_ui.sh, lint_art.gd, capture_hub.gd,
│                     art/ (công thức low-poly + bake_art.gd, F067) (`make godot-lint`, `make godot-test`, `make godot-art-bake`)
└── tests/            unit/, scene/, contract/, integration/, fixtures/ (JSON response mẫu sinh bởi tools/gen_fixtures.mjs)
```

Quy tắc đặt tên: file/thư mục `snake_case`, scene `PascalCase.tscn`, class_name `PascalCase`, signal `snake_case` ở thì quá khứ (`quest_progress_updated`), hằng `UPPER_SNAKE`.

## 4. Autoload singletons

Thứ tự khai báo trong `project.godot` (phụ thuộc từ trên xuống):

| # | Autoload | Loại | Trách nhiệm | Không làm |
|---|---|---|---|---|
| 1 | `Config` | Node | Đọc cấu hình môi trường từ `res://config/env/<env>.json` (đường dẫn duy nhất, sinh lúc build) + override `user://` (chỉ debug build; bản release không bao giờ đọc override — F133-AC-02): `api_base_url`, `realtime_url`, `cdn_base_url`, feature flag mặc định; bản phát hành thêm `build_number`, `store_urls`, `bundles_base_url`, `releases_base_url`, `manifest_public_key` do `scripts/godot/gen-config.mjs` sinh (§11) (không có cấu hình OIDC/issuer/client id — game không gọi Keycloak, ADR-0068); **cấu hình thiết bị** `device.cfg` đọc qua `DeviceConfig` (`shared_device` cho máy phòng tin học: không lưu refresh token, không nhớ username, tự đăng xuất — xem §5.2; `lan_cache_url`, `low_data_mode`, `preinstalled_bundles_dir`, `grade_bands` — §11) | Chứa secret (không có secret nào trong client) |
| 2 | `Log` | Node | Structured log, ring buffer 500 dòng gửi kèm crash report, lọc PII | Gửi log liên tục lên server |
| 3 | `EventBus` | Node | Signal toàn cục cho sự kiện cắt ngang (`session_expired`, `network_state_changed`, `notification_received`, `zone_changed`, `locale_changed`, `density_changed`, `ui_requested(screen_id, args)`, `ui_closed(screen_id)` — F062: đóng panel = quay lại Hub; F102: `party_invitation_received(invitation)` — HUD bật `InvitationToast`; F119: `question_shown()` / `question_hidden()` — màn câu hỏi F063/F109/F110 phát, `ChatDock` thu thành dải 2 dòng) | Truyền dữ liệu lớn, thay thế signal cục bộ |
| 4 | `AppState` | Node | Store trạng thái phiên: `player` (bootstrap), `school_policies`, `feature_flags`, `party` (F102: `PartyModel` hiện hành do `PartyStore` cập nhật, chỉ RAM, xóa khi đăng xuất/bị thay phiên), `current_zone`, `connectivity`, `blocking_activity` (F069: hoạt động có giờ đang chạy — `challenge`, `exam`, `boss` (F110, BossStore từ Lobby tới khi đóng kết quả) — giữ hiệu ứng lên cấp S07; `begin_blocking`/`end_blocking`), `social_policy` (F111: `SocialPolicyModel` từ `policies.social` — chỉ ẩn/hiện "Tạo club", vắng → `disabled`) | Gọi mạng |
| 5 | `AuthService` | Node | Đăng nhập username/password bằng form trong game, gọi `POST /auth/game/login` của module identity (ADR-0068; không trình duyệt, không PKCE/loopback), không chọn trường (ADR-0063); chọn tenant bằng `login_ticket` khi thuộc nhiều tenant; refresh qua `/auth/game/token:refresh`, logout qua `/auth/game/logout`; lưu `tenant_id` của phiên cho `ApiClient` gắn `X-Tenant-Id` (ADR-0065); khi khởi động, nếu `SecureStorage` có refresh token thì tự vào lại bằng `token:refresh` `mode=resume` (ADR-0086); access token chỉ trong RAM, refresh token + `tenant_id` lưu qua `SecureStorage` (thiết bị cá nhân) hoặc chỉ RAM (Web, `shared_device`); refresh single-flight (rotation, ghi đè token đã lưu), reconnect, Đăng xuất + revoke; đọc token từ `GameLoginResponse.tokens` hoặc trực tiếp từ `GameTokenRefreshResponse` (cùng trường `GameTokenSet`, thêm `bootstrap` khi `resume`); cung cấp access token hợp lệ cho `ApiClient`. Game session do `GameSessionService` tạo sau đăng nhập (§5, ADR-0083) | Lưu mật khẩu hoặc access token xuống đĩa; lưu refresh token ngoài `SecureStorage` (file rõ, `user://`, localStorage); dùng embedded WebView, tạo game session, giữ mật khẩu sau lời gọi login |
| 6 | `ApiClient` | Node | HTTP REST: pool `HTTPRequest`, header chuẩn (`Authorization`, **`X-Tenant-Id`** — tenant của phiên từ bootstrap, gửi ở mọi request trừ `client-config` và `/auth/game/login`, `tenant:select` (ADR-0065), `Idempotency-Key`, `X-Client-Version`, `X-Device-Id` — UUID sinh lần đầu cài, lưu `user://device_id`, ADR-0031, `traceparent`), parse Problem Details, retry/backoff | Logic nghiệp vụ |
| 7 | `RealtimeClient` | Node | WebSocket `/realtime/v1`, ticket, heartbeat, reconnect/resume, phân phối message theo `type` | Quyết định kết quả trận |
| 8 | `ContentCache` | Node | Cache nội dung data-driven (quest/minigame/dialogue/catalog) theo `version`, tải asset PCK từ CDN, kiểm tra checksum | Cache câu hỏi chấm điểm hay answer key (không tồn tại phía client) |
| 9 | `SceneRouter` | Node | Chuyển scene/zone, màn hình loading, `ResourceLoader.load_threaded_request`, giải phóng zone cũ; F102: `enter_party_session(scene_ref, room_id)` nạp zone của phiên party như một lần đổi khu (`area_entered` kèm `room_id`), giữ `party_room_id` để quay lại đúng phòng sau khi kết nối lại | Biết logic quest |
| 10 | `AudioDirector` | Node | Nhạc nền theo vùng/màn (crossfade), ambience, SFX pool, stinger sự kiện, giảm nhạc dưới giọng, tắt nhạc khi kiểm tra, volume theo settings (§10.3) | — |
| 11 | `Settings` | Node | Settings người dùng (`user://settings.cfg`): âm lượng, chất lượng đồ họa, ngôn ngữ, cỡ chữ, chế độ màu | Lưu dữ liệu nghiệp vụ |
| 12 | `QualityManager` | Node | Chọn renderer và preset Thấp/Trung bình/Cao, benchmark tự phát hiện lần đầu, độ phân giải động, trần FPS, hạ cấp theo nhiệt/pin, tạm dừng render 3D khi mở activity player, phát signal `quality_changed` cho zone/hiệu ứng; mọi giá trị theo [PERFORMANCE_BUDGET](PERFORMANCE_BUDGET.md) §4–§6, §12 | Tự đổi preset giữa trận/bài; lưu lên server |
| 13 | `ActivityRendererRegistry` | Node | Ánh xạ `activity_type` → scene renderer (§6.2); kiểm `min_client_version` của nội dung với phiên bản client trước khi mở (F063) | Chấm điểm, giữ đáp án |
| 14 | `OrientationGuard` | Node (`PROCESS_MODE_ALWAYS`) | F113: theo dõi cỡ cửa sổ; khi khung nhìn dọc (cao > rộng) hiện màn "Xoay ngang" (`RotatePrompt`, `CanvasLayer` lớp 120, `content_scale_factor` của cửa sổ đặt canvas cạnh ngắn 720 trong lúc hiện) phủ UI game, tạm dừng SceneTree (chỉ bỏ dừng nếu chính nó dừng), trên Web thử `screen.orientation.lock('landscape')`; quy tắc thuần trong `OrientationPolicy` (§10.2) | Đổi bố cục sang dọc; dừng mạng (`ApiClient`, `RealtimeClient` chạy `PROCESS_MODE_ALWAYS`) |

Service theo domain (`QuestService`, `LearningService`, `PartyService`, `ChatService`, `InventoryService`, `NotificationService` (F123), `MatchmakingService`...) là `RefCounted` tạo bởi `ServiceLocator` trong `AppState` sau bootstrap, nhận `ApiClient`/`RealtimeClient` qua constructor → test bằng fake.

**Party (F102).** `PartyService` (`GameApiService`) là nơi duy nhất gọi API party: REST tạo/mời/chấp nhận/từ chối/rời/kick/chuyển leader/giải tán/cài đặt/bắt đầu (một `Idempotency-Key` mỗi ý định, giữ khi thử lại sau lỗi mạng), lệnh WS `party.member.ready_set` / `party.activity.select` (`expected_version`) khi kết nối nhận lệnh, nếu không thì REST `setPartyReady`/`selectPartyActivity`; handler dispatcher tiền tố `party` đưa message vào `PartyStore`. `PartyStore` (`RefCounted`) áp snapshot và message theo `state_version` (cũ/lặp → bỏ, nhảy cóc → `getParty`), phát `party_updated`, `member_updated(student_id)` (chỉ vẽ lại thẻ đó), `party_closed`, `leader_changed`, `activity_changed`, `session_started/ended`, `invitations_changed`. Mất kết nối (RealtimeClient đang kết nối lại hoặc REST lỗi mạng) → khóa thao tác ghi, giữ dữ liệu; có mạng lại → `getMyParty` + lời mời, vào lại phòng phiên nếu party `in_activity`. Màn: `UiScreenRegistry` id `party` → `PartyLobby` (cũng là đích của thông báo `party_invitation`, args `{view: "invitations", id}`); `PartyHud` ở slot `PartyChip` của HUD; phím `P` (`open_party`). Không ghi party xuống `user://`; `ServiceLocator.end_session()`/`start_session()` gọi `PartyService.clear()`.

**Đấu trường (F109).** `MatchmakingService` (`GameApiService`) là nơi duy nhất gọi API vào trận: chế độ server mở (`listCompetitionModes`), tên môn/chủ đề cho picker (`listSubjects`/`listTopics`), ticket hàng chờ (một `Idempotency-Key` mỗi ý định, giữ khi thử lại), hủy/nhận/từ chối ready check bằng lệnh WS `matchmaking.ticket.cancel` / `matchmaking.proposal.accept|decline` khi kết nối nhận lệnh, nếu không thì REST; trận Robot (`startBotMatch`), thách đấu bạn (`createDuel`/`acceptDuel`/`declineDuel`); handler tiền tố `matchmaking`; `match_assigned(match_id, mode)` → `WorldRoot` mở màn `battle`; có mạng lại → `getMatchmakingTicket` (404 = "Hàng chờ đã kết thúc"). `BattleClient` (`RefCounted`, handler `battle`): `BattleView` dựng chỉ từ `battle.state.snapshot` + message (snapshot cũ hơn `state_version` bị bỏ, nhảy cóc → `battle.state.request`); `submit_answer` gửi đúng một `battle.answer.submit` (khóa ngay; `ANSWER_LATE`/`ANSWER_ALREADY_SUBMITTED`/`MATCH_NOT_ACTIVE` giữ khóa, không gửi lại); kết nối lại → `battle.state.request`. `LeaderboardService` (handler `competition`: `competition.tier.updated` → đọc lại `getMyRatings`), `TournamentService` (handler `tournament`), `MatchHistoryService` (báo cáo qua `ReportService`, chặn qua `SocialService`). Màn: `UiScreenRegistry` `arena` → `ArenaScreen`, `leaderboard` → cùng màn mở ở tab Bảng xếp hạng (`LeaderboardScreen.tscn`), `battle` → `BattleArena` (`QualityManager.suspend_world("battle")`, `AppState.begin_blocking("battle")`, phát `EventBus.question_shown`/`question_hidden`, nhúng `ChatDock.show_match` + `ChatPlayerSafety`); `ArenaHud` (thanh hàng chờ, ready check, toast giải) ở layer `Overlays` của `WorldRoot`; phím `K` (`open_arena`); thông báo `tournament_update` mở `arena` tab Giải đấu (`NotificationService.KIND_SCREENS`). Kênh chat trận lấy từ `listMyChannels` (channel `match`/`team` đang mở — contract chưa gắn id kênh vào trận, câu hỏi mở F109). Không ghi dữ liệu thi đấu xuống `user://`; `ServiceLocator.start_session()`/`end_session()` xóa cả năm service.

**Chat (F119).** `ChatService` (`GameApiService`) là nơi duy nhất gọi API chat: REST `listMyChannels`, `listChannelMessages`, `listQuickMessages`, `listStickerPacks`, `listGifs`, `listChannelPins`, fallback `sendChannelMessage`; lệnh WS `chat.channel.join/leave/sync`, `chat.message.send/edit/recall/forward`, `chat.reaction.toggle`, `chat.pin.add/remove`, `chat.typing.start/stop`, `chat.receipt.delivered/read`; handler tiền tố `chat` đưa message vào `ChatStore` (`RefCounted` thuần: sắp theo `seq`, tin chờ, con trỏ liên tục + gap thử một lần, ≤ `chat_recent_buffer` tin/channel, receipts, unread, ẩn người bị chặn/tắt tiếng, sanction). `SocialService` (`blockUser`/`muteUser`, phát `relation_changed` → `ChatStore.hide_user`) và `ReportService` (`createReport`, một `Idempotency-Key` mỗi báo cáo) cũng do `ServiceLocator` tạo. Phản hồi kiểm duyệt → `ChatFeedbackMapper` (chỉ nhận mã lỗi/`category_code`/sanction, không nhận nội dung). Màn: `ChatDock` nhúng trong `PartyLobby` (PC: cột phải cao hết cửa sổ; điện thoại: nút "Chat nhóm" + panel trượt phải 45% từ đỉnh thanh tiêu đề — danh sách tin giữ chỗ "≥ 3 tin" theo [STUDENT_GAME_UX_SOCIAL §7](../05-ux/STUDENT_GAME_UX_SOCIAL.md#7-chat)) và sẵn cho trận/boss (F109/F110). Không ghi chat xuống `user://` (chỉ cache ảnh sticker/GIF theo URL bất biến trong `user://cache/chat_assets/`); `ServiceLocator.start_session()`/`end_session()` gọi `ChatService.clear()`.

**Boss, quest co-op, bạn bè (F110).** `BossClient` (`GameApiService`, dispatcher `boss`) là nơi duy nhất gọi API boss: `listBosses` (thẻ boss `boss_info` của cổng/NPC), `createBossEncounter` `mode = solo` (một `Idempotency-Key` mỗi ý định, giữ khi thử lại), `getBossEncounter` (vào màn, lệch `state_version`, có mạng lại — trả `my_questions`), `leaveBossEncounter`; lệnh WS `boss.encounter.ready` (không chờ ack để màn hiện ngay; gửi lại sau mỗi lần kết nối lại) và `boss.answer.submit` (khóa câu tới khi server ack/từ chối; không gửi được thì mở lại với cùng `question_instance_id`). `BossStore` áp `boss.*` theo `state_version`, năng lượng chỉ lấy giá trị server, đếm câu đúng của chính học sinh, giữ `AppState.blocking_activity = boss` từ Lobby tới khi đóng kết quả. Boss party vào từ `party.session.started` `room_type = boss` (`room_id` = encounter, `scene_ref` là khóa hình boss) → `PartyService.enter_session` → `SceneRouter.enter_boss_encounter` → màn `boss_arena`: arena 2D trên thế giới tạm dừng (`QualityManager.suspend_world("boss")`, không camera/joystick, panel câu hỏi là Control, particle ≤ 200 và tắt ở preset Thấp). `CoopQuestService` (dispatcher `quest`: `party_progress` của `quest.progress.updated`, `quest.roles.assigned`, `quest.clue.shared` → `getQuestStepClues`) giữ `CoopQuestStore` (thẻ khóa theo `(quest, step, role)`, không trùng, không ghi đĩa; vai khác chỉ có tên — `QuestStepClue` không `content`; thân thẻ là chữ của mọi block material kể cả `content.blocks` của block `rich_text`; toast "Em giữ thêm vai" chỉ khi số vai của em tăng — leader đổi vai không phải vai thêm); việc học của bước luôn là `startQuestActivity` của chính học sinh qua `QuestService`, và `ActivityHost` nhận intent có `attempt_id` (attempt server đã tạo: quest, challenge) luôn tải đúng attempt đó (`getActivityAttempt`), không bao giờ tạo attempt luyện tập mới của activity (2026-12-06, chạy thật T035). `SocialService` (F119) thêm bạn bè, lời mời, mã bạn bè, bỏ chặn/bỏ tắt tiếng, `listBlocks`/`listMutes`, "Mời party" qua `PartyService`; `FriendsStore` gộp `presence.friend.updated` (nhận qua `PresenceService`, dispatcher `presence`) tối đa 1 lần/giây; `PresenceService.set_hidden` gửi cờ `hidden` của `presence.status.set`. Mọi store F110 xóa ở `ServiceLocator.end_session` (đăng xuất, bị thay phiên). Quyết định chi tiết: [F110 Clarifications](../../specs/110-godot-boss-coop-friends/spec.md#clarifications).

**Event center, club, "Vừa chơi cùng", "Tham gia bạn" (F111).** `KeyedWriteService` (`GameApiService` + một `Idempotency-Key` mỗi ý định giữ khi thử lại, đếm bận, câu `ui.error.<CODE>`) là gốc của `LiveEventService` (`listGameEvents` `status=live&status=upcoming` — `ApiClient` gửi query mảng dạng lặp khóa, `getGameEvent`, `joinGameEvent`, `claimEventMilestone`, `getCommunityGoal`; dispatcher `event`), `SeasonTrackService` (`getSeasonTrack`, `claimSeasonTier`, `listSeasonTrackHistory`; dispatcher `season`) và `ClubService` (`/social/clubs*`, `/social/club-*`). Store (`LiveEventStore`, `SeasonTrackStore`, `ClubStore`) chỉ trong RAM, giá trị realtime THAY (không cộng), xóa ở `end_session`. Màn `event_center` (`EventCenterScreen`, tạm dừng thế giới 3D khi mở, vẽ gộp một lần mỗi khung) mở từ nút lịch `EventCenterButton` cạnh "Thêm" (hàng `MenuRow` của SideBar HUD) (chấm tĩnh khi có sự kiện mới, tắt khi đã mở), ô "Sự kiện" của menu "Thêm", bảng tin `kind = event_board` ở Quảng trường và deep link `open_event`; tab Hôm nay/Tuần này đọc `QuestService.load_type(daily|weekly)`, "Đi" qua `QuestGo` (nhận rồi theo dõi quest). Tab Club là một tab của `friends` (deep link `open_club` → `{tab: "clubs", id}`); "Chat club" mở `ChatDock.show_club` (channel `team` của club). "Tham gia bạn": `JoinFriendService` đọc `area_id` mới nhất của `FriendsStore` — cùng khu → `HubSync.follow(user_id)`; khác khu → `SceneRouter.request_area(area_id, "", null, {follow_user_id})` → `area_entered` mang `follow_user_id` → `WorldRoot` → `HubSync.enter_area(…, follow_user_id)` (gọi khi một `hub.instance.join` đang chờ trả lời thì join mới được gửi ngay khi join cũ được trả lời, không bị bỏ — 2026-12-05); lệnh follow bị từ chối là `follow_failed(code)` (không phải thông báo hub chung), dịch vụ vào instance thường và nói câu chung. `AppState.social_policy` (`SocialPolicyModel` từ `policies.social`) chỉ để ẩn/hiện "Tạo club". Quyết định chi tiết: [F111 Clarifications](../../specs/111-godot-clubs-events-social/spec.md#clarifications).

## 5. Vòng đời ứng dụng

**Nhận diện khi khởi động (F096, owner 2026-11-26).** Không màn nào hiện logo hay icon Godot: (1) bản Web hiện màn chờ của shell (logo Tia Sáng + chữ "EduWorld", Mây nói "Đang chuẩn bị thế giới cho em…", thanh tiến độ bo tròn — §11); (2) engine hiện **boot splash** `application/boot_splash/image = res://resources/branding/boot_splash.png` trên nền màu token `component.backdrop.sky_top` (lọc ảnh bật, giãn "Keep"); (3) scene `Splash` rồi các màn trước thế giới (`ResumeSplash`, `CurfewNotice`, `LoginWaiting`) dùng cùng bố cục: nền trời `SkyBackdrop`, `BrandLockup` (Tia Sáng + wordmark), bong bóng lời của Mây, nên chuyển cảnh liền mạch. Ảnh boot splash và icon ứng dụng (`application/config/icon` → favicon/apple-touch-icon của Web; Android launcher 192 + adaptive 432; iOS 1024) do `tools/brand_assets.gd` vẽ lại từ chính các component S01 và token (asset tự làm, MIT — [ADR-0102](../adr/ADR-0102-nguon-asset-do-hoa-theo-license-mit-hoac-de-dai-hon.md)); `brand_assets.gd --check` (headless, chạy trong `make godot-lint`) chặn lệch file/kích thước/cài đặt/dòng license. Thông báo giấy phép MIT của Godot và thành phần bên thứ ba hiển thị trong Cài đặt → Thông tin → Giấy phép (đọc từ `Engine.get_license_text()`/`get_copyright_info()`/`get_license_info()`, [STUDENT_GAME_UX_SOCIAL §10](../05-ux/STUDENT_GAME_UX_SOCIAL.md#10-cài-đặt)).

Học sinh đăng nhập **username + password**, **không chọn trường** (ADR-0063). Trên thiết bị cá nhân, refresh token được lưu trong kho bảo mật của hệ điều hành; **mở lại game khi phiên còn hạn thì hiện màn "Tiếp tục là <nickname>?" rồi vào game, không hiện form** (trạng thái `Resume` → `ResumeConfirm`, [ADR-0086](../adr/ADR-0086-giu-phien-game-bang-refresh-token.md), thay ADR-0064 mục 1, 2, 4, 5); Web (gồm PC phòng máy — không có bản Windows, [ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md)) và máy dùng chung (`shared_device`) vẫn phải đăng nhập mỗi lần mở [Confirmed — Technical Architect 2026-11-17]. Backend xác định tenant sau khi xác thực; bước chọn tenant chỉ xuất hiện **sau** đăng nhập khi người dùng thuộc nhiều tenant. Đăng nhập (module identity) và tạo game session (module game) là **hai lời gọi riêng** ([ADR-0083](../adr/ADR-0083-dang-nhap-game-va-tao-game-session-tach-biet.md)): `/auth/game/login` không tạo game session, không trả `game_session_id`; client gọi `POST /game/sessions` ngay sau khi có token.

```mermaid
stateDiagram-v2
  [*] --> Boot
  Boot --> VersionCheck: Config loaded
  VersionCheck --> UpdateRequired: client_version < min_supported
  VersionCheck --> Resume: có refresh token trong SecureStorage (thiết bị cá nhân, ADR-0086)
  VersionCheck --> Login: không có token / shared_device / Web
  Resume --> ResumeConfirm: token#58;refresh mode=resume OK (lưu token mới, bỏ qua form)
  ResumeConfirm --> Bootstrap: Tiếp tục là nickname? → Tiếp tục
  ResumeConfirm --> Login: Không phải tôi → logout, xóa SecureStorage
  Resume --> Curfew: 403 giờ giới nghiêm → giữ token, báo giờ mở lại
  Resume --> Login: 401 REFRESH_TOKEN_* hoặc 403 → xóa SecureStorage, thông báo phiên hết
  Resume --> Resume: lỗi mạng / 5xx / 429 → giữ token, thử lại có backoff
  Login --> Bootstrap: POST /auth/game/login thành công (form trong game, ADR-0068)
  Login --> Login: 401 INVALID_CREDENTIALS / 429 (hàng chờ, thử lại)
  Bootstrap --> TenantChoice: 403 TENANT_NOT_SELECTED + login_ticket (nhiều tenant)
  TenantChoice --> Bootstrap: POST /auth/game/tenant#58;select (không nhập lại mật khẩu)
  TenantChoice --> Login: 401 LOGIN_TICKET_INVALID (quá 2 phút)
  Bootstrap --> NotProvisioned: 403 ACCOUNT_NOT_PROVISIONED (không thuộc tenant chung lẫn tenant SIS)
  NotProvisioned --> Login: xóa token RAM + SecureStorage (phiên Keycloak đã bị thu hồi)
  Bootstrap --> Login: 403 TENANT_MISMATCH (header X-Tenant-Id không còn khớp membership) → đăng nhập lại
  Bootstrap --> AccountBlocked: 403 ACCOUNT_LOCKED / NO_ACTIVE_ENROLLMENT / TENANT_ACCESS_DISABLED
  Bootstrap --> NotStudent: 403 GAME_ACCESS_STUDENT_ONLY (nhân sự/vận hành)
  NotStudent --> Login: đăng xuất, hướng dẫn dùng trang quản trị
  Bootstrap --> FirstTimeSetup: chưa có game_profile (chọn nickname/avatar)
  Bootstrap --> SessionStart
  FirstTimeSetup --> SessionStart
  SessionStart --> ConfirmTakeover: 409 ACTIVE_SESSION_ON_OTHER_DEVICE
  ConfirmTakeover --> SessionStart: học sinh đồng ý → takeover=true
  ConfirmTakeover --> Login: học sinh từ chối → đăng xuất
  SessionStart --> InWorld: game_session + realtime ticket + zone
  InWorld --> ReplacedNotice: session.session.replaced / close 4409
  ReplacedNotice --> Login: xóa token RAM + SecureStorage, về màn hình đăng nhập
  InWorld --> InWorld: chuyển zone / mini-game / exam
  InWorld --> Curfew: tới giờ giới nghiêm (cảnh báo trước 10 phút, lưu tiến độ, #58;end)
  InWorld --> Login: session_expired (refresh lỗi) → xóa SecureStorage
  InWorld --> Login: Đăng xuất (#58;end, logout, xóa SecureStorage)
  InWorld --> [*]: thoát game (#58;end; thiết bị cá nhân giữ refresh token, shared_device đăng xuất)
```

| Bước | API |
|---|---|
| VersionCheck | `GET /api/v1/game/client-config?platform=&version=` (public, cache được, không `X-Tenant-Id`) — trả `min_supported_version`, `content_manifest_version`, maintenance flag, URL API đăng nhập |
| Resume (ADR-0086) | Chỉ khi `SecureStorage` có bản ghi `eduworld.game.session`: `POST /api/v1/auth/game/token:refresh` `{refresh_token, device_id, client_version, mode: "resume"}` + `X-Tenant-Id` = `tenant_id` đã lưu → `GameTokenRefreshResponse` (token mới + `bootstrap`); ghi đè refresh token mới vào `SecureStorage` ngay, rồi hiện **ResumeConfirm** (S01b "Tiếp tục là <nickname>?", nickname từ `bootstrap`, `resume_confirm_screen`, [Confirmed — Technical Architect 2026-11-17]): "Tiếp tục" → Bootstrap/SessionStart, không hiện S01; "Không phải tôi" → `POST /auth/game/logout`, xóa `SecureStorage` + RAM, S01. Lỗi giờ giới nghiêm (`platform_curfew`, [CHILD_SAFETY §4.1](../10-security/CHILD_SAFETY.md#41-giờ-giới-nghiêm-cấp-platform-adr-0078)) → màn "giờ mở lại", giữ token. `401 REFRESH_TOKEN_INVALID`/`REFRESH_TOKEN_REUSED`/`REFRESH_TOKEN_DEVICE_MISMATCH` hoặc `403` tài khoản/tenant → xóa bản ghi, S01 kèm thông điệp; lỗi mạng/5xx/`429` → giữ token, màn "Đang kết nối…" thử lại; `426` → UpdateRequired (§11) |
| Login | Form Godot (S01) → `POST /api/v1/auth/game/login` `{username, password, device_id, client_version, locale}` ([KEYCLOAK_SSO §6](../09-identity/KEYCLOAK_SSO.md#6-luồng-đăng-nhập-game--form-trong-godot-qua-backend-adr-0068), ADR-0068); không trình duyệt, không PKCE; lỗi `401 INVALID_CREDENTIALS`, `426 CLIENT_VERSION_UNSUPPORTED`, `429 RATE_LIMITED`/`LOGIN_QUEUE_BUSY` |
| Bootstrap | Trả cùng response `/auth/game/login` (hoặc `/auth/game/tenant:select`) — `GameLoginResponse {tokens, bootstrap}`, không có `game_session_id`: `tokens.access_token`/`tokens.refresh_token`/`tokens.expires_in` + player bootstrap (`tenant_id`, `tenant_type`, `is_common_tenant`, profile, school, class, grade, policies, flags); `ApiClient` lưu `tenant_id` để gắn `X-Tenant-Id`. Lỗi `TENANT_NOT_SELECTED` kèm `choices[]` + `login_ticket`, `ACCOUNT_NOT_PROVISIONED` (phiên Keycloak đã bị backend thu hồi) |
| SessionStart | `GameSessionService.create()` → `POST /api/v1/game/sessions` (`createGameSession`; header `X-Device-Id`, `X-Tenant-Id`, `Idempotency-Key`) → `game_session_id`; 409 `ACTIVE_SESSION_ON_OTHER_DEVICE` → `ConfirmTakeover` → đồng ý thì gọi lại với `takeover: true` và `Idempotency-Key` mới, không nhập lại mật khẩu (ADR-0083); `POST /api/v1/game/sessions/{id}/realtime-tickets` → ticket |
| Đăng xuất / thoát | **Đăng xuất** (nút trong menu Cài đặt của hub, STUDENT_GAME_UX_CORE): `POST /game/sessions/{id}:end` (best effort, gọi trước) → `POST /auth/game/logout` (module identity chỉ thu hồi refresh token + phiên Keycloak, không đóng game session — ADR-0083) → xóa `SecureStorage` + RAM → S01. **Thoát game** (`NOTIFICATION_WM_CLOSE_REQUEST`) trên thiết bị cá nhân: chỉ `:end` game session (best effort), **giữ** refresh token đã lưu để lần sau tự vào (ADR-0086); máy `shared_device: true`: thoát = Đăng xuất. Không gọi được `:end` → module game đóng phiên theo heartbeat timeout. Mobile: app vào nền quá 5 phút → kết thúc game session (best effort); quay lại → refresh (`renew`) + tạo game session mới, không hỏi mật khẩu khi phiên Keycloak còn hạn; bị hệ điều hành đóng → mở lại đi đường Resume. Máy phòng tin học không nhớ username, 30 phút không hoạt động → đăng xuất (`shared_device_idle_logout`) |
| Thế giới | `GET /api/v1/game/world/areas`, `GET /api/v1/game/profile`, `GET /api/v1/game/quests?status=active` |

### 5.1. Đăng nhập và xác định tenant (ADR-0063, ADR-0064, ADR-0065, ADR-0068)

Màn đăng nhập (UX: [STUDENT_GAME_UX_CORE S01](../05-ux/STUDENT_GAME_UX_CORE.md#s01--đăng-nhập)) là **một form vẽ bằng Godot**: logo, chọn ngôn ngữ, ô username, ô password (`LineEdit.secret`, nút hiện/ẩn), nút "Đăng nhập", ô "Nhớ tên đăng nhập trên máy này", "Quên mật khẩu? Liên hệ nhà trường để đặt lại". `AuthService` gửi tới `POST /auth/game/login` (ADR-0068); **không** mở trình duyệt hệ thống, Custom Tabs, `ASWebAuthenticationSession`, WebView; không TCPServer loopback, không PKCE, không `prompt=login`/`login_hint`; game không biết client secret hay endpoint Keycloak. **Không có bước chọn trường, không có ô mã trường, không có cách đăng nhập nhanh** trong Release 1.0 (ADR-0063; thiết kế mở rộng ở [KEYCLOAK_SSO §8.1](../09-identity/KEYCLOAK_SSO.md#81-mở-rộng-sau--ngoài-release-10-adr-0063)).

Trong cùng lời gọi đăng nhập, module identity xác định tenant theo membership trong DB (ADR-0063 mục 3):

| Membership | Client |
|---|---|
| Đúng 1 tenant (tenant SIS hoặc tenant chung do platform tạo) | Bootstrap thành công, vào game (`is_common_tenant` cho biết tenant chung) |
| Nhiều tenant (hiếm) | `403 TENANT_NOT_SELECTED` kèm `choices[]` + `login_ticket` → `TenantChoice` **sau** đăng nhập → `AuthService.select_tenant(ticket, tenant_id)` gọi `POST /auth/game/tenant:select` (không nhập lại mật khẩu, ticket 2 phút) → Bootstrap |
| Không thuộc tenant chung và không thuộc tenant SIS nào | `403 ACCOUNT_NOT_PROVISIONED` → màn "chưa được kích hoạt", xóa token (RAM + `SecureStorage`); backend đã ghi audit và thu hồi phiên Keycloak |

Quy tắc token và phiên (ADR-0064 mục 3, 6, 7 còn hiệu lực; ADR-0086):

- **Máy dùng chung** (`shared_device_default`, [Confirmed — Technical Architect 2026-11-17], ADR-0078, ADR-0086, [ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md)): Android/iOS mặc định `false` (thiết bị cá nhân); `device.cfg` (đọc bởi `Config`) nếu có `shared_device: true` thì ghi đè, MDM của trường có thể đặt `true`. Web luôn `MemoryOnly` (PC phòng máy chơi bản Web nên mỗi lần mở phải đăng nhập). Hệ điều hành không phát hành (Windows, macOS, Linux khi chạy từ editor/bản debug) mặc định `true`. Không có bộ cài Windows (ADR-0101).
- Khởi động game: có refresh token trong `SecureStorage` → `Resume` (§5.2) → `ResumeConfirm`; không có (lần đầu, đã đăng xuất, phiên hết, Web, `shared_device`) → `Login` với ô mật khẩu trống.
- Access token **chỉ trong RAM** của `AuthService`. Refresh token: RAM + `SecureStorage` trên thiết bị cá nhân; chỉ RAM trên Web và `shared_device`. Không ghi token vào `user://` dạng rõ, file cấu hình, localStorage, log, telemetry hay crash report. Trong lúc game mở, refresh token gia hạn access token (5 phút) và reconnect, không hỏi mật khẩu.
- Mật khẩu chỉ nằm trong `LineEdit` và body request; xóa ô và biến ngay sau khi nhận phản hồi; không bao giờ lưu mật khẩu; không log, không telemetry, không crash report chứa body đăng nhập (ADR-0068). Certificate pinning cho tên miền API [Confirmed].
- Nhớ **username** (`user://settings.cfg` → `last_username`, tùy chọn, mặc định bật) để điền sẵn ô tên đăng nhập khi phải đăng nhập lại; máy `device.cfg` có `shared_device: true` thì ẩn tùy chọn và không lưu username.
- Thoát game trên thiết bị cá nhân → `:end` game session, giữ refresh token; Đăng xuất → `:end`, `POST /auth/game/logout`, xóa `SecureStorage`; tắt đột ngột → module game đóng game session theo heartbeat timeout, phiên Keycloak còn hiệu lực tới idle 7 ngày/tối đa 30 ngày (`game_session_sso`).
- **Header `X-Tenant-Id` bắt buộc** (ADR-0065): sau bootstrap, `ApiClient` gắn `X-Tenant-Id = bootstrap.tenant_id` vào mọi request REST (trừ `client-config`, `/auth/game/login`, `/auth/game/tenant:select`); backend kiểm tra header khớp membership và game session. `tenant_id` của phiên được lưu cùng refresh token trong `SecureStorage` (để gửi khi Resume), không còn `user://tenant.cfg`, không gợi ý tenant trước đăng nhập. Không đổi tenant giữa phiên (muốn đổi → đăng xuất, đăng nhập lại). Nhận `400 TENANT_HEADER_REQUIRED` là lỗi lập trình (báo telemetry, về `Login`).

### 5.2. Lưu phiên bằng SecureStorage (ADR-0086)

`SecureStorage` là interface (`scripts/platform/secure_storage.gd`: `is_available() -> bool`, `save(key, bytes) -> Error`, `load(key) -> PackedByteArray`, `erase(key) -> Error`) với adapter theo nền tảng, chọn một lần lúc khởi động bởi `SecureStorageFactory` (adapter native trong plugin `addons/eduworld_platform`):

| Nền tảng | Adapter | Cơ chế |
|---|---|---|
| Android | `AndroidKeystoreSecureStorage` | Khóa AES-GCM 256 sinh trong Android Keystore (không xuất được), ciphertext trong bộ nhớ riêng của app; file loại khỏi Auto Backup (`dataExtractionRules`/`allowBackup=false`, F133) |
| iOS | `IosKeychainSecureStorage` | Keychain `kSecClassGenericPassword`, `kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly`, không đồng bộ iCloud |
| Web, `shared_device: true`, hệ điều hành không phát hành (Windows/macOS/Linux khi chạy từ editor/bản debug — ADR-0101), kho lỗi/không khả dụng | `MemoryOnlySecureStorage` | Chỉ RAM; mở lại game phải đăng nhập |

- Bản ghi khóa `eduworld.game.session` (JSON mã hóa bởi kho): `refresh_token`, `tenant_id`, `saved_at`. **Không** lưu access token, mật khẩu, bootstrap. `device_id` vẫn ở `user://device_id` (không phải credential).
- Ghi sau mỗi lần nhận token mới (login, tenant:select, refresh `resume`/`renew`) — ghi đè nguyên tử (ghi file tạm rồi đổi tên với adapter dùng file). Ghi thất bại → log `secure_storage_write_failed` (không kèm token), tiếp tục với RAM; lần mở sau phải đăng nhập.
- Xóa khi: Đăng xuất, `401 REFRESH_TOKEN_*`, `403` tài khoản/tenant khi Resume/refresh, close 4409 (takeover), `ACCOUNT_NOT_PROVISIONED`. Bản ghi không đọc được (hỏng, khóa Keystore bị xóa) → xóa và hiện S01.
- Refresh **single-flight** trong `AuthService` (một `Promise` dùng chung): hai lời gọi song song với cùng refresh token bị server coi là dùng lại và thu hồi cả phiên (`REFRESH_TOKEN_REUSED`).
- Thông điệp khi Resume thất bại do phiên hết/thu hồi: "Phiên đăng nhập đã hết, em đăng nhập lại nhé." (khóa dịch `auth.session_expired`); các mã `403` dùng thông điệp ở §9.

## 6. Phân tách UI / Gameplay / Service

Ví dụ "học sinh nói chuyện với NPC để nhận quest":

1. `Interactable` (gameplay) phát `interacted(npc_id)`.
2. `NPC` mở `DialogueRunner` với `NPCDialogue` lấy từ `ContentCache` (đã version).
3. Node action `give_quest` → gọi `QuestService.accept(quest_id)` (intent). Action trả lỗi (vd. `404` quest chưa có) → hội thoại dừng ở câu dự phòng `ui.world.dialogue.unavailable`, xóa các nút lựa chọn, không đi tiếp sang nút sau (`DialogueRunner.stopped`, 2026-12-06).
4. `QuestService` gọi `POST /api/v1/game/quests/{quest_id}:accept`, nhận `QuestProgress` từ server, cập nhật `AppState.quests`, phát `quest_progress_updated`.
5. `QuestTracker` (UI) render lại. NPC không biết UI, UI không biết NPC.

Quy tắc review code:
- Script trong `scenes/ui/**` chỉ được gọi method public của service và đọc `AppState`.
- Script gameplay không `preload` scene UI; mở UI qua `EventBus.ui_requested(screen_id, args)` hoặc `SceneRouter`.
- Logic có nhánh nghiệp vụ (điều kiện quest, chọn câu hỏi, tính thời gian còn lại) nằm ở server hoặc service thuần, không trong `_process` của scene.

### 6.1. Chat UI component (ADR-0034, ADR-0035)

| Thành phần | Trách nhiệm | Ghi chú |
|---|---|---|
| `ChatService` (service của `ServiceLocator`) | Gửi lệnh WS (`chat.message.send/edit/recall/forward`, `chat.reaction.toggle`, `chat.pin.add/remove`, `chat.typing.start/stop`, `chat.receipt.delivered/read`, `chat.channel.sync`), REST fallback, xử lý `system.command.failed` theo mã lỗi | Không chứa logic kiểm duyệt; mọi quyết định ở server |
| `ChatStore` (`RefCounted`, test được) | Danh sách tin theo `channel_id` sắp theo `seq`; trạng thái tin của mình: *pending* (đồng hồ) → *sent* (`chat.message.acked`) → *delivered/read* (`chat.receipt.updated`); **phát hiện seq gap** (seq nhận > last_seq + 1) → gọi `chat.channel.sync`, nếu > 200 tin → REST lịch sử; unread + mention count | Gap do tin bị lỗi gửi được đánh dấu "đã kiểm tra" sau một lần sync để không lặp vô hạn |
| `ChatMessageList` / `ChatBubble` | Render text, emoji, sticker, GIF (AnimatedTexture từ cache), quick message, khung reply/quote (bản đã che), nhãn "Đã chuyển tiếp", "đã chỉnh sửa", placeholder thu hồi, reaction | Virtualized list (chỉ instance bubble trong viewport) để giữ FPS |
| `ChatDialogs` trên `ChatSheet` (menu tin) | Long-press (mobile) / chuột phải hoặc nút ⋯ (Web/PC): Trả lời, Trích dẫn, Chuyển tiếp, Sao chép, Ghim, Sửa, Thu hồi, Thả cảm xúc, Báo cáo — hiển thị theo `Channel.features` và quyền | Sao chép dùng `DisplayServer.clipboard_set(text_hien_thi)` (bản đã che) |
| `ChatComposer` | Ô nhập + nút emoji/sticker/GIF + quick message; gửi `chat.typing.start` khi gõ (throttle 3 s), `stop` khi gửi/xóa; giữ `client_message_id` để gửi lại khi mất mạng | Giới hạn độ dài theo policy |
| `ChatPicker` | 3 tab; sticker theo pack (`GET /chat/stickers`, pack khóa có ổ khóa); GIF theo tag (`GET /chat/gifs?tag=`) | Asset tải từ CDN EduWorld, cache theo version |
| `MentionAutocomplete` | Gõ `@` → gợi ý nickname thành viên channel; trả `mentions[]` (user_id) | Không hiển thị username đăng nhập |
| `PinnedBar`, `TypingIndicator`, `ReceiptBadge`, `ChatSearch` | Thanh ghim (≤ 3), "An đang soạn tin…", ✓/✓✓/✓✓ xanh, tìm kiếm (`GET /chat/search`) | Ẩn theo `features` của channel (World/Area không có typing/receipts/pin) |

- Panel chat trong trận/party luôn có (ADR-0020 mục 6): `ChatDock` chỉ thu gọn (badge) hoặc thu thành dải 2 dòng khi `EventBus.question_shown`, không có tùy chọn tắt (F119).
- Badge unread trên HUD lấy từ `ChatStore`, đồng bộ đa màn hình bằng `chat.unread.updated`.
- Client **không** kết nối NATS/Valkey; chỉ WebSocket `/realtime/v1` và REST.

### 6.2. Activity renderers (ADR-0048)

`ActivityRendererRegistry` (autoload) ánh xạ `activity_type` → scene renderer trong `scenes/learning/activity_renderers/`. `ActivityHost` nhận render payload từ `LearningService`, chọn renderer, chuyển phản hồi/sự kiện tiến độ về service; renderer **không** chấm điểm, **không** giữ đáp án ([ACTIVITY_ENGINE](../02-learning/ACTIVITY_ENGINE.md)).

| Renderer | Điểm chính |
|---|---|
| `quiz` / `interactive_exercise` | Renderer theo 11 dạng câu hỏi (`scenes/learning/questions/`, chọn qua `question_renderer_registry.gd`), gửi câu trả lời thô, hiển thị phản hồi server ([QUESTION_BANK](../02-learning/QUESTION_BANK.md)) |
| `minigame` | Chọn scene theo `minigame_type` qua `MiniGameRegistry` ([MINIGAME_ENGINE](MINIGAME_ENGINE.md)) |
| `video_lesson` | `VideoStreamPlayer` (Ogg Theora), phụ đề WebVTT tự parse và vẽ theo Theme, dừng tại cue để hiện câu hỏi chèn, heartbeat tiến độ 10 s ([VIDEO_LEARNING](../02-learning/VIDEO_LEARNING.md)) |
| `audio_lesson` | `AudioStreamPlayer` (Ogg Vorbis), nghe hiểu với câu hỏi tự chấm; không ghi âm ([AUDIO_LANGUAGE_LEARNING](../02-learning/AUDIO_LANGUAGE_LEARNING.md)) |
| `simulation` | Nạp template PCK đã ký, áp tham số + seed từ server, ghi action log, gửi server kiểm chứng ([SIMULATION_ENGINE](../02-learning/SIMULATION_ENGINE.md)) |

Release 1.0 không có renderer cho loại activity ngoài version này (ADR-0082); client không xin quyền micro. Loại chưa có renderer (nếu server trả về do lỗi cấu hình) → màn "Cần cập nhật game", gửi telemetry, không crash.

**Thành phần dùng chung của mọi renderer câu hỏi** [Confirmed]:

| Thành phần | Hành vi |
|---|---|
| `HintPanel` — nút "Gợi ý" | Hiện khi câu có `hint_count > 0` trong render payload; mỗi lần bấm gọi `LearningService.request_next_hint(attempt_id, position)` → `POST /learning/activity-attempts/{attempt_id}/items/{position}/hints:next`, hiển thị gợi ý cấp tiếp theo; hết cấp thì nút mờ. Client không biết trước nội dung gợi ý, không tự đếm `hints_used` (server ghi) ([ACTIVITY_ENGINE](../02-learning/ACTIVITY_ENGINE.md)) |
| Phản hồi sau khi chấm | Hiển thị `ActivityResponseResult.feedback` (phản hồi theo phương án đã chọn) và liên kết `worked_example` nếu có; render payload không bao giờ chứa feedback hay đáp án |
| `WorkedExampleOverlay` — ví dụ mẫu từng bước (F149) | `FeedbackStrip` phát `worked_example_requested(lesson_id, block_id)`; `ActivityHost` gọi `LearningService.get_lesson` một lần (lỗi `404` không xóa attempt) rồi `open_lesson(lesson, ctx, block_id)` hoặc `show_unavailable()`. Model thuần `WorkedExample` (`scripts/learning/models/worked_example.gd`: `list_from`, `pick(list, block_id)`, `media_url`) chọn và parse; overlay chỉ vẽ: `RichContentView` (công thức qua `MathSvgCache`, ảnh qua `media_lookup` → `media[]`), `VoiceOverPlayer` (`stem_on_screen`, tín hiệu `playback_finished` để đọc tiếp bước 1 sau đề bài ở `g1_3`). Không gửi request nào khác, không lưu tiến độ ([STUDENT_GAME_UX_LEARNING §4.8](../05-ux/STUDENT_GAME_UX_LEARNING.md#48-phản-hồi-theo-phương-án-sau-khi-chấm-ped-04)) |
| `VoiceOverPlayer` — lồng tiếng g1_3 | Với `grade_band = g1_3`, tự phát lồng tiếng đề bài/hướng dẫn quest (asset audio theo version nội dung), nút nghe lại; khi không có tai nghe hoặc tắt tiếng → phụ đề + icon minh họa ([CONTENT_MODEL](../02-learning/CONTENT_MODEL.md)) |
| Trả lời quá nhanh | Client không tự gắn cờ đoán bừa; server tính `rapid_guess` từ thời gian server ([LEARNING_ANALYTICS](../02-learning/LEARNING_ANALYTICS.md)) |

**Tab "Nhà trường giao"** trong `QuestJournal`: liệt kê bài/đề do `school_admin`/`academic_manager` giao (assignment `open`, hạn, trạng thái nộp) lấy từ API learning, mở thẳng activity host; không có nhận xét của giáo viên trong màn kết quả, kết quả/đáp án hiển thị theo `ResultRelease` của bài giao (ADR-0072, [SCHOOL_LMS](../04-admin-portal/SCHOOL_LMS.md)). UX chi tiết: [STUDENT_GAME_UX_CORE](../05-ux/STUDENT_GAME_UX_CORE.md).

### 6.3. Hiển thị công thức Toán, Lý, Hóa (ADR-0055)

- Game **chỉ hiển thị** công thức, **không nhập** (không có bàn phím toán).
- Render payload chứa khối `math` với `math_ref` (`math/<sha256>.svg`, SVG đã render bằng MathJax 4 trên portal và sanitize ở server), `svg_url` (URL CDN tuyệt đối do server dựng, bucket `ew-media-public`) và `speech_text`; client tải theo `svg_url`, vắng thì ghép `cdn_base_url` + `math_ref`.
- `MathInline` tải SVG qua CDN, cache bất biến `user://cache/math/<sha256>.svg` (`math_svg_cache.gd`), tạo texture bằng `Image.load_svg_from_string()` với **scale theo DPI màn hình và cỡ chữ** (density theo grade band), tô màu theo Theme game, chèn vào `RichTextLabel` bằng `add_image()` (inline) hoặc khối riêng (block). Texture được cache theo `(sha256, scale, màu)`.
- Trợ năng: `speech_text` dùng cho TTS và mô tả thay thế; khi SVG lỗi, hiển thị `speech_text` dạng chữ làm fallback (`MathAssetRef` không chứa `latex`).
- Lựa chọn đáp án, thẻ kéo thả, cặp ghép có thể chứa công thức (đều là SVG đã render).
- **Công thức viết trong văn bản** (ADR-0111, [CONTENT_MODEL §9.1](../02-learning/CONTENT_MODEL.md#91-công-thức-toán-lý-hóa-adr-0055)) đến dạng chỗ giữ chỗ `[[math:<sha256>]]` / `[[math-block:<sha256>]]` kèm bảng `math_assets` cùng response. `MathText` (`scripts/learning/math_text.gd`) gom bảng (`collect` vào `RendererContext.math_lookup`, `lookup_of` cho danh sách cạnh văn bản thuần), cắt văn bản tại chỗ giữ chỗ và vẽ từng công thức bằng `MathInline.append_to` **đúng vị trí** trong `RichTextLabel` (đề và đoạn của `RichContentView`, phản hồi/giải thích của `FeedbackStrip`, gợi ý của `HintPanel`; `math-block` xuống dòng riêng). Ô đáp án có chữ quanh công thức: `MathTileLabel` nằm trong ô, viết chữ bằng font, cỡ và màu Theme của kiểu ô hiện tại (chọn, đúng/chưa đúng, nghỉ — đọc từ một Button thăm dò cùng Theme type, ghi thành nội dung nhãn `push_font`/`push_color`, không theme override, R32); ô không còn chữ riêng — bản đọc `speech_text` là `accessibility_name` và meta `plain_text` — và cao theo nội dung nhãn; ô mà cả đáp án là **một công thức** (khối `math` hoặc chỗ giữ chỗ đứng một mình — `RichText.text_with_math` đưa khối `math` thành chỗ giữ chỗ) cũng đi qua `MathTileLabel`, chỉ vẽ công thức (không kèm chữ `speech_text`, không icon) với cỡ `component.answer_tile.formula_scale` × cỡ chữ ô (cao ít nhất bằng chữ đáp án của khối); công thức rộng hơn ô thì thu nhỏ cho vừa. Khối công thức của `RichContentView` (ví dụ giải từng bước F149) lấy cỡ và màu của biến thể Label đoạn quanh nó (`MathInline.text_variation`). Mọi SVG MathJax được tô thêm nét viền `component.math.stroke` cùng màu (view box nới nửa nét mỗi cạnh) để công thức đậm như font game; texture được raster theo mật độ điểm ảnh thật của cửa sổ (`MathInline.screen_scale`: kích thước cửa sổ / canvas) và vẽ đúng kích thước canvas (`MathInline.drawn_size`). Đoạn có công thức của `RichContentView` cũng ghi font/cỡ/màu của biến thể Label thành nội dung nhãn (`MathText.style_of`). Nơi chỉ hiện chữ (`ctx.text`, nút, tiêu đề/hướng dẫn activity) đọc công thức bằng `speech_text`; chỗ giữ chỗ không có trong bảng bị bỏ. Server cũ (công thức nối sau văn bản) vẫn hiển thị như trước. Một nhãn được vẽ lại khi lần vẽ trước còn chờ SVG (ô đáp án đổi màu/độ rộng): lần vẽ cũ dừng ngay sau khi SVG về (`alive` của `MathText.append_to` được kiểm cả sau `MathInline.append_to`), không thêm ảnh vào nhãn mới và không gỡ font/màu đã push của lần vẽ mới — chạy thật 2026-12-08 từng thấy ô "6 quả, vì 12 : 2 = 612 : 2 = 6".


## 7. Signal conventions

| Quy ước | Ví dụ |
|---|---|
| Signal là sự kiện đã xảy ra, thì quá khứ | `answer_submitted(attempt_id, item_id)`, `zone_loaded(area_id)` |
| Typed signal arguments | `signal party_updated(party: PartyModel)` |
| Kết nối trong code bằng `Callable` (`sig.connect(_on_x)`), không kết nối qua editor cho signal xuyên scene | |
| Child → parent: signal; parent → child: gọi method | |
| Signal toàn cục chỉ qua `EventBus`, có danh sách cố định trong `event_bus.gd` (review khi thêm) | `session_expired`, `network_state_changed(state)` |
| Ngắt kết nối khi node rời cây (`CONNECT_ONE_SHOT` hoặc connect với node owner để Godot tự dọn) | |

## 8. Data-driven loading & Content Cache

### 8.1. Loại dữ liệu tải từ backend

| Dữ liệu | Nguồn | Schema | Cache |
|---|---|---|---|
| Content manifest | `GET /api/v1/game/content-manifest` | OpenAPI `ContentManifest` | ETag; tải khi khởi động và khi vào màn mới (§8.2) |
| Level session (version ghim) | `POST /api/v1/game/levels/{level_id}:start` | OpenAPI `LevelSession` | Chỉ trong bộ nhớ trong màn |
| Quest definitions (version) | snapshot CDN trong manifest hoặc `GET /api/v1/game/quests/{quest_id}/versions/{version}` | [quest.schema.json](../../specs/schemas/quest.schema.json) | Theo `(item_id, version)` — bất biến (ADR-0015/0043), cache vô thời hạn |
| Mini-game config | `GET /api/v1/game/minigames/{config_id}/versions/{version}` | [minigame-config.schema.json](../../specs/schemas/minigame-config.schema.json) | Bất biến theo version |
| NPC dialogue | `GET /api/v1/game/world/npcs/{npc_id}/dialogue` | [npc-dialogue.schema.json](../../specs/schemas/npc-dialogue.schema.json) | Bất biến theo version |
| Item catalog, area list | `GET /api/v1/game/world/manifest` (gộp trong content manifest) | — | ETag + `manifest_version` |
| Media (ảnh, âm thanh, video .ogv) | CDN `media/<sha256>/<variant>.<ext>` (signed URL nếu private) | — | `user://cache/media/<sha256>/` bất biến (ADR-0044) |
| Câu hỏi (render payload) | `/api/v1/learning/activity-attempts/...` | OpenAPI | **Không cache bền**; chỉ giữ trong bộ nhớ trong attempt |
| Asset bundles (PCK) | CDN, URL trong manifest | manifest | `user://cache/pck/<sha256>.pck` |

### 8.2. Content manifest & versioning (ADR-0043)

Client tải **content manifest** của tenant `GET /api/v1/game/content-manifest` (header `If-None-Match: <etag>` → `304` nếu không đổi):

```json
{
  "manifest_version": 1287,
  "tenant_id": "01J...",
  "generated_at": "2026-11-15T08:00:00Z",
  "min_client_version": "0.4.0",
  "items": [
    { "item_type": "quest", "item_id": "01J...", "version_id": "01J...", "version_no": 5,
      "snapshot_url": "https://cdn.../content/quest/01J.../5/9f2c….json", "sha256": "9f2c…" },
    { "item_type": "minigame_config", "item_id": "01J...", "version_id": "01J...", "version_no": 3,
      "snapshot_url": "https://cdn.../content/minigame_config/01J.../3/1ab4….json", "sha256": "1ab4…" }
  ],
  "bundles": [
    { "bundle_id": "zone.learning_zone_math", "version": 7, "url": "https://cdn.../bundles/zone.learning_zone_math/7/<sha256>.pck",
      "sha256": "…", "size_bytes": 18452211, "platforms": ["android","ios","web"], "requires_client": ">=0.4.0" }
  ],
  "areas": [ { "area_id": "learning_zone.math", "scene_ref": "res://zones/learning_zone_math/Zone.tscn", "bundle_id": "zone.learning_zone_math" } ]
}
```

**Khi nào tải manifest:** lúc khởi động (sau bootstrap) và **mỗi khi vào màn/level mới**. Không tải lại giữa màn. Sự kiện realtime `content.manifest.updated` chỉ đặt cờ "có bản mới"; bản mới được áp dụng ở màn kế tiếp.

**Vào màn mới — ghim version:**

```mermaid
sequenceDiagram
  participant G as Godot (SceneRouter + ContentCache)
  participant API as module game
  participant CDN
  G->>API: GET /game/content-manifest (If-None-Match)
  API-->>G: 200 manifest mới | 304
  G->>API: POST /game/levels/{level_id}:start
  API-->>G: level_session_id + content_versions (item → version ghim) + danh sách media/bundle cần
  G->>CDN: tải snapshot/bundle/media còn thiếu theo (item_id, version) / sha256
  G->>G: kiểm tra sha256, preload media của màn, vào màn
  Note over G: Trong màn chỉ dùng content_versions đã ghim
  G->>API: POST /game/levels/{level_session_id}:end (hoặc timeout)
```

- **ContentCache** lưu theo khóa `(item_type, item_id, version_no)` tại `user://cache/content/<item_type>/<item_id>/<version_no>.json` (bất biến, kiểm tra `sha256`), bundle tại `user://cache/pck/<sha256>.pck`, media tại `user://cache/media/<sha256>/<variant>` (ADR-0044). Không bao giờ lẫn version vì khóa có version/hash.
- Học sinh đang ở màn với version cũ tiếp tục thấy nội dung cũ đến khi rời màn, kể cả khi CMS publish bản mới hoặc rollback.
- **Preload màn:** trước khi vào màn, tải đủ snapshot + bundle + media trong danh sách `:start` trả về (ưu tiên biến thể ảnh 1024 px trên mobile, 2048 px trên PC); hiển thị màn hình chờ có tiến trình. Thiếu mạng giữa chừng → thử lại có backoff; không vào màn khi thiếu tài nguyên bắt buộc.
- **Nội dung không cache bền:** câu hỏi đề kiểm tra, render payload của attempt, mọi dữ liệu tenant nhạy cảm — chỉ giữ trong bộ nhớ trong attempt. Answer key không bao giờ xuống client.
- Bundle chỉ chứa **asset và scene** (mesh, texture, audio, scene zone). **Không chứa script thực thi logic mới** [Confirmed] — giảm rủi ro an ninh và tương thích; logic mới đi theo bản build client.
- LRU dọn cache khi vượt ngân sách lưu trữ (Android mặc định 1.5 GB [Confirmed]); không xóa tài nguyên của màn đang chơi.
- Không cache dữ liệu tenant (danh sách lớp, kết quả bài) xuống đĩa trừ settings và bản sao profile tối thiểu để hiển thị offline screen.

## 9. Error handling & offline

| Tình huống | Hành vi client |
|---|---|
| Mất mạng ngắn (< 30s) | Banner "Đang kết nối lại…", RealtimeClient reconnect, chặn thao tác ghi; avatar đứng yên |
| Mất mạng dài | Màn hình chờ kết nối; không cho làm bài offline [Confirmed] (server-authoritative) |
| Đang làm bài khi mất mạng | Câu trả lời đã gửi được server lưu; câu chưa gửi giữ trong hàng đợi bộ nhớ, gửi lại cùng `Idempotency-Key` khi có mạng; attempt resume theo policy (§4.4 Master Prompt) qua `GET /api/v1/learning/activity-attempts/{id}` |
| 401 | `AuthService.refresh()` (single-flight) một lần, lặp lại request; thất bại → xóa token (RAM + `SecureStorage`), `EventBus.session_expired` → Login (nhập mật khẩu) |
| 401 `REFRESH_TOKEN_INVALID` (Resume hoặc refresh) | "Phiên đăng nhập đã hết, em đăng nhập lại nhé." → xóa `SecureStorage` + RAM, về `Login` (điền sẵn username nếu nhớ) (ADR-0086) |
| 401 `REFRESH_TOKEN_REUSED` | Như `REFRESH_TOKEN_INVALID` (server đã thu hồi cả phiên); thêm telemetry `auth_refresh_reused` (không kèm token) |
| 401 `REFRESH_TOKEN_DEVICE_MISMATCH` | Như `REFRESH_TOKEN_INVALID`; xảy ra khi bản ghi `SecureStorage` không thuộc `device_id` hiện tại (ví dụ `user://device_id` bị xóa) |
| 403 `ACCOUNT_NOT_PROVISIONED` | Không thuộc tenant chung và không thuộc tenant SIS nào (ADR-0063): "Tài khoản của em chưa được kích hoạt trong EduWorld. Em hãy nhờ nhà trường kiểm tra nhé."; xóa token (RAM + `SecureStorage`; backend đã thu hồi phiên Keycloak), về `Login` |
| 403 `ACCOUNT_LOCKED` | "Tài khoản đang tạm khóa. Em hãy liên hệ nhà trường." |
| 403 `ACCOUNT_DEACTIVATED` | "Tài khoản không còn hoạt động." |
| 403 `NO_ACTIVE_ENROLLMENT` | "Em chưa được xếp lớp trong năm học này." (không áp dụng tenant chung) |
| 403 `TENANT_ACCESS_DISABLED` | "Trường của em hiện chưa mở EduWorld." |
| 403 `ACCESS_OUTSIDE_ALLOWED_HOURS` | "Bây giờ chưa đến giờ chơi EduWorld." |
| 401 `INVALID_CREDENTIALS` | "Tên đăng nhập hoặc mật khẩu chưa đúng" (+ gợi ý đợi vài phút từ lần sai thứ 3); xóa ô mật khẩu (ADR-0068) |
| 401 `LOGIN_TICKET_INVALID` | "Phiên chọn trường đã hết, em đăng nhập lại nhé" → `Login` |
| 426 `CLIENT_VERSION_UNSUPPORTED` | Màn `UpdateRequired` ("Có bản game mới rồi!", `UpdateService` — §11) mở `store_url` của server/`store_urls` của build, Web tải lại trang, máy dùng chung của trường nhờ thầy cô; giữ refresh token đã lưu (Resume sau khi cập nhật) |
| Resume gặp lỗi mạng / 5xx / 429 | "Đang kết nối…", giữ token, thử lại theo backoff; nút "Đăng nhập bằng tài khoản khác" (= Đăng xuất best effort rồi S01) |
| 429 `LOGIN_QUEUE_BUSY` | "Đang vào lớp…", tự thử lại theo `Retry-After` + jitter |
| 400 `TENANT_HEADER_REQUIRED` | Lỗi lập trình (thiếu header): gửi telemetry `client_bug`, xóa token, về `Login` "Em hãy đăng nhập lại" |
| 403 `TENANT_NOT_SELECTED` | Hiển thị `TenantChoice` từ `choices[]` trong response; chọn xong gọi `/auth/game/tenant:select` với `login_ticket` (không nhập lại mật khẩu) |
| 403 `TENANT_MISMATCH` | Hiếm (tenant của phiên vừa bị gỡ membership, hoặc header sai): xóa token, về `Login` với thông điệp chung "Em hãy đăng nhập lại"; không tiết lộ tài khoản thuộc trường nào |
| 403 `GAME_ACCESS_STUDENT_ONLY` | Màn hình "Tài khoản này dùng cho cán bộ quản lý, không dùng để vào game. Vui lòng dùng trang quản trị EduWorld."; đăng xuất, xóa token |
| 409 `ACTIVE_SESSION_ON_OTHER_DEVICE` | Hộp thoại xác nhận (scene `ui/dialogs/TakeoverConfirm.tscn`): "Tài khoản của em đang được dùng trên {device_label} (hoạt động lúc {last_seen_at}). Nếu tiếp tục ở đây, thiết bị kia sẽ bị đăng xuất." — nút **Tiếp tục ở thiết bị này** / **Hủy**. Lớp 1–5: thêm biểu tượng và câu ngắn. Đồng ý → gọi lại `POST /game/sessions` với `takeover: true` và `Idempotency-Key` **mới** (body khác lần gọi bị 409; dùng lại key cũ → `409 IDEMPOTENCY_KEY_REUSED`); không hỏi lại mật khẩu (ADR-0083). Hủy → `AuthService.logout()` |
| `session.session.replaced` / close 4409 | Dừng gameplay, hộp thoại không tự đóng: "Em đã được đăng xuất vì tài khoản vừa đăng nhập trên thiết bị khác. Nếu không phải em, hãy báo nhà trường hoặc bố mẹ." → xóa token (RAM + `SecureStorage`), không tự reconnect, về `Login` |
| 409 `ATTEMPT_ALREADY_SUBMITTED` | Coi như thành công, tải kết quả |
| 429 | Tôn trọng `Retry-After`; UI làm mờ nút |
| 5xx | Retry theo [GAME_NETWORKING](GAME_NETWORKING.md) §2.3; thông báo chung không lộ chi tiết |
| `maintenance` trong client-config | Màn hình bảo trì, kiểm tra lại mỗi 60s |

Thông điệp lỗi cho lớp 1–5 dùng ngôn ngữ đơn giản + biểu tượng; mã lỗi `code` chỉ hiện trong màn hình "Chi tiết" để nhân sự nhà trường hỗ trợ.

## 10. Settings, i18n & accessibility

- Game **song ngữ** `vi-VN` (mặc định) + `en-US` [Confirmed — ADR-0056]; chi tiết §10.1.
- Nội dung học tập và nội dung game (câu hỏi, hội thoại NPC, quest) đã được bản địa hóa phía backend; client chỉ chọn bản theo ngôn ngữ, không dịch.
- **Theme và token (ADR-0047, [DESIGN_SYSTEM §5](../05-ux/DESIGN_SYSTEM.md#5-game-design-system-godot-3d)):** game dùng **game design system** riêng, không dùng UI admin. `Theme` (`resources/ui/theme/eduworld_theme.tres`), lớp hằng `UiTokens` và resource 3D (`resources/art/generated/`) được **sinh** từ `design/game-tokens/` bằng `make design-tokens`; không sửa tay. Mọi `Control` lấy style từ Theme; không override màu/font/cỡ chữ trong scene (lint `src/game/tools/lint_theme_overrides.gd` chặn trong CI, trừ allowlist). Kiểm tra trực quan bằng scene `UiGallery.tscn` (build debug).
- UI có hai lớp dùng chung Theme: **overlay 2D** (`CanvasLayer`: HUD, panel nhiệm vụ, câu hỏi, chat) và **UI trong không gian 3D** (`SubViewport` → `ViewportTexture` trên mesh/`Sprite3D`; `Label3D` cho nickname) cho bảng tên NPC, bảng câu hỏi gắn trong màn, biển chỉ dẫn.
- Font: font tiêu đề tròn thân thiện + font nội dung dễ đọc, hỗ trợ đầy đủ tiếng Việt có dấu, license OFL (vd. Baloo 2 + Be Vietnam Pro) [Confirmed, Game Director chọn], fallback font trong `Theme`.
- Theme theo grade band (density token): `g1_3` chữ cơ sở 24px, nút ≥ 64px; `g4_5` 22px/56px; `g6_7` 18px/48px; `g8_9` 18px/44px; icon kèm chữ ở lớp nhỏ. Biến thể chọn từ `AppState.player.grade_band`.
- Tùy chọn: cỡ chữ (3 mức), chế độ tương phản cao, giảm chuyển động (tắt camera shake/particle), phụ đề cho mọi audio có lời, âm lượng riêng nhạc/SFX/giọng.
- **Màn Cài đặt S15 (F114):** `scenes/ui/settings/SettingsPanel.tscn` + `settings_panel.gd` (cửa sổ có thanh tiêu đề, cột tab Ngôn ngữ/Đồ họa/Âm thanh/Trợ năng/Thông báo (F123)/Thông tin, Đăng xuất ở đáy, trang cuộn; bố cục ở [STUDENT_GAME_UX_SOCIAL §10](../05-ux/STUDENT_GAME_UX_SOCIAL.md#10-cài-đặt)) chỉ hiển thị và gọi `Settings` (`set_locale`, `set_volume`, `nudge_volume` bước `VOLUME_STEP` 10%, `set_font_scale`, `set_high_contrast`, `set_reduce_motion`, `set_notification_popups` — F123, khóa `ui.notification_popups` của `user://settings.cfg`, mặc định bật) / `QualityManager` (R1). Component dùng chung trong `scenes/ui/components/`: `ToggleSwitch` (CheckButton biến thể `ToggleSwitch`, luôn ghi chữ Bật/Tắt, `accessibility_name` "{tên}: {trạng thái}"), `VolumeRow` (icon + tên, −/+, `HSlider`, nhãn `ValueChip` %), `UiMotion.pop_in` (phóng 0,96 → 1 ≤ 0,2 s, không chạy khi Giảm chuyển động), `UiBuild.scrim(nested)` (lớp phủ `Scrim`/`ScrimNested`). `LogoutConfirm` là Control toàn khung có lớp phủ lồng, focus mặc định ở "Hủy". `ThemeService` cũng gán Theme hiện hành cho Control gốc ngay dưới mỗi `CanvasLayer` (HUD, `Panels`, `Overlays`, `Dialogs` của WorldRoot) khi vào cây và theo mọi lần đổi khối/cỡ chữ/tương phản — Godot 4 không truyền Theme của Window qua `CanvasLayer`, trước F114 các lớp này luôn dùng Theme dự án `g1_3` ở mọi khối; Control gốc có Theme riêng (màn "Xoay ngang") giữ nguyên. Ở chế độ tương phản cao `ThemeService` chép cả bề dày viền của Theme tương phản cao (viền 3 px mọi khối, cạnh dưới giữ theo khối — [DESIGN_SYSTEM §5.2](../05-ux/DESIGN_SYSTEM.md#52-mật-độ-theo-grade-band)).
- Nhắc nghỉ giải lao (`break_reminder`, CHILD_SAFETY): ngưỡng do server gửi trong `PlayerBootstrap.policies.play_time.break_reminder_minutes`; `PlayTimeService` chỉ đếm thời gian phiên liên tục để hiện hộp nhắc (`BreakReminderDialog`), không chặn chơi; chặn ngoài khung giờ do server (`403 ACCESS_OUTSIDE_ALLOWED_HOURS`).

### 10.1. Quốc tế hóa i18n

Theo [ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md). Quy tắc ngôn ngữ của dữ liệu nội dung: [CONTENT_MODEL §8](../02-learning/CONTENT_MODEL.md#8-ngôn-ngữ-nội-dung-và-bản-dịch-adr-0056).

**Hai nguồn chuỗi**

| Nguồn | Ví dụ | Cơ chế |
|---|---|---|
| **Chuỗi UI tĩnh** (đóng gói trong build) | Nút, menu, HUD, thông điệp lỗi, tutorial cố định, tên màn hình | Gettext: `src/game/locale/messages.pot` (sinh tự động) → `vi.po`, `en.po`; nạp bằng `TranslationServer`; trong code dùng `tr("ui.hud.quest_tracker.title")`, trong scene đặt `text` = khóa dịch (auto-translate của `Control` bật) |
| **Chuỗi dữ liệu** (từ backend, `localized_text`/`i18nText`) | Tên vùng, NPC, quest, item, đề bài | `ContentCache` giữ cả `vi` và `en` của snapshot game; helper `L10n.pick(text_dict)` chọn theo locale hiện tại, fallback theo CONTENT_MODEL §8 |

**Quy ước khóa dịch:** `ui.<screen>.<element>[.<state>]` (ví dụ `ui.login.school_code.placeholder`, `ui.quest_journal.empty`, `ui.error.ACCOUNT_LOCKED`). Mã lỗi API ánh xạ khóa `ui.error.<CODE>`; thiếu khóa thì dùng `ui.error.generic`. Khóa bất biến; sửa câu = sửa bản dịch, không đổi khóa.

**Số nhiều và tham số:** dùng `tr_n()` với `Plural-Forms` trong `.po` (tiếng Việt 1 dạng, tiếng Anh 2 dạng); tham số theo tên `{count}`, `{name}` thay bằng `String.format()`. Không ghép câu từ nhiều mảnh.

**Định dạng theo locale** (lớp `LocaleFormat`, không dùng định dạng của OS):

| Kiểu | `vi-VN` | `en-US` |
|---|---|---|
| Số | `1.234,5` | `1,234.5` |
| Ngày | `15/11/2026` | `Nov 15, 2026` |
| Giờ | `14:30` | `2:30 PM` |
| Thời lượng | `3 phút 20 giây` | `3 min 20 s` |
| Số trong đề toán | Theo `content_language` của câu hỏi; ô nhập chấp nhận `,` và `.` | Như cột trái |

**Đổi ngôn ngữ lúc chạy:** Cài đặt → Ngôn ngữ (mặc định theo tenant, lưu vào hồ sơ qua `PUT /game/profile` field `preferred_language`). Đổi ngay không khởi động lại: `TranslationServer.set_locale()` → `EventBus.locale_changed` → các màn đang mở tự cập nhật; NPC đang nói và câu hỏi đang hiển thị giữ ngôn ngữ cũ đến khi chuyển câu/hội thoại tiếp theo (tránh nhảy chữ giữa chừng). Tùy chọn "Hiện tên song ngữ" theo [WORLD_DESIGN §2.4](../01-game-design/WORLD_DESIGN.md#24-tên-song-ngữ-và-quy-tắc-hiển-thị-confirmed--adr-0056).

**Cách nói trung tính cho tenant `common` (F141, quy tắc ở [MULTITENANCY §8.3](../06-architecture/MULTITENANCY.md#83-tenant-chung)):** `TenantWording` (`scripts/core/tenant_wording.gd`) giữ bảng `COMMON_VARIANTS` (khóa gốc → khóa trung tính `<key>.common`, tab chat thế giới → `ui.chat.hub.tab.community`) và danh sách `PRE_LOGIN_KEYS` (chuỗi S01/chọn tenant, chưa biết tenant). `AppState.set_player` gọi `TenantWording.apply(TenantWording.is_common(bootstrap))`: phiên tenant `common` (`is_common_tenant` hoặc `school.is_virtual`) thay mỗi catalog đã nạp (mọi locale) bằng một bản sao của phiên có khóa gốc mang chữ của biến thể, nên `tr()`, nhãn trong scene và khóa ghép đều ra biến thể trung tính mà không sửa từng chỗ gọi; mỗi locale chỉ còn một catalog nên kết quả không phụ thuộc thứ tự TranslationServer duyệt (locale khớp đúng như `vi` lấy catalog đầu, locale vùng như `vi_VN` của game lấy catalog cuối); `clear_player`/tenant khác trả catalog gốc lại. Tên trường sau đăng nhập chỉ qua `TenantWording.school_name()` (rỗng với trường ảo). Test `tests/unit/locale/test_common_tenant_wording.gd` quét `vi.po`/`en.po`: khóa mới có "trường"/"school" mà không có biến thể hay không thuộc `PRE_LOGIN_KEYS` thì fail.

**Cờ hiện "Nhà trường giao" (F141, quy tắc ở [SCHOOL_LMS §4.6](../04-admin-portal/SCHOOL_LMS.md#46-hiện-bài-giao-trong-game-theo-tenant-f141)):** `SchoolAssignmentsGate.enabled(AppState.feature_flags)` — chỉ giá trị `true` tường minh của `feature_flags["learning.school_assignments_in_game"]` mới hiện. HUD, `NextStepHint`, `OnboardingGuide`, `QuestJournal`, `ZoneRoot` (ẩn và tắt vật lý bảng `board.school_assignments`), `NotificationService` (`school_assignments_check`: không toast, `visible_items()` không có, chuông = `unread_count` trừ mục ẩn chưa đọc, hộp thông báo không đánh dấu đã đọc mục ẩn) và `AssignmentService.refresh()` (không gửi `listMyAssignments`) cùng đọc cờ này; không có logic nghiệp vụ ở client.

**Font và bố cục:** Theme có font chính hỗ trợ đầy đủ tiếng Việt có dấu và Latin mở rộng, fallback font cho ký hiệu; không dùng font chỉ có Latin. Mọi `Label`/`Button` thiết kế cho chuỗi dài hơn **35%** so với bản ngắn nhất (autowrap, `text_overrun_behavior = ellipsis` kèm tooltip, không cố định chiều rộng theo chữ). Chữ trong texture 3D (biển hiệu) dùng `Label3D`/`SubViewport` để dịch được, không vẽ chữ vào ảnh.

**Kiểm tra trong CI:**
- `src/game/tools/extract_pot.gd` sinh `.pot`; thiếu khóa trong `vi.po` hoặc `en.po` → lỗi build.
- **Pseudo-localization**: build debug có locale `xx-PS` (chuỗi kéo dài 40% và có dấu `[!! Ẩnh Ẹxẗ !!]`) để phát hiện chuỗi hardcode và tràn chữ; chạy chụp ảnh các màn chính ở `vi`, `en`, `xx-PS` (visual regression).
- Lint scene: `Label.text` không phải khóa dịch (trừ allowlist số/ký hiệu) → cảnh báo.
- Telemetry `i18n.missing_key` ở runtime (không hiển thị khóa thô cho học sinh).

### 10.2. Hiển thị, stretch và hướng màn hình (F113)

Quy tắc UX (ngang trên mọi nền tảng, không bố cục dọc, màn "Xoay ngang" khi cửa sổ dọc) do [STUDENT_GAME_UX §2](../05-ux/STUDENT_GAME_UX.md#2-nền-tảng-và-hướng-màn-hình) sở hữu; mục này chỉ ghi cài đặt client.

| Cài đặt | Giá trị | Ghi chú |
|---|---|---|
| Canvas cơ sở | `display/window/size/viewport_width` × `viewport_height` = 1280×720, `window/stretch/mode = canvas_items`, `aspect = expand` | Không đổi lúc chạy; cửa sổ khác 16:9 mở rộng canvas logic theo chiều dài hơn (844×390 → 1558×720) |
| Hướng màn hình native | `display/window/handheld/orientation = 4` (`DisplayServer.SCREEN_SENSOR_LANDSCAPE`) | Android (`screenOrientation`) và iOS (`UISupportedInterfaceOrientations` = Landscape Left + Right) sinh từ cài đặt này; preset Android/iOS không ghi đè (không tùy chọn hướng, `additional_plist_content` không chứa danh sách hướng) — kiểm bởi `tests/unit/core/test_orientation_config.gd` |
| Cửa sổ dọc (Web, hoặc cửa sổ bất kỳ cao > rộng) | Autoload `OrientationGuard` (§4) + `OrientationPolicy` | Nối `root.size_changed`; dọc → đặt hệ số `OrientationPolicy.prompt_content_scale` (canvas cạnh ngắn 720 — 16/9 cho cửa sổ dọc: chữ như trên canvas ngang của cùng máy, sắc nét vì font oversampling theo content scale; `CanvasLayer.scale` làm chữ nhỏ nhòe nên không dùng), `RotatePrompt` neo toàn khung trên `CanvasLayer` lớp 120, Theme mật độ lớn nhất `g1_3` (giữ cỡ chữ/tương phản người dùng), SceneTree dừng; ngang/vuông → ẩn, trả hệ số cũ, bỏ dừng. UI game phía sau tự xếp lại theo canvas tạm rồi trở lại, không tải lại |
| Chế độ `compact` — điện thoại (F125) | `OrientationGuard` + `CompactPolicy` (thuần) → `AppState.set_compact` → `ThemeService.set_compact` | Mỗi lần cửa sổ đổi cỡ: cạnh ngắn / `DisplayServer.screen_get_scale()` (+ chiều cao bàn phím ảo) < `eduworld/ui/compact_short_side` → `compact`; hệ số `content_scale_factor` của chế độ = canvas cao `component.compact.logical_height` (844×390 → 1168×540), ghi chỉ khi khác; Theme `compact` của khối (`UiTokens.COMPACT_THEME_PATHS`), `UiBuild.target()` theo chế độ, `density_changed`/`compact_changed` cho màn xếp lại; màn "Xoay ngang" hiện thì hệ số của nó thắng, ẩn thì trả hệ số của chế độ (không còn nhớ hệ số trước đó). Ngưỡng/giá trị: [STUDENT_GAME_UX §2](../05-ux/STUDENT_GAME_UX.md#2-nền-tảng-và-hướng-màn-hình), [DESIGN_SYSTEM §5.2](../05-ux/DESIGN_SYSTEM.md#52-mật-độ-theo-grade-band) |
| Chạy sau màn nhắc | `ApiClient`, `RealtimeClient`, `LifecycleWatcher` `PROCESS_MODE_ALWAYS`; heartbeat game session dùng `ClientClock.wait` (timer `process_always`) | Request đang bay hoàn tất, WebSocket vẫn poll, đăng xuất khi rảnh trên máy dùng chung vẫn chạy; scene game không xử lý, không nhận input, giữ nguyên trạng thái |
| Khóa ngang trình duyệt | Shell: trong handler "Chơi" trên thiết bị cảm ứng (`pointer: coarse`) thử `requestFullscreen()` → `screen.orientation.lock('landscape')`; game: `JavaScriptBridge.eval` thử `lock` khi chuyển sang dọc | Lỗi/không hỗ trợ (iOS Safari, máy tính, không có cử chỉ) bỏ qua im lặng |

### 10.3. Âm thanh (AudioDirector, F137)

Quy tắc trải nghiệm và bảng âm thanh theo màn ở [STUDENT_GAME_UX §8a](../05-ux/STUDENT_GAME_UX.md#8a-âm-thanh-trong-game); quy tắc sư phạm (giảm/tắt nhạc khi học, khi kiểm tra) ở [LEARNING_EXPERIENCE §9.1](../02-learning/LEARNING_EXPERIENCE.md#91-âm-thanh-khi-học-và-khi-kiểm-tra); asset, manifest, lint ở [WORLD_RENDERING §8.4](WORLD_RENDERING.md#84-âm-thanh-nguồn-manifest-lint-f137); ngân sách ở [PERFORMANCE_BUDGET §8, §11](PERFORMANCE_BUDGET.md#8-ngân-sách-asset); quyết định ở [ADR-0106](../adr/ADR-0106-am-thanh-game-phu-hop-giao-duc-va-nguon-cc0-mit.md).

| Thành phần | Trách nhiệm |
|---|---|
| `AudioCatalog` (`scripts/core/audio_catalog.gd`, thuần) | Đọc `res://resources/audio/audio_catalog.json`: id → file, loại (`music`/`ambience`/`sfx`/`ui`/`stinger`), bus, `bundle_id` (lõi hay gói vùng), `loop`; id lạ → `null` + log WARN (không lỗi). Không chứa nội dung học tập (R2) |
| `AudioDirector` (autoload #10) | Nhận **ngữ cảnh âm thanh** chứ không nhận file: `set_context(context_id)` (zone/màn: `hub`, `zone.<area_id>`, `arena`, `boss`, `learning`, `exam`, `menu`, `login`), `play_ui(event)`, `play_event(event)`, `set_ambience(id)`. Nhạc: hai `AudioStreamPlayer` luân phiên trên bus `Music`, crossfade `audio_music_crossfade`; cùng id → không khởi động lại; file nhạc/ambience stream (`AudioStreamOggVorbis` nạp khi vào vùng, giải phóng khi rời) |
| Giảm/tắt nhạc | Lý do theo ngăn xếp: `voice` (lồng tiếng, "Đọc to", thoại NPC — giảm `audio_voice_duck_db`, trả lại sau giọng), `listening` (bài nghe F066 — tắt, giữ `duck_music` hiện có), `exam` (`AppState.blocking_activity` là bài kiểm tra/thi hoặc activity/thử thách có `time_limit_seconds` — tắt nhạc và ambience, chỉ giữ âm thanh UI tối thiểu). Còn lý do nào thì nhạc không trở lại |
| SFX pool | Tối đa `audio_sfx_max_voices` `AudioStreamPlayer` trên bus `SFX`; quá thì bỏ tiếng ưu tiên thấp (UI tap) trước tiếng phản hồi học tập; cùng một sự kiện không phát chồng trong 80 ms; SFX ≤ 1 s nạp sẵn |
| Stinger sự kiện | Lên cấp, hoàn thành quest, nhận thưởng, thắng/thua trận, boss bị hạ: phát trên `SFX`, nhạc giảm tạm thời; khi `Settings.reduce_motion` bật thì gain `audio_reduced_motion_stinger_gain` và bỏ lớp "fanfare" dài, chỉ giữ một nốt ngắn |
| Âm lượng, tắt tiếng | Mọi player chỉ phát qua bus `Music`/`SFX`/`Voice` (không bus riêng, không bỏ qua `Settings`); bus 0% → không phát (không tốn CPU giải mã); app vào nền (`NOTIFICATION_APPLICATION_PAUSED`/tab ẩn) → tạm dừng nhạc/ambience, không phát chuông |
| Tín hiệu hình | Mỗi `play_event` có cặp hiển thị do màn gọi sẵn (icon/chữ/hiệu ứng); `AudioDirector` không là nguồn thông tin duy nhất (NFR-A11Y-001). Test kiến trúc kiểm mỗi event trong catalog có khóa `visual_cue` |
| Dự phòng | Thiếu file (gói vùng chưa tải, lỗi giải mã) → im lặng có log, game chạy tiếp; tiếng đúng/sai sinh bằng code `MiniGameFeedbackSfx` (F073) giữ làm dự phòng khi catalog chưa có file tương ứng |
| Scene | Zone scene khai `music_id`, `ambience_id` (export, dữ liệu); màn gọi `AudioDirector` qua intent `EventBus.audio_requested` hoặc service — scene không giữ `AudioStreamPlayer` riêng (trừ bước chân gắn nhân vật, `FootstepEmitter`, tắt mặc định ở preset Thấp) |

**Hiện thực client (2026-11-29, F137 T006–T011, T013–T018, T025–T034, T036–T042):**

- **API của `AudioDirector`** (scene chỉ gọi các hàm này hoặc phát `EventBus.audio_requested(event)`): `enter_zone(area_id, music_id, ambience_id)` (ZoneRoot gọi khi vào vùng; `music_id` lạ/trống → `hub`), `set_context(id)` (S01/S02 `menu`), `push_music(key, id)` / `pop_music(key)` (lớp nhạc đè: activity player `learning`, mini-game `background_music_id`, boss/Arena theo `AppState.blocking_activity` `boss`/`battle`; id không có trong catalog → giữ nhạc), `voice_started(source)` / `voice_finished(source)` (VoiceOverPlayer, "Đọc to" TTS), `duck_music(reason, on)` (API F066 giữ nguyên), `set_timed(key, on)` (activity/thử thách có `time_limit_seconds`), `set_blocking_activity` (nối `AppState.blocking_activity_changed`: `exam` → im lặng), `set_background(on)` (`NOTIFICATION_APPLICATION_PAUSED/RESUMED`, `FOCUS_OUT/IN` — tab Web ẩn), `play(event)` / `play_ui(event)` / `play_feedback(has_verdict, is_correct)` / `play_minigame(kind)` / `play_sample(bus_key)`.
- **Lớp thuần** (test không cần audio server): `AudioCatalog` (`scripts/core/audio_catalog.gd`), `AudioDuckStack`, `AudioContextResolver` (bảng S01–S18 của STUDENT_GAME_UX §8a dạng dữ liệu, test so với tài liệu), `AudioSfxPool` (chặn lặp 80 ms, ưu tiên `feedback` > `stinger` > `ui` > `world`).
- **Âm thanh UI dùng chung**: `AudioDirector` nối `SceneTree.node_added` — mọi `BaseButton` phát `ui_tap` khi bấm (tab `ui_tab`, nút "Đóng" để `ui_close`), nút mờ không phát; `EventBus.ui_requested`/`ui_closed` → `ui_open`/`ui_close`; `EventBus.level_up_shown` → `level_up`; không màn nào tự giữ player.
- **Tham số** (project settings, giá trị ở CONFIG_DEFAULTS): `eduworld/audio/music_crossfade` (1,5 s), `voice_duck_db` (−12), `sfx_max_voices` (8), `reduced_motion_stinger_gain` (−6), `footstep_gain_db` (−10, bước chân "rất nhỏ"). Giảm nhạc dưới giọng đạt mức trong 0,25 s; stinger cắt bằng fade 0,2 s khi bài kiểm tra bắt đầu.
- **Web**: nhạc chỉ bắt đầu sau lần chạm/phím đầu (`require_interaction` trên `OS.has_feature("web")`).
- **Stream theo gói**: nhạc/ambience nạp trên luồng phụ (`ResourceLoader.load_threaded_request`; `menu`/`hub` bắt đầu nạp ngay khi mở game), bài cũ chạy tiếp tới khi bài mới sẵn sàng rồi mới crossfade — đổi vùng không tốn khung hình cho giải mã (đo: lời gọi âm thanh chậm nhất 4,7 ms, `tests/perf/test_audio_hub_perf.gd`); nạp xong được bỏ khỏi bộ nhớ khi rời vùng, bỏ khỏi bộ nhớ khi rời vùng (trừ gói `core`); file chưa có trên máy (gói vùng chưa tải) → `hub` thay nhạc vùng, ambience im; đếm `audio_missing_<kind>` / `audio_decode_failed_<kind>` qua `AppState.queue_telemetry` (không tên file). Hai file dữ liệu `resources/audio/audio_catalog.json` và `assets/audio/audio_manifest.json` có trong `include_filter` của mọi preset export (không phải resource nên phải khai). File `.ogg.import` được commit; nhạc/ambience bật `loop` khi nạp.
- **Allowlist `AudioStreamPlayer`**: `src/game/tools/audio/player_allowlist.txt` (AudioDirector, FootstepEmitter, player bài nghe F066, VoiceOverPlayer, dự phòng `MiniGameFeedbackSfx`); test `tests/unit/audio/test_audio_boundaries.gd`.
- **Bước chân**: `FootstepEmitter` (`scripts/player/footstep_emitter.gd`) do `PlayerController` (nhân vật của chính em) thêm vào; nhịp `walk` 0,5 s / `run` 0,32 s; cỏ ở các vùng, đá ở Hub/Exam/Arena; phát qua `AudioDirector` (bus `SFX`, gain bước chân). Công tắc `Settings.footsteps` (`[audio] footsteps` −1 theo preset / 0 / 1).
- **Trang Giấy phép**: mục "Âm thanh" sinh lúc chạy từ manifest (`SettingsPanel.audio_credits()`: nguồn — tác giả (license), không gõ tay).

## 11. Build & export pipeline

Release 1.0 chỉ export **Web, Android, iOS** ([ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md), [Confirmed — owner 2026-11-24]): không có export preset, bộ cài, ký Authenticode, auto-update hay adapter DPAPI cho Windows; PC phòng máy chơi bản Web.

| Nền tảng | Trạng thái | Template | Ghi chú |
|---|---|---|---|
| Android 9+ arm64-v8a | Pilot trở đi, phát triển từ Phase 1 (ADR-0013) | Mobile renderer (Vulkan), dự phòng Compatibility; ETC2/ASTC | Keystore ký app inject từ CI secret; plugin `AndroidKeystoreSecureStorage` (ADR-0086, không cần permission runtime); file phiên loại khỏi Auto Backup (`dataExtractionRules`/`allowBackup=false`); không có intent filter/deep link đăng nhập (đăng nhập bằng form trong game, ADR-0068); AAB cho store, APK cho MDM trường |
| Web | Pilot trở đi (ADR-0013, ADR-0079 Rejected); build CI từ Phase 2, phát hành cùng pilot | Compatibility renderer, single-threaded export, preset tối đa Trung bình | Kích thước tải đầu và bộ nhớ theo [PERFORMANCE_BUDGET](PERFORMANCE_BUDGET.md) §11, §14; zone tải lười; đăng nhập bằng form trong game qua `fetch` (không redirect OIDC, ADR-0068); refresh token chỉ trong RAM (`MemoryOnly`, ADR-0086) — tải lại tab phải đăng nhập lại; hosting qua CDN |
| iOS 15+ arm64 | Pilot trở đi (ADR-0013, ADR-0079 Rejected); pipeline ký + TestFlight trước pilot | Mobile renderer, ASTC | Đăng nhập bằng form trong game (ADR-0068, không `ASWebAuthenticationSession`); refresh token trong Keychain `AfterFirstUnlockThisDeviceOnly`, không iCloud Keychain sharing, không cần entitlement thêm (ADR-0086); ký + TestFlight từ CI (runner macOS); phát hành App Store |

Pipeline CI (GitHub Actions, workflow `godot.yml` lọc path `src/game/**`, `design/**` — [DEPLOYMENT §10](../11-operations/DEPLOYMENT.md)):

```mermaid
flowchart LR
  T[make design-tokens-check\nTheme/UiTokens/art generated khớp nguồn] --> A
  A["lint: gdlint + typed check + lint_theme_overrides"] --> B[GdUnit4 headless]
  B --> C[import assets --headless]
  C --> D["export Android · Web · iOS"]
  D --> E[build PCK zone bundles + manifest + sha256]
  E --> F[upload artifact / CDN staging]
  F --> G["smoke test: boot → login mock → hub"]
```

- Chạy Godot headless trong container có phiên bản Godot + export templates khóa cứng.
- `client_version` = SemVer, nhúng vào `Config` lúc build; build number = `github.run_number`.
- `export_presets.cfg` có đúng 3 preset phát hành: "Android" (arm64-v8a, Android 9+), "iOS" (arm64, iOS 15+, bundle `vn.eduworld.game`), "Web" (Compatibility, đơn luồng, không GDExtension). Cả ba có cùng feature `eduworld_production`, chỉ đóng gói `config/env/production.json`, và loại cùng một danh sách (mock, test, tool, scene debug, pseudo-locale, `web/*`). File không chứa mật khẩu, team id Apple hay provisioning profile; CI ghi đè qua biến môi trường hoặc job ký trên runner macOS (F133 T002, T019).
- Bản Web dùng shell riêng `src/game/web/shell.html`. Shell kiểm WebGL 2 trước khi tải engine (thiếu thì hiện trang thông báo); Chrome/Edge được hỗ trợ chính thức, trình duyệt khác chỉ có banner, không bị chặn. Shell giữ heap wasm theo [PERFORMANCE_BUDGET §14](PERFORMANCE_BUDGET.md) (dành 512 MiB ở lần tăng đầu, không quá 1 GiB) và chỉ khởi động engine (âm thanh) sau tương tác đầu. Màn chờ là nhận diện EduWorld (F096): nền trời + đồi của S01, logo Tia Sáng + "EduWorld", Mây (SVG nội tuyến cùng hình `CloudyMascot`) nói câu trạng thái trong bong bóng ("Đang chuẩn bị thế giới cho em…" / "Getting your world ready…" theo ngôn ngữ trình duyệt), thanh tiến độ bo tròn (phần trăm đã tải; khi chưa biết kích thước thì chạy qua lại nhẹ, đứng yên khi `prefers-reduced-motion`); không ảnh bitmap, không logo Godot, không tải thêm file. Màu và cỡ chữ lấy từ `shell_tokens.css`, sinh từ token game (gồm `--ew-component-{logo,backdrop,mascot,progress}-*`). Bản Web nằm ở origin khác API: CORS theo [DEPLOYMENT §9](../11-operations/DEPLOYMENT.md#9-cdn-và-phân-phối-godot-client).
- Lời nhắc xoay ngang của shell (F113): khi cửa sổ dọc ở trạng thái `checking`/`loading`/`ready`/`starting`, màn chờ hiện "Xoay ngang điện thoại để chơi nhé!" (icon điện thoại xoay vẽ SVG nội tuyến như `design/icons/game/rotate_phone.svg`, Mây dùng lại hình của màn chờ, vi/en theo ngôn ngữ trình duyệt, chỉ biến `shell_tokens.css`); trang thông báo không hỗ trợ/lỗi không bị che; "Chơi" trên thiết bị cảm ứng thử toàn màn hình + khóa ngang (§10.2). Cửa sổ ngang từ 2:1 trở lên (điện thoại cầm ngang) dùng Mây nhỏ (1/3 `--ew-component-mascot-size`) để logo, câu trạng thái và "Chơi" vừa khung. Lời nhắc nằm trong màn chờ nên tự hết khi engine chạy — sau đó `OrientationGuard` hiện màn nhắc của game. Test: `src/game/web/tests/shell.test.mjs`, `shell.browser.test.mjs`.
- Mỗi target export kiểm tra có adapter `SecureStorage` đúng nền tảng (Android/iOS native; Web `MemoryOnly`) — thiếu thì build fail (F133, ADR-0086): `scripts/godot/check-secure-storage.mjs` (Android: plugin Keystore trong dex, manifest có `android:dataExtractionRules` + `android:fullBackupContent` trỏ `res/xml/data_extraction_rules.xml`/`backup_rules.xml` của plugin — loại `secure/`, `cache/` khỏi sao lưu đám mây và chuyển thiết bị; iOS: có `IosKeychainSecureStorage`, không `keychain-access-groups`/iCloud; Web: có `MemoryOnly`, trang không dùng localStorage/sessionStorage/IndexedDB/cookie).
- **Script phát hành** (`scripts/godot/`, F133): `export.sh <android|ios|web>` (APK + AAB cho Android; iOS chỉ trên macOS) chạy `gen-config.mjs` đóng dấu `client_version` (tag `client/vX.Y.Z`, ngoài tag `0.0.0-ci.<run>`) + `build_number` vào `config/env/production.json` rồi khôi phục file đã commit; `scan-artifact.sh --platform=<…>` (mẫu cấm của `src/game/tools/scan_artifact.sh`: client `eduworld-game-backend`, endpoint token Keycloak, intent filter/redirect OAuth, khóa riêng, nội dung câu hỏi/answer key — cộng kiểm kho bảo mật); `check-build-size.mjs` (ngưỡng đọc từ [PERFORMANCE_BUDGET §11](PERFORMANCE_BUDGET.md), báo cáo Markdown); `build-bundles.sh` + `sign-manifest.mjs` (gói vùng theo khóa hash, chỉ mục ký — [`bundle-index.schema.json`](../../specs/schemas/bundle-index.schema.json), manifest phát hành — [`client-release-manifest.schema.json`](../../specs/schemas/client-release-manifest.schema.json)); `smoke.sh` (client-config → đăng nhập học sinh QA → phiên → Hub); `publish-web.mjs` (CDN theo thư mục phiên bản, quy tắc `deploy/cdn/play/headers.yaml`). Job tương ứng trong `godot.yml`: [DEPLOYMENT §10.2](../11-operations/DEPLOYMENT.md#102-workflow-và-path-filter).
- **Cập nhật client** (`UpdateService`, `scenes/bootstrap/UpdateRequired.tscn`): `426 CLIENT_VERSION_UNSUPPORTED` hoặc `getClientConfig.update_required`/phiên bản dưới `min_client_version` → màn "Có bản game mới rồi!" với **một** nút: Android/iOS "Cập nhật ngay" mở `store_url` của server, không có thì `store_urls` của build (chỉ link https); Web "Tải lại trang"; máy Android dùng chung của trường hoặc không có link "Nhờ thầy cô cập nhật" + "Thử lại". Không có tự cập nhật/installer (ADR-0101).
- **Nội dung vùng và phòng máy** ([PERFORMANCE_BUDGET §10.1](PERFORMANCE_BUDGET.md#101-ngân-sách-phòng-máy-classroom-budget-confirmed)): `ManifestVerifier` kiểm chữ ký RSA-SHA256 (khóa `manifest_public_key`) và hình dạng của chỉ mục gói/manifest phát hành — sai thì bỏ cả file; `ContentDownloader` lấy gói theo thứ tự cache thiết bị → gói cài sẵn của gói APK trường (`res://preinstalled`, không chép, không xóa) → cache LAN (`lan_cache_url`, chỉ khóa nội dung công khai theo hash) → CDN, kiểm SHA-256 mọi gói, xóa LRU khi cache vượt `build_size`, gửi `content_download` (`source`, `bytes`); `PrefetchScheduler` (máy Android dùng chung, trong `offhours_prefetch_window`, không chế độ dữ liệu thấp) tải trước gói của các khối trong `device.cfg` từ chỉ mục ký — GET công khai, không token; `BandwidthProbe` bật chế độ dữ liệu thấp dưới `low_data_bandwidth_threshold`. `device.cfg` (`[device]`): `shared_device`, `lan_cache_url` (http(s), ≤ 2048, không query — sai thì bỏ qua + cảnh báo), `low_data_mode`, `preinstalled_bundles_dir` (≤ 512), `grade_bands`; bản Web không có `device.cfg`.

## 12. Testing

| Loại | Công cụ | Phạm vi |
|---|---|---|
| Unit | GdUnit4 | `login_form.gd` (xóa mật khẩu sau gửi, map lỗi), `auth_service.gd` với `FakeSecureStorage` (Resume OK/401/lỗi mạng, ghi đè token sau rotation, xóa khi Đăng xuất, `shared_device` → `MemoryOnly`, refresh single-flight), `backoff.gd`, `ws_envelope.gd`, answer models, `QuestService` với `FakeApiClient`, interpolation buffer |
| Scene test | GdUnit4 scene runner | Question renderer nhận render payload → tạo response đúng định dạng; mini-game lifecycle |
| Contract | Fixture JSON sinh từ `specs/` | Parse mọi response mẫu OpenAPI/AsyncAPI không lỗi; validate quest/minigame example theo JSON Schema trong CI |
| Integration | Headless client + backend docker compose | Login qua `/auth/game/login` (Keycloak test realm, user test) → bootstrap → mọi request có `X-Tenant-Id` → vào hub → làm 1 quest; kiểm tra log client không chứa mật khẩu/token; thoát rồi mở lại → tự vào hub qua Resume (TC-AUTH-082) |
| Performance | Kiểm tra import asset + cảnh benchmark headless trong CI (frame time CPU, draw call, tam giác qua `RenderingServer`); thiết bị lab thật mỗi milestone | Không vượt ngân sách [PERFORMANCE_BUDGET](PERFORMANCE_BUDGET.md) §7–§8 quá 5%; AC-PERF-001…011 |
| Theme / UI | `UiGallery.tscn` chụp ảnh từng density + lint override | Không màu/font hardcode trong `.tscn`; ảnh UI Gallery so với baseline (DESIGN_SYSTEM §9) |
| Renderer parity | Chụp ảnh zone/nhân vật mẫu trên Mobile, Forward+, Compatibility | Sai khác vượt ngưỡng SSIM → cảnh báo cho Art/Game Director [Confirmed] |
| Lớp vật lý (F148) | `tools/lint_physics_layers.gd` trong `make godot-lint` (khác `lint_layers.gd` — lint tầng kiến trúc R1/G-4) + scene test `test_camera_block.gd` | Tên lớp `world`/`camera_block`, mask camera, body `Bounds` và hình học thật của 12 vùng ([WORLD_RENDERING §2.1](WORLD_RENDERING.md#21-lớp-vật-lý-f148)) |

Mục tiêu: service layer coverage ≥ 70% [Confirmed]; mọi bug liên quan dữ liệu nghiệp vụ phải có test tái hiện.

## 13. Mã mẫu

### 13.1. `ApiClient` (rút gọn)

```gdscript
# scripts/networking/api_client.gd
class_name ApiClientImpl
extends Node

signal request_failed(problem: Dictionary)

const MAX_RETRIES := 3
var _base_url: String
var _auth: AuthServiceImpl

func setup(base_url: String, auth: AuthServiceImpl) -> void:
	_base_url = base_url
	_auth = auth

## Trả về Dictionary { ok: bool, status: int, data: Variant, problem: Dictionary }
func request_json(method: HTTPClient.Method, path: String, body: Variant = null,
		idempotency_key: String = "") -> Dictionary:
	var attempt := 0
	var refreshed := false
	while true:
		var token: String = await _auth.get_access_token()
		var headers := PackedStringArray([
			"Authorization: Bearer %s" % token,
			"Content-Type: application/json",
			"Accept: application/json, application/problem+json",
			"X-Client-Version: %s" % Config.client_version,
			"X-Device-Id: %s" % Device.id,
		])
		if _auth.tenant_id != "":                       # ADR-0065: bắt buộc sau bootstrap
			headers.append("X-Tenant-Id: %s" % _auth.tenant_id)
		if idempotency_key != "":
			headers.append("Idempotency-Key: %s" % idempotency_key)
		var http := HTTPRequest.new()
		http.timeout = 15.0
		add_child(http)
		var payload := "" if body == null else JSON.stringify(body)
		http.request(_base_url + path, headers, method, payload)
		var res: Array = await http.request_completed
		http.queue_free()
		var status: int = res[1]
		var text := (res[3] as PackedByteArray).get_string_from_utf8()
		var parsed: Variant = JSON.parse_string(text) if text != "" else null
		if status >= 200 and status < 300:
			return { "ok": true, "status": status, "data": parsed, "problem": {} }
		if status == 401 and not refreshed:
			refreshed = true
			if await _auth.refresh():
				continue
			EventBus.session_expired.emit()
		var retryable := res[0] != HTTPRequest.RESULT_SUCCESS or status in [502, 503, 504]
		# Chỉ retry request an toàn hoặc có Idempotency-Key
		if retryable and attempt < MAX_RETRIES and (method == HTTPClient.METHOD_GET or idempotency_key != ""):
			attempt += 1
			await get_tree().create_timer(Backoff.delay(attempt)).timeout
			continue
		var problem: Dictionary = parsed if parsed is Dictionary else { "status": status, "code": "NETWORK_ERROR" }
		request_failed.emit(problem)
		return { "ok": false, "status": status, "data": null, "problem": problem }
	return {}
```

### 13.2. Đăng nhập bằng form trong game qua backend (ADR-0068)

```gdscript
# scripts/authentication/auth_service.gd (trích)
const SESSION_KEY := "eduworld.game.session"
var tenant_id := ""                                     # tenant của phiên (ADR-0065), lưu cùng refresh token
var _access_token := ""                                 # access token CHỈ trong RAM
var _refresh_token := ""                                # RAM + SecureStorage (thiết bị cá nhân) — ADR-0086
var _access_expires_at := 0.0
var _is_refreshing := false                             # single-flight
@onready var _store: SecureStorage = SecureStorageFactory.create(Config.shared_device)  # MemoryOnly khi shared_device/Web

## Khởi động: Resume bằng token đã lưu (ADR-0086). Trả { ok, code }; ok=false + code rỗng → không có token, hiện S01.
func resume() -> Dictionary:
	var saved: Dictionary = _load_saved()
	if saved.is_empty():
		return { "ok": false, "code": "" }
	var res: Dictionary = await Api.post_public("/api/v1/auth/game/token:refresh",
		{ "refresh_token": saved["refresh_token"], "device_id": Device.id,
		  "client_version": Config.client_version, "mode": "resume" },
		{ "X-Tenant-Id": saved["tenant_id"] })
	if res.ok:
		_apply_tokens(res.data, res.data["bootstrap"]["tenant_id"])
		AppState.apply_bootstrap(res.data["bootstrap"])
		return { "ok": true }
	var code: String = res.problem.get("code", "NETWORK_ERROR")
	if res.status in [401, 403]:
		_clear()                                          # REFRESH_TOKEN_* / tài khoản / tenant → xóa, hiện S01
	return { "ok": false, "code": code }              # lỗi mạng/5xx/429/426: giữ token

## Trả { ok, code, choices, login_ticket, retry_after }. Không tạo game session (ADR-0083) — gọi GameSessionService.create() sau khi ok.
func login(username: String, password: String) -> Dictionary:
	var body := {
		"username": username.strip_edges(),
		"password": password,                            # không log, không telemetry
		"device_id": Device.id,
		"client_version": Config.client_version,
		"locale": Settings.locale(),
	}
	var res: Dictionary = await Api.post_public("/api/v1/auth/game/login", body)  # không Authorization, không X-Tenant-Id
	body.clear()                                        # best effort xóa mật khẩu khỏi bộ nhớ
	return _handle_login_response(res)

func select_tenant(login_ticket: String, chosen_tenant_id: String) -> Dictionary:
	var res: Dictionary = await Api.post_public("/api/v1/auth/game/tenant:select",
		{ "login_ticket": login_ticket, "tenant_id": chosen_tenant_id })
	return _handle_login_response(res)

func _handle_login_response(res: Dictionary) -> Dictionary:
	if res.ok:
		var d: Dictionary = res.data
		# GameLoginResponse {tokens, bootstrap}, không có game_session_id
		_apply_tokens(d["tokens"], d["bootstrap"]["tenant_id"])  # ApiClient gắn X-Tenant-Id từ tenant_id
		AppState.apply_bootstrap(d["bootstrap"])
		return { "ok": true }
	var p: Dictionary = res.problem
	return { "ok": false, "code": p.get("code", "NETWORK_ERROR"), "choices": p.get("choices", []),
		"login_ticket": p.get("login_ticket", ""), "retry_after": res.get("retry_after", 0) }

signal _refresh_done(ok: bool)

func refresh() -> bool:                                 # single-flight; gọi qua backend vì client là confidential
	if _is_refreshing:
		return await _refresh_done                      # dùng chung kết quả, không gửi token cũ lần hai (tránh REFRESH_TOKEN_REUSED)
	_is_refreshing = true
	var res: Dictionary = await Api.post_public("/api/v1/auth/game/token:refresh",
		{ "refresh_token": _refresh_token, "device_id": Device.id, "mode": "renew" }, { "X-Tenant-Id": tenant_id })
	var ok: bool = res.ok
	if ok:
		_apply_tokens(res.data, tenant_id)              # rotation: token mới ghi đè SecureStorage
	elif res.status == 401:
		_clear()
	_is_refreshing = false
	_refresh_done.emit(ok)
	return ok

func logout() -> void:                                  # nút Đăng xuất; thoát game trên thiết bị cá nhân KHÔNG gọi hàm này
	await _session_service.end()                        # GameSessionService (RefCounted, §4): :end game session trước (best effort); logout không đóng game session
	await Api.post_public("/api/v1/auth/game/logout", { "refresh_token": _refresh_token })  # best effort
	_clear()

func _apply_tokens(t: Dictionary, tid: String) -> void:
	_access_token = t["access_token"]
	_refresh_token = t["refresh_token"]
	_access_expires_at = Time.get_unix_time_from_system() + float(t["expires_in"]) - 30.0
	tenant_id = tid
	var rec := JSON.stringify({ "refresh_token": _refresh_token, "tenant_id": tid,
		"saved_at": Time.get_datetime_string_from_system(true) })
	if _store.save(SESSION_KEY, rec.to_utf8_buffer()) != OK:
		Log.warn("secure_storage_write_failed")           # không kèm token; tiếp tục với RAM

func _load_saved() -> Dictionary:
	var raw: PackedByteArray = _store.load(SESSION_KEY)
	var v: Variant = JSON.parse_string(raw.get_string_from_utf8()) if raw.size() > 0 else null
	if v is Dictionary and v.has("refresh_token") and v.has("tenant_id"):
		return v
	if raw.size() > 0:
		_store.erase(SESSION_KEY)                         # bản ghi hỏng → xóa
	return {}

func _clear() -> void:
	_access_token = ""; _refresh_token = ""; tenant_id = ""
	_store.erase(SESSION_KEY)
```

```gdscript
# scripts/authentication/game_session_service.gd (trích) — POST /game/sessions sau đăng nhập (ADR-0031, ADR-0083)
signal takeover_required(other_device: Dictionary)
var game_session_id := ""

## Trả { ok, code }; code = ACTIVE_SESSION_ON_OTHER_DEVICE → UI hỏi rồi gọi start(true)
func start(takeover: bool = false) -> Dictionary:
	var body := { "client_platform": Device.platform, "client_version": Config.client_version, "takeover": takeover }
	# Idempotency-Key mới cho mỗi lần gọi: lần takeover có body khác lần bị 409
	var res: Dictionary = await Api.request_json(HTTPClient.METHOD_POST, "/api/v1/game/sessions", body, Uuid.v7())
	if res.ok:
		game_session_id = res.data["game_session_id"]
		return { "ok": true }
	if res.status == 409 and res.problem.get("code", "") == "ACTIVE_SESSION_ON_OTHER_DEVICE":
		takeover_required.emit(res.problem.get("other_device", {}))  # không hỏi lại mật khẩu
	return { "ok": false, "code": res.problem.get("code", "NETWORK_ERROR") }

func end() -> void:
	if game_session_id != "":
		await Api.request_json(HTTPClient.METHOD_POST, "/api/v1/game/sessions/%s:end" % game_session_id)
		game_session_id = ""
```

Ghi chú: game không xác thực chữ ký token; **xác thực có thẩm quyền do backend thực hiện** khi nhận access token (ADR-0008). `Api.post_public` dùng cùng pool `HTTPRequest`, tắt ghi body vào log debug cho mọi path `/auth/game/*`.

## 14. Quyết định chi tiết đã chốt (owner 2026-11-20)

- Certificate pinning trong Godot (Android/iOS — không có bản desktop, ADR-0101) cho tên miền API và realtime [Confirmed, ADR-0068]: dùng `TLSOptions.client(trusted_chain)` với `trusted_chain` chỉ gồm CA phát hành chứng chỉ của tên miền API (CA chính + một CA dự phòng), đóng gói trong build; xoay chứng chỉ lá không cần cập nhật client; đổi CA phải phát hành build mới chứa CA mới trước khi đổi và nâng `min_client_version`. Web không pin (HSTS, `certificate_pinning`) [Confirmed — owner 2026-11-20].
- Danh sách GPU/SoC cần ép Compatibility hoặc preset Thấp nằm trong `client-config.device_profiles` (dữ liệu cấu hình, không build lại client); khảo sát thiết bị trường pilot (OQ-04) và benchmark Phase 1 chỉ cập nhật danh sách [Confirmed — owner 2026-11-20].
- Device Authorization Grant cho máy dùng chung: ngoài Release 1.0 (ADR-0063).
- `SecureStorage` cho Windows/macOS/Linux: không làm (Release 1.0 không phát hành các nền tảng này, F133, ADR-0101); Web chỉ giữ refresh token trong RAM (ADR-0086 mục 1) [Confirmed].
