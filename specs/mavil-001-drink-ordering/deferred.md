# Deferred — Đặt đồ uống (Drink ordering)

Công việc phát hiện khi làm Đặt đồ uống nhưng **không thuộc feature này**.
Không mục nào ở đây chặn việc đóng feature này và không mục nào là task của
feature này.

## Entries

### D-01 — Voucher/promotion khi hủy order

- **Vấn đề**: Quy tắc “hủy order đã thanh toán đủ điều kiện → tạo voucher giá trị
  tương đương order cho account” chưa có requirement/workflow/DEC đã duyệt.
- **Vì sao ngoài phạm vi**: Voucher là capability mới, ảnh hưởng data model,
  ledger/price snapshot, refund policy và contract; không thuộc WF-002.
- **Điều kiện gỡ**: Team chốt requirement + workflow + decision (mô hình voucher,
  ownership, stacking, hạn dùng, tác động refund/ledger) và tạo Spec Kit spec riêng.
- **Ảnh hưởng task đã tick**: Không.

### D-02 — Hoàn một phần sau khi bắt đầu pha chế

- **Vấn đề**: Chính sách hoàn một phần khi hủy sau khi quán đã bắt đầu pha chế
  chưa được chốt trong WF-002/BR-010.
- **Vì sao ngoài phạm vi**: Feature này chỉ xử lý hoàn 100% trước prep hoặc khi
  quán không thể phục vụ; không tự quyết policy hoàn một phần.
- **Điều kiện gỡ**: Có DEC mới cho policy hoàn sau prep, sau đó bổ sung state/test.
- **Ảnh hưởng task đã tick**: Không (các test hiện tại chỉ cover trước prep).

### D-03 — Menu published/capacity

- **Vấn đề**: Order cần đọc menu/giá và pickup slot; feature Menu chưa được
  implement.
- **Vì sao ngoài phạm vi**: Clarification chốt Menu là Spec Kit spec tiếp theo;
  order chỉ dùng `MenuReader` contract.
- **Điều kiện gỡ**: Feature Menu publish contract + implementation; thay
  `UnavailablePorts` bằng adapter thật trong DI.
- **Ảnh hưởng task đã tick**: T020, T030, T049 dùng stub/fail-closed; E2E chưa
  verify được cho đến khi Menu có thật.

### D-04 — Payment/refund feature

- **Vấn đề**: Order cần xác nhận payment, cash receipt và refund obligation;
  feature payment/refund chưa được implement.
- **Vì sao ngoài phạm vi**: Clarification chốt payment/refund là feature riêng;
  order chỉ dùng `PaymentPort`/`RefundPort`.
- **Điều kiện gỡ**: Feature payment/refund cung cấp contract + adapter; cập nhật
  `UnavailablePorts` trong DI và chạy E2E payment/refund.
- **Ảnh hưởng task đã tick**: T023, T049 dùng fail-closed/stub; E2E payment chưa
  verify được.

### D-05 — Identity auth middleware

- **Vấn đề**: Handler/route cần `USER_ID`, roles kèm `branchId` trong context;
  Identity chưa có middleware xác thực/authorization.
- **Vì sao ngoài phạm vi**: AuthN/AuthZ thuộc feature Identity; order chỉ tiêu thụ
  context do Identity set.
- **Điều kiện gỡ**: Identity middleware set actor context; sau đó làm T019/T024/
  T025/T028/T031/T036/T037/T038.
- **Ảnh hưởng task đã tick**: Use case đã test bằng `dto.Actor`; HTTP handler/E2E
  chưa verify được.

### D-06 — Assignment checker

- **Vấn đề**: Staff fulfillment cần assignment tại branch; feature assignment
  chưa có implementation.
- **Vì sao ngoài phạm vi**: Assignment thuộc Identity/Experience theo quyết định
  hiện hành; order chỉ dùng `AssignmentChecker`.
- **Điều kiện gỡ**: Contract/implementation assignment có thật; thay fail-closed
  adapter và chạy test fulfillment thật.
- **Ảnh hưởng task đã tick**: T029 dùng fake/fail-closed; E2E Staff chưa verify.
