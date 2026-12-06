# Specification Quality Checklist: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

**Purpose**: kiểm chất lượng spec trước khi lập plan · **Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Spec mô tả hành vi và tiêu chí (camera giữ khoảng cách, không vào tường/nhân vật), chi tiết cài đặt nằm ở plan.md
- [x] Tập trung giá trị người dùng (học sinh luôn thấy nhân vật từ sau lưng, không thấy bên trong đầu hay tường)
- [x] Mã FR/NFR chỉ từ PRD (FR-GAME-003, FR-GAME-009, NFR-COMP-001, NFR-COMP-004)

## Requirement Completeness

- [x] Không còn [NEEDS CLARIFICATION]; điểm tài liệu có ghi [Confirmed] kèm nguồn, điểm tài liệu chưa có ghi [Proposed] với lựa chọn an toàn nhất (Session 2026-12-06)
- [x] Mỗi tiêu chí F148-AC-* theo EARS và kiểm được (scene test, lint, ảnh, chạy thật)
- [x] Tham số trỏ về tài liệu sở hữu (`camera_distance` CONFIG_DEFAULTS; góc nghiêng CHARACTER_SYSTEM §3; `camera_collision_margin` = giá trị đã có, đăng ký [Proposed])
- [x] Edge case có tiêu chí
- [x] Phạm vi và ngoài phạm vi rõ ràng (không pinch, auto-follow, hội thoại, làm mượt)
- [x] Phụ thuộc (F062, F068, F093, F094, F096) và quan hệ với F140 ghi rõ

## Feature Readiness

- [x] Mọi AC có task test trong tasks.md
- [x] User story độc lập, có Independent Test
- [x] Success criteria đo được
