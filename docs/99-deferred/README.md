# Nội dung deferred — không thuộc version này

> Trạng thái: Approved · Phiên bản: 1.1 · Owner: Technical Architect · Cập nhật: 2026-12-06 (ADR-0110: tích hợp SIS qua API, webhook, đồng bộ theo lịch, đồng bộ khi đăng nhập) · 2026-11-15
> Liên quan: [ADR-0082](../adr/ADR-0082-spec-driven-development-va-noi-dung-deferred.md) · [ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md) · [ADR-0072](../adr/ADR-0072-bo-vai-tro-giao-vien-hoc-sinh-tu-hoc-kiem-duyet-tap-trung.md) · [specs/_deferred](../../specs/_deferred/README.md)

> [!WARNING]
> **AI coding agent không đọc thư mục này để triển khai.** Nội dung ở đây là thiết kế tham khảo cho phiên bản sau, không có feature spec, không nằm trong codegen hay lint contract. Mở lại phải có ADR mới (ADR-0082 mục 3).

## 1. Mục đích và phạm vi

Lưu thiết kế của các nội dung **không làm trong version này**, tách khỏi cây tài liệu chính để không bị triển khai nhầm.

| Nội dung | Lý do | Tài liệu |
|---|---|---|
| Kỹ năng viết: tự luận, rubric, hàng đợi chấm | Không làm (ADR-0072, ADR-0082) | [WRITTEN_RESPONSE_RUBRIC](WRITTEN_RESPONSE_RUBRIC.md) |
| Kỹ năng nói: ghi âm, chấm bài nói | Không làm (ADR-0072, ADR-0082) | [SPEAKING_ASSESSMENT](SPEAKING_ASSESSMENT.md) |
| Pháp lý: rà soát luật bảo vệ dữ liệu cá nhân, consent, DPIA, quy định game cho người dưới 18 tuổi | Chưa có trong version này (ADR-0082; ADR-0077 hoãn) | [LEGAL_COMPLIANCE](LEGAL_COMPLIANCE.md) |
| Tích hợp SIS ngoài nhập CSV: pull API `contract_v1`, webhook, đồng bộ theo lịch, conformance kit/`sis-mock`, màn SIS connection/sync run, tra cứu/đồng bộ SIS khi đăng nhập (code F017 giữ trong repo, tắt mặc định) | Hoãn (owner 2026-12-06, ADR-0110); nhập CSV vẫn làm — [SIS_INTEGRATION](../09-identity/SIS_INTEGRATION.md) | [SIS_CONTRACT_SYNC](SIS_CONTRACT_SYNC.md) |

Schema và ví dụ liên quan nằm ở [specs/_deferred](../../specs/_deferred/README.md).
