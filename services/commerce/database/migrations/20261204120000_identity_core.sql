-- +goose Up
CREATE SCHEMA IF NOT EXISTS identity;

CREATE TABLE IF NOT EXISTS identity.accounts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    email TEXT NOT NULL,
    password_hash TEXT,
    display_name TEXT NOT NULL,
    phone TEXT,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    token_version BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT chk_accounts_status CHECK (status IN ('ACTIVE', 'DISABLED')),
    CONSTRAINT chk_accounts_email_not_empty CHECK (email <> ''),
    CONSTRAINT chk_accounts_display_name_not_empty CHECK (display_name <> '')
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_accounts_email_lower ON identity.accounts (LOWER(email));
CREATE INDEX IF NOT EXISTS idx_accounts_status ON identity.accounts (status);

CREATE TABLE IF NOT EXISTS identity.account_identities (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    account_id UUID NOT NULL REFERENCES identity.accounts (id),
    provider TEXT NOT NULL,
    provider_user_id TEXT NOT NULL,
    CONSTRAINT chk_account_identities_provider CHECK (provider IN ('GOOGLE'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_account_identities_provider_user
    ON identity.account_identities (provider, provider_user_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_account_identities_account_provider
    ON identity.account_identities (account_id, provider);

CREATE TABLE IF NOT EXISTS identity.branches (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    address TEXT,
    phone TEXT,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    created_by UUID REFERENCES identity.accounts (id),
    disabled_at TIMESTAMPTZ,
    CONSTRAINT chk_branches_status CHECK (status IN ('ACTIVE', 'DISABLED'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_branches_code ON identity.branches (code);
CREATE INDEX IF NOT EXISTS idx_branches_status ON identity.branches (status);

CREATE TABLE IF NOT EXISTS identity.account_role_grants (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    account_id UUID NOT NULL REFERENCES identity.accounts (id),
    role_slug TEXT NOT NULL,
    branch_id UUID REFERENCES identity.branches (id),
    granted_by UUID REFERENCES identity.accounts (id),
    revoked_at TIMESTAMPTZ,
    revoked_by UUID REFERENCES identity.accounts (id),
    reason TEXT,
    CONSTRAINT chk_account_role_grants_role CHECK (role_slug IN ('GUARDIAN', 'STAFF', 'MANAGER', 'ADMIN')),
    CONSTRAINT chk_account_role_grants_branch CHECK (
        (role_slug IN ('STAFF', 'MANAGER') AND branch_id IS NOT NULL)
        OR (role_slug IN ('GUARDIAN', 'ADMIN') AND branch_id IS NULL)
    )
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_active_grant_no_branch
    ON identity.account_role_grants (account_id, role_slug)
    WHERE revoked_at IS NULL AND branch_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_active_grant_branch
    ON identity.account_role_grants (account_id, role_slug, branch_id)
    WHERE revoked_at IS NULL AND branch_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_account_role_grants_account
    ON identity.account_role_grants (account_id);
CREATE INDEX IF NOT EXISTS idx_account_role_grants_branch_role_active
    ON identity.account_role_grants (branch_id, role_slug)
    WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS identity.child_profiles (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    nickname TEXT NOT NULL,
    date_of_birth DATE NOT NULL,
    gender TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    created_by UUID NOT NULL REFERENCES identity.accounts (id),
    CONSTRAINT chk_child_profiles_nickname_length CHECK (CHAR_LENGTH(nickname) BETWEEN 1 AND 50),
    CONSTRAINT chk_child_profiles_gender CHECK (gender IN ('MALE', 'FEMALE', 'OTHER', 'UNSPECIFIED')),
    CONSTRAINT chk_child_profiles_status CHECK (status IN ('ACTIVE', 'DELETED'))
);
CREATE INDEX IF NOT EXISTS idx_child_profiles_status ON identity.child_profiles (status);

CREATE TABLE IF NOT EXISTS identity.guardian_links (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    guardian_id UUID NOT NULL REFERENCES identity.accounts (id),
    child_id UUID NOT NULL REFERENCES identity.child_profiles (id),
    revoked_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_active_guardian_link
    ON identity.guardian_links (guardian_id, child_id)
    WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_guardian_links_child_active
    ON identity.guardian_links (child_id)
    WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_guardian_links_guardian_active
    ON identity.guardian_links (guardian_id)
    WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS identity.refresh_sessions (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    account_id UUID NOT NULL REFERENCES identity.accounts (id),
    family_id UUID NOT NULL,
    token_digest TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    rotated_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_refresh_sessions_token_digest
    ON identity.refresh_sessions (token_digest);
CREATE INDEX IF NOT EXISTS idx_refresh_sessions_account ON identity.refresh_sessions (account_id);
CREATE INDEX IF NOT EXISTS idx_refresh_sessions_family ON identity.refresh_sessions (family_id);
CREATE INDEX IF NOT EXISTS idx_refresh_sessions_expires_at ON identity.refresh_sessions (expires_at);

CREATE TABLE IF NOT EXISTS identity.account_invites (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    email TEXT NOT NULL,
    role_slug TEXT NOT NULL,
    branch_id UUID NOT NULL REFERENCES identity.branches (id),
    invited_by UUID NOT NULL REFERENCES identity.accounts (id),
    token_digest TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL,
    accepted_at TIMESTAMPTZ,
    accepted_by UUID REFERENCES identity.accounts (id),
    revoked_at TIMESTAMPTZ,
    CONSTRAINT chk_account_invites_role CHECK (role_slug IN ('STAFF', 'MANAGER')),
    CONSTRAINT chk_account_invites_status CHECK (status IN ('PENDING', 'ACCEPTED', 'REVOKED')),
    CONSTRAINT chk_account_invites_email_not_empty CHECK (email <> '')
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_account_invites_token_digest
    ON identity.account_invites (token_digest);
CREATE INDEX IF NOT EXISTS idx_account_invites_email_lower ON identity.account_invites (LOWER(email));
CREATE INDEX IF NOT EXISTS idx_account_invites_status_expires_at
    ON identity.account_invites (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_account_invites_branch_role
    ON identity.account_invites (branch_id, role_slug);

-- +goose Down
DROP TABLE IF EXISTS identity.account_invites;
DROP TABLE IF EXISTS identity.refresh_sessions;
DROP TABLE IF EXISTS identity.guardian_links;
DROP TABLE IF EXISTS identity.child_profiles;
DROP TABLE IF EXISTS identity.account_role_grants;
DROP TABLE IF EXISTS identity.branches;
DROP TABLE IF EXISTS identity.account_identities;
DROP TABLE IF EXISTS identity.accounts;
DROP SCHEMA IF EXISTS identity;
