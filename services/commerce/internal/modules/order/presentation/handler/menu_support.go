package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
)

type listMenuQuery struct {
	BranchID *string `form:"branchId"`
	Limit    *int    `form:"limit"`
	Cursor   *string `form:"cursor"`
}

type listPickupSlotsQuery struct {
	BranchID *string `form:"branchId"`
	From     *string `form:"from"`
	To       *string `form:"to"`
}

type listMenuItemsQuery struct {
	Limit  *int    `form:"limit"`
	Cursor *string `form:"cursor"`
}

type listOverridesQuery struct {
	BranchID *string `form:"branchId"`
}

func menuActorFromContext(c *gin.Context) (orderdto.Actor, error) {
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

func menuListInput(c *gin.Context) (orderdto.ListMenuInput, error) {
	var query listMenuQuery
	if err := validation.BindQuery(c, &query); err != nil {
		return orderdto.ListMenuInput{}, err
	}
	branchID, err := menuRequiredBranchID(query.BranchID)
	if err != nil {
		return orderdto.ListMenuInput{}, err
	}
	if err := menuValidateLimit(query.Limit); err != nil {
		return orderdto.ListMenuInput{}, err
	}
	input := orderdto.ListMenuInput{BranchID: branchID}
	if query.Limit != nil {
		input.Limit = *query.Limit
	}
	if query.Cursor != nil {
		input.Cursor = *query.Cursor
	}
	return input, nil
}

func menuPickupSlotsInput(c *gin.Context) (orderdto.ListPickupSlotsInput, error) {
	var query listPickupSlotsQuery
	if err := validation.BindQuery(c, &query); err != nil {
		return orderdto.ListPickupSlotsInput{}, err
	}
	branchID, err := menuRequiredBranchID(query.BranchID)
	if err != nil {
		return orderdto.ListPickupSlotsInput{}, err
	}
	from, err := menuParseTime(query.From, "from")
	if err != nil {
		return orderdto.ListPickupSlotsInput{}, err
	}
	to, err := menuParseTime(query.To, "to")
	if err != nil {
		return orderdto.ListPickupSlotsInput{}, err
	}
	return orderdto.ListPickupSlotsInput{BranchID: branchID, From: from, To: to}, nil
}

func menuItemsInput(c *gin.Context) (orderdto.ListMenuItemsInput, error) {
	var query listMenuItemsQuery
	if err := validation.BindQuery(c, &query); err != nil {
		return orderdto.ListMenuItemsInput{}, err
	}
	if err := menuValidateLimit(query.Limit); err != nil {
		return orderdto.ListMenuItemsInput{}, err
	}
	input := orderdto.ListMenuItemsInput{}
	if query.Limit != nil {
		input.Limit = *query.Limit
	}
	if query.Cursor != nil {
		input.Cursor = *query.Cursor
	}
	return input, nil
}

func menuOverridesInput(c *gin.Context) (uuid.UUID, error) {
	var query listOverridesQuery
	if err := validation.BindQuery(c, &query); err != nil {
		return uuid.Nil, err
	}
	return menuRequiredBranchID(query.BranchID)
}

func menuRequiredBranchID(raw *string) (uuid.UUID, error) {
	if raw == nil || *raw == "" {
		return uuid.Nil, ordererrors.ErrInvalidInput(i18n.ValidationParamMissing, "branchId")
	}
	branchID, err := uuid.Parse(*raw)
	if err != nil {
		return uuid.Nil, ordererrors.ErrInvalidInput(i18n.ValidationParamInvalid, "branchId")
	}
	return branchID, nil
}

func menuValidateLimit(limit *int) error {
	if limit == nil {
		return nil
	}
	if *limit < 1 {
		return ordererrors.ErrInvalidInput(i18n.ValidationMin, "limit", "1")
	}
	if *limit > 100 {
		return ordererrors.ErrInvalidInput(i18n.ValidationMaxInt, "limit", "100")
	}
	return nil
}

func menuParseTime(raw *string, field string) (*time.Time, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *raw)
	if err != nil {
		return nil, ordererrors.ErrInvalidInput(i18n.ValidationParamInvalid, field)
	}
	return &parsed, nil
}

func menuItemLocation(id uuid.UUID) string {
	return "/api/v1/order/menu-items/" + id.String()
}

func menuPickupSlotLocation(id uuid.UUID) string {
	return "/api/v1/order/pickup-slots/" + id.String()
}

func menuOverrideLocation(id uuid.UUID) string {
	return "/api/v1/order/menu-overrides/" + id.String()
}

func menuUUIDPtr(value uuid.UUID) *openapi_types.UUID {
	converted := openapi_types.UUID(value)
	return &converted
}

