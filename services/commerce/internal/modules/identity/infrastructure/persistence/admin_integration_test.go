package persistence

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/hycat-team/littlecafe-backend/contracts/grpcx"
	identityv1 "github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	identitygrpc "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/grpc"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/infrastructure/audit"
	shareddb "github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

type emptyRegistrationStore struct{}

func (emptyRegistrationStore) Save(context.Context, ports.RegistrationData) error { return nil }
func (emptyRegistrationStore) GetByID(context.Context, uuid.UUID) (*ports.RegistrationData, error) {
	return nil, ports.ErrRegistrationNotFound
}
func (emptyRegistrationStore) GetByEmail(context.Context, string) (*ports.RegistrationData, error) {
	return nil, ports.ErrRegistrationNotFound
}
func (emptyRegistrationStore) Delete(context.Context, uuid.UUID) error { return nil }

// TestAdminAndGRPCIntegration proves the admin disable path and the gRPC child
// read against PostgreSQL and a real ES256 token. It runs only when
// TEST_DATABASE_DSN points at a disposable database.
func TestAdminAndGRPCIntegration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL admin/gRPC test")
	}

	gdb, err := openTestDB(t, dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	migrateCommerceTestDB(t, sqlDB)

	ctx := context.Background()
	accounts := NewAccountRepository(gdb)
	grants := NewRoleGrantRepository(gdb)
	sessions := NewRefreshSessionRepository(gdb)
	branches := NewBranchRepository(gdb)
	links := NewGuardianLinkRepository(gdb)
	children := NewChildProfileRepository(gdb)
	invites := NewAccountInviteRepository(gdb)
	uow := shareddb.NewGormUnitOfWork(gdb)

	guardian, err := entities.NewAccount("guardian-"+uuid.NewString()+"@example.com", "Guardian", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount guardian: %v", err)
	}
	if err := accounts.Create(ctx, guardian); err != nil {
		t.Fatalf("create guardian: %v", err)
	}
	child, err := entities.NewChildProfile("Bé An", time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC), constants.GenderFemale, guardian.ID)
	if err != nil {
		t.Fatalf("NewChildProfile: %v", err)
	}
	if err := children.Create(ctx, child); err != nil {
		t.Fatalf("create child: %v", err)
	}
	link, err := entities.NewGuardianLink(guardian.ID, child.ID)
	if err != nil {
		t.Fatalf("NewGuardianLink: %v", err)
	}
	if err := links.Create(ctx, link); err != nil {
		t.Fatalf("create link: %v", err)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	server, err := identitygrpc.NewServer(identitygrpc.ServerDeps{
		Accounts:      accounts,
		Branches:      branches,
		Links:         links,
		Children:      children,
		Invites:       invites,
		Registrations: emptyRegistrationStore{},
		PublicKey:     &key.PublicKey,
		Authorize:     func(context.Context, ...string) error { return nil },
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	snapshot, err := server.GetChildProfile(withGuardianJWT(ctx, t, key, guardian.ID), &identityv1.GetChildProfileRequest{ChildId: child.ID.String()})
	if err != nil {
		t.Fatalf("GetChildProfile: %v", err)
	}
	if snapshot.GetId() != child.ID.String() || snapshot.GetNickname() != child.Nickname {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	if _, err := server.GetChildProfile(ctx, &identityv1.GetChildProfileRequest{ChildId: child.ID.String()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("missing JWT error = %v, want PermissionDenied", err)
	}

	target, err := entities.NewAccount("target-"+uuid.NewString()+"@example.com", "Target", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount target: %v", err)
	}
	if err := accounts.Create(ctx, target); err != nil {
		t.Fatalf("create target: %v", err)
	}
	session, err := entities.NewRefreshSession(target.ID, uuid.New(), "digest-"+uuid.NewString(), time.Now().UTC().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession: %v", err)
	}
	if err := sessions.Create(ctx, session); err != nil {
		t.Fatalf("create session: %v", err)
	}
	adminUC, err := usecase.NewAdminAccountUseCase(usecase.AdminAccountUseCaseDeps{
		UnitOfWork:      uow,
		Accounts:        accounts,
		RoleGrants:      grants,
		Identities:      NewAccountIdentityRepository(gdb),
		RefreshSessions: sessions,
		Branches:        branches,
		Audit:           audit.NewDBRecorder(gdb),
	})
	if err != nil {
		t.Fatalf("NewAdminAccountUseCase: %v", err)
	}
	view, err := adminUC.Disable(ctx, guardian.ID, target.ID)
	if err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if view.Status != constants.AccountStatusDisabled {
		t.Fatalf("disabled view = %+v", view)
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, session.TokenDigest, time.Now().UTC()); err == nil {
		t.Fatal("disable must revoke every session")
	}
}

func withGuardianJWT(ctx context.Context, t *testing.T, key *ecdsa.PrivateKey, guardianID uuid.UUID) context.Context {
	t.Helper()
	claims := &jwtutils.CustomClaims{
		Roles: []jwtutils.RoleClaim{{Role: roleslug.Guardian}},
		Type:  jwttype.AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   guardianID.String(),
			Issuer:    jwtutils.DefaultIssuer,
			Audience:  jwt.ClaimStrings{jwtutils.DefaultAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return metadata.NewIncomingContext(ctx, metadata.Pairs(grpcx.MetadataAppJWT, signed))
}

func openTestDB(t *testing.T, dsn string) (*gorm.DB, error) {
	t.Helper()
	return gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
}
