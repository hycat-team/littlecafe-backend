package contract

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
)

type fakeAccounts struct {
	account *entities.Account
}

func (f *fakeAccounts) GetByID(context.Context, uuid.UUID) (*entities.Account, error) {
	return f.account, nil
}
func (f *fakeAccounts) GetByIDs(context.Context, []uuid.UUID) ([]*entities.Account, error) {
	return nil, nil
}
func (f *fakeAccounts) GetByEmail(context.Context, string) (*entities.Account, error) {
	return nil, nil
}
func (f *fakeAccounts) Create(context.Context, *entities.Account) error { return nil }
func (f *fakeAccounts) UpdateProfile(context.Context, uuid.UUID, string, *string) error {
	return nil
}
func (f *fakeAccounts) UpdatePassword(context.Context, uuid.UUID, string, bool) (int64, error) {
	return 0, nil
}
func (f *fakeAccounts) SetStatus(context.Context, uuid.UUID, constants.AccountStatus) (int64, error) {
	return 0, nil
}
func (f *fakeAccounts) IncrementTokenVersion(context.Context, uuid.UUID) (int64, error) {
	return 0, nil
}
func (f *fakeAccounts) List(context.Context, repositories.AccountFilter, repositories.AdminPageRequest) (*repositories.AdminPageResult[*entities.Account], error) {
	return nil, nil
}

type fakeBranches struct {
	branch *entities.Branch
}

func (f *fakeBranches) GetByID(context.Context, uuid.UUID) (*entities.Branch, error) {
	return f.branch, nil
}
func (f *fakeBranches) GetByCode(context.Context, string) (*entities.Branch, error) { return nil, nil }
func (f *fakeBranches) Create(context.Context, *entities.Branch) error              { return nil }
func (f *fakeBranches) UpdateDetails(context.Context, uuid.UUID, string, *string, *string) error {
	return nil
}
func (f *fakeBranches) SetStatus(context.Context, uuid.UUID, constants.BranchStatus, *time.Time) error {
	return nil
}
func (f *fakeBranches) List(context.Context, repositories.BranchFilter, repositories.CursorPageRequest) (*repositories.CursorPageResult[*entities.Branch], error) {
	return nil, nil
}

func TestAccountReader(t *testing.T) {
	account, _ := entities.NewAccount("a@example.com", "A", nil, nil)
	reader := NewAccountReader(&fakeAccounts{account: account})
	summary, err := reader.GetAccountSummary(context.Background(), account.ID)
	if err != nil || summary.ID != account.ID || summary.DisplayName != "A" {
		t.Fatalf("summary = %+v, %v", summary, err)
	}
	empty := NewAccountReader(&fakeAccounts{})
	if _, err := empty.GetAccountSummary(context.Background(), uuid.New()); err != nil {
		t.Fatalf("nil account should return nil error: %v", err)
	}
}

func TestBranchReader(t *testing.T) {
	branch, _ := entities.NewBranch("A-1", "Branch A", nil, nil, nil)
	reader := NewBranchReader(&fakeBranches{branch: branch})
	summary, err := reader.GetBranchSummary(context.Background(), branch.ID)
	if err != nil || summary.Code != "A-1" || summary.Status != constants.BranchStatusActive {
		t.Fatalf("summary = %+v, %v", summary, err)
	}
}
