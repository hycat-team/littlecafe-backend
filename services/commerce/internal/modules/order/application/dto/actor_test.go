package dto

import (
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestActorRoleHelpers(t *testing.T) {
	t.Parallel()

	branchA, branchB := uuid.New(), uuid.New()
	actor := Actor{
		AccountID: uuid.New(),
		Grants: []RoleGrant{
			{Role: roleslug.Guardian},
			{Role: roleslug.Manager, BranchID: &branchA},
			{Role: roleslug.Manager, BranchID: &branchB},
		},
	}
	if !actor.HasRole(roleslug.Guardian) || actor.HasRole(roleslug.Staff) {
		t.Fatal("HasRole mismatch")
	}
	if !actor.HasBranchRole(roleslug.Manager, branchA) || actor.HasBranchRole(roleslug.Manager, uuid.New()) {
		t.Fatal("HasBranchRole mismatch")
	}
	if len(actor.BranchIDs()) != 2 {
		t.Fatalf("BranchIDs() = %v, want 2 distinct", actor.BranchIDs())
	}
}
