package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/hycat-team/littlecafe-backend/contracts/grpcx"
	identityv1 "github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type fakeAccountRepo struct {
	account *entities.Account
}

func (f *fakeAccountRepo) GetByID(context.Context, uuid.UUID) (*entities.Account, error) {
	return f.account, nil
}
func (f *fakeAccountRepo) GetByIDs(context.Context, []uuid.UUID) ([]*entities.Account, error) {
	return nil, nil
}
func (f *fakeAccountRepo) GetByEmail(context.Context, string) (*entities.Account, error) {
	return nil, nil
}
func (f *fakeAccountRepo) Create(context.Context, *entities.Account) error { return nil }
func (f *fakeAccountRepo) UpdateProfile(context.Context, uuid.UUID, string, *string) error {
	return nil
}
func (f *fakeAccountRepo) UpdatePassword(context.Context, uuid.UUID, string, bool) (int64, error) {
	return 0, nil
}
func (f *fakeAccountRepo) SetStatus(context.Context, uuid.UUID, constants.AccountStatus) (int64, error) {
	return 0, nil
}
func (f *fakeAccountRepo) IncrementTokenVersion(context.Context, uuid.UUID) (int64, error) {
	return 0, nil
}
func (f *fakeAccountRepo) List(context.Context, repositories.AccountFilter, repositories.AdminPageRequest) (*repositories.AdminPageResult[*entities.Account], error) {
	return nil, nil
}

type fakeBranchRepo struct {
	branch *entities.Branch
}

func (f *fakeBranchRepo) GetByID(context.Context, uuid.UUID) (*entities.Branch, error) {
	return f.branch, nil
}
func (f *fakeBranchRepo) GetByCode(context.Context, string) (*entities.Branch, error) {
	return nil, nil
}
func (f *fakeBranchRepo) Create(context.Context, *entities.Branch) error { return nil }
func (f *fakeBranchRepo) UpdateDetails(context.Context, uuid.UUID, string, *string, *string) error {
	return nil
}
func (f *fakeBranchRepo) SetStatus(context.Context, uuid.UUID, constants.BranchStatus, *time.Time) error {
	return nil
}
func (f *fakeBranchRepo) List(context.Context, repositories.BranchFilter, repositories.CursorPageRequest) (*repositories.CursorPageResult[*entities.Branch], error) {
	return nil, nil
}

type fakeInviteRepo struct {
	invite *entities.AccountInvite
}

func (f *fakeInviteRepo) GetByID(context.Context, uuid.UUID) (*entities.AccountInvite, error) {
	return f.invite, nil
}
func (f *fakeInviteRepo) GetByTokenDigest(context.Context, string) (*entities.AccountInvite, error) {
	return nil, nil
}
func (f *fakeInviteRepo) Create(context.Context, *entities.AccountInvite) error { return nil }
func (f *fakeInviteRepo) Accept(context.Context, uuid.UUID, uuid.UUID, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeInviteRepo) Revoke(context.Context, uuid.UUID, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeInviteRepo) Resend(context.Context, uuid.UUID, time.Time, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeInviteRepo) List(context.Context, repositories.AccountInviteFilter, repositories.AdminPageRequest) (*repositories.AdminPageResult[*entities.AccountInvite], error) {
	return nil, nil
}

type fakeRegistrationRepo struct {
	data *ports.RegistrationData
}

func (f *fakeRegistrationRepo) Save(context.Context, ports.RegistrationData) error { return nil }
func (f *fakeRegistrationRepo) GetByID(context.Context, uuid.UUID) (*ports.RegistrationData, error) {
	if f.data == nil {
		return nil, ports.ErrRegistrationNotFound
	}
	return f.data, nil
}
func (f *fakeRegistrationRepo) GetByEmail(context.Context, string) (*ports.RegistrationData, error) {
	return nil, ports.ErrRegistrationNotFound
}
func (f *fakeRegistrationRepo) Delete(context.Context, uuid.UUID) error { return nil }

func testServer(account *entities.Account, branch *entities.Branch, invite *entities.AccountInvite, registration *ports.RegistrationData) *Server {
	return &Server{
		accounts:      &fakeAccountRepo{account: account},
		branches:      &fakeBranchRepo{branch: branch},
		links:         &fakeLinkRepo{},
		children:      &fakeChildRepo{},
		invites:       &fakeInviteRepo{invite: invite},
		registrations: &fakeRegistrationRepo{data: registration},
		authorize:     allowAllServices,
	}
}

func TestContactRPCsRequirePlatformService(t *testing.T) {
	t.Setenv("SERVER_ENV", "development")
	t.Setenv("GRPC_MTLS_REQUIRED", "false")

	account, _ := entities.NewAccount("contact@example.com", "Contact", nil, nil)
	server := testServer(account, nil, nil, nil)
	server.authorize = grpcx.RequireService

	platformCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(grpcx.MetadataService, "platform"))
	if _, err := server.GetAccountContact(platformCtx, &identityv1.GetAccountContactRequest{AccountId: account.ID.String()}); err != nil {
		t.Fatalf("platform GetAccountContact: %v", err)
	}

	for _, caller := range []string{"experience", "ai", "commerce", ""} {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(grpcx.MetadataService, caller))
		if _, err := server.GetAccountContact(ctx, &identityv1.GetAccountContactRequest{AccountId: account.ID.String()}); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("caller %q GetAccountContact = %v, want PermissionDenied", caller, err)
		}
	}

	// Read RPCs stay available to every registered service.
	experienceCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(grpcx.MetadataService, "experience"))
	if _, err := server.GetAccount(experienceCtx, &identityv1.GetAccountRequest{AccountId: account.ID.String()}); err != nil {
		t.Fatalf("experience GetAccount: %v", err)
	}
}

