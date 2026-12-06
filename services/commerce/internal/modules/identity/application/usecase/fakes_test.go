package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

// Shared fake errors. The registration use case only needs to distinguish a
// missing row from a live one; domain repositories return driver-specific
// errors in production, so the fakes keep a single sentinel.
var (
	errFakeNotFound       = errors.New("fake: not found")
	errFakeDuplicate      = errors.New("fake: duplicate")
	errFakeDuplicateEmail = errors.New("fake: duplicate email")
)

// testClock is the single time source shared by a register use case and its
// fake stores so TTL/cooldown assertions are deterministic.
type testClock struct {
	current time.Time
}

func newTestClock() *testClock {
	return &testClock{current: time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)}
}

func (c *testClock) Now() time.Time { return c.current }

func (c *testClock) Advance(d time.Duration) { c.current = c.current.Add(d) }

// fakeUnitOfWork records the transaction boundary. Outbox/audit fakes read
// depth to prove their write happened inside Execute.
type fakeUnitOfWork struct {
	calls int
	depth int
	err   error
}

func (u *fakeUnitOfWork) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	u.calls++
	u.depth++
	defer func() { u.depth-- }()
	if u.err != nil {
		return u.err
	}
	return fn(ctx)
}

func (u *fakeUnitOfWork) inTransaction() bool { return u.depth > 0 }

// fakeAccountRepository is an in-memory AccountRepository. It is reusable by
// the login/Google tests in this package.
type fakeAccountRepository struct {
	byID          map[uuid.UUID]*entities.Account
	byEmail       map[string]*entities.Account
	createErr     error
	getByIDErr    error
	getByEmailErr error
	listErr       error
	updateErr     error
	passwordErr   error
	statusErr     error
	incrementErr  error
}

func newFakeAccountRepository() *fakeAccountRepository {
	return &fakeAccountRepository{
		byID:    make(map[uuid.UUID]*entities.Account),
		byEmail: make(map[string]*entities.Account),
	}
}

func (r *fakeAccountRepository) put(account *entities.Account) {
	if account.ID == uuid.Nil {
		account.ID = uuid.New()
	}
	r.byID[account.ID] = account
	r.byEmail[strings.ToLower(strings.TrimSpace(account.Email))] = account
}

