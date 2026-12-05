package usecase

import "testing"

func TestNewUseCasesRejectMissingDeps(t *testing.T) {
	if _, err := NewAccountInviteUseCase(AccountInviteUseCaseDeps{}); err == nil {
		t.Fatal("account invite use case must reject empty deps")
	}
	if _, err := NewAdminAccountUseCase(AdminAccountUseCaseDeps{}); err == nil {
		t.Fatal("admin account use case must reject empty deps")
	}
	if _, err := NewChildUseCase(ChildUseCaseDeps{}); err == nil {
		t.Fatal("child use case must reject empty deps")
	}
	if _, err := NewGuardianLinkUseCase(GuardianLinkUseCaseDeps{}); err == nil {
		t.Fatal("guardian link use case must reject empty deps")
	}
	if _, err := NewRoleGrantUseCase(RoleGrantUseCaseDeps{}); err == nil {
		t.Fatal("role grant use case must reject empty deps")
	}
	if _, err := NewBranchUseCase(BranchUseCaseDeps{}); err == nil {
		t.Fatal("branch use case must reject empty deps")
	}
	if _, err := NewPasswordWriter(PasswordWriterDeps{}); err == nil {
		t.Fatal("password writer must reject empty deps")
	}
	if _, err := NewPasswordResetUseCase(PasswordResetUseCaseDeps{}); err == nil {
		t.Fatal("password reset use case must reject empty deps")
	}
	if _, err := NewChangePasswordUseCase(ChangePasswordUseCaseDeps{}); err == nil {
		t.Fatal("change password use case must reject empty deps")
	}
}
