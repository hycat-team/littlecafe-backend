// Command seed-admin creates the first active Admin outside the public API.
// Credentials come only from SEED_ADMIN_EMAIL / SEED_ADMIN_PASSWORD; the
// command records an identity.admin.seed audit row in the same transaction and
// is idempotent because any existing active Admin stops it.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identityentities "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	identityrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	identitypersistence "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/persistence"
	identitysecurity "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	infraaudit "github.com/hycat-team/littlecafe-backend/shared/infrastructure/audit"
	shareddb "github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
)

const auditActionAdminSeeded = "identity.admin.seed"

func main() {
	cfg := commerceconfig.Load()
	log := logger.New(cfg.App.Env, cfg.Logger.FilePath, cfg.Logger.LogLevel, cfg.Logger.LogToFile)

	if err := run(context.Background(), cfg, log); err != nil {
		log.Fatal("failed to seed the initial admin", zap.Error(err))
	}
}

func run(ctx context.Context, cfg *commerceconfig.Config, log logger.Interface) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")))
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	displayName := strings.TrimSpace(os.Getenv("SEED_ADMIN_DISPLAY_NAME"))
	if email == "" || password == "" {
		return errors.New("SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD are required")
	}
	if displayName == "" {
		displayName = "Administrator"
	}

	gdb, err := shareddb.NewPostgresConnection(&cfg.Config, log)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	seeded, err := seedAdmin(ctx, seedDeps{
		Accounts:   identitypersistence.NewAccountRepository(gdb),
		RoleGrants: identitypersistence.NewRoleGrantRepository(gdb),
		UnitOfWork: shareddb.NewGormUnitOfWork(gdb),
		Hasher:     identitysecurity.NewPasswordHasher(),
		Audit:      infraaudit.NewDBRecorder(gdb),
	}, email, password, displayName)
	if err != nil {
		return err
	}
	if seeded {
		log.Info("initial admin seeded")
	} else {
		log.Info("an active admin already exists; nothing to do")
	}
	return nil
}

type seedDeps struct {
	Accounts   identityrepositories.AccountRepository
	RoleGrants identityrepositories.RoleGrantRepository
	UnitOfWork sharedrepos.IUnitOfWork
	Hasher     interface {
		Hash(password string) (string, error)
	}
	Audit appaudit.Recorder
}

// seedAdmin creates the account and ADMIN grant only when no active Admin
// exists. It never overwrites an existing local password.
func seedAdmin(ctx context.Context, deps seedDeps, email, password, displayName string) (bool, error) {
	if deps.Audit == nil {
		return false, errors.New("audit recorder is required")
	}
	activeAdmins, err := deps.RoleGrants.CountActiveAdmins(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("count active admins: %w", err)
	}
	if activeAdmins > 0 {
		return false, nil
	}

	account, err := deps.Accounts.GetByEmail(ctx, email)
	if err != nil && account != nil {
		return false, fmt.Errorf("load seed account: %w", err)
	}

	var passwordHash string
	createAccount := account == nil
	setPassword := false
	if createAccount {
		passwordHash, err = deps.Hasher.Hash(password)
		if err != nil {
			return false, fmt.Errorf("hash seed password: %w", err)
		}
		account, err = identityentities.NewAccount(email, displayName, &passwordHash, nil)
		if err != nil {
			return false, fmt.Errorf("build seed account: %w", err)
		}
	} else if account.PasswordHash == nil {
		passwordHash, err = deps.Hasher.Hash(password)
		if err != nil {
			return false, fmt.Errorf("hash seed password: %w", err)
		}
		setPassword = true
	}

	grant, err := identityentities.NewRoleGrant(account.ID, roleslug.Admin, nil, nil, nil)
	if err != nil {
		return false, fmt.Errorf("build admin grant: %w", err)
	}

	err = deps.UnitOfWork.Execute(ctx, func(txCtx context.Context) error {
		if createAccount {
			if createErr := deps.Accounts.Create(txCtx, account); createErr != nil {
				return createErr
			}
		}
		if setPassword {
			if _, updateErr := deps.Accounts.UpdatePassword(txCtx, account.ID, passwordHash, true); updateErr != nil {
				return updateErr
			}
		}
		if createErr := deps.RoleGrants.Create(txCtx, grant); createErr != nil {
			return createErr
		}
		return deps.Audit.Record(txCtx, appaudit.Entry{
			Action:     auditActionAdminSeeded,
			TargetType: "account",
			TargetID:   account.ID.String(),
			Detail:     map[string]any{"role": string(roleslug.Admin)},
		})
	})
	if err != nil {
		return false, fmt.Errorf("persist seed admin: %w", err)
	}
	return true, nil
}
