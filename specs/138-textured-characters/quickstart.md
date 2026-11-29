# Quickstart: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F068 (rig, clip, mặt sinh bằng code), F070 (`AvatarBuilder`, S02, Tủ đồ), F096/F137 (trang Giấy phép), F133 (export, `check-build-size.mjs`).
- Máy dựng asset: Blender 4.5 LTS (`blender --version` → `4.5.x LTS`); Node 20+ (`npm ci --prefix scripts` trong worktree).
- Pack: tải Kenney "Mini Characters" từ trang [research.md](research.md) vào một **thư mục tạm mới ngoài repo**, giải nén ở đó; đối chiếu `pack_sha256` của manifest. Không mở file nào trong pack bằng tay; không mở `.blend`.
- Tích hợp: Godot 4.x của repo, chạy `res://scenes/bootstrap/bootstrap.tscn` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); backend local cho S02/Tủ đồ (`make up`, `make seed`, `make up-app`), tài khoản `hs.an.3a`, `hs.dung.7a`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `make godot-models-build SRC=<thư mục pack>` | Đủ `.glb` + atlas theo bảng tên; log in số tam giác/xương/material; không mở `.blend` | F138-AC-01, F138-AC-02 |
| 2 | Chạy lại lệnh 1 | Mọi file trùng sha256 với lần trước | F138-AC-01 |
| 3 | `node --test src/game/tools/blender/tests/` | Pass toàn bộ (lint, parser, asset thật) | F138-AC-03…AC-05, AC-08…AC-11, AC-13…AC-16 |
| 4 | `node src/game/tools/blender/lint_models.mjs` | 0 vi phạm; in tổ hợp avatar nặng nhất theo LOD | F138-AC-09, F138-AC-10 |
| 5 | Sửa một byte của `chr_hair_bob_a.glb`, chạy lint | Exit 1, báo sha256 lệch đúng file | F138-AC-09 |
| 6 | `make godot-models-previews` rồi xem `specs/138-textured-characters/screenshots/` | Contact sheet dáng người × màu da, tóc × màu tóc, trang phục, phụ kiện, mặt, LOD, khung hình mọi clip, MP4 turntable và clip | F138-AC-06, AC-07, AC-14, AC-15, AC-17 |
| 7 | (Tích hợp) `hs.an.3a` lần đầu vào game → S02 chọn preset, đổi tóc/màu tóc/da/trang phục | Preview là model có texture, đổi màu tức thì, vào Hub đúng ngoại hình | F138-AC-18, F138-AC-19 |
| 8 | (Tích hợp) Xóa `chr_outfit_rain_a.glb` khỏi bản build, trang bị áo mưa | Áo mưa hiện bằng mesh sinh bằng code, các slot khác vẫn có texture, không lỗi | F138-AC-18 |
| 9 | (Tích hợp) Chạy, nhảy, rơi từ bậc, ngồi ghế, vẫy tay, vỗ tay | Clip đúng trạng thái, chuyển mượt `chr_anim_blend_time`, mặt đổi theo trạng thái, chớp mắt | F138-AC-20, F138-AC-21 |
| 10 | (Tích hợp) Mở Hub trên Web (Compatibility) và Android (Mobile) | Cel shading + viền mực giống nhau, blob shadow trên Web | F138-AC-22 |
| 11 | (Tích hợp) Cài đặt → Thông tin → Giấy phép | Mục đồ họa liệt kê Kenney Mini Characters, CC0, sinh từ manifest | F138-AC-24 |
| 12 | (Tích hợp) `ZoneBenchmark --area=main_hub --avatars=40` trên Android tầm trung + Web | ≤ `scene_budget_hub`, ≥ 30 FPS p10 ≥ 27 | F138-AC-25, AC-27 |
| 13 | (Tích hợp) Export Web, `check-build-size.mjs` | Tải đầu ≤ 40 MB, nhân vật lõi ≤ `chr_textured_core_budget` | F138-AC-26 |
| 14 | (Tích hợp) Vào Quảng trường gặp Bưu tá Nhím | NPC dùng `chr_npc_postie_a` khi có | F138-AC-28 |

## 3. Lệnh test tự động

```bash
node --test src/game/tools/blender/tests/          # parser GLB/PNG, lint, schema, asset thật
node src/game/tools/blender/lint_models.mjs        # lint repo (CI)
make godot-models-build SRC=<pack dir>             # dựng lại (cần Blender 4.5 LTS)
make godot-models-previews                          # ảnh xem trước (cần Blender)
make godot-test                                     # GdUnit4 (tích hợp)
make godot-export-check                             # export + ngân sách (tích hợp)
```

## 4. Bằng chứng cần nộp

- Log dựng (số liệu từng file), kết quả `node --test`, `lint_models.mjs`; sha256 hai lần dựng; ảnh/MP4 trong `screenshots/` (agent đã xem, owner duyệt); khi tích hợp: GdUnit4, ảnh parity, bảng benchmark, size-check.
