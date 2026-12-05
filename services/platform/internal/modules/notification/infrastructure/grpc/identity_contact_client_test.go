package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"

	identityv1 "github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
)

type fakeIdentityReadClient struct {
	accountName string
	branchName  string
}

func (f *fakeIdentityReadClient) GetAccount(context.Context, *identityv1.GetAccountRequest, ...grpc.CallOption) (*identityv1.AccountSummary, error) {
	return &identityv1.AccountSummary{DisplayName: f.accountName}, nil
}
func (f *fakeIdentityReadClient) GetBranch(context.Context, *identityv1.GetBranchRequest, ...grpc.CallOption) (*identityv1.BranchSummary, error) {
	return &identityv1.BranchSummary{Name: f.branchName}, nil
}
func (f *fakeIdentityReadClient) CheckGuardianLink(context.Context, *identityv1.CheckGuardianLinkRequest, ...grpc.CallOption) (*identityv1.CheckGuardianLinkResponse, error) {
	return nil, nil
}
func (f *fakeIdentityReadClient) GetChildProfile(context.Context, *identityv1.GetChildProfileRequest, ...grpc.CallOption) (*identityv1.ChildSnapshot, error) {
	return nil, nil
}
func (f *fakeIdentityReadClient) GetAccountContact(context.Context, *identityv1.GetAccountContactRequest, ...grpc.CallOption) (*identityv1.AccountContact, error) {
	return nil, nil
}
func (f *fakeIdentityReadClient) GetAccountInviteContact(context.Context, *identityv1.GetAccountInviteContactRequest, ...grpc.CallOption) (*identityv1.AccountInviteContact, error) {
	return nil, nil
}
func (f *fakeIdentityReadClient) GetRegistrationContact(context.Context, *identityv1.GetRegistrationContactRequest, ...grpc.CallOption) (*identityv1.RegistrationContact, error) {
	return nil, nil
}
func (f *fakeIdentityReadClient) GetAccountAuthState(context.Context, *identityv1.GetAccountAuthStateRequest, ...grpc.CallOption) (*identityv1.AccountAuthState, error) {
	return nil, nil
}

func TestIdentityContactClientResolvesInviteDetails(t *testing.T) {
	client := &identityContactClient{
		timeout: time.Second,
		client:  &fakeIdentityReadClient{accountName: "E2E Admin", branchName: "E2E Branch A"},
	}

	name, err := client.GetAccountDisplayName(context.Background(), uuid.New())
	if err != nil || name != "E2E Admin" {
		t.Fatalf("GetAccountDisplayName = %q, %v", name, err)
	}
	branch, err := client.GetBranchName(context.Background(), uuid.New())
	if err != nil || branch != "E2E Branch A" {
		t.Fatalf("GetBranchName = %q, %v", branch, err)
	}
}

func TestIdentityContactClientRequiresMTLS(t *testing.T) {
	t.Setenv("GRPC_MTLS_REQUIRED", "true")
	t.Setenv("SERVER_ENV", "production")
	t.Setenv("GRPC_CLIENT_TLS_CA_FILE", "")
	t.Setenv("GRPC_CLIENT_TLS_CERT_FILE", "")
	t.Setenv("GRPC_CLIENT_TLS_KEY_FILE", "")
	client := NewIdentityContactClient("localhost:9090", time.Second)
	ctx := context.Background()
	if _, err := client.GetAccountContact(ctx, uuid.New()); err == nil {
		t.Fatal("account contact must fail without certificates")
	}
	if _, err := client.GetAccountInviteContact(ctx, uuid.New()); err == nil {
		t.Fatal("invite contact must fail without certificates")
	}
	if _, err := client.GetRegistrationContact(ctx, uuid.New()); err == nil {
		t.Fatal("registration contact must fail without certificates")
	}
}
