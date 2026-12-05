package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// BranchUseCase is the branch-administration slice consumed by the handler.
type BranchUseCase interface {
	List(ctx context.Context, includeDisabled bool, cursor string, limit int) (*identitydto.BranchPage, error)
	Get(ctx context.Context, branchID uuid.UUID) (*identitydto.BranchView, error)
	Create(ctx context.Context, actorID uuid.UUID, req identitydto.CreateBranchRequest) (*identitydto.BranchView, error)
	Update(ctx context.Context, actorID, branchID uuid.UUID, req identitydto.UpdateBranchRequest) (*identitydto.BranchView, error)
	Disable(ctx context.Context, actorID, branchID uuid.UUID, reason *string) (*identitydto.BranchView, error)
	Enable(ctx context.Context, actorID, branchID uuid.UUID) (*identitydto.BranchView, error)
}

// BranchHandler owns the branch HTTP operations.
type BranchHandler struct {
	branches BranchUseCase
}

// NewBranchHandler builds the branch handler.
func NewBranchHandler(branches BranchUseCase) *BranchHandler {
	return &BranchHandler{branches: branches}
}

// ListBranches implements GET /identity/branches.
func (h *BranchHandler) ListBranches(c *gin.Context) error {
	includeDisabled, err := queryBool(c, "includeDisabled")
	if err != nil {
		return err
	}
	if includeDisabled && !currentUserHasRole(c, roleslug.Admin) {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	cursor, limit, err := queryCursorPage(c)
	if err != nil {
		return err
	}
	result, err := h.branches.List(c.Request.Context(), includeDisabled, cursor, limit)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessBranches), toOpenAPIBranchPage(*result))
	return nil
}

// GetBranch implements GET /identity/branches/{branchId}.
func (h *BranchHandler) GetBranch(c *gin.Context) error {
	branchID, err := validation.GetUUIDParam(c, "branchId")
	if err != nil {
		return err
	}
	view, err := h.branches.Get(c.Request.Context(), branchID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessBranch), toOpenAPIBranch(*view))
	return nil
}

// CreateBranch implements POST /identity/branches.
func (h *BranchHandler) CreateBranch(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.CreateBranchJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	view, err := h.branches.Create(c.Request.Context(), actorID, createBranchRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	location := "/api/v1/identity/branches/" + view.ID.String()
	presentation.CreatedWithLocation(c, location, presentation.Message(c, locales.SuccessBranchCreated), toOpenAPIBranch(*view))
	return nil
}

// UpdateBranch implements PATCH /identity/branches/{branchId}.
func (h *BranchHandler) UpdateBranch(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	branchID, err := validation.GetUUIDParam(c, "branchId")
	if err != nil {
		return err
	}
	var body openapi.UpdateBranchJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	view, err := h.branches.Update(c.Request.Context(), actorID, branchID, updateBranchRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessBranchUpdated), toOpenAPIBranch(*view))
	return nil
}

// DisableBranch implements POST /identity/branches/{branchId}/disable.
func (h *BranchHandler) DisableBranch(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	branchID, err := validation.GetUUIDParam(c, "branchId")
	if err != nil {
		return err
	}
	var body openapi.DisableBranchJSONRequestBody
	if err := bindOptionalJSON(c, &body); err != nil {
		return err
	}
	view, err := h.branches.Disable(c.Request.Context(), actorID, branchID, body.Reason)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessBranchDisabled), toOpenAPIBranch(*view))
	return nil
}

// EnableBranch implements POST /identity/branches/{branchId}/enable.
func (h *BranchHandler) EnableBranch(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	branchID, err := validation.GetUUIDParam(c, "branchId")
	if err != nil {
		return err
	}
	view, err := h.branches.Enable(c.Request.Context(), actorID, branchID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessBranchEnabled), toOpenAPIBranch(*view))
	return nil
}

func currentUserHasRole(c *gin.Context, role roleslug.RoleSlug) bool {
	roles, err := contextutils.GetRoles(c)
	if err != nil {
		return false
	}
	for _, granted := range roles {
		if granted.Slug == role {
			return true
		}
	}
	return false
}
