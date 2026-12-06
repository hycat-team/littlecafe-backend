package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestRoleClaimsFromGrants(t *testing.T) {
	accountID := uuid.New()
	branchID := uuid.New()
	active, err := entities.NewRoleGrant(accountID, roleslug.Staff, &branchID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	guardian, err := entities.NewRoleGrant(accountID, roleslug.Guardian, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	revoked, err := entities.NewRoleGrant(accountID, roleslug.Manager, &branchID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	revokedAt := time.Now().UTC()
	revoked.RevokedAt = &revokedAt

	claims := RoleClaimsFromGrants([]*entities.RoleGrant{active, nil, revoked, guardian})
	if len(claims) != 2 {
		t.Fatalf("RoleClaimsFromGrants() = %+v, want two active claims", claims)
	}
	if claims[0].Role != roleslug.Staff || claims[0].BranchID == nil || *claims[0].BranchID != branchID {
		t.Fatalf("staff claim = %+v", claims[0])
	}
	if claims[1].Role != roleslug.Guardian || claims[1].BranchID != nil {
		t.Fatalf("guardian claim = %+v", claims[1])
	}
}