func TestReadMethods(t *testing.T) {
	account, _ := entities.NewAccount("user@example.com", "User", nil, nil)
	branch, _ := entities.NewBranch("A-1", "Branch A", nil, nil, nil)
	invite, _ := entities.NewAccountInvite("invitee@example.com", roleslug.Staff, branch.ID, uuid.New(), "digest", time.Now().Add(time.Hour))
	registrationID := uuid.New()
	registration := &ports.RegistrationData{RegistrationID: registrationID, Email: "pending@example.com"}
	server := testServer(account, branch, invite, registration)
	ctx := context.Background()

	summary, err := server.GetAccount(ctx, &identityv1.GetAccountRequest{AccountId: account.ID.String()})
	if err != nil || summary.GetDisplayName() != "User" {
		t.Fatalf("GetAccount = %+v, %v", summary, err)
	}
	if _, err := server.GetAccount(ctx, &identityv1.GetAccountRequest{AccountId: "bad"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid account id error = %v", err)
	}

	branchSummary, err := server.GetBranch(ctx, &identityv1.GetBranchRequest{BranchId: branch.ID.String()})
	if err != nil || branchSummary.GetCode() != "A-1" {
		t.Fatalf("GetBranch = %+v, %v", branchSummary, err)
	}

	if _, err := server.CheckGuardianLink(ctx, &identityv1.CheckGuardianLinkRequest{GuardianId: uuid.NewString(), ChildId: uuid.NewString()}); err != nil {
		t.Fatalf("CheckGuardianLink: %v", err)
	}

	contact, err := server.GetAccountContact(ctx, &identityv1.GetAccountContactRequest{AccountId: account.ID.String()})
	if err != nil || contact.GetEmail() != "user@example.com" {
		t.Fatalf("GetAccountContact = %+v, %v", contact, err)
	}
	inviteContact, err := server.GetAccountInviteContact(ctx, &identityv1.GetAccountInviteContactRequest{InviteId: invite.ID.String()})
	if err != nil || inviteContact.GetEmail() != "invitee@example.com" {
		t.Fatalf("GetAccountInviteContact = %+v, %v", inviteContact, err)
	}
	registrationContact, err := server.GetRegistrationContact(ctx, &identityv1.GetRegistrationContactRequest{RegistrationId: registrationID.String()})
	if err != nil || registrationContact.GetEmail() != "pending@example.com" {
		t.Fatalf("GetRegistrationContact = %+v, %v", registrationContact, err)
	}
	authState, err := server.GetAccountAuthState(ctx, &identityv1.GetAccountAuthStateRequest{AccountId: account.ID.String()})
	if err != nil || authState.GetTokenVersion() != account.TokenVersion {
		t.Fatalf("GetAccountAuthState = %+v, %v", authState, err)
	}
}

func TestReadMethodsInvalidIDs(t *testing.T) {
	server := testServer(nil, nil, nil, nil)
	ctx := context.Background()
	cases := []func() error{
		func() error {
			_, err := server.GetAccount(ctx, &identityv1.GetAccountRequest{AccountId: "bad"})
			return err
		},
		func() error {
			_, err := server.GetBranch(ctx, &identityv1.GetBranchRequest{BranchId: "bad"})
			return err
		},
		func() error {
			_, err := server.CheckGuardianLink(ctx, &identityv1.CheckGuardianLinkRequest{GuardianId: "bad", ChildId: "bad"})
			return err
		},
		func() error {
			_, err := server.GetAccountContact(ctx, &identityv1.GetAccountContactRequest{AccountId: "bad"})
			return err
		},
		func() error {
			_, err := server.GetAccountInviteContact(ctx, &identityv1.GetAccountInviteContactRequest{InviteId: "bad"})
			return err
		},
		func() error {
			_, err := server.GetRegistrationContact(ctx, &identityv1.GetRegistrationContactRequest{RegistrationId: "bad"})
			return err
		},
		func() error {
			_, err := server.GetAccountAuthState(ctx, &identityv1.GetAccountAuthStateRequest{AccountId: "bad"})
			return err
		},
	}
	for i, call := range cases {
		if code := status.Code(call()); code != codes.InvalidArgument {
			t.Fatalf("case %d code = %v, want InvalidArgument", i, code)
		}
	}
}

func TestReadMethodsNotFound(t *testing.T) {
	server := testServer(nil, nil, nil, nil)
	ctx := context.Background()
	if _, err := server.GetAccount(ctx, &identityv1.GetAccountRequest{AccountId: uuid.NewString()}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing account error = %v", err)
	}
	if _, err := server.GetBranch(ctx, &identityv1.GetBranchRequest{BranchId: uuid.NewString()}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing branch error = %v", err)
	}
	if _, err := server.GetAccountInviteContact(ctx, &identityv1.GetAccountInviteContactRequest{InviteId: uuid.NewString()}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing invite error = %v", err)
	}
	if _, err := server.GetRegistrationContact(ctx, &identityv1.GetRegistrationContactRequest{RegistrationId: uuid.NewString()}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing registration error = %v", err)
	}
	if _, err := server.GetAccountContact(ctx, &identityv1.GetAccountContactRequest{AccountId: uuid.NewString()}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing contact error = %v", err)
	}
}
