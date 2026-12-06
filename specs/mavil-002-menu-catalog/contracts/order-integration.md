# Order integration contract — Menu catalog

**Feature**: `specs/mavil-002-menu-catalog` | **Date**: 2026-12-04

Menu và Order cùng thuộc Commerce/Order module, nên tích hợp qua **application
interface nội bộ**, không qua gRPC/HTTP. Tài liệu này chốt interface để feature
order (đang pause) mở rộng port tương ứng khi resume.

## Interface dự kiến

```go
type EffectiveMenuItem struct {
    MenuItemID     uuid.UUID
    Name           string
    EffectivePrice int64
    PriceSource    string // GLOBAL | OVERRIDE
    Available      bool
}

type MenuReader interface {
    GetEffectiveMenu(ctx context.Context, branchID uuid.UUID, itemIDs []uuid.UUID) ([]EffectiveMenuItem, error)
    GetPickupSlot(ctx context.Context, slotID uuid.UUID) (PickupSlotInfo, error)
    ReservePickupSlot(ctx context.Context, slotID, orderID uuid.UUID, ttl time.Duration) (reservationID uuid.UUID, err error)
    ReleasePickupSlot(ctx context.Context, orderID uuid.UUID) error
}
```

## Ghi chú tương thích

- Order branch hiện có port `MenuReader` với `GetEffectiveMenu`/`GetPickupSlot`/
  `ReservePickupSlot`/`ReleasePickupSlot` sau fix 2026-12-04; order pre-order
  chọn `pickupSlotId`, reserve/release và snapshot start/end.
- Menu feature cung cấp implementation của interface này sau khi cả hai feature
  merge; không expose HTTP public reserve/release.
- Reserve/release idempotent theo `orderID`; release khi payment fail/hủy/hết TTL.
- Không import entity/repository của nhau; chỉ dùng DTO/interface.
- Đây là thay đổi trong cùng service; không cần `backend-integration-guide.md`.
