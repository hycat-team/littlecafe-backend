# Deferred — Menu catalog

Công việc phát hiện khi làm Menu catalog nhưng **không thuộc feature này**.
Không mục nào ở đây chặn việc đóng feature này và không mục nào là task của
feature này.

## Entries

### D-01 — Order integration port extension

- **Vấn đề**: Order branch hiện có `MenuReader` với `GetItems`/`ValidatePickupSlot`;
  Menu catalog cần `GetEffectiveMenu` + `ReservePickupSlot`/`ReleasePickupSlot`.
- **Vì sao ngoài phạm vi**: Code order nằm trên `feat/drink-ordering`, không phải
  feature Menu; sửa order branch từ menu branch sẽ vi phạm 1 feature/1 branch.
- **Điều kiện gỡ**: Khi order feature resume/merge, mở rộng port theo
  `contracts/order-integration.md`, thêm adapter gọi menu use case và test tích hợp.
- **Ảnh hưởng task đã tick**: Không (menu chưa implement).

### D-02 — Identity auth middleware

- **Vấn đề**: Handler menu cần actor/role/branch từ Identity; hiện chưa có
  middleware set context.
- **Vì sao ngoài phạm vi**: AuthN/AuthZ thuộc Identity.
- **Điều kiện gỡ**: Identity middleware sẵn sàng; làm T042 và handler tests.
- **Ảnh hưởng task đã tick**: Không.

### D-03 — Branch existence/status contract

- **Vấn đề**: Menu cần xác nhận branch tồn tại/active; branch do Identity sở hữu.
- **Vì sao ngoài phạm vi**: Branch lifecycle thuộc Identity.
- **Điều kiện gỡ**: Identity cung cấp branch read/validate contract; thay
  `BranchReader` fail-closed bằng adapter thật.
- **Ảnh hưởng task đã tick**: Không.

### D-04 — Order feature migration/contract/package coordination

- **Vấn đề**: Order feature đang mở và đã có migration/contract/package order;
  menu feature cũng cần migration/contract/package order.
- **Vì sao ngoài phạm vi**: Đây là quan hệ giữa hai feature, không phải code menu.
- **Điều kiện gỡ**: Developer chọn merge order trước hoặc exception; feature sau
  rebase và regenerate. Không sửa migration/contract của feature kia.
- **Ảnh hưởng task đã tick**: Không.
