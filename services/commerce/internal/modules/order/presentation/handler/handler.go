// Package handler maps generated order request models to application use cases.
package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// CreateOrderUseCase is the order-creation slice.
type CreateOrderUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.CreateOrderInput) (*orderdto.OrderOutput, error)
}

// GetOrderUseCase is the single-order read slice.
type GetOrderUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error)
}

// ListOrdersUseCase is the order-page read slice.
type ListOrdersUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.ListOrdersInput) (*orderdto.OrderPage, error)
}

// CancelOrderUseCase is the cancellation slice.
type CancelOrderUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error)
}

// FulfillmentUseCase is the Staff state-transition slice.
type FulfillmentUseCase interface {
	Accept(ctx context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error)
	Serve(ctx context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error)
	Complete(ctx context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error)
}

// WalkInOrderUseCase is the counter-order slice.
type WalkInOrderUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.CreateOrderInput) (*orderdto.OrderOutput, error)
}

// Handler owns the order HTTP operations.
type Handler struct {
	create  CreateOrderUseCase
	get     GetOrderUseCase
	list    ListOrdersUseCase
	cancel  CancelOrderUseCase
	fulfill FulfillmentUseCase
	walkIn  WalkInOrderUseCase
}

// NewHandler builds the order handler.
func NewHandler(
	create CreateOrderUseCase,
	get GetOrderUseCase,
	list ListOrdersUseCase,
	cancel CancelOrderUseCase,
	fulfill FulfillmentUseCase,
	walkIn WalkInOrderUseCase,
) *Handler {
	return &Handler{create: create, get: get, list: list, cancel: cancel, fulfill: fulfill, walkIn: walkIn}
}

// CreateOrder implements POST /order/orders.
func (h *Handler) CreateOrder(c *gin.Context) error {
	var body openapi.CreateOrderJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	input := createOrderInput(body)
	if err := validateCreateOrderInput(input); err != nil {
		return err
	}
	out, err := h.create.Execute(c.Request.Context(), actor, input)
	if err != nil {
		return err
	}
	presentation.CreatedWithLocation(c, orderLocation(out.ID), presentation.Message(c, i18n.SuccessOK), toOpenAPIOrder(*out))
	return nil
}

// ListOrders implements GET /order/orders.
func (h *Handler) ListOrders(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	input, err := listOrdersInput(c)
	if err != nil {
		return err
	}
	page, err := h.list.Execute(c.Request.Context(), actor, input)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIOrderPage(*page))
	return nil
}

// GetOrder implements GET /order/orders/{orderId}.
func (h *Handler) GetOrder(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	orderID, err := validation.GetUUIDParam(c, "orderId")
	if err != nil {
		return err
	}
	out, err := h.get.Execute(c.Request.Context(), actor, orderID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIOrder(*out))
	return nil
}

// CancelOrder implements POST /order/orders/{orderId}/cancel.
func (h *Handler) CancelOrder(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	orderID, err := validation.GetUUIDParam(c, "orderId")
	if err != nil {
		return err
	}
	out, err := h.cancel.Execute(c.Request.Context(), actor, orderID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIOrder(*out))
	return nil
}

// AcceptOrder implements POST /order/orders/{orderId}/accept.
func (h *Handler) AcceptOrder(c *gin.Context) error {
	return h.fulfillmentAction(c, func(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.OrderOutput, error) {
		return h.fulfill.Accept(ctx, actor, id)
	})
}

// ServeOrder implements POST /order/orders/{orderId}/serve.
func (h *Handler) ServeOrder(c *gin.Context) error {
	return h.fulfillmentAction(c, func(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.OrderOutput, error) {
		return h.fulfill.Serve(ctx, actor, id)
	})
}

// CompleteOrder implements POST /order/orders/{orderId}/complete.
func (h *Handler) CompleteOrder(c *gin.Context) error {
	return h.fulfillmentAction(c, func(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.OrderOutput, error) {
		return h.fulfill.Complete(ctx, actor, id)
	})
}

// CreateWalkInOrder implements POST /order/walk-in-orders.
func (h *Handler) CreateWalkInOrder(c *gin.Context) error {
	var body openapi.CreateWalkInOrderJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	input := createWalkInInput(body)
	if err := validateWalkInOrderInput(input); err != nil {
		return err
	}
	out, err := h.walkIn.Execute(c.Request.Context(), actor, input)
	if err != nil {
		return err
	}
	presentation.CreatedWithLocation(c, orderLocation(out.ID), presentation.Message(c, i18n.SuccessOK), toOpenAPIOrder(*out))
	return nil
}

