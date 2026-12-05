package usecase

import (
	"context"
	"net/http"
	"testing"
	"time"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type childTestEnv struct {
	children  *ChildUseCase
	links     *GuardianLinkUseCase
	accounts  *fakeAccountRepository
	childRepo *fakeChildRepository
	linkRepo  *fakeGuardianLinkRepository
	invites   *fakeGuardianInviteStore
	audit     *fakeAuditRecorder
	uow       *fakeUnitOfWork
	clock     *testClock
}

func newChildTestEnv(t *testing.T) *childTestEnv {
	t.Helper()

	clock := newTestClock()
	uow := &fakeUnitOfWork{}
	linkRepo := newFakeGuardianLinkRepository()
	childRepo := newFakeChildRepository()
	childRepo.links = linkRepo
	env := &childTestEnv{
		accounts:  newFakeAccountRepository(),
		childRepo: childRepo,
		linkRepo:  linkRepo,
		invites:   newFakeGuardianInviteStore(clock),
		audit:     newFakeAuditRecorder(uow),
		uow:       uow,
		clock:     clock,
	}
	children, err := NewChildUseCase(ChildUseCaseDeps{
		UnitOfWork: uow,
		Accounts:   env.accounts,
		Children:   childRepo,
		Links:      linkRepo,
		Audit:      env.audit,
		Now:        clock.Now,
	})
	if err != nil {
		t.Fatalf("NewChildUseCase: %v", err)
	}
	links, err := NewGuardianLinkUseCase(GuardianLinkUseCaseDeps{
		UnitOfWork: uow,
		Children:   childRepo,
		Links:      linkRepo,
		Invites:    env.invites,
		Audit:      env.audit,
		InviteTTL:  48 * time.Hour,
		Now:        clock.Now,
	})
	if err != nil {
		t.Fatalf("NewGuardianLinkUseCase: %v", err)
	}
	env.children = children
	env.links = links
	return env
}

func seedChildGuardian(t *testing.T, env *childTestEnv, email string, phone *string) *entities.Account {
	t.Helper()

	account, err := entities.NewAccount(email, "Guardian", nil, phone)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(account)
	return account
}

func validChildRequest() identitydto.CreateChildRequest {
	return identitydto.CreateChildRequest{
		Nickname:    "Bé An",
		DateOfBirth: time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC),
		Gender:      constants.GenderFemale,
	}
}

