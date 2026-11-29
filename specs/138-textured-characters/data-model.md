# Data Model: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

## 1. Entity

Không áp dụng cho database — F138 không thêm bảng, cột hay contract server. Dữ liệu là file trong repo client:

| Thực thể | Nơi lưu | Trường chính | Ghi chú |
|---|---|---|---|
| `CharacterPart` | `src/game/assets/models/chr/textured/<category>_<name>_a.glb` | node mesh `<slot>_LOD0/1/2` (trang phục: `top_LOD0`, `bottom_LOD0`, `shoes_LOD0`, …), skin `kid_base` (8 joint: `root`, `hips`, `chest`, `head`, `arm_l`, `arm_r`, `leg_l`, `leg_r`), material theo tên `chr_skin`/`chr_hair`/`chr_cloth`, không ảnh nhúng | `category` ∈ `chr`; tên theo [CHARACTER_SYSTEM §4.2](../../docs/01-game-design/CHARACTER_SYSTEM.md#42-nhân-vật-có-texture-f138) |
| `ClipSet` | `…/textured/anim_kid_a.glb` | skin `kid_base` + mesh nhỏ nhất bắt buộc của glTF (không hiển thị), 22 animation glTF (bộ v2, CHARACTER_SYSTEM §4.2): `idle`, `walk`, `run`, `jump`, `fall`, `land`, `sit`, `wave`, `celebrate`, `cheer`, `clap`, `dance`, `thank`, `apologize`, `nod`, `shake_head`, `think`, `sad_gentle`, `interact`, `pick_up`, `open`, `touch_board`; `extras`: `loop`, `face` ("t biểu_cảm|…"), `ground_speed` (m/s, `walk`/`run`); mỗi animation có channel `rotation` 8 joint + `translation`/`scale` của `root` + `scale` của `chest` | Lặp: `idle`, `walk`, `run`, `fall`, `sit` (ghi ở `extras.loop` của animation) |
| `CharacterAtlas` | `…/textured/chr_kit_a_albedo.png` | 512×512 RGBA; RGB màu (ô token, mặt anime), A = mặt nạ tô (255 = nhân màu da/tóc của avatar, 0 = giữ màu) | Sinh bằng `chr_atlas.py` từ token, MIT |
| `ModelManifest` | `src/game/assets/models/model_manifest.json` | `schema_version`; `packs{<id>: page_url, download_note, author, license, license_evidence, license_file, pack_sha256, version, retrieved}`; `files[]{path, kind, budget_class, license, derivative_license, author, sources[{pack, file, source_sha256}], sha256, generator{script, recipe, blender}, review{agent_checked, owner_approved}}` | JSON Schema `tools/blender/schemas/model-manifest.schema.json`, mọi chuỗi có `maxLength`/`pattern`/`enum` (R28) |
| `CharacterRecipe` | `src/game/tools/blender/chr_recipe.json` | `source_pack`, `pack_sha256`, `target_height_m`, `subdivision`, `lod`, `parts{<item_id>: {source, slot, classes, colors{<class>: <token>}}}`, `faces`, `npcs`; v2: `rest_arm` (tư thế nghỉ), `refine` (bo tròn theo phần cơ thể), `lod_tris` (mục tiêu tam giác theo LOD), `hair.<id>.shape` (thao tác dáng tóc), `accessories.acc_cap_star` (nắn mũ theo tóc), `anim` (clip, độ dài, mặt, tham số dáng đi) | Dữ liệu dựng, không vào bản build |
| `kind` | — | `character_part`, `character_face`, `character_clips`, `character_npc`, `texture` | |
| `budget_class` | — | `character` (tổng avatar theo `character_asset_budget`), `character_texture` (atlas 512²) | F140 thêm `prop_small`, `prop_large`, `building`, `vegetation`, `terrain` |

## 2. Vòng đời / trạng thái

- Asset: `candidate` (pack trong thư mục tạm) → `built` (file trong repo + bản ghi manifest, `review.agent_checked = true`) → `approved` (`review.owner_approved = true`) → `integrated` (client dùng khi có, dự phòng khi không).
- Client (tích hợp): mỗi slot `textured` khi `.glb` có và nạp được, ngược lại `fallback_code_mesh`.

## 3. Quy tắc kiểm tra dữ liệu

- Mọi `.glb`/`.png` dưới `assets/models/**/textured/` có đúng một bản ghi; `sha256` khớp; `license`, license pack ∈ {`CC0-1.0`, `MIT`}; `license_file` tồn tại.
- `character`: tổng tam giác tổ hợp nặng nhất ≤ `character_asset_budget` ở `_LOD0/1/2`; joint ≤ 60; ảnh hưởng ≤ 4 (bộ này: ≤ 2); material ≤ 3; ảnh nhúng = 0. `character_texture`: PNG lũy thừa 2, ≤ 512².
- Rig: đúng 8 joint tên `kid_base`, cha như `KidSkeleton.BONE_PARENTS`, rest rotation đơn vị (sai số 1e-4).
- Không file `.blend`, `.fbx`, `.obj`, `.zip` dưới `src/game/assets/`.

## 4. Event / outbox

| Event | Vai trò | Ghi chú |
|---|---|---|
| — | Không áp dụng | Asset client, không domain event |
