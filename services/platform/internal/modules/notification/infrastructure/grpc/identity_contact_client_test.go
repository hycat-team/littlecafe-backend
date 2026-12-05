package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIdentityContactClientRequiresMTLS(t *testing.T) {
	t.Setenv("GRPC_TLS_CA_FILE", "")
	t.Setenv("GRPC_TLS_CERT_FILE", "")
	t.Setenv("GRPC_TLS_KEY_FILE", "")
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