func (r *fakeAccountRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.Account, error) {
	account, ok := r.byID[id]
	if r.getByIDErr != nil {
		if !ok {
			account = &entities.Account{}
		}
		return account, r.getByIDErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return account, nil
}

func (r *fakeAccountRepository) GetByIDs(_ context.Context, ids []uuid.UUID) ([]*entities.Account, error) {
	accounts := make([]*entities.Account, 0, len(ids))
	for _, id := range ids {
		if account, ok := r.byID[id]; ok {
			accounts = append(accounts, account)
		}
	}
	return accounts, nil
}

func (r *fakeAccountRepository) GetByEmail(_ context.Context, email string) (*entities.Account, error) {
	account, ok := r.byEmail[strings.ToLower(strings.TrimSpace(email))]
	if r.getByEmailErr != nil {
		if !ok {
			account = &entities.Account{Email: email}
		}
		return account, r.getByEmailErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return account, nil
}

func (r *fakeAccountRepository) Create(_ context.Context, account *entities.Account) error {
	if r.createErr != nil {
		return r.createErr
	}
	key := strings.ToLower(strings.TrimSpace(account.Email))
	if _, exists := r.byEmail[key]; exists {
		return errFakeDuplicateEmail
	}
	r.put(account)
	return nil
}

func (r *fakeAccountRepository) UpdateProfile(_ context.Context, id uuid.UUID, displayName string, phone *string) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	account, ok := r.byID[id]
	if !ok {
		return errFakeNotFound
	}
	account.DisplayName = displayName
	account.Phone = phone
	account.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *fakeAccountRepository) UpdatePassword(_ context.Context, id uuid.UUID, passwordHash string, bumpTokenVersion bool) (int64, error) {
	if r.passwordErr != nil {
		return 0, r.passwordErr
	}
	account, ok := r.byID[id]
	if !ok {
		return 0, errFakeNotFound
	}
	account.PasswordHash = &passwordHash
	if bumpTokenVersion {
		account.TokenVersion++
	}
	return account.TokenVersion, nil
}

func (r *fakeAccountRepository) SetStatus(_ context.Context, id uuid.UUID, status constants.AccountStatus) (int64, error) {
	if r.statusErr != nil {
		return 0, r.statusErr
	}
	account, ok := r.byID[id]
	if !ok {
		return 0, errFakeNotFound
	}
	account.Status = status
	account.TokenVersion++
	return account.TokenVersion, nil
}

func (r *fakeAccountRepository) IncrementTokenVersion(_ context.Context, id uuid.UUID) (int64, error) {
	if r.incrementErr != nil {
		return 0, r.incrementErr
	}
	account, ok := r.byID[id]
	if !ok {
		return 0, errFakeNotFound
	}
	account.TokenVersion++
	return account.TokenVersion, nil
}

func (r *fakeAccountRepository) List(_ context.Context, filter domainrepositories.AccountFilter, _ domainrepositories.AdminPageRequest) (*domainrepositories.AdminPageResult[*entities.Account], error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	items := make([]*entities.Account, 0, len(r.byID))
	for _, account := range r.byID {
		if filter.Email != "" && !strings.EqualFold(account.Email, filter.Email) {
			continue
		}
		if filter.Status != "" && account.Status != filter.Status {
			continue
		}
		items = append(items, account)
	}
	return &domainrepositories.AdminPageResult[*entities.Account]{Items: items, TotalItems: int64(len(items))}, nil
}

// fakeRoleGrantRepository is an in-memory RoleGrantRepository.
type fakeRoleGrantRepository struct {
	grants []*entities.RoleGrant

	getByIDErr                error
	getActiveErr              error
	existsErr                 error
	listActiveByAccountErr    error
	listActiveByAccountIDsErr error
	listActiveByBranchErr     error
	listByAccountErr          error
	countActiveAdminsErr      error
	createErr                 error
	revokeErr                 error
	listErr                   error
}

func newFakeRoleGrantRepository() *fakeRoleGrantRepository {
	return &fakeRoleGrantRepository{}
}

func (r *fakeRoleGrantRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.RoleGrant, error) {
	if r.getByIDErr != nil {
		for _, grant := range r.grants {
			if grant.ID == id {
				return grant, r.getByIDErr
			}
		}
		return &entities.RoleGrant{}, r.getByIDErr
	}
	for _, grant := range r.grants {
		if grant.ID == id {
			return grant, nil
		}
	}
	return nil, errFakeNotFound
}

func (r *fakeRoleGrantRepository) GetActiveByAccountRoleBranch(_ context.Context, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) (*entities.RoleGrant, error) {
	if r.getActiveErr != nil {
		for _, grant := range r.grants {
			if grant.AccountID == accountID && grant.RoleSlug == role && grant.IsActive() && sameBranch(grant.BranchID, branchID) {
				return grant, r.getActiveErr
			}
		}
		return &entities.RoleGrant{AccountID: accountID, RoleSlug: role, BranchID: branchID}, r.getActiveErr
	}
	for _, grant := range r.grants {
		if grant.AccountID == accountID && grant.RoleSlug == role && grant.IsActive() && sameBranch(grant.BranchID, branchID) {
			return grant, nil
		}
	}
	return nil, errFakeNotFound
}

func (r *fakeRoleGrantRepository) ListActiveByAccount(_ context.Context, accountID uuid.UUID) ([]*entities.RoleGrant, error) {
	if r.listActiveByAccountErr != nil {
		return nil, r.listActiveByAccountErr
	}
	grants := make([]*entities.RoleGrant, 0)
	for _, grant := range r.grants {
		if grant.AccountID == accountID && grant.IsActive() {
			grants = append(grants, grant)
		}
	}
	return grants, nil
}

func (r *fakeRoleGrantRepository) ListActiveByAccountIDs(_ context.Context, accountIDs []uuid.UUID) ([]*entities.RoleGrant, error) {
	if r.listActiveByAccountIDsErr != nil {
		return nil, r.listActiveByAccountIDsErr
	}
	wanted := make(map[uuid.UUID]struct{}, len(accountIDs))
	for _, accountID := range accountIDs {
		wanted[accountID] = struct{}{}
	}
	grants := make([]*entities.RoleGrant, 0)
	for _, grant := range r.grants {
		if _, ok := wanted[grant.AccountID]; ok && grant.IsActive() {
			grants = append(grants, grant)
		}
	}
	return grants, nil
}

func (r *fakeRoleGrantRepository) ListActiveByBranch(_ context.Context, branchID uuid.UUID) ([]*entities.RoleGrant, error) {
	if r.listActiveByBranchErr != nil {
		return nil, r.listActiveByBranchErr
	}
	grants := make([]*entities.RoleGrant, 0)
	for _, grant := range r.grants {
		if grant.IsActive() && sameBranch(grant.BranchID, &branchID) {
			grants = append(grants, grant)
		}
	}
	return grants, nil
}

func (r *fakeRoleGrantRepository) ListByAccount(_ context.Context, accountID uuid.UUID) ([]*entities.RoleGrant, error) {
	if r.listByAccountErr != nil {
		return nil, r.listByAccountErr
	}
	grants := make([]*entities.RoleGrant, 0)
	for _, grant := range r.grants {
		if grant.AccountID == accountID {
			grants = append(grants, grant)
		}
	}
	return grants, nil
}

func (r *fakeRoleGrantRepository) ExistsActive(ctx context.Context, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) (bool, error) {
	if r.existsErr != nil {
		return false, r.existsErr
	}
	grant, err := r.GetActiveByAccountRoleBranch(ctx, accountID, role, branchID)
	if err != nil {
		if errors.Is(err, errFakeNotFound) {
			return false, nil
		}
		return false, err
	}
	return grant != nil, nil
}

func (r *fakeRoleGrantRepository) CountActiveAdmins(_ context.Context, excludeAccountID *uuid.UUID) (int64, error) {
	if r.countActiveAdminsErr != nil {
		return 0, r.countActiveAdminsErr
	}
	accounts := make(map[uuid.UUID]struct{})
	for _, grant := range r.grants {
		if grant.RoleSlug != roleslug.Admin || !grant.IsActive() {
			continue
		}
		if excludeAccountID != nil && grant.AccountID == *excludeAccountID {
			continue
		}
		accounts[grant.AccountID] = struct{}{}
	}
	return int64(len(accounts)), nil
}

func (r *fakeRoleGrantRepository) Create(_ context.Context, grant *entities.RoleGrant) error {
	if r.createErr != nil {
		return r.createErr
	}
	if grant.ID == uuid.Nil {
		grant.ID = uuid.New()
	}
	for _, existing := range r.grants {
		if existing.AccountID == grant.AccountID && existing.RoleSlug == grant.RoleSlug && existing.IsActive() && sameBranch(existing.BranchID, grant.BranchID) {
			return errFakeDuplicate
		}
	}
	r.grants = append(r.grants, grant)
	return nil
}

func (r *fakeRoleGrantRepository) Revoke(_ context.Context, id uuid.UUID, revokedBy *uuid.UUID, revokedAt time.Time, reason *string) (bool, error) {
	if r.revokeErr != nil {
		return false, r.revokeErr
	}
	for _, grant := range r.grants {
		if grant.ID == id && grant.IsActive() {
			grant.RevokedAt = &revokedAt
			grant.RevokedBy = revokedBy
			grant.Reason = reason
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeRoleGrantRepository) List(_ context.Context, filter domainrepositories.RoleGrantFilter, _ domainrepositories.AdminPageRequest) (*domainrepositories.AdminPageResult[*entities.RoleGrant], error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	items := make([]*entities.RoleGrant, 0, len(r.grants))
	for _, grant := range r.grants {
		if filter.AccountID != nil && grant.AccountID != *filter.AccountID {
			continue
		}
		if filter.Role != "" && grant.RoleSlug != filter.Role {
			continue
		}
		if filter.BranchID != nil && !sameBranch(grant.BranchID, filter.BranchID) {
			continue
		}
		if filter.ActiveOnly && !grant.IsActive() {
			continue
		}
		items = append(items, grant)
	}
	return &domainrepositories.AdminPageResult[*entities.RoleGrant]{Items: items, TotalItems: int64(len(items))}, nil
}

func sameBranch(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// fakeRefreshSessionRepository is an in-memory RefreshSessionRepository.
type fakeRefreshSessionRepository struct {
	byID           map[uuid.UUID]*entities.RefreshSession
	byDigest       map[string]*entities.RefreshSession
	uow            *fakeUnitOfWork
	createdInTx    []bool
	rotateOverride *bool

	getByTokenErr   error
	createErr       error
	rotateErr       error
	revokeErr       error
	revokeFamilyErr error
	revokeAllErr    error
}

func newFakeRefreshSessionRepository(uow ...*fakeUnitOfWork) *fakeRefreshSessionRepository {
	repo := &fakeRefreshSessionRepository{
		byID:     make(map[uuid.UUID]*entities.RefreshSession),
		byDigest: make(map[string]*entities.RefreshSession),
	}
	if len(uow) > 0 {
		repo.uow = uow[0]
	}
	return repo
}

func (r *fakeRefreshSessionRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.RefreshSession, error) {
	session, ok := r.byID[id]
	if !ok {
		return nil, errFakeNotFound
	}
	return session, nil
}

func (r *fakeRefreshSessionRepository) GetByTokenDigest(_ context.Context, tokenDigest string) (*entities.RefreshSession, error) {
	session, ok := r.byDigest[tokenDigest]
	if r.getByTokenErr != nil {
		if !ok {
			session = &entities.RefreshSession{TokenDigest: tokenDigest}
		}
		return session, r.getByTokenErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return session, nil
}

func (r *fakeRefreshSessionRepository) GetActiveByTokenDigest(_ context.Context, tokenDigest string, now time.Time) (*entities.RefreshSession, error) {
	session, ok := r.byDigest[tokenDigest]
	if !ok || !session.IsActive(now) {
		return nil, errFakeNotFound
	}
	return session, nil
}

func (r *fakeRefreshSessionRepository) Create(_ context.Context, session *entities.RefreshSession) error {
	if r.createErr != nil {
		return r.createErr
	}
	if session.ID == uuid.Nil {
		session.ID = uuid.New()
	}
	r.byID[session.ID] = session
	r.byDigest[session.TokenDigest] = session
	r.createdInTx = append(r.createdInTx, r.uow != nil && r.uow.inTransaction())
	return nil
}

func (r *fakeRefreshSessionRepository) Rotate(_ context.Context, id uuid.UUID, rotatedAt time.Time) (bool, error) {
	if r.rotateErr != nil {
		return false, r.rotateErr
	}
	if r.rotateOverride != nil {
		// A lost rotation means another request already rotated the row.
		if !*r.rotateOverride {
			if session, ok := r.byID[id]; ok {
				session.RotatedAt = &rotatedAt
			}
		}
		return *r.rotateOverride, nil
	}
	session, ok := r.byID[id]
	if !ok || !session.IsActive(rotatedAt) {
		return false, nil
	}
	session.RotatedAt = &rotatedAt
	return true, nil
}

func (r *fakeRefreshSessionRepository) Revoke(_ context.Context, id uuid.UUID, revokedAt time.Time) error {
	if r.revokeErr != nil {
		return r.revokeErr
	}
	if session, ok := r.byID[id]; ok {
		session.RevokedAt = &revokedAt
	}
	return nil
}

func (r *fakeRefreshSessionRepository) RevokeFamily(_ context.Context, familyID uuid.UUID, revokedAt time.Time) (int64, error) {
	if r.revokeFamilyErr != nil {
		return 0, r.revokeFamilyErr
	}
	var changed int64
	for _, session := range r.byID {
		if session.FamilyID == familyID && session.IsActive(revokedAt) {
			session.RevokedAt = &revokedAt
			changed++
		}
	}
	return changed, nil
}

func (r *fakeRefreshSessionRepository) RevokeAllByAccount(_ context.Context, accountID uuid.UUID, revokedAt time.Time) (int64, error) {
	if r.revokeAllErr != nil {
		return 0, r.revokeAllErr
	}
	var changed int64
	for _, session := range r.byID {
		if session.AccountID == accountID && session.IsActive(revokedAt) {
			session.RevokedAt = &revokedAt
			changed++
		}
	}
	return changed, nil
}

// fakePasswordResetStore is an in-memory one-time reset-token store. TakeToken
// consumes the entry so reuse tests see the documented single-use behaviour.
type fakePasswordResetStore struct {
	tokens  map[string]uuid.UUID
	saved   []string
	saveErr error
	takeErr error
}

func newFakePasswordResetStore() *fakePasswordResetStore {
	return &fakePasswordResetStore{tokens: make(map[string]uuid.UUID)}
}

func (s *fakePasswordResetStore) SaveToken(_ context.Context, token string, accountID uuid.UUID) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.tokens[token] = accountID
	s.saved = append(s.saved, token)
	return nil
}

func (s *fakePasswordResetStore) TakeToken(_ context.Context, token string) (uuid.UUID, error) {
	if s.takeErr != nil {
		return uuid.Nil, s.takeErr
	}
	accountID, ok := s.tokens[token]
	if !ok {
		return uuid.Nil, ports.ErrResetTokenNotFound
	}
	delete(s.tokens, token)
	return accountID, nil
}

// fakeAccountInviteRepository is an in-memory AccountInviteRepository.
type fakeAccountInviteRepository struct {
	byID map[uuid.UUID]*entities.AccountInvite

	getByIDErr    error
	getByTokenErr error
	createErr     error
	acceptErr     error
	revokeErr     error
	resendErr     error
	listErr       error
}

func newFakeAccountInviteRepository() *fakeAccountInviteRepository {
	return &fakeAccountInviteRepository{byID: make(map[uuid.UUID]*entities.AccountInvite)}
}

func (r *fakeAccountInviteRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.AccountInvite, error) {
	invite, ok := r.byID[id]
	if r.getByIDErr != nil {
		if !ok {
			invite = &entities.AccountInvite{}
		}
		return invite, r.getByIDErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return invite, nil
}

func (r *fakeAccountInviteRepository) GetByTokenDigest(_ context.Context, digest string) (*entities.AccountInvite, error) {
	for _, invite := range r.byID {
		if invite.TokenDigest == digest {
			if r.getByTokenErr != nil {
				return invite, r.getByTokenErr
			}
			return invite, nil
		}
	}
	if r.getByTokenErr != nil {
		return &entities.AccountInvite{TokenDigest: digest}, r.getByTokenErr
	}
	return nil, errFakeNotFound
}

func (r *fakeAccountInviteRepository) Create(_ context.Context, invite *entities.AccountInvite) error {
	if r.createErr != nil {
		return r.createErr
	}
	if invite.ID == uuid.Nil {
		invite.ID = uuid.New()
	}
	r.byID[invite.ID] = invite
	return nil
}

func (r *fakeAccountInviteRepository) Accept(_ context.Context, id uuid.UUID, acceptedBy uuid.UUID, acceptedAt time.Time) (bool, error) {
	if r.acceptErr != nil {
		return false, r.acceptErr
	}
	invite, ok := r.byID[id]
	if !ok || invite.Status != constants.InviteStatusPending || !invite.ExpiresAt.After(acceptedAt) {
		return false, nil
	}
	invite.Status = constants.InviteStatusAccepted
	invite.AcceptedAt = &acceptedAt
	invite.AcceptedBy = &acceptedBy
	return true, nil
}

func (r *fakeAccountInviteRepository) Revoke(_ context.Context, id uuid.UUID, revokedAt time.Time) (bool, error) {
	if r.revokeErr != nil {
		return false, r.revokeErr
	}
	invite, ok := r.byID[id]
	if !ok || invite.Status != constants.InviteStatusPending {
		return false, nil
	}
	invite.Status = constants.InviteStatusRevoked
	invite.RevokedAt = &revokedAt
	return true, nil
}

func (r *fakeAccountInviteRepository) Resend(_ context.Context, id uuid.UUID, now, expiresAt time.Time) (bool, error) {
	if r.resendErr != nil {
		return false, r.resendErr
	}
	invite, ok := r.byID[id]
	if !ok || invite.Status != constants.InviteStatusPending || !invite.ExpiresAt.After(now) {
		return false, nil
	}
	invite.ExpiresAt = expiresAt
	return true, nil
}

func (r *fakeAccountInviteRepository) List(_ context.Context, filter domainrepositories.AccountInviteFilter, _ domainrepositories.AdminPageRequest) (*domainrepositories.AdminPageResult[*entities.AccountInvite], error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	items := make([]*entities.AccountInvite, 0)
	for _, invite := range r.byID {
		if filter.BranchID != nil && invite.BranchID != *filter.BranchID {
			continue
		}
		if filter.Status != "" && invite.Status != filter.Status {
			continue
		}
		if filter.Expired && !invite.IsExpired(time.Now().UTC()) {
			continue
		}
		items = append(items, invite)
	}
	return &domainrepositories.AdminPageResult[*entities.AccountInvite]{Items: items, TotalItems: int64(len(items))}, nil
}

// fakeInviteTokenStore is an in-memory AccountInviteTokenStore.
type fakeInviteTokenStore struct {
	tokens    map[uuid.UUID]string
	saveErr   error
	getErr    error
	deleteErr error
}

func newFakeInviteTokenStore() *fakeInviteTokenStore {
	return &fakeInviteTokenStore{tokens: make(map[uuid.UUID]string)}
}

func (s *fakeInviteTokenStore) Save(_ context.Context, inviteID uuid.UUID, token string, _ time.Duration) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.tokens[inviteID] = token
	return nil
}

func (s *fakeInviteTokenStore) Get(_ context.Context, inviteID uuid.UUID) (string, error) {
	if s.getErr != nil {
		return "", s.getErr
	}
	token, ok := s.tokens[inviteID]
	if !ok {
		return "", ports.ErrInviteTokenNotFound
	}
	return token, nil
}

func (s *fakeInviteTokenStore) Delete(_ context.Context, inviteID uuid.UUID) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.tokens, inviteID)
	return nil
}

// fakeCooldownStore is an in-memory CooldownStore.
type fakeCooldownStore struct {
	clock         *testClock
	until         map[string]time.Time
	inCooldownErr error
	startErr      error
}

func newFakeCooldownStore(clock *testClock) *fakeCooldownStore {
	return &fakeCooldownStore{clock: clock, until: make(map[string]time.Time)}
}

func (s *fakeCooldownStore) InCooldown(_ context.Context, key string) (bool, error) {
	if s.inCooldownErr != nil {
		return false, s.inCooldownErr
	}
	until, ok := s.until[key]
	return ok && s.clock.Now().Before(until), nil
}

func (s *fakeCooldownStore) Start(_ context.Context, key string, ttl time.Duration) error {
	if s.startErr != nil {
		return s.startErr
	}
	s.until[key] = s.clock.Now().Add(ttl)
	return nil
}

// fakeChildRepository is an in-memory ChildProfileRepository.
type fakeChildRepository struct {
	byID  map[uuid.UUID]*entities.ChildProfile
	links *fakeGuardianLinkRepository

	getByIDErr error
	createErr  error
	updateErr  error
	listErr    error
}

func newFakeChildRepository() *fakeChildRepository {
	return &fakeChildRepository{byID: make(map[uuid.UUID]*entities.ChildProfile)}
}

func (r *fakeChildRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.ChildProfile, error) {
	child, ok := r.byID[id]
	if r.getByIDErr != nil {
		if !ok {
			child = &entities.ChildProfile{}
		}
		return child, r.getByIDErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return child, nil
}

func (r *fakeChildRepository) Create(_ context.Context, child *entities.ChildProfile) error {
	if r.createErr != nil {
		return r.createErr
	}
	if child.ID == uuid.Nil {
		child.ID = uuid.New()
	}
	r.byID[child.ID] = child
	return nil
}

func (r *fakeChildRepository) UpdateDetails(_ context.Context, id uuid.UUID, nickname string, dateOfBirth time.Time, gender constants.Gender) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	child, ok := r.byID[id]
	if !ok {
		return errFakeNotFound
	}
	child.Nickname = nickname
	child.DateOfBirth = dateOfBirth
	child.Gender = gender
	return nil
}

func (r *fakeChildRepository) ListByGuardian(_ context.Context, guardianID uuid.UUID, _ domainrepositories.CursorPageRequest) (*domainrepositories.CursorPageResult[*entities.ChildProfile], error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	items := make([]*entities.ChildProfile, 0)
	seen := make(map[uuid.UUID]struct{})
	if r.links != nil {
		for _, link := range r.links.links {
			if link.GuardianID != guardianID || link.RevokedAt != nil {
				continue
			}
			if _, ok := seen[link.ChildID]; ok {
				continue
			}
			if child, ok := r.byID[link.ChildID]; ok {
				seen[link.ChildID] = struct{}{}
				items = append(items, child)
			}
		}
	}
	return &domainrepositories.CursorPageResult[*entities.ChildProfile]{Items: items}, nil
}

// fakeGuardianLinkRepository is an in-memory GuardianLinkRepository.
type fakeGuardianLinkRepository struct {
	links []*entities.GuardianLink

	getByIDErr     error
	existsErr      error
	listByChildErr error
	listActiveErr  error
	createErr      error
	revokeErr      error
}

func newFakeGuardianLinkRepository() *fakeGuardianLinkRepository {
	return &fakeGuardianLinkRepository{}
}

func (r *fakeGuardianLinkRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.GuardianLink, error) {
	for _, link := range r.links {
		if link.ID == id {
			if r.getByIDErr != nil {
				return link, r.getByIDErr
			}
			return link, nil
		}
	}
	if r.getByIDErr != nil {
		return &entities.GuardianLink{}, r.getByIDErr
	}
	return nil, errFakeNotFound
}

func (r *fakeGuardianLinkRepository) GetActiveByGuardianAndChild(_ context.Context, guardianID, childID uuid.UUID) (*entities.GuardianLink, error) {
	for _, link := range r.links {
		if link.GuardianID == guardianID && link.ChildID == childID && link.IsActive() {
			return link, nil
		}
	}
	return nil, errFakeNotFound
}

func (r *fakeGuardianLinkRepository) ExistsActive(_ context.Context, guardianID, childID uuid.UUID) (bool, error) {
	if r.existsErr != nil {
		return false, r.existsErr
	}
	for _, link := range r.links {
		if link.GuardianID == guardianID && link.ChildID == childID && link.IsActive() {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeGuardianLinkRepository) ListByChild(_ context.Context, childID uuid.UUID) ([]*entities.GuardianLink, error) {
	if r.listByChildErr != nil {
		return nil, r.listByChildErr
	}
	items := make([]*entities.GuardianLink, 0)
	for _, link := range r.links {
		if link.ChildID == childID {
			items = append(items, link)
		}
	}
	return items, nil
}

func (r *fakeGuardianLinkRepository) ListActiveByChild(_ context.Context, childID uuid.UUID) ([]*entities.GuardianLink, error) {
	if r.listActiveErr != nil {
		return nil, r.listActiveErr
	}
	items := make([]*entities.GuardianLink, 0)
	for _, link := range r.links {
		if link.ChildID == childID && link.IsActive() {
			items = append(items, link)
		}
	}
	return items, nil
}

func (r *fakeGuardianLinkRepository) Create(_ context.Context, link *entities.GuardianLink) error {
	if r.createErr != nil {
		return r.createErr
	}
	if link.ID == uuid.Nil {
		link.ID = uuid.New()
	}
	for _, existing := range r.links {
		if existing.GuardianID == link.GuardianID && existing.ChildID == link.ChildID && existing.IsActive() {
			return errFakeDuplicate
		}
	}
	r.links = append(r.links, link)
	return nil
}

func (r *fakeGuardianLinkRepository) Revoke(_ context.Context, id uuid.UUID, revokedAt time.Time) (bool, error) {
	if r.revokeErr != nil {
		return false, r.revokeErr
	}
	for _, link := range r.links {
		if link.ID == id && link.IsActive() {
			link.RevokedAt = &revokedAt
			return true, nil
		}
	}
	return false, nil
}

// fakeGuardianInviteStore is an in-memory GuardianInviteStore with a clock.
type fakeGuardianInviteStore struct {
	clock     *testClock
	codes     map[string]ports.GuardianInviteData
	cooldowns map[uuid.UUID]time.Time

	saveErr       error
	takeErr       error
	inCooldownErr error
	startErr      error
}

func newFakeGuardianInviteStore(clock *testClock) *fakeGuardianInviteStore {
	return &fakeGuardianInviteStore{
		clock:     clock,
		codes:     make(map[string]ports.GuardianInviteData),
		cooldowns: make(map[uuid.UUID]time.Time),
	}
}

func (s *fakeGuardianInviteStore) Save(_ context.Context, code string, data ports.GuardianInviteData, _ time.Duration) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.codes[code] = data
	return nil
}

func (s *fakeGuardianInviteStore) Take(_ context.Context, code string) (*ports.GuardianInviteData, error) {
	if s.takeErr != nil {
		return nil, s.takeErr
	}
	data, ok := s.codes[code]
	if !ok {
		return nil, ports.ErrGuardianInviteNotFound
	}
	delete(s.codes, code)
	return &data, nil
}

func (s *fakeGuardianInviteStore) InCooldown(_ context.Context, childID uuid.UUID) (bool, error) {
	if s.inCooldownErr != nil {
		return false, s.inCooldownErr
	}
	until, ok := s.cooldowns[childID]
	return ok && s.clock.Now().Before(until), nil
}

func (s *fakeGuardianInviteStore) StartCooldown(_ context.Context, childID uuid.UUID, ttl time.Duration) error {
	if s.startErr != nil {
		return s.startErr
	}
	s.cooldowns[childID] = s.clock.Now().Add(ttl)
	return nil
}

// fakeBranchRepository is an in-memory BranchRepository. The me tests only
// need GetByID to resolve branch display names; the remaining methods keep the
// domain interface satisfied.
type fakeBranchRepository struct {
	byID   map[uuid.UUID]*entities.Branch
	byCode map[string]*entities.Branch

	getByIDErr   error
	getByCodeErr error
	createErr    error
	updateErr    error
	statusErr    error
	listErr      error
}

func newFakeBranchRepository() *fakeBranchRepository {
	return &fakeBranchRepository{
		byID:   make(map[uuid.UUID]*entities.Branch),
		byCode: make(map[string]*entities.Branch),
	}
}

func (r *fakeBranchRepository) put(branch *entities.Branch) {
	if branch.ID == uuid.Nil {
		branch.ID = uuid.New()
	}
	r.byID[branch.ID] = branch
	r.byCode[branch.Code] = branch
}

func (r *fakeBranchRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.Branch, error) {
	branch, ok := r.byID[id]
	if r.getByIDErr != nil {
		if !ok {
			branch = &entities.Branch{}
		}
		return branch, r.getByIDErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return branch, nil
}

func (r *fakeBranchRepository) GetByCode(_ context.Context, code string) (*entities.Branch, error) {
	branch, ok := r.byCode[code]
	if r.getByCodeErr != nil {
		if !ok {
			branch = &entities.Branch{Code: code}
		}
		return branch, r.getByCodeErr
	}
	if !ok {
		return nil, errFakeNotFound
	}
	return branch, nil
}

func (r *fakeBranchRepository) Create(_ context.Context, branch *entities.Branch) error {
	if r.createErr != nil {
		return r.createErr
	}
	if branch.ID == uuid.Nil {
		branch.ID = uuid.New()
	}
	if _, exists := r.byCode[branch.Code]; exists {
		return errFakeDuplicate
	}
	r.put(branch)
	return nil
}

func (r *fakeBranchRepository) UpdateDetails(_ context.Context, id uuid.UUID, name string, address, phone *string) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	branch, ok := r.byID[id]
	if !ok {
		return errFakeNotFound
	}
	branch.Name = name
	branch.Address = address
	branch.Phone = phone
	return nil
}

func (r *fakeBranchRepository) SetStatus(_ context.Context, id uuid.UUID, status constants.BranchStatus, disabledAt *time.Time) error {
	if r.statusErr != nil {
		return r.statusErr
	}
	branch, ok := r.byID[id]
	if !ok {
		return errFakeNotFound
	}
	branch.Status = status
	branch.DisabledAt = disabledAt
	return nil
}

func (r *fakeBranchRepository) List(_ context.Context, filter domainrepositories.BranchFilter, _ domainrepositories.CursorPageRequest) (*domainrepositories.CursorPageResult[*entities.Branch], error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	items := make([]*entities.Branch, 0, len(r.byID))
	for _, branch := range r.byID {
		if filter.Status != nil && branch.Status != *filter.Status {
			continue
		}
		items = append(items, branch)
	}
	return &domainrepositories.CursorPageResult[*entities.Branch]{Items: items}, nil
}

// fakeAccountIdentityRepository is an in-memory AccountIdentityRepository.
type fakeAccountIdentityRepository struct {
	byID       map[uuid.UUID]*entities.AccountIdentity
	byProvider map[string]*entities.AccountIdentity

	listErr         error
	getByAccountErr error
	createErr       error
	deleteErr       error
}

func newFakeAccountIdentityRepository() *fakeAccountIdentityRepository {
	return &fakeAccountIdentityRepository{
		byID:       make(map[uuid.UUID]*entities.AccountIdentity),
		byProvider: make(map[string]*entities.AccountIdentity),
	}
}

func providerKey(provider constants.IdentityProvider, providerUserID string) string {
	return string(provider) + ":" + providerUserID
}

func (r *fakeAccountIdentityRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.AccountIdentity, error) {
	identity, ok := r.byID[id]
	if !ok {
		return nil, errFakeNotFound
	}
	return identity, nil
}

func (r *fakeAccountIdentityRepository) GetByProviderUserID(_ context.Context, provider constants.IdentityProvider, providerUserID string) (*entities.AccountIdentity, error) {
	identity, ok := r.byProvider[providerKey(provider, providerUserID)]
	if !ok {
		return nil, errFakeNotFound
	}
	return identity, nil
}

func (r *fakeAccountIdentityRepository) GetByAccountAndProvider(_ context.Context, accountID uuid.UUID, provider constants.IdentityProvider) (*entities.AccountIdentity, error) {
	if r.getByAccountErr != nil {
		for _, identity := range r.byID {
			if identity.AccountID == accountID && identity.Provider == provider {
				return identity, r.getByAccountErr
			}
		}
		return &entities.AccountIdentity{AccountID: accountID, Provider: provider}, r.getByAccountErr
	}
	for _, identity := range r.byID {
		if identity.AccountID == accountID && identity.Provider == provider {
			return identity, nil
		}
	}
	return nil, errFakeNotFound
}

func (r *fakeAccountIdentityRepository) ListByAccount(_ context.Context, accountID uuid.UUID) ([]*entities.AccountIdentity, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	identities := make([]*entities.AccountIdentity, 0)
	for _, identity := range r.byID {
		if identity.AccountID == accountID {
			identities = append(identities, identity)
		}
	}
	return identities, nil
}

func (r *fakeAccountIdentityRepository) Create(_ context.Context, identity *entities.AccountIdentity) error {
	if r.createErr != nil {
		return r.createErr
	}
	if identity.ID == uuid.Nil {
		identity.ID = uuid.New()
	}
	key := providerKey(identity.Provider, identity.ProviderUserID)
	if _, exists := r.byProvider[key]; exists {
		return errFakeDuplicate
	}
	r.byID[identity.ID] = identity
	r.byProvider[key] = identity
	return nil
}

func (r *fakeAccountIdentityRepository) Delete(_ context.Context, id uuid.UUID) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	identity, ok := r.byID[id]
	if !ok {
		return errFakeNotFound
	}
	delete(r.byProvider, providerKey(identity.Provider, identity.ProviderUserID))
	delete(r.byID, id)
	return nil
}

func (r *fakeAccountIdentityRepository) DeleteByAccountAndProvider(_ context.Context, accountID uuid.UUID, provider constants.IdentityProvider) (int64, error) {
	var deleted int64
	for id, identity := range r.byID {
		if identity.AccountID == accountID && identity.Provider == provider {
			delete(r.byProvider, providerKey(identity.Provider, identity.ProviderUserID))
			delete(r.byID, id)
			deleted++
		}
	}
	return deleted, nil
}

// fakeRegistrationStore is an in-memory RegistrationStore.
type fakeRegistrationStore struct {
	byID      map[uuid.UUID]ports.RegistrationData
	byEmail   map[string]uuid.UUID
	saveErr   error
	getErr    error
	deleteErr error
}

func newFakeRegistrationStore() *fakeRegistrationStore {
	return &fakeRegistrationStore{
		byID:    make(map[uuid.UUID]ports.RegistrationData),
		byEmail: make(map[string]uuid.UUID),
	}
}

func (s *fakeRegistrationStore) Save(_ context.Context, data ports.RegistrationData) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	data.Email = strings.ToLower(strings.TrimSpace(data.Email))
	s.byID[data.RegistrationID] = data
	s.byEmail[data.Email] = data.RegistrationID
	return nil
}

func (s *fakeRegistrationStore) GetByID(_ context.Context, registrationID uuid.UUID) (*ports.RegistrationData, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	data, ok := s.byID[registrationID]
	if !ok {
		return nil, ports.ErrRegistrationNotFound
	}
	copy := data
	return &copy, nil
}

func (s *fakeRegistrationStore) GetByEmail(_ context.Context, email string) (*ports.RegistrationData, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	registrationID, ok := s.byEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return nil, ports.ErrRegistrationNotFound
	}
	data, ok := s.byID[registrationID]
	if !ok {
		return nil, ports.ErrRegistrationNotFound
	}
	copy := data
	return &copy, nil
}

