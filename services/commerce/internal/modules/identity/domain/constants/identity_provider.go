package constants

// IdentityProvider is an external identity provider linked to an account.
type IdentityProvider string

const (
	IdentityProviderGoogle IdentityProvider = "GOOGLE"
)

// IsValid reports whether the provider is supported by the identity schema.
func (p IdentityProvider) IsValid() bool {
	return p == IdentityProviderGoogle
}
