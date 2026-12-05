// Package router mounts the Identity US4 role-grant and branch routes.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// RoleBranchRouter mounts role grants and branch administration.
type RoleBranchRouter struct {
	roles    *handler.RoleHandler
	branches *handler.BranchHandler
	auth     *middleware.AuthMiddleware
}

// NewRoleBranchRouter builds the US4 router.
func NewRoleBranchRouter(roles *handler.RoleHandler, branches *handler.BranchHandler, auth *middleware.AuthMiddleware) *RoleBranchRouter {
	return &RoleBranchRouter{roles: roles, branches: branches, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *RoleBranchRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")

	// Role-grant management: Admin and Manager. The use case scopes Manager
	// writes and lists to branches where they hold an active MANAGER grant.
	manager := identity.Group("")
	manager.Use(r.auth.Handle(), middleware.RolesAuthorize(roleslug.Admin, roleslug.Manager))
	manager.GET("/role-grants", presentation.WrapHandler(r.roles.ListRoleGrants))
	manager.POST("/role-grants", presentation.WrapHandler(r.roles.GrantRole))
	manager.POST("/role-grants/:grantId/revoke", presentation.WrapHandler(r.roles.RevokeRoleGrant))

	// A Guardian may read their own grant history; Admin may read any account.
	protected := identity.Group("")
	protected.Use(r.auth.Handle())
	protected.GET("/accounts/:accountId/role-grants", presentation.WrapHandler(r.roles.ListAccountRoleGrants))

	// Branch reads are public with optional auth so includeDisabled can require
	// Admin. Writes are Admin-only.
	public := identity.Group("")
	public.Use(r.auth.OptionalHandle())
	public.GET("/branches", presentation.WrapHandler(r.branches.ListBranches))
	public.GET("/branches/:branchId", presentation.WrapHandler(r.branches.GetBranch))

	admin := identity.Group("")
	admin.Use(r.auth.Handle(), middleware.RolesAuthorize(roleslug.Admin))
	admin.POST("/branches", presentation.WrapHandler(r.branches.CreateBranch))
	admin.PATCH("/branches/:branchId", presentation.WrapHandler(r.branches.UpdateBranch))
	admin.POST("/branches/:branchId/disable", presentation.WrapHandler(r.branches.DisableBranch))
	admin.POST("/branches/:branchId/enable", presentation.WrapHandler(r.branches.EnableBranch))
}