func (s *fakeRegistrationStore) Delete(_ context.Context, registrationID uuid.UUID) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	data, ok := s.byID[registrationID]
	if !ok {
		return nil
	}
	delete(s.byID, registrationID)
	if s.byEmail[strings.ToLower(strings.TrimSpace(data.Email))] == registrationID {
		delete(s.byEmail, strings.ToLower(strings.TrimSpace(data.Email)))
	}
	return nil
}

// fakeOTPStore is an in-memory OTPStore that honours MaxAttempts and the
// resend cooldown against the shared test clock.
type fakeOTPStore struct {
	clock       *testClock
	maxAttempts int
	cooldown    time.Duration
	codes       map[string]string
	attempts    map[string]int
	cooldowns   map[string]time.Time

	issueErr         error
	getErr           error
	clearErr         error
	recordFailureErr error
	inCooldownErr    error
	startCooldownErr error
}

func newFakeOTPStore(clock *testClock, policy ports.OTPPolicy) *fakeOTPStore {
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = 5
	}
	if policy.ResendCooldown <= 0 {
		policy.ResendCooldown = time.Minute
	}
	return &fakeOTPStore{
		clock:       clock,
		maxAttempts: policy.MaxAttempts,
		cooldown:    policy.ResendCooldown,
		codes:       make(map[string]string),
		attempts:    make(map[string]int),
		cooldowns:   make(map[string]time.Time),
	}
}

