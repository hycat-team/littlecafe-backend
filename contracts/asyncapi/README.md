# AsyncAPI và JSON Schema

Exchange chuẩn là `littlecafe.events`, kiểu topic. Mỗi consumer sở hữu queue riêng, retry có giới hạn và DLQ riêng. Envelope phải có `messageId`, `eventType`, `eventVersion`, `occurredAt`, `producer`, `traceId` và `payload`.

Các event thông báo Identity là những channel đầu tiên; chỉ thêm event sau khi owner, schema, idempotency và chiến lược replay được duyệt.

