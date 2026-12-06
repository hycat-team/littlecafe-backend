// Package grpc exposes the Identity read contract over gRPC. It never exposes
// mutations; writes stay in the owning use cases and events.
package grpc

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/hycat-team/littlecafe-backend/contracts/grpcx"
	identityv1 "github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

// ServerDeps is the explicit read-only dependency set of the gRPC server.
type ServerDeps struct {
	Accounts      repositories.AccountRepository
	Branches      repositories.BranchRepository
	Links         repositories.GuardianLinkRepository
	Children      repositories.ChildProfileRepository
	Invites       repositories.AccountInviteRepository
	Registrations ports.RegistrationStore
	PublicKey     *ecdsa.PublicKey
	Authorize     func(context.Context, ...string) error
	Issuer        string
	Audience      string
}

// Server implements IdentityReadService.
type Server struct {
	identityv1.UnimplementedIdentityReadServiceServer

	accounts      repositories.AccountRepository
	branches      repositories.BranchRepository
	links         repositories.GuardianLinkRepository
	children      repositories.ChildProfileRepository
	invites       repositories.AccountInviteRepository
	registrations ports.RegistrationStore
	publicKey     *ecdsa.PublicKey
	authorize     func(context.Context, ...string) error
	issuer        string
	audience      string
}

// NewServer validates the read dependencies.
func NewServer(deps ServerDeps) (*Server, error) {
	switch {
	case deps.Accounts == nil:
		return nil, errors.New("identity grpc: account repository is required")
	case deps.Branches == nil:
		return nil, errors.New("identity grpc: branch repository is required")
	case deps.Links == nil:
		return nil, errors.New("identity grpc: guardian link repository is required")
	case deps.Children == nil:
		return nil, errors.New("identity grpc: child repository is required")
	case deps.Invites == nil:
		return nil, errors.New("identity grpc: invite repository is required")
	case deps.Registrations == nil:
		return nil, errors.New("identity grpc: registration store is required")
	case deps.PublicKey == nil:
		return nil, errors.New("identity grpc: JWT public key is required")
	}
	issuer := strings.TrimSpace(deps.Issuer)
	if issuer == "" {
		issuer = jwtutils.DefaultIssuer
	}
	audience := strings.TrimSpace(deps.Audience)
	if audience == "" {
		audience = jwtutils.DefaultAudience
	}
	authorize := deps.Authorize
	if authorize == nil {
		authorize = grpcx.RequireService
	}
	return &Server{
		accounts:      deps.Accounts,
		branches:      deps.Branches,
		links:         deps.Links,
		children:      deps.Children,
		invites:       deps.Invites,
		registrations: deps.Registrations,
		publicKey:     deps.PublicKey,
		authorize:     authorize,
		issuer:        issuer,
		audience:      audience,
	}, nil
}

// RegisterGRPC mounts the read service.
func (s *Server) RegisterGRPC(server *grpc.Server) {
	identityv1.RegisterIdentityReadServiceServer(server, s)
}

// GetAccount returns the minimal account summary.
func (s *Server) GetAccount(ctx context.Context, req *identityv1.GetAccountRequest) (*identityv1.AccountSummary, error) {
	if err := s.authorizeService(ctx, "commerce", "experience", "ai", "platform"); err != nil {
		return nil, err
	}
	accountID, err := uuid.Parse(strings.TrimSpace(req.GetAccountId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "account_id must be a UUID")
	}
	account, err := s.accounts.GetByID(context.Background(), accountID)
	if err != nil && account != nil {
		return nil, status.Error(codes.Internal, "load account")
	}
	if account == nil {
		return nil, status.Error(codes.NotFound, "account not found")
	}
	return accountSummary(account), nil
}

// GetBranch returns the branch summary.
func (s *Server) GetBranch(ctx context.Context, req *identityv1.GetBranchRequest) (*identityv1.BranchSummary, error) {
	if err := s.authorizeService(ctx, "commerce", "experience", "ai", "platform"); err != nil {
		return nil, err
	}
	branchID, err := uuid.Parse(strings.TrimSpace(req.GetBranchId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "branch_id must be a UUID")
	}
	branch, err := s.branches.GetByID(context.Background(), branchID)
	if err != nil && branch != nil {
		return nil, status.Error(codes.Internal, "load branch")
	}
	if branch == nil {
		return nil, status.Error(codes.NotFound, "branch not found")
	}
	return branchSummary(branch), nil
}

// CheckGuardianLink reports whether the guardian has an active link.
func (s *Server) CheckGuardianLink(ctx context.Context, req *identityv1.CheckGuardianLinkRequest) (*identityv1.CheckGuardianLinkResponse, error) {
	if err := s.authorizeService(ctx, "commerce", "experience", "ai", "platform"); err != nil {
		return nil, err
	}
	guardianID, err := uuid.Parse(strings.TrimSpace(req.GetGuardianId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "guardian_id must be a UUID")
	}
	childID, err := uuid.Parse(strings.TrimSpace(req.GetChildId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "child_id must be a UUID")
	}
	active, err := s.links.ExistsActive(context.Background(), guardianID, childID)
	if err != nil {
		return nil, status.Error(codes.Internal, "check guardian link")
	}
	return &identityv1.CheckGuardianLinkResponse{Active: active}, nil
}

