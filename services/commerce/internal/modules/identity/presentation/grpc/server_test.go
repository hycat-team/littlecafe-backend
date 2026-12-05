package grpc

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/hycat-team/littlecafe-backend/contracts/grpcx"
	identityv1 "github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

type fakeLinkRepo struct {
	active bool
}

func allowAllServices(context.Context, ...string) error { return nil }

func (f *fakeLinkRepo) GetByID(context.Context, uuid.UUID) (*entities.GuardianLink, error) {
	return nil, nil
}
func (f *fakeLinkRepo) GetActiveByGuardianAndChild(context.Context, uuid.UUID, uuid.UUID) (*entities.GuardianLink, error) {
	return nil, nil
}
func (f *fakeLinkRepo) ExistsActive(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return f.active, nil
}
func (f *fakeLinkRepo) ListByChild(context.Context, uuid.UUID) ([]*entities.GuardianLink, error) {
	return nil, nil
}
func (f *fakeLinkRepo) ListActiveByChild(context.Context, uuid.UUID) ([]*entities.GuardianLink, error) {
	return nil, nil
}
func (f *fakeLinkRepo) Create(context.Context, *entities.GuardianLink) error { return nil }
func (f *fakeLinkRepo) Revoke(context.Context, uuid.UUID, time.Time) (bool, error) {
	return true, nil
}

type fakeChildRepo struct {
	child *entities.ChildProfile
}

func (f *fakeChildRepo) GetByID(context.Context, uuid.UUID) (*entities.ChildProfile, error) {
	return f.child, nil
}
func (f *fakeChildRepo) Create(context.Context, *entities.ChildProfile) error { return nil }
func (f *fakeChildRepo) UpdateDetails(context.Context, uuid.UUID, string, time.Time, constants.Gender) error {
	return nil
}
func (f *fakeChildRepo) ListByGuardian(context.Context, uuid.UUID, repositories.CursorPageRequest) (*repositories.CursorPageResult[*entities.ChildProfile], error) {
	return &repositories.CursorPageResult[*entities.ChildProfile]{Items: []*entities.ChildProfile{}}, nil
}

func TestGetChildProfileRequiresJWTAndActiveLink(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	guardianID := uuid.New()
	childID := uuid.New()
	child, err := entities.NewChildProfile("Bé An", time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC), constants.GenderFemale, guardianID)
	if err != nil {
		t.Fatalf("NewChildProfile: %v", err)
	}
	child.ID = childID

	links := &fakeLinkRepo{active: false}
	server := &Server{
		links:     links,
		children:  &fakeChildRepo{child: child},
		publicKey: &key.PublicKey,
		issuer:    jwtutils.DefaultIssuer,
		audience:  jwtutils.DefaultAudience,
		authorize: allowAllServices,
	}

	req := &identityv1.GetChildProfileRequest{ChildId: childID.String()}
	_, err = server.GetChildProfile(context.Background(), req)
	wantCode(t, err, codes.PermissionDenied)

	_, err = server.GetChildProfile(withJWT(context.Background(), "not-a-token"), req)
	wantCode(t, err, codes.PermissionDenied)

	links.active = false
	_, err = server.GetChildProfile(withJWT(context.Background(), signToken(t, key, guardianID)), req)
	wantCode(t, err, codes.PermissionDenied)

	links.active = true
	snapshot, err := server.GetChildProfile(withJWT(context.Background(), signToken(t, key, guardianID)), req)
	if err != nil {
		t.Fatalf("GetChildProfile: %v", err)
	}
	if snapshot.GetId() != childID.String() || snapshot.GetNickname() != "Bé An" || snapshot.GetGender() != identityv1.Gender_GENDER_FEMALE {
		t.Fatalf("snapshot = %+v", snapshot)
	}
}

func withJWT(ctx context.Context, token string) context.Context {
	return metadata.NewIncomingContext(ctx, metadata.Pairs(grpcx.MetadataAppJWT, token))
}

func signToken(t *testing.T, key *ecdsa.PrivateKey, subject uuid.UUID) string {
	t.Helper()
	claims := &jwtutils.CustomClaims{
		Roles: []jwtutils.RoleClaim{{Role: roleslug.Guardian}},
		Type:  jwttype.AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject.String(),
			Issuer:    jwtutils.DefaultIssuer,
			Audience:  jwt.ClaimStrings{jwtutils.DefaultAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func wantCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	st, ok := status.FromError(err)
	if !ok || st.Code() != want {
		t.Fatalf("status = %v, want %v", err, want)
	}
}
