# Specification Quality Checklist: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Purpose**: Kiểm chất lượng spec trước khi lập kế hoạch (`/speckit.plan`) · **Created**: 2026-12-06 · **Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Không có chi tiết hiện thực trong spec.md ngoài tên operation, enum, hằng và bảng mà contract/tài liệu đã công bố — chi tiết ở plan.md
- [x] Tập trung vào giá trị cho System Admin (không còn lựa chọn luôn lỗi; backend không lưu quy tắc gán mặc định vô dụng)
- [x] Mọi mục bắt buộc đã điền

## Requirement Completeness

- [x] Không còn marker [NEEDS CLARIFICATION] (6 câu chốt: 4 [Confirmed — owner "chốt hết"] theo ADR-0029, DATABASE_DESIGN §2.14/§2.17, SCHOOL_LMS §4.1, ADMIN_PORTAL §3.7; 2 [Proposed] phương án an toàn nhất)
- [x] FR có mã PRD đúng: FR-CMS-015, FR-ORG-012, FR-LMS-002 — không tạo mã FR mới
- [x] Mọi tiêu chí viết theo EARS, kiểm thử được
- [x] Có tiêu chí cho authorization (F147-AC-04), không ghi gì khi từ chối (F147-AC-02, AC-03), lớp bảo vệ bên sở hữu (F147-AC-05), dữ liệu cũ (F147-AC-06), chống lệch (F147-AC-01, AC-07), không mở rộng phạm vi (F147-AC-09)
- [x] Success criteria đo được (0 lựa chọn luôn lỗi, 0 lời gọi facade/ghi, 0 lệch)
- [x] Edge case đã liệt kê
- [x] Phạm vi và "Ngoài phạm vi" rõ ràng (clone/Thùng rác bài giao, CHECK, enum); không có nội dung hoãn
- [x] Phụ thuộc và giả định đã ghi (F146 Done trước)

## Feature Readiness

- [x] Mỗi user story có Independent Test
- [x] Không có tham số mới (không cần đăng ký CONFIG_DEFAULTS)
- [x] Không mâu thuẫn tài liệu sở hữu và ADR hiện hành: ADR-0029 (chỉ dữ liệu platform gán được), ADR-0095 (bài giao theo trường/khối), ADR-0028 (Thùng rác không đổi); không breaking contract (enum giữ nguyên)

## Notes

- Khoảng trống hiện thực của F045/F057 (FR-CMS-015) phát hiện khi viết F146; không mở phạm vi mới (R34). F146-AC-01 được ghi chú trỏ tới F147-AC-07 (tập chống lệch bỏ thêm `assignment`).