func TestCreateChildRequiresPhoneAndValidFields(t *testing.T) {
	env := newChildTestEnv(t)
	noPhone := seedChildGuardian(t, env, "nophone@example.com", nil)
	_, err := env.children.Create(context.Background(), noPhone.ID, validChildRequest())
	wantStatus(t, err, http.StatusConflict)

	guardian := seedChildGuardian(t, env, "guardian@example.com", sessionStringPtr("+84901234567"))
	future := validChildRequest()
	future.DateOfBirth = time.Now().UTC().Add(24 * time.Hour)
	_, err = env.children.Create(context.Background(), guardian.ID, future)
	wantStatus(t, err, http.StatusBadRequest)

	view, err := env.children.Create(context.Background(), guardian.ID, validChildRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(view.GuardianLinks) != 1 || view.GuardianLinks[0].GuardianID != guardian.ID {
		t.Fatalf("child view = %+v", view)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionChildCreated {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
}

func TestChildAccessRequiresActiveLink(t *testing.T) {
	env := newChildTestEnv(t)
	guardian := seedChildGuardian(t, env, "guardian@example.com", sessionStringPtr("+84901234567"))
	other := seedChildGuardian(t, env, "other@example.com", sessionStringPtr("+84907654321"))
	view, err := env.children.Create(context.Background(), guardian.ID, validChildRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := env.children.Get(context.Background(), guardian.ID, view.ID)
	if err != nil {
		t.Fatalf("Get own child: %v", err)
	}
	if got.ID != view.ID {
		t.Fatalf("child id = %s", got.ID)
	}
	_, err = env.children.Get(context.Background(), other.ID, view.ID)
	wantStatus(t, err, http.StatusForbidden)
}

func TestUpdateChildMergesFields(t *testing.T) {
	env := newChildTestEnv(t)
	guardian := seedChildGuardian(t, env, "guardian@example.com", sessionStringPtr("+84901234567"))
	view, err := env.children.Create(context.Background(), guardian.ID, validChildRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	nickname := "Bé Bình"
	gender := constants.GenderMale
	updated, err := env.children.Update(context.Background(), guardian.ID, view.ID, identitydto.UpdateChildRequest{
		Nickname: &nickname,
		Gender:   &gender,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Nickname != nickname || updated.Gender != gender || !updated.DateOfBirth.Equal(view.DateOfBirth) {
		t.Fatalf("updated child = %+v", updated)
	}
}

func TestGuardianInviteFlow(t *testing.T) {
	env := newChildTestEnv(t)
	guardianA := seedChildGuardian(t, env, "a@example.com", sessionStringPtr("+84901234567"))
	guardianB := seedChildGuardian(t, env, "b@example.com", sessionStringPtr("+84907654321"))
	child, err := env.children.Create(context.Background(), guardianA.ID, validChildRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	invite, err := env.links.CreateInvite(context.Background(), guardianA.ID, child.ID)
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if invite.Code == "" || !invite.ExpiresAt.After(env.clock.Now()) {
		t.Fatalf("invite = %+v", invite)
	}

	link, err := env.links.AcceptInvite(context.Background(), guardianB.ID, invite.Code)
	if err != nil {
		t.Fatalf("AcceptInvite: %v", err)
	}
	if link.ChildID != child.ID || link.GuardianID != guardianB.ID {
		t.Fatalf("link = %+v", link)
	}
	if len(env.audit.entries) != 2 || env.audit.entries[1].Action != auditActionGuardianLinkCreated {
		t.Fatalf("audit = %+v", env.audit.entries)
	}

	_, err = env.links.AcceptInvite(context.Background(), guardianB.ID, invite.Code)
	wantStatus(t, err, http.StatusBadRequest)

	_, err = env.links.CreateInvite(context.Background(), guardianA.ID, child.ID)
	wantStatus(t, err, http.StatusTooManyRequests)
	env.clock.Advance(2 * time.Minute)
	second, err := env.links.CreateInvite(context.Background(), guardianA.ID, child.ID)
	if err != nil {
		t.Fatalf("second invite: %v", err)
	}
	_, err = env.links.AcceptInvite(context.Background(), guardianB.ID, second.Code)
	wantStatus(t, err, http.StatusConflict)
}

func TestRevokeGuardianLink(t *testing.T) {
	env := newChildTestEnv(t)
	guardianA := seedChildGuardian(t, env, "a@example.com", sessionStringPtr("+84901234567"))
	guardianB := seedChildGuardian(t, env, "b@example.com", sessionStringPtr("+84907654321"))
	admin := seedChildGuardian(t, env, "admin@example.com", nil)
	child, err := env.children.Create(context.Background(), guardianA.ID, validChildRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	activeLinks, _ := env.linkRepo.ListActiveByChild(context.Background(), child.ID)
	if len(activeLinks) != 1 {
		t.Fatalf("active links = %d", len(activeLinks))
	}
	linkA := activeLinks[0]
	linkB, _ := entities.NewGuardianLink(guardianB.ID, child.ID)
	if err := env.linkRepo.Create(context.Background(), linkB); err != nil {
		t.Fatalf("create link B: %v", err)
	}

	actorA := Actor{AccountID: guardianA.ID, Roles: []roleslug.RoleSlug{roleslug.Guardian}}
	actorB := Actor{AccountID: guardianB.ID, Roles: []roleslug.RoleSlug{roleslug.Guardian}}
	if err := env.links.RevokeLink(context.Background(), actorA, child.ID, linkA.ID); err != nil {
		t.Fatalf("guardian revoke: %v", err)
	}
	if linkA.RevokedAt == nil {
		t.Fatal("link A must be revoked")
	}
	if err := env.links.RevokeLink(context.Background(), actorB, child.ID, linkB.ID); err != nil {
		t.Fatalf("guardian B revoke: %v", err)
	}
	if linkB.RevokedAt == nil {
		t.Fatal("link B must be revoked")
	}

	// A Guardian cannot revoke another Guardian's link.
	otherLink, _ := entities.NewGuardianLink(guardianB.ID, child.ID)
	_ = env.linkRepo.Create(context.Background(), otherLink)
	err = env.links.RevokeLink(context.Background(), actorA, child.ID, otherLink.ID)
	wantStatus(t, err, http.StatusForbidden)

	// Admin revokes by ID without reading the child profile.
	adminActor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	if err := env.links.RevokeLink(context.Background(), adminActor, child.ID, otherLink.ID); err != nil {
		t.Fatalf("admin revoke: %v", err)
	}
	if otherLink.RevokedAt == nil {
		t.Fatal("admin must revoke the link by id")
	}
}

func TestListChildrenForGuardian(t *testing.T) {
	env := newChildTestEnv(t)
	guardian := seedChildGuardian(t, env, "guardian@example.com", sessionStringPtr("+84901234567"))
	for i := 0; i < 2; i++ {
		req := validChildRequest()
		req.Nickname = "Bé " + string(rune('A'+i))
		if _, err := env.children.Create(context.Background(), guardian.ID, req); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}
	page, err := env.children.List(context.Background(), guardian.ID, "", 20)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("children = %d, want 2", len(page.Items))
	}
}
