// Package grpc resolves Identity contacts through the read-only IdentityReadService.
package grpc

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"

	"github.com/hycat-team/littlecafe-backend/contracts/grpcx"
	identityv1 "github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
)

type identityContactClient struct {
	address string
	timeout time.Duration

	mu     sync.Mutex
	conn   *grpc.ClientConn
	client identityv1.IdentityReadServiceClient
}

// NewIdentityContactClient builds a lazy client. Shared environments use mTLS;
// local development may use plaintext with the service-name metadata fallback.
func NewIdentityContactClient(address string, timeout time.Duration) ports.ContactClient {
	return &identityContactClient{address: address, timeout: timeout}
}

func (c *identityContactClient) GetAccountContact(ctx context.Context, accountID uuid.UUID) (string, error) {
	client, err := c.resolve()
	if err != nil {
		return "", err
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	contact, err := client.GetAccountContact(callCtx, &identityv1.GetAccountContactRequest{AccountId: accountID.String()})
	if err != nil {
		return "", fmt.Errorf("identity grpc account contact: %w", err)
	}
	return contact.GetEmail(), nil
}

func (c *identityContactClient) GetAccountInviteContact(ctx context.Context, inviteID uuid.UUID) (string, error) {
	client, err := c.resolve()
	if err != nil {
		return "", err
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	contact, err := client.GetAccountInviteContact(callCtx, &identityv1.GetAccountInviteContactRequest{InviteId: inviteID.String()})
	if err != nil {
		return "", fmt.Errorf("identity grpc invite contact: %w", err)
	}
	return contact.GetEmail(), nil
}

func (c *identityContactClient) GetRegistrationContact(ctx context.Context, registrationID uuid.UUID) (string, error) {
	client, err := c.resolve()
	if err != nil {
		return "", err
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	contact, err := client.GetRegistrationContact(callCtx, &identityv1.GetRegistrationContactRequest{RegistrationId: registrationID.String()})
	if err != nil {
		return "", fmt.Errorf("identity grpc registration contact: %w", err)
	}
	return contact.GetEmail(), nil
}

func (c *identityContactClient) GetAccountDisplayName(ctx context.Context, accountID uuid.UUID) (string, error) {
	client, err := c.resolve()
	if err != nil {
		return "", err
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	account, err := client.GetAccount(callCtx, &identityv1.GetAccountRequest{AccountId: accountID.String()})
	if err != nil {
		return "", fmt.Errorf("identity grpc account: %w", err)
	}
	return account.GetDisplayName(), nil
}

func (c *identityContactClient) GetBranchName(ctx context.Context, branchID uuid.UUID) (string, error) {
	client, err := c.resolve()
	if err != nil {
		return "", err
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	branch, err := client.GetBranch(callCtx, &identityv1.GetBranchRequest{BranchId: branchID.String()})
	if err != nil {
		return "", fmt.Errorf("identity grpc branch: %w", err)
	}
	return branch.GetName(), nil
}

func (c *identityContactClient) resolve() (identityv1.IdentityReadServiceClient, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client != nil {
		return c.client, nil
	}
	files := grpcx.MTLSFiles{
		CAFile:     os.Getenv("GRPC_CLIENT_TLS_CA_FILE"),
		CertFile:   os.Getenv("GRPC_CLIENT_TLS_CERT_FILE"),
		KeyFile:    os.Getenv("GRPC_CLIENT_TLS_KEY_FILE"),
		ServerName: os.Getenv("GRPC_CLIENT_TLS_SERVER_NAME"),
	}
	if files.CAFile == "" || files.CertFile == "" || files.KeyFile == "" {
		mtlsRequired := strings.EqualFold(os.Getenv("GRPC_MTLS_REQUIRED"), "true")
		if !mtlsRequired && os.Getenv("SERVER_ENV") == "development" {
			conn, err := grpcx.DialServiceInsecure(c.address, "platform")
			if err != nil {
				return nil, fmt.Errorf("identity grpc: dial insecure: %w", err)
			}
			c.conn = conn
			c.client = identityv1.NewIdentityReadServiceClient(conn)
			return c.client, nil
		}
		return nil, fmt.Errorf("identity grpc: mTLS certificate paths are required")
	}
	conn, err := grpcx.DialService(c.address, files)
	if err != nil {
		return nil, fmt.Errorf("identity grpc: dial: %w", err)
	}
	c.conn = conn
	c.client = identityv1.NewIdentityReadServiceClient(conn)
	return c.client, nil
}

var _ ports.ContactClient = (*identityContactClient)(nil)
