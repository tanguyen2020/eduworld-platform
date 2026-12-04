# Specification Quality Checklist: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Purpose**: Kiểm chất lượng spec trước khi lập kế hoạch (`/speckit.plan`) · **Created**: 2026-12-04 · **Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Không có chi tiết hiện thực trong spec.md ngoài tên operation, khóa danh mục và component dùng chung mà portal tiêu thụ — chi tiết ở plan.md
- [x] Tập trung vào giá trị cho nhân sự nhà trường, biên tập nội dung và đội platform
- [x] Mọi mục bắt buộc đã điền

## Requirement Completeness

- [x] Không còn marker [NEEDS CLARIFICATION] (quyết định "chốt hết" ở Clarifications)
- [x] FR có mã PRD đúng: FR-CMS-009, FR-CMS-010, FR-CMS-012, FR-CMS-018, FR-CMS-003, FR-LMS-002, FR-LMS-011; NFR-A11Y-003, NFR-I18N-001, NFR-I18N-003, NFR-MAINT-007 — không tạo mã FR mới
- [x] Mọi tiêu chí viết theo EARS, kiểm thử được
- [x] Có tiêu chí cho phân quyền hiển thị (F143-AC-05, F143-AC-11, F143-AC-15), phạm vi tenant (F143-AC-09, F143-AC-13), không số giả (F143-AC-11), accessibility (F143-AC-22)
- [x] Success criteria đo được và không phụ thuộc công nghệ
- [x] Edge case đã liệt kê
- [x] Phạm vi và "Ngoài phạm vi" rõ ràng (không billing/gói giá; không nội dung hoãn)
- [x] Phụ thuộc và giả định đã ghi

## Feature Readiness

- [x] Mỗi user story có Independent Test
- [x] Không tham số CONFIG_DEFAULTS mới
- [x] Không mâu thuẫn tài liệu sở hữu và ADR hiện hành (ADR-0027 một portal, ADR-0047 Ant Design + token, ADR-0090 danh mục không đổi, ADR-0098 Tailwind tiền tố `tw-`)

## Notes

- Nhóm điều hướng đặt ở portal để không đổi contract danh mục (kéo theo backend/DB); test bảo đảm phủ đúng một lần.