func (h *Handler) fulfillmentAction(
	c *gin.Context,
	fn func(context.Context, orderdto.Actor, uuid.UUID) (*orderdto.OrderOutput, error),
) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	orderID, err := validation.GetUUIDParam(c, "orderId")
	if err != nil {
		return err
	}
	out, err := fn(c.Request.Context(), actor, orderID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIOrder(*out))
	return nil
}

func actorFromContext(c *gin.Context) (orderdto.Actor, error) {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return orderdto.Actor{}, err
	}
	roles, err := contextutils.GetRoles(c)
	if err != nil {
		return orderdto.Actor{}, err
	}
	grants := make([]orderdto.RoleGrant, 0, len(roles))
	for _, role := range roles {
		grants = append(grants, orderdto.RoleGrant{Role: role.Slug, BranchID: role.BranchID})
	}
	return orderdto.Actor{AccountID: accountID, Grants: grants}, nil
}

func createOrderInput(body openapi.CreateOrderJSONRequestBody) orderdto.CreateOrderInput {
	items := make([]orderdto.CreateOrderItemInput, 0, len(body.Items))
	for _, item := range body.Items {
		items = append(items, orderdto.CreateOrderItemInput{
			MenuItemID: uuid.UUID(item.MenuItemId),
			Quantity:   item.Quantity,
		})
	}
	input := orderdto.CreateOrderInput{
		BranchID:      uuid.UUID(body.BranchId),
		ServiceMode:   orderconstants.ServiceMode(body.ServiceMode),
		PaymentMethod: orderconstants.PaymentMethod(body.PaymentMethod),
		Items:         items,
	}
	if body.PickupSlotId != nil {
		slotID := uuid.UUID(*body.PickupSlotId)
		input.PickupSlotID = &slotID
	}
	return input
}

func createWalkInInput(body openapi.CreateWalkInOrderJSONRequestBody) orderdto.CreateOrderInput {
	items := make([]orderdto.CreateOrderItemInput, 0, len(body.Items))
	for _, item := range body.Items {
		items = append(items, orderdto.CreateOrderItemInput{
			MenuItemID: uuid.UUID(item.MenuItemId),
			Quantity:   item.Quantity,
		})
	}
	return orderdto.CreateOrderInput{
		BranchID:      uuid.UUID(body.BranchId),
		ServiceMode:   orderconstants.ServiceModeWalkIn,
		PaymentMethod: orderconstants.PaymentMethod(body.PaymentMethod),
		Items:         items,
	}
}

type listOrdersQuery struct {
	Limit    *int    `form:"limit"`
	Cursor   *string `form:"cursor"`
	Status   *string `form:"status"`
	BranchID *string `form:"branchId"`
}

func listOrdersInput(c *gin.Context) (orderdto.ListOrdersInput, error) {
	var query listOrdersQuery
	if err := validation.BindQuery(c, &query); err != nil {
		return orderdto.ListOrdersInput{}, err
	}
	input := orderdto.ListOrdersInput{}
	if query.Limit != nil {
		if *query.Limit < 1 {
			return orderdto.ListOrdersInput{}, ordererrors.ErrInvalidInput(i18n.ValidationMin, "limit", "1")
		}
		if *query.Limit > 100 {
			return orderdto.ListOrdersInput{}, ordererrors.ErrInvalidInput(i18n.ValidationMaxInt, "limit", "100")
		}
		input.Limit = *query.Limit
	}
	if query.Cursor != nil {
		input.Cursor = *query.Cursor
	}
	if query.Status != nil && *query.Status != "" {
		status := orderconstants.OrderStatus(*query.Status)
		if !status.IsValid() {
			return orderdto.ListOrdersInput{}, ordererrors.ErrInvalidInput(i18n.ValidationOneOf, "status")
		}
		input.Status = &status
	}
	if query.BranchID != nil && *query.BranchID != "" {
		branchID, err := uuid.Parse(*query.BranchID)
		if err != nil {
			return orderdto.ListOrdersInput{}, ordererrors.ErrInvalidInput(i18n.ValidationParamInvalid, "branchId")
		}
		input.BranchID = &branchID
	}
	return input, nil
}

