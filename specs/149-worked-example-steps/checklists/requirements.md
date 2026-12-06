# Specification Quality Checklist: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Purpose**: Kiểm chất lượng spec trước khi lập kế hoạch (`/speckit.plan`) · **Created**: 2026-12-06 · **Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Không có chi tiết hiện thực trong spec.md ngoài tên operation, schema, khóa dịch và thành phần client mà contract/tài liệu đã công bố — chi tiết ở plan.md
- [x] Tập trung vào giá trị cho học sinh lớp 1–9 (xem lời giải từng bước ngay sau câu sai, có lồng tiếng cho lớp 1–3)
- [x] Mọi mục bắt buộc đã điền

## Requirement Completeness

- [x] Không còn marker [NEEDS CLARIFICATION] (8 câu chốt: phần đã có trong CONTENT_MODEL §8.1/§9.1/§9.2, QUESTION_BANK §2, LEARNING_EXPERIENCE §5.1, ADR-0043/ADR-0055 ghi [Confirmed — owner "chốt hết"]; đường giao, `worked_example_block_id`, trình bày cộng dồn, lồng tiếng qua `VoiceOverPlayer`, learning material ghi [Proposed] — phương án an toàn, ít xáo trộn nhất)
- [x] FR có mã PRD đúng: FR-CNT-020, FR-QB-013, FR-EXR-003, FR-CNT-017, FR-CNT-019; NFR-A11Y-001 — không tạo mã FR mới
- [x] Mọi tiêu chí viết theo EARS, kiểm thử được
- [x] Có tiêu chí cho không lộ đáp án/LaTeX (F149-AC-02, AC-04), cô lập tenant + phân quyền (F149-AC-04), ghim version (F149-AC-05), contract không breaking + `maxLength` (F149-AC-07), lỗi (F149-AC-12), token/khóa dịch (F149-AC-13)
- [x] Success criteria đo được (100% bước đúng thứ tự, 0 khóa cấm, số lần bấm, 0 breaking)
- [x] Edge case đã liệt kê
- [x] Phạm vi và "Ngoài phạm vi" rõ ràng (learning material, NPC trước bài mới, TTS, evidence); không có nội dung hoãn
- [x] Phụ thuộc và giả định đã ghi (F024, F027, F030, F031, F063)

## Feature Readiness

- [x] Mỗi user story có Independent Test
- [x] Tham số chỉ từ CONFIG_DEFAULTS/tài liệu sở hữu (`media_signed_url_ttl`, 1–8 bước, cỡ chữ NFR-A11Y-001); không tham số mới
- [x] Không mâu thuẫn tài liệu sở hữu và ADR hiện hành: ADR-0043 (ghim version), ADR-0044 (media có chữ ký), ADR-0055 (không LaTeX tới game), ADR-0047 (token); contract chỉ cộng thêm

## Notes

- Bản vá seed dev 2026-12-06 (`summary` của "worked-mul7") giữ nguyên làm dự phòng khi lesson không có ví dụ (F149-AC-08).
- Câu hỏi mở F149-1 (đích learning material) chờ owner; không chặn F149.
