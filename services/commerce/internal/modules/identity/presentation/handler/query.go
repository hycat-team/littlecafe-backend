package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
)

func queryAdminPage(c *gin.Context) (repositories.AdminPageRequest, error) {
	page, err := queryInt(c, "page", 1, 1, 10000)
	if err != nil {
		return repositories.AdminPageRequest{}, err
	}
	limit, err := queryInt(c, "limit", 20, 1, 100)
	if err != nil {
		return repositories.AdminPageRequest{}, err
	}
	return repositories.AdminPageRequest{Page: page, Limit: limit}, nil
}

func queryCursorPage(c *gin.Context) (string, int, error) {
	limit, err := queryInt(c, "limit", 20, 1, 100)
	if err != nil {
		return "", 0, err
	}
	return strings.TrimSpace(c.Query("cursor")), limit, nil
}

func queryOptionalUUID(c *gin.Context, name string) (*uuid.UUID, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return nil, apperror.NewBadRequest(i18n.ValidationParamInvalid, name)
	}
	return &parsed, nil
}

func queryOptionalRole(c *gin.Context, name string) (roleslug.RoleSlug, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return "", nil
	}
	role := roleslug.RoleSlug(strings.ToUpper(raw))
	if !role.IsValid() {
		return "", apperror.NewBadRequest(i18n.ValidationParamInvalid, name)
	}
	return role, nil
}

func queryBool(c *gin.Context, name string) (bool, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, apperror.NewBadRequest(i18n.ValidationParamInvalid, name)
	}
	return value, nil
}

func queryInt(c *gin.Context, name string, def, min, max int) (int, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return def, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < min || value > max {
		return 0, apperror.NewBadRequest(i18n.ValidationParamInvalid, name)
	}
	return value, nil
}

func actorFromContext(c *gin.Context) (usecase.Actor, error) {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return usecase.Actor{}, err
	}
	ctxRoles, err := contextutils.GetRoles(c)
	if err != nil {
		return usecase.Actor{}, err
	}
	roles := make([]roleslug.RoleSlug, 0, len(ctxRoles))
	for _, role := range ctxRoles {
		roles = append(roles, role.Slug)
	}
	return usecase.Actor{AccountID: accountID, Roles: roles}, nil
}
