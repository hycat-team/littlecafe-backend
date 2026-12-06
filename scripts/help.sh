#!/usr/bin/env sh
# Print Makefile help. No argument prints the group index; a group name prints
# every target in that group; "all" prints every group.
set -eu

group=${1:-}

summary() {
  cat <<'EOF'
LittleCafe backend Makefile

Usage: make <target> [svc=...]

Groups:
  dev        build, run, tooling, clean              make help-dev
  quality    formatting, tidy, vet, full gate        make help-quality
  test       unit/race tests and layered coverage    make help-test
  env        SOPS env decrypt/encrypt/edit/check     make help-env
  contracts  OpenAPI, AsyncAPI, protobuf, docs       make help-contracts
  data       database migrations                     make help-data
  ops        Docker Compose and Nginx                make help-ops
  team       Spec Kit checks                         make help-team

  make help-all       show every target
  make help GROUP=env show one group (same as make help-env)
EOF
}

group_dev() {
  cat <<'EOF'
Development and tooling
  make install-tools          install pinned wire, buf and goose
  make wire svc=commerce      regenerate Wire for one service
  make wire-all               regenerate Wire for all services
  make build svc=commerce     build one service into bin/
  make build-all              build every service
  make run svc=commerce       build and run one service
  make dev                    generate code and build all services
  make clean                  remove bin/ and coverage/
  make hash-password PASS=... print an Argon2id password hash
EOF
}

group_quality() {
  cat <<'EOF'
Quality gates
  make fmt                    gofmt -w .
  make fmt-check              fail when any Go file is not formatted
  make tidy                   go work sync + go mod tidy for every module
  make tidy-check             fail when any module is not tidy
  make vet                    go vet every workspace module
  make generate-check         fail when Wire/OpenAPI output is stale
  make lint                   fmt-check + vet
  make check                  full gate: fmt, tidy, generate, vet, race, contracts,
                              build, team, coverage, env
EOF
}

group_test() {
  cat <<'EOF'
Tests and coverage
  make test                   run every workspace test
  make test-race              run every workspace test with the race detector
  make test-cover             write coverage/coverage.out
  make coverage-report        write business/data-access profiles and layer report
  make coverage-check         enforce global + layer coverage (DIFF_BASE=ref for diff)
  make coverage-test          run coverage tooling tests
  make test-cover-html        write coverage/coverage.html
EOF
}

group_env() {
  cat <<'EOF'
Environment and SOPS
  make env-local              local.env.enc + .env.local -> .env
  make env-local-refresh      strict refresh; fails without the local age key
  make env-local-check        compare .env with local.env.example
  make env-decrypt            all: .env, .env.staging, .env.production
  make env-decrypt ENV=staging  one environment
  make env-encrypt ENV=staging  validate key order, then write staging.env.enc
  make env-edit ENV=local     open the SOPS editor (local|staging|production)
  make env-check              check keys/order/duplicates/CR/SOPS metadata
  make env-verify             list environments this machine can decrypt
  make env-verify ENV=staging strict check for one environment
  make env-updatekeys         sync age recipients
  make env-sops-test          run SOPS helper tests

Plaintext .env files are gitignored; do not commit them.
EOF
}

group_contracts() {
  cat <<'EOF'
Contracts and docs
  make generate               regenerate Wire + OpenAPI
  make openapi-gen            regenerate OpenAPI server types
  make openapi-lint           lint contracts/openapi/components.yaml
  make openapi-check          regenerate OpenAPI and fail on diff
  make asyncapi-lint          validate contracts/asyncapi/asyncapi.yaml
  make buf-gen                regenerate protobuf stubs
  make buf-lint               lint protobuf contracts
  make error-codes-check      validate OpenAPI x-error-codes
  make contract-lint          buf + OpenAPI + AsyncAPI + error codes
  make docs-build             build the OpenAPI docs site
  make docs-preview           serve docs at http://127.0.0.1:8090
EOF
}

group_data() {
  cat <<'EOF'
Database and migrations
  make migrate-status svc=commerce   show Goose status
  make migrate-up svc=commerce       apply pending migrations
  make migrate-down svc=commerce     roll back one migration
  make migrate-create svc=commerce name=add_feature  create a SQL migration
  make migrate-version svc=commerce  show the current Goose version
  make seed-admin-local        create the local admin in the local DB
EOF
}

group_ops() {
  cat <<'EOF'
Operations
  make docker-infra-up        start local Postgres, Redis and RabbitMQ
  make docker-dev-up          start local infrastructure and every service
  make docker-dev-stop        stop the local stack
  make docker-dev-down        stop the local stack and remove its volumes
  make nginx-reload-local     test and reload the local Nginx container
  make docker-prod-up         start the production Compose project
  make docker-prod-stop       stop the production Compose project
  make docker-prod-down       stop production without deleting volumes
EOF
}

group_team() {
  cat <<'EOF'
Spec Kit and team tooling
  make team-check             validate specs/<owner>-<NNN>-<slug> layout
  make team-list              print the feature table from meta.json files
  make team-test              run the team-feature helper tests
EOF
}

case "$group" in
  "")
    summary
    ;;
  all)
    group_dev
    printf '\n'
    group_quality
    printf '\n'
    group_test
    printf '\n'
    group_env
    printf '\n'
    group_contracts
    printf '\n'
    group_data
    printf '\n'
    group_ops
    printf '\n'
    group_team
    ;;
  dev) group_dev ;;
  quality) group_quality ;;
  test) group_test ;;
  env) group_env ;;
  contracts) group_contracts ;;
  data) group_data ;;
  ops) group_ops ;;
  team) group_team ;;
  *)
    printf 'help: unknown group "%s"\n' "$group" >&2
    printf 'help: run "make help" to list groups\n' >&2
    exit 2
    ;;
esac