func otpKey(purpose ports.OTPPurpose, subjectID uuid.UUID) string {
	return string(purpose) + ":" + subjectID.String()
}

func (s *fakeOTPStore) Issue(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID, code string) error {
	if s.issueErr != nil {
		return s.issueErr
	}
	key := otpKey(purpose, subjectID)
	s.codes[key] = code
	s.attempts[key] = 0
	s.cooldowns[key] = s.clock.Now().Add(s.cooldown)
	return nil
}

func (s *fakeOTPStore) GetCode(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (string, error) {
	if s.getErr != nil {
		return "", s.getErr
	}
	code, ok := s.codes[otpKey(purpose, subjectID)]
	if !ok {
		return "", ports.ErrOTPNotFound
	}
	return code, nil
}

func (s *fakeOTPStore) Clear(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) error {
	if s.clearErr != nil {
		return s.clearErr
	}
	key := otpKey(purpose, subjectID)
	delete(s.codes, key)
	delete(s.attempts, key)
	delete(s.cooldowns, key)
	return nil
}

func (s *fakeOTPStore) RecordFailure(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (int, error) {
	if s.recordFailureErr != nil {
		return 0, s.recordFailureErr
	}
	key := otpKey(purpose, subjectID)
	s.attempts[key]++
	if s.attempts[key] >= s.maxAttempts {
		delete(s.codes, key)
	}
	return s.attempts[key], nil
}

func (s *fakeOTPStore) Attempts(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (int, error) {
	return s.attempts[otpKey(purpose, subjectID)], nil
}

func (s *fakeOTPStore) StartCooldown(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) error {
	if s.startCooldownErr != nil {
		return s.startCooldownErr
	}
	s.cooldowns[otpKey(purpose, subjectID)] = s.clock.Now().Add(s.cooldown)
	return nil
}

func (s *fakeOTPStore) InCooldown(_ context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (bool, error) {
	if s.inCooldownErr != nil {
		return false, s.inCooldownErr
	}
	deadline, ok := s.cooldowns[otpKey(purpose, subjectID)]
	return ok && s.clock.Now().Before(deadline), nil
}

func (s *fakeOTPStore) codeFor(registrationID uuid.UUID) string {
	return s.codes[otpKey(ports.OTPPurposeRegistration, registrationID)]
}

// fakeOutboxRepository is an in-memory OutboxRepository that records whether
// Create ran inside a unit of work.
type fakeOutboxRepository struct {
	uow         *fakeUnitOfWork
	records     []sharedrepos.OutboxRecord
	createdInTx []bool
	createErr   error
}

func newFakeOutboxRepository(uow *fakeUnitOfWork) *fakeOutboxRepository {
	return &fakeOutboxRepository{uow: uow}
}

func (r *fakeOutboxRepository) Create(_ context.Context, record *sharedrepos.OutboxRecord) error {
	if r.createErr != nil {
		return r.createErr
	}
	copied := *record
	if copied.ID == uuid.Nil {
		copied.ID = uuid.New()
	}
	r.records = append(r.records, copied)
	r.createdInTx = append(r.createdInTx, r.uow != nil && r.uow.inTransaction())
	return nil
}

func (r *fakeOutboxRepository) ClaimToPublish(_ context.Context, _ int, _ int, _ time.Duration) ([]sharedrepos.OutboxRecord, error) {
	return nil, nil
}

func (r *fakeOutboxRepository) MarkPublished(_ context.Context, _ uuid.UUID) error { return nil }

func (r *fakeOutboxRepository) MarkFailed(_ context.Context, _ uuid.UUID, _ error) error {
	return nil
}

func (r *fakeOutboxRepository) DeletePublishedBefore(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

func (r *fakeOutboxRepository) CountPending(_ context.Context) (int64, error) {
	return int64(len(r.records)), nil
}

func (r *fakeOutboxRepository) CountFailed(_ context.Context) (int64, error) {
	return 0, nil
}

func (r *fakeOutboxRepository) OldestPendingAge(_ context.Context) (time.Duration, error) {
	return 0, nil
}

func (r *fakeOutboxRepository) SendNotification(_ context.Context) error { return nil }

// fakePasswordHasher keeps tests fast. The marker makes it obvious that the
// stored value is not the plain password.
type fakePasswordHasher struct {
	err error
}

const fakePasswordPrefix = "fake-argon2id:"

func (h fakePasswordHasher) Hash(password string) (string, error) {
	if h.err != nil {
		return "", h.err
	}
	if password == "" {
		return "", errors.New("fake: empty password")
	}
	return fakePasswordPrefix + password, nil
}

func (fakePasswordHasher) Verify(encodedHash, password string) bool {
	return encodedHash == fakePasswordPrefix+password
}

// fakeOTPGenerator returns the queued codes in order, then repeats the last
// one (or "123456").
type fakeOTPGenerator struct {
	codes   []string
	index   int
	lengths []int
	err     error
}

func newFakeOTPGenerator(codes ...string) *fakeOTPGenerator {
	return &fakeOTPGenerator{codes: codes}
}

func (g *fakeOTPGenerator) Generate(length int) (string, error) {
	g.lengths = append(g.lengths, length)
	if g.err != nil {
		return "", g.err
	}
	if len(g.codes) == 0 {
		return strings.Repeat("1", length), nil
	}
	code := g.codes[g.index]
	if g.index < len(g.codes)-1 {
		g.index++
	}
	return code, nil
}

// fakeOAuthProvider returns the queued Google identity and records the code it
// received. It never performs network I/O.
type fakeOAuthProvider struct {
	identity         ports.OAuthIdentity
	err              error
	calls            int
	lastCode         string
	lastRedirectURI  string
	lastCodeVerifier string
}

func (p *fakeOAuthProvider) AuthURL(state string) string {
	return "https://accounts.google.com/o/oauth2/auth?state=" + state
}

func (p *fakeOAuthProvider) Exchange(_ context.Context, code string, redirectURI string, codeVerifier string) (ports.OAuthIdentity, error) {
	p.calls++
	p.lastCode = code
	p.lastRedirectURI = redirectURI
	p.lastCodeVerifier = codeVerifier
	if p.err != nil {
		return ports.OAuthIdentity{}, p.err
	}
	return p.identity, nil
}

// fakeTokenService returns deterministic credentials and records the last
// access-token claims.
type fakeTokenService struct {
	access          *ports.IssuedAccessToken
	refresh         *ports.IssuedRefreshToken
	refreshQueue    []*ports.IssuedRefreshToken
	signErr         error
	refreshErr      error
	signCalls       int
	refreshCalls    int
	lastAccessInput ports.AccessTokenInput
}

func newFakeTokenService() *fakeTokenService {
	return &fakeTokenService{
		access: &ports.IssuedAccessToken{
			Token:     "access-token",
			ExpiresAt: time.Date(2026, time.December, 4, 10, 15, 0, 0, time.UTC),
			ExpiresIn: 15 * time.Minute,
			JTI:       "jti-1",
		},
		refresh: &ports.IssuedRefreshToken{
			Token:     "refresh-token",
			Digest:    "refresh-digest",
			ExpiresAt: time.Date(2027, time.January, 3, 10, 0, 0, 0, time.UTC),
			ExpiresIn: 30 * 24 * time.Hour,
		},
	}
}

func (s *fakeTokenService) SignAccessToken(input ports.AccessTokenInput) (*ports.IssuedAccessToken, error) {
	s.signCalls++
	s.lastAccessInput = input
	if s.signErr != nil {
		return nil, s.signErr
	}
	return s.access, nil
}

func (s *fakeTokenService) NewRefreshToken() (*ports.IssuedRefreshToken, error) {
	s.refreshCalls++
	if s.refreshErr != nil {
		return nil, s.refreshErr
	}
	if len(s.refreshQueue) > 0 {
		next := s.refreshQueue[0]
		s.refreshQueue = s.refreshQueue[1:]
		return next, nil
	}
	return s.refresh, nil
}

// DigestRefreshToken keeps the fake digest deterministic and distinguishable
// from the stored value so tests can seed a known plain token.
func (s *fakeTokenService) DigestRefreshToken(token string) string {
	return token + "-digest"
}

func (s *fakeTokenService) queueRefresh(tokens ...*ports.IssuedRefreshToken) {
	s.refreshQueue = append(s.refreshQueue, tokens...)
}

// fakeAuthStateStore is an in-memory AuthStateStore for logout-all cache
// invalidation assertions.
type fakeAuthStateStore struct {
	states  map[uuid.UUID]ports.AuthState
	deleted []uuid.UUID
	delErr  error
}

func newFakeAuthStateStore() *fakeAuthStateStore {
	return &fakeAuthStateStore{states: make(map[uuid.UUID]ports.AuthState)}
}

func (s *fakeAuthStateStore) Get(_ context.Context, accountID uuid.UUID) (*ports.AuthState, error) {
	state, ok := s.states[accountID]
	if !ok {
		return nil, ports.ErrAuthStateNotFound
	}
	return &state, nil
}

func (s *fakeAuthStateStore) Set(_ context.Context, accountID uuid.UUID, state ports.AuthState) error {
	s.states[accountID] = state
	return nil
}

func (s *fakeAuthStateStore) Delete(_ context.Context, accountID uuid.UUID) error {
	if s.delErr != nil {
		return s.delErr
	}
	delete(s.states, accountID)
	s.deleted = append(s.deleted, accountID)
	return nil
}

// fakeAuthStateInvalidator records outbox invalidations.
type fakeAuthStateInvalidator struct {
	ids []uuid.UUID
	err error
}

func newFakeAuthStateInvalidator() *fakeAuthStateInvalidator {
	return &fakeAuthStateInvalidator{ids: make([]uuid.UUID, 0)}
}

func (i *fakeAuthStateInvalidator) Invalidate(_ context.Context, accountID uuid.UUID) error {
	if i.err != nil {
		return i.err
	}
	i.ids = append(i.ids, accountID)
	return nil
}

// fakeAuditRecorder records entries and whether they were written inside a
// unit of work.
type fakeAuditRecorder struct {
	entries []appaudit.Entry
	inTx    []bool
	uow     *fakeUnitOfWork
	err     error
}

func newFakeAuditRecorder(uow *fakeUnitOfWork) *fakeAuditRecorder {
	return &fakeAuditRecorder{uow: uow}
}

func (r *fakeAuditRecorder) Record(_ context.Context, entry appaudit.Entry) error {
	if r.err != nil {
		return r.err
	}
	r.entries = append(r.entries, entry)
	r.inTx = append(r.inTx, r.uow != nil && r.uow.inTransaction())
	return nil
}
