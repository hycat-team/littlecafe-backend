package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// RoleGrantUseCase is the direct-grant slice consumed by the HTTP handler.
type RoleGrantUseCase interface {
	Grant(ctx context.Context, actor usecase.Actor, req identitydto.GrantRoleRequest) (*identitydto.RoleGrantView, error)
	Revoke(ctx context.Context, actor usecase.Actor, grantID uuid.UUID, reason *string) (*identitydto.RoleGrantView, error)
	List(ctx context.Context, actor usecase.Actor, filter repositories.RoleGrantFilter, page repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error)
	ListForAccount(ctx context.Context, actor usecase.Actor, accountID uuid.UUID, page repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error)
}

// RoleHandler owns the role-grant HTTP operations.
type RoleHandler struct {
	roles RoleGrantUseCase
}

// NewRoleHandler builds the role-grant handler.
func NewRoleHandler(roles RoleGrantUseCase) *RoleHandler {
	return &RoleHandler{roles: roles}
}

// GrantRole implements POST /identity/role-grants.
func (h *RoleHandler) GrantRole(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	var body openapi.GrantRoleJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	view, err := h.roles.Grant(c.Request.Context(), actor, grantRoleRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Created(c, presentation.Message(c, locales.SuccessRoleGranted), toOpenAPIRoleGrant(*view))
	return nil
}

// RevokeRoleGrant implements POST /identity/role-grants/{grantId}/revoke.
func (h *RoleHandler) RevokeRoleGrant(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	grantID, err := validation.GetUUIDParam(c, "grantId")
	if err != nil {
		return err
	}
	var body openapi.RevokeRoleGrantJSONRequestBody
	if err := bindOptionalJSON(c, &body); err != nil {
		return err
	}
	view, err := h.roles.Revoke(c.Request.Context(), actor, grantID, revokeRoleGrantRequestFromOpenAPI(body).Reason)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessRoleRevoked), toOpenAPIRoleGrant(*view))
	return nil
}

// ListRoleGrants implements GET /identity/role-grants.
func (h *RoleHandler) ListRoleGrants(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	page, err := queryAdminPage(c)
	if err != nil {
		return err
	}
	branchID, err := queryOptionalUUID(c, "branchId")
	if err != nil {
		return err
	}
	accountID, err := queryOptionalUUID(c, "accountId")
	if err != nil {
		return err
	}
	role, err := queryOptionalRole(c, "role")
	if err != nil {
		return err
	}

	result, err := h.roles.List(c.Request.Context(), actor, repositories.RoleGrantFilter{
		AccountID: accountID,
		Role:      role,
		BranchID:  branchID,
	}, page)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessRoleGrants), toOpenAPIRoleGrantPage(*result))
	return nil
}

// ListAccountRoleGrants implements GET /identity/accounts/{accountId}/role-grants.
func (h *RoleHandler) ListAccountRoleGrants(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	accountID, err := validation.GetUUIDParam(c, "accountId")
	if err != nil {
		return err
	}
	page, err := queryAdminPage(c)
	if err != nil {
		return err
	}
	result, err := h.roles.ListForAccount(c.Request.Context(), actor, accountID, page)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessRoleGrants), toOpenAPIRoleGrantPage(*result))
	return nil
}