// GetChildProfile requires a user JWT and an active GuardianLink for that
// subject. Missing or invalid identity is PERMISSION_DENIED, never NotFound.
func (s *Server) GetChildProfile(ctx context.Context, req *identityv1.GetChildProfileRequest) (*identityv1.ChildSnapshot, error) {
	if err := s.authorizeService(ctx, "commerce", "experience", "ai", "platform"); err != nil {
		return nil, err
	}
	guardianID, err := s.guardianFromMetadata(ctx)
	if err != nil {
		return nil, err
	}
	childID, err := uuid.Parse(strings.TrimSpace(req.GetChildId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "child_id must be a UUID")
	}
	active, err := s.links.ExistsActive(context.Background(), guardianID, childID)
	if err != nil {
		return nil, status.Error(codes.Internal, "check guardian link")
	}
	if !active {
		return nil, status.Error(codes.PermissionDenied, "no active guardian link")
	}
	child, err := s.children.GetByID(context.Background(), childID)
	if err != nil && child != nil {
		return nil, status.Error(codes.Internal, "load child")
	}
	if child == nil || !child.IsActive() {
		return nil, status.Error(codes.NotFound, "child not found")
	}
	return childSnapshot(child), nil
}

// GetAccountContact returns PII for internal email delivery only.
func (s *Server) GetAccountContact(ctx context.Context, req *identityv1.GetAccountContactRequest) (*identityv1.AccountContact, error) {
	if err := s.authorizeService(ctx, "platform"); err != nil {
		return nil, err
	}
	accountID, err := uuid.Parse(strings.TrimSpace(req.GetAccountId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "account_id must be a UUID")
	}
	account, err := s.accounts.GetByID(context.Background(), accountID)
	if err != nil && account != nil {
		return nil, status.Error(codes.Internal, "load account")
	}
	if account == nil {
		return nil, status.Error(codes.NotFound, "account not found")
	}
	return &identityv1.AccountContact{
		AccountId:   account.ID.String(),
		Email:       account.Email,
		DisplayName: account.DisplayName,
		Locale:      "vi",
	}, nil
}

// GetAccountInviteContact returns the invite recipient email for Platform.
func (s *Server) GetAccountInviteContact(ctx context.Context, req *identityv1.GetAccountInviteContactRequest) (*identityv1.AccountInviteContact, error) {
	if err := s.authorizeService(ctx, "platform"); err != nil {
		return nil, err
	}
	inviteID, err := uuid.Parse(strings.TrimSpace(req.GetInviteId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invite_id must be a UUID")
	}
	invite, err := s.invites.GetByID(context.Background(), inviteID)
	if err != nil && invite != nil {
		return nil, status.Error(codes.Internal, "load invite")
	}
	if invite == nil {
		return nil, status.Error(codes.NotFound, "invite not found")
	}
	return &identityv1.AccountInviteContact{InviteId: invite.ID.String(), Email: invite.Email}, nil
}

// GetRegistrationContact returns the pending registration email for Platform.
func (s *Server) GetRegistrationContact(ctx context.Context, req *identityv1.GetRegistrationContactRequest) (*identityv1.RegistrationContact, error) {
	if err := s.authorizeService(ctx, "platform"); err != nil {
		return nil, err
	}
	registrationID, err := uuid.Parse(strings.TrimSpace(req.GetRegistrationId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "registration_id must be a UUID")
	}
	data, err := s.registrations.GetByID(context.Background(), registrationID)
	if err != nil {
		if errors.Is(err, ports.ErrRegistrationNotFound) {
			return nil, status.Error(codes.NotFound, "registration not found")
		}
		return nil, status.Error(codes.Internal, "load registration")
	}
	if data == nil {
		return nil, status.Error(codes.NotFound, "registration not found")
	}
	return &identityv1.RegistrationContact{
		RegistrationId: data.RegistrationID.String(),
		Email:          data.Email,
		Locale:         "vi",
	}, nil
}

// GetAccountAuthState returns the authoritative token version and status.
func (s *Server) GetAccountAuthState(ctx context.Context, req *identityv1.GetAccountAuthStateRequest) (*identityv1.AccountAuthState, error) {
	if err := s.authorizeService(ctx, "commerce", "experience", "ai", "platform"); err != nil {
		return nil, err
	}
	accountID, err := uuid.Parse(strings.TrimSpace(req.GetAccountId()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "account_id must be a UUID")
	}
	account, err := s.accounts.GetByID(context.Background(), accountID)
	if err != nil && account != nil {
		return nil, status.Error(codes.Internal, "load account")
	}
	if account == nil {
		return nil, status.Error(codes.NotFound, "account not found")
	}
	return &identityv1.AccountAuthState{
		AccountId:    account.ID.String(),
		TokenVersion: account.TokenVersion,
		Status:       accountStatusToProto(account.Status),
	}, nil
}

func (s *Server) authorizeService(ctx context.Context, allowed ...string) error {
	if s.authorize != nil {
		return s.authorize(ctx, allowed...)
	}
	return grpcx.RequireService(ctx, allowed...)
}

func (s *Server) guardianFromMetadata(ctx context.Context) (uuid.UUID, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return uuid.Nil, status.Error(codes.PermissionDenied, "missing user JWT")
	}
	values := md.Get(grpcx.MetadataAppJWT)
	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return uuid.Nil, status.Error(codes.PermissionDenied, "missing user JWT")
	}
	claims, err := jwtutils.ValidateTokenES256(
		strings.TrimSpace(values[0]),
		jwttype.AccessToken,
		s.publicKey,
		jwtutils.WithIssuer(s.issuer),
		jwtutils.WithAudience(s.audience),
	)
	if err != nil {
		return uuid.Nil, status.Error(codes.PermissionDenied, "invalid user JWT")
	}
	guardianID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, status.Error(codes.PermissionDenied, "invalid user JWT subject")
	}
	return guardianID, nil
}

var _ identityv1.IdentityReadServiceServer = (*Server)(nil)
