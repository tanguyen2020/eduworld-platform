# Specification Quality Checklist: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Purpose**: Kiểm chất lượng spec trước khi lập kế hoạch (`/speckit.plan`) · **Created**: 2026-11-29 · **Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Không có chi tiết hiện thực trong spec.md ngoài tên khóa flag, operation và khóa dịch mà client/portal tiêu thụ — chi tiết ở plan.md
- [x] Tập trung vào giá trị cho học sinh, nhà trường và System Admin
- [x] Mọi mục bắt buộc đã điền

## Requirement Completeness

- [x] Không còn marker [NEEDS CLARIFICATION]
- [x] FR có mã PRD đúng: FR-LMS-014, FR-ORG-019 (mới, cấp trong PRD), FR-LMS-006, FR-ORG-007
- [x] Mọi tiêu chí viết theo EARS, kiểm thử được
- [x] Có tiêu chí cho authorization (F141-AC-10), tenant isolation (F141-AC-12), audit (F141-AC-11), mặc định an toàn (F141-AC-02, F141-AC-03)
- [x] Success criteria đo được và không phụ thuộc công nghệ
- [x] Edge case đã liệt kê
- [x] Phạm vi và "Ngoài phạm vi" rõ ràng; không có nội dung hoãn
- [x] Phụ thuộc và giả định đã ghi

## Feature Readiness

- [x] Mỗi user story có Independent Test
- [x] Tham số dùng tên CONFIG_DEFAULTS (`learning.school_assignments_in_game` đăng ký cùng MR)
- [x] Không mâu thuẫn tài liệu sở hữu và ADR hiện hành (ADR-0090 feature flag; ADR-0104 mục 5 "Nhà trường giao rỗng" nay phụ thuộc cờ — ghi ở SCHOOL_LMS §4.6 và FR-AUTH-033)

## Notes

- Dùng lại feature flag F015 thay vì bảng/endpoint riêng để giữ một nơi cho cờ tính năng theo tenant (R33) — cùng chỗ với `social.friends_enabled`.