func menuUUIDPtrIf(value *uuid.UUID) *openapi_types.UUID {
	if value == nil {
		return nil
	}
	return menuUUIDPtr(*value)
}

func toOpenAPIEffectiveMenuItem(item *orderdto.EffectiveMenuItemOutput) openapi.EffectiveMenuItem {
	return openapi.EffectiveMenuItem{
		MenuItemId:     openapi_types.UUID(item.MenuItemID),
		Name:           item.Name,
		EffectivePrice: item.EffectivePrice,
		PriceSource:    openapi.PriceSource(item.PriceSource),
		Available:      item.Available,
	}
}

func toOpenAPIMenuPage(page *orderdto.MenuPage) openapi.MenuPageData {
	items := make([]openapi.EffectiveMenuItem, 0, len(page.Items))
	for _, item := range page.Items {
		if item != nil {
			items = append(items, toOpenAPIEffectiveMenuItem(item))
		}
	}
	out := openapi.MenuPageData{Items: items, HasMore: page.HasMore}
	if page.NextCursor != "" {
		cursor := page.NextCursor
		out.NextCursor = &cursor
	}
	return out
}

func toOpenAPIMenuItem(item *orderdto.MenuItemOutput) openapi.MenuItem {
	return openapi.MenuItem{
		Id:          openapi_types.UUID(item.ID),
		Name:        item.Name,
		Price:       item.Price,
		Status:      openapi.MenuItemStatus(item.Status),
		Available:   item.Available,
		PublishedAt: item.PublishedAt,
		ArchivedAt:  item.ArchivedAt,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func toOpenAPIMenuItemPage(page *orderdto.MenuItemPage) openapi.MenuItemPageData {
	items := make([]openapi.MenuItem, 0, len(page.Items))
	for _, item := range page.Items {
		if item != nil {
			items = append(items, toOpenAPIMenuItem(item))
		}
	}
	out := openapi.MenuItemPageData{Items: items, HasMore: page.HasMore}
	if page.NextCursor != "" {
		cursor := page.NextCursor
		out.NextCursor = &cursor
	}
	return out
}

func toOpenAPIOverride(override *orderdto.OverrideOutput) openapi.BranchMenuOverride {
	return openapi.BranchMenuOverride{
		Id:           openapi_types.UUID(override.ID),
		MenuItemId:   openapi_types.UUID(override.MenuItemID),
		BranchId:     openapi_types.UUID(override.BranchID),
		Price:        override.Price,
		EffectiveAt:  override.EffectiveAt,
		Status:       openapi.OverrideStatus(override.Status),
		ProposedBy:   menuUUIDPtr(override.ProposedBy),
		ApprovedBy:   menuUUIDPtrIf(override.ApprovedBy),
		ApprovedAt:   override.ApprovedAt,
		SupersededAt: override.SupersededAt,
		CreatedAt:    override.CreatedAt,
		UpdatedAt:    override.UpdatedAt,
	}
}

func toOpenAPIOverridePage(page *orderdto.OverridePage) openapi.OverridePageData {
	items := make([]openapi.BranchMenuOverride, 0, len(page.Items))
	for _, item := range page.Items {
		if item != nil {
			items = append(items, toOpenAPIOverride(item))
		}
	}
	out := openapi.OverridePageData{Items: items, HasMore: page.HasMore}
	if page.NextCursor != "" {
		cursor := page.NextCursor
		out.NextCursor = &cursor
	}
	return out
}

func toOpenAPIPickupSlot(slot *orderdto.PickupSlotOutput) openapi.PickupSlot {
	return openapi.PickupSlot{
		Id:        openapi_types.UUID(slot.ID),
		BranchId:  openapi_types.UUID(slot.BranchID),
		StartAt:   slot.StartAt,
		EndAt:     slot.EndAt,
		Capacity:  slot.Capacity,
		Reserved:  slot.Reserved,
		Available: slot.Available,
		Status:    openapi.PickupSlotStatus(slot.Status),
		CreatedAt: slot.CreatedAt,
		UpdatedAt: slot.UpdatedAt,
	}
}

func toOpenAPIPickupSlotPage(page *orderdto.PickupSlotPage) openapi.PickupSlotPageData {
	items := make([]openapi.PickupSlot, 0, len(page.Items))
	for _, item := range page.Items {
		if item != nil {
			items = append(items, toOpenAPIPickupSlot(item))
		}
	}
	out := openapi.PickupSlotPageData{Items: items, HasMore: page.HasMore}
	if page.NextCursor != "" {
		cursor := page.NextCursor
		out.NextCursor = &cursor
	}
	return out
}
