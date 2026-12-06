# Specification Quality Checklist: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Purpose**: Kiểm chất lượng spec trước khi lập kế hoạch (`/speckit.plan`) · **Created**: 2026-12-06 · **Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Không có chi tiết hiện thực trong spec.md ngoài tên operation, enum, hằng và action mà contract/danh mục đã công bố — chi tiết ở plan.md
- [x] Tập trung vào giá trị cho System Admin (xem và gỡ gán mọi loại dữ liệu platform trên portal)
- [x] Mọi mục bắt buộc đã điền

## Requirement Completeness

- [x] Không còn marker [NEEDS CLARIFICATION] (6 câu chốt: 3 [Confirmed — owner "chốt hết"] theo ADR/quy tắc có sẵn, 3 [Proposed] phương án an toàn nhất)
- [x] FR có mã PRD đúng: FR-CMS-015, FR-ORG-012 — không tạo mã FR mới
- [x] Mọi tiêu chí viết theo EARS, kiểm thử được
- [x] Có tiêu chí cho authorization (F146-AC-06, F146-AC-11), idempotency (F146-AC-04), lỗi backend (F146-AC-05), định tuyến module sở hữu (F146-AC-08…10), không mở rộng phạm vi (F146-AC-07)
- [x] Success criteria đo được (19/19 loại, 0 lệch, ≤ 5 thao tác)
- [x] Edge case đã liệt kê
- [x] Phạm vi và "Ngoài phạm vi" rõ ràng (Thùng rác `boss`, `assignment`, ô tìm theo tên, clone); không có nội dung hoãn
- [x] Phụ thuộc và giả định đã ghi

## Feature Readiness

- [x] Mỗi user story có Independent Test
- [x] Không có tham số mới (không cần đăng ký CONFIG_DEFAULTS)
- [x] Không mâu thuẫn tài liệu sở hữu và ADR hiện hành: ADR-0029 (chỉ System Admin gán, không clone dữ liệu học sinh), ADR-0028 (Thùng rác), ADMIN_PORTAL §3.7/§3.8; điều chỉnh về F145 Clarifications (Thùng rác `boss`) ghi rõ lý do kiểm được trong mã

## Notes

- Khoảng trống hiện thực của F057 (FR-CMS-015), không mở phạm vi mới (R34). Backend không đổi; chỉ thêm test hồi quy.