func validateCreateOrderInput(input orderdto.CreateOrderInput) error {
	if err := validateOrderItems(input); err != nil {
		return err
	}
	if input.BranchID == uuid.Nil {
		return ordererrors.ErrInvalidInput(i18n.ValidationParamMissing, "branchId")
	}
	if !input.ServiceMode.IsValid() || input.ServiceMode.IsWalkIn() {
		return ordererrors.ErrInvalidInput(i18n.ValidationOneOf, "serviceMode")
	}
	if !input.PaymentMethod.IsValid() {
		return ordererrors.ErrInvalidInput(i18n.ValidationOneOf, "paymentMethod")
	}
	if input.ServiceMode.RequiresPickupSlot() && input.PickupSlotID == nil {
		return ordererrors.ErrInvalidInput(i18n.ValidationRequired, "pickupSlotId")
	}
	return nil
}

func validateWalkInOrderInput(input orderdto.CreateOrderInput) error {
	if err := validateOrderItems(input); err != nil {
		return err
	}
	if input.BranchID == uuid.Nil {
		return ordererrors.ErrInvalidInput(i18n.ValidationParamMissing, "branchId")
	}
	if !input.PaymentMethod.IsValid() {
		return ordererrors.ErrInvalidInput(i18n.ValidationOneOf, "paymentMethod")
	}
	return nil
}

func validateOrderItems(input orderdto.CreateOrderInput) error {
	if len(input.Items) == 0 {
		return ordererrors.ErrInvalidInput(i18n.ValidationRequired, "items")
	}
	for _, item := range input.Items {
		if item.MenuItemID == uuid.Nil {
			return ordererrors.ErrInvalidInput(i18n.ValidationParamMissing, "items.menuItemId")
		}
		if item.Quantity < 1 {
			return ordererrors.ErrInvalidInput(i18n.ValidationMin, "items.quantity", "1")
		}
	}
	return nil
}

func orderLocation(id uuid.UUID) string {
	return "/api/v1/order/orders/" + id.String()
}

func toOpenAPIOrder(out orderdto.OrderOutput) openapi.Order {
	lines := make([]openapi.OrderLine, 0, len(out.Lines))
	for _, line := range out.Lines {
		lines = append(lines, openapi.OrderLine{
			Id:         openapi_types.UUID(line.ID),
			MenuItemId: openapi_types.UUID(line.MenuItemID),
			ItemName:   line.ItemName,
			UnitPrice:  line.UnitPrice,
			Quantity:   line.Quantity,
			LineTotal:  line.LineTotal,
		})
	}
	order := openapi.Order{
		Id:                  openapi_types.UUID(out.ID),
		BranchId:            openapi_types.UUID(out.BranchID),
		AccountId:           uuidPtrToOpenAPI(out.AccountID),
		ServiceMode:         openapi.ServiceMode(out.ServiceMode),
		Status:              openapi.OrderStatus(out.Status),
		Subtotal:            out.Subtotal,
		Total:               out.Total,
		PickupSlotId:        uuidPtrToOpenAPI(out.PickupSlotID),
		PickupSlotStart:     out.PickupSlotStart,
		PickupSlotEnd:       out.PickupSlotEnd,
		PickupReservationId: uuidPtrToOpenAPI(out.PickupReservationID),
		PaymentReference:    out.PaymentReference,
		PaidAt:              out.PaidAt,
		CancelledAt:         out.CancelledAt,
		RefundRequestedAt:   out.RefundRequestedAt,
		RefundedAt:          out.RefundedAt,
		Lines:               lines,
		CreatedAt:           out.CreatedAt,
		UpdatedAt:           out.UpdatedAt,
	}
	if out.PaymentMethod != nil {
		method := openapi.PaymentMethod(*out.PaymentMethod)
		order.PaymentMethod = &method
	}
	return order
}

func toOpenAPIOrderPage(page orderdto.OrderPage) openapi.OrderPageData {
	items := make([]openapi.Order, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, toOpenAPIOrder(*item))
	}
	out := openapi.OrderPageData{Items: items, HasMore: page.HasMore}
	if page.NextCursor != "" {
		cursor := page.NextCursor
		out.NextCursor = &cursor
	}
	return out
}

func uuidPtrToOpenAPI(value *uuid.UUID) *openapi_types.UUID {
	if value == nil {
		return nil
	}
	converted := openapi_types.UUID(*value)
	return &converted
}
