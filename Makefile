# Config and variables
export

SERVICES := commerce experience ai platform
WIRE_VERSION := v0.7.0
GOOSE_VERSION := v3.28.0
BUF_VERSION := v1.57.2
OAPI_CODEGEN_VERSION := v2.4.1
REDOCLY_VERSION := 1.34.5
ASYNCAPI_VERSION := 6.2.1
DOCS_SPEC ?= contracts/openapi/components.yaml
DOCS_OUT ?= docs-site
DOCS_PORT ?= 8090
DOCS_TITLE ?= LittleCafe API
GO_BUILD_FLAGS := -trimpath -ldflags="-s -w"
BIN_DIR := bin
PROTO_FILES := $(wildcard contracts/proto/*.proto contracts/proto/*/*.proto contracts/proto/*/*/*.proto contracts/proto/*/*/*/*.proto)

DB_HOST ?= localhost
DB_USER ?= littlecafe_$(SVC)
DB_PASSWORD ?= local_$(SVC)_password
DB_NAME ?= littlecafe_$(SVC)
DB_PORT ?= 5432
DB_SSLMODE ?= disable
DB_TIMEZONE ?= Asia/Ho_Chi_Minh
MIGRATION_DSN := "host=$(DB_HOST) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) port=$(DB_PORT) sslmode=$(DB_SSLMODE) TimeZone=$(DB_TIMEZONE)"

SERVER_PORT ?= 8080
CONFIG_BASE ?= $(abspath configs/base.yaml)
CONFIG_OVERLAY ?= $(abspath configs/$(SVC).yaml)
TEST_FLAGS ?=
COVER_DIR ?= coverage
COVER_PROFILE := $(COVER_DIR)/coverage.out
COVER_BUSINESS_PROFILE := $(COVER_DIR)/coverage.business.out
COVER_DATA_PROFILE := $(COVER_DIR)/coverage.data-access.out
COVER_SUMMARY := $(COVER_DIR)/summary.md
COVER_HTML := $(COVER_DIR)/coverage.html
COVER_FLAGS ?= -covermode=atomic
COVER_MIN ?= 80
COVER_RULES ?= scripts/coverage/layers.txt
COVER_EXCLUDE ?= cmd/,internal/di/,internal/bootstrap/,database/migrations/,contracts/openapi/,shared/provider.go,_gen.go,.pb.go,_mock.go,mocks/,tests/
COVER_PKGS := ./shared/... ./contracts/... ./services/commerce/... ./services/experience/... ./services/ai/... ./services/platform/...
DIFF_BASE ?=
COVER_DIFF_MIN ?=
MODULES := shared contracts services/commerce services/experience services/ai services/platform
COVER_FILTER_ARGS := -in "$(COVER_PROFILE)" -out "$(COVER_BUSINESS_PROFILE)" -out-data "$(COVER_DATA_PROFILE)" -rules "$(COVER_RULES)" -exclude "$(COVER_EXCLUDE)" -summary "$(COVER_SUMMARY)"
COVER_DIFF_ARGS := $(if $(DIFF_BASE),-diff-base "$(DIFF_BASE)" $(if $(COVER_DIFF_MIN),-diff-min $(COVER_DIFF_MIN)))

# SOPS runs from a local binary on developer machines; the VPS and CI set
# SOPS_MODE=docker to use the pinned image instead.
SOPS_MODE ?= binary

ifeq ($(OS),Windows_NT)
GO_BIN_EXT := .exe
PWSH ?= powershell
MKDIR_BIN_CMD := $(PWSH) -NoProfile -Command "New-Item -ItemType Directory -Force -Path '$(BIN_DIR)' | Out-Null"
CLEAN_BIN_CMD := $(PWSH) -NoProfile -Command "Remove-Item -Recurse -Force -Path '$(BIN_DIR)' -ErrorAction SilentlyContinue"
MKDIR_COVER_CMD := $(PWSH) -NoProfile -Command "New-Item -ItemType Directory -Force -Path '$(COVER_DIR)' | Out-Null"
CLEAN_COVER_CMD := $(PWSH) -NoProfile -Command "Remove-Item -Recurse -Force -Path '$(COVER_DIR)' -ErrorAction SilentlyContinue"
FMT_CHECK_CMD := powershell -Command '$$files = gofmt -l .; if ($$files) { Write-Error ($$files -join [Environment]::NewLine); exit 1 }'
TEST_CMD := go test $(TEST_FLAGS) ./...
RACE_TEST_CMD := go test -race $(TEST_FLAGS) ./...
RUN_BIN = ..\..\$(subst /,\,$(BIN_DIR))\$(SVC)$(GO_BIN_EXT)
else
GO_BIN_EXT :=
PWSH ?= pwsh
MKDIR_BIN_CMD := mkdir -p "$(BIN_DIR)"
CLEAN_BIN_CMD := rm -rf "$(BIN_DIR)"
MKDIR_COVER_CMD := mkdir -p "$(COVER_DIR)"
CLEAN_COVER_CMD := rm -rf "$(COVER_DIR)"
FMT_CHECK_CMD := test -z "$$(gofmt -l .)"
TEST_CMD := go test $(TEST_FLAGS) ./...
RACE_TEST_CMD := go test -race $(TEST_FLAGS) ./...
RUN_BIN = ../../$(BIN_DIR)/$(SVC)$(GO_BIN_EXT)
endif

FMT_CMD := gofmt -w .

SVC := $(or $(SVC),$(svc))
name := $(or $(name),$(NAME))
SVC_REQ = $(if $(filter $(SVC),$(SERVICES)),,$(error This target requires svc=<$(SERVICES)> — e.g. make $@ svc=commerce))
unexport SVC_REQ

.PHONY: help install-tools wire wire-all buf-gen buf-lint openapi-gen openapi-lint \
	asyncapi-lint openapi-check docs-build docs-preview error-codes-check contract-lint \
	gateway-policy generate generate-check fmt fmt-check tidy tidy-check vet test test-race test-cover \
	coverage-report coverage-test test-cover-html coverage-check lint check team-check team-list team-test build build-all \
	run dev clean migrate-status migrate-up migrate-down migrate-create migrate-version \
	hash-password seed-admin-local \
	docker-infra-up docker-dev-up docker-dev-stop docker-dev-down docker-prod-up \
	docker-prod-stop docker-prod-down nginx-reload-local env-local env-local-refresh \
	env-local-check env-decrypt env-encrypt env-edit env-updatekeys env-check env-verify \
	env-sops-test

GROUP ?=

help:
	@sh scripts/help.sh $(GROUP)

help-%:
	@sh scripts/help.sh $*

install-tools:
	@echo Installing pinned development tools...
	@go install github.com/google/wire/cmd/wire@$(WIRE_VERSION)
	@go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	@go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	@echo Development tools installed.

wire:
	$(SVC_REQ)
	@echo Running Google Wire for service $(SVC)...
	@go run github.com/google/wire/cmd/wire@$(WIRE_VERSION) ./services/$(SVC)/internal/di/...
	@echo Google Wire finished for $(SVC).

wire-all:
	@echo Running Google Wire for all services...
	@for svc in $(SERVICES); do \
		go run github.com/google/wire/cmd/wire@$(WIRE_VERSION) ./services/$$svc/internal/di/... || exit 1; \
	done
	@echo Google Wire finished for all services.

buf-gen:
	@echo Generating protobuf stubs into contracts/...
	@$(if $(strip $(PROTO_FILES)),buf generate,echo "No protobuf contracts yet; skipping generation.")
	@echo Protobuf generation finished.

buf-lint:
	@echo Linting protobuf contracts...
	@$(if $(strip $(PROTO_FILES)),buf lint,echo "No protobuf contracts yet; skipping lint.")
	@echo Protobuf lint finished.

openapi-gen:
	@echo Generating strict OpenAPI server types...
	@cd contracts/openapi && go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) --config oapi-codegen.yaml components.yaml
	@echo OpenAPI generation finished.

openapi-lint:
	@echo Linting OpenAPI contracts...
	@npx --yes @redocly/cli@$(REDOCLY_VERSION) lint contracts/openapi/components.yaml

asyncapi-lint:
	@echo Validating AsyncAPI contracts...
	@npx --yes @asyncapi/cli@$(ASYNCAPI_VERSION) validate contracts/asyncapi/asyncapi.yaml

openapi-check: openapi-gen
	@git diff --exit-code -- contracts/openapi

docs-build:
	@echo Building OpenAPI docs...
	@mkdir -p "$(DOCS_OUT)"
	@npx --yes @redocly/cli@$(REDOCLY_VERSION) build-docs "$(DOCS_SPEC)" -o "$(DOCS_OUT)/index.html" --title "$(DOCS_TITLE)"

docs-preview:
	@echo OpenAPI docs: http://127.0.0.1:$(DOCS_PORT)
	@npx --yes @redocly/cli@$(REDOCLY_VERSION) preview-docs "$(DOCS_SPEC)" --host 127.0.0.1 --port $(DOCS_PORT) --use-community-edition

error-codes-check:
	@sh deployments/scripts/check-error-codes.sh

contract-lint: buf-lint openapi-lint asyncapi-lint error-codes-check
	@echo Contract lint finished.


gateway-policy:
	@echo Generating OpenResty route policy from OpenAPI...
	@go run ./contracts/cmd/gateway-policy -input contracts/openapi/components.yaml -output deployments/openresty/lua/policy_gen.json
	@echo Gateway policy generation finished.

generate: wire-all openapi-gen gateway-policy

fmt:
	@echo Formatting Go source files...
	@$(FMT_CMD)
	@echo Go source formatting finished.

fmt-check:
	@echo Checking Go source formatting...
	@$(FMT_CHECK_CMD)
	@echo Go source formatting is valid.

tidy:
	@echo "Tidying Go modules (workspace)..."
	@go work sync
	@for module in $(MODULES); do \
		( cd "$$module" && go mod tidy ) || exit 1; \
	done
	@echo Go module tidy finished.

tidy-check:
	@echo Checking whether go.mod and go.sum files are tidy...
	@for module in $(MODULES); do \
		( cd "$$module" && go mod tidy -diff ) || { \
			echo "$$module is not tidy; run 'make tidy' and commit the result."; \
			exit 1; \
		}; \
	done
	@echo Go module files are tidy.

generate-check:
	@echo Checking generated Wire and OpenAPI sources...
	@$(MAKE) generate
	@git diff --exit-code -- contracts/openapi go.work.sum services/commerce/internal/di services/experience/internal/di services/ai/internal/di services/platform/internal/di deployments/openresty/lua/policy_gen.json || \
		{ echo "Generated files or go.work.sum are stale; run 'make generate' and commit the result."; exit 1; }
	@echo Generated files are up to date.

vet:
	@echo "Running go vet (all workspace modules)..."
	@for module in $(MODULES); do \
		( cd "$$module" && go vet ./... ) || exit 1; \
	done
	@echo Go vet finished.

test:
	@echo "Running Go tests (all workspace modules)..."
	@for module in $(MODULES); do \
		( cd "$$module" && $(TEST_CMD) ) || exit 1; \
	done
	@echo Go tests finished.

test-race:
	@echo "Running Go tests with race detector (all workspace modules)..."
	@for module in $(MODULES); do \
		( cd "$$module" && $(RACE_TEST_CMD) ) || exit 1; \
	done
	@echo Go race tests finished.

certs-test:
	@echo "Running certificate lifecycle tests..."
	@bash deployments/scripts/tests/certs_test.sh

test-cover:
	@echo "Running Go statement coverage (all workspace modules)..."
	@$(MKDIR_COVER_CMD)
	@go test $(TEST_FLAGS) $(COVER_FLAGS) -coverprofile="$(COVER_PROFILE)" $(COVER_PKGS)
	@echo "Coverage profile: $(COVER_PROFILE)"

coverage-report: test-cover
	@go run scripts/coverage/filter.go $(COVER_FILTER_ARGS)

coverage-check: test-cover
	@go run scripts/coverage/filter.go $(COVER_FILTER_ARGS) -min $(COVER_MIN) $(COVER_DIFF_ARGS)

coverage-test:
	@echo "Running coverage tooling tests..."
	@go test scripts/coverage/filter.go scripts/coverage/filter_test.go

test-cover-html: coverage-report
	@go tool cover -html="$(COVER_BUSINESS_PROFILE)" -o "$(COVER_HTML)"
	@echo "Coverage report: $(COVER_HTML)"

team-check:
	@echo Checking Spec Kit feature layout...
	@$(PWSH) -NoProfile -File scripts/speckit/team-feature.ps1 check -Strict
	@$(PWSH) -NoProfile -File scripts/speckit/check-template-markers.ps1

team-list:
	@$(PWSH) -NoProfile -File scripts/speckit/team-feature.ps1 list

team-test:
	@$(PWSH) -NoProfile -File scripts/speckit/tests/team-feature.tests.ps1

env-local:
	@SOPS_MODE=$(SOPS_MODE) sh deployments/scripts/local-env.sh

env-local-refresh:
	@SOPS_MODE=$(SOPS_MODE) sh deployments/scripts/local-env.sh --refresh

env-local-check:
	@sh scripts/env/check-local-env.sh

env-decrypt:
	@SOPS_MODE=$(SOPS_MODE) ENVS="$(if $(ENV),$(ENV),local staging production)" sh deployments/scripts/decrypt-envs.sh

env-encrypt:
	@if [ -z "$(ENV)" ]; then echo "usage: make env-encrypt ENV=local|staging|production"; exit 64; fi
	@SOPS_MODE=$(SOPS_MODE) ENV=$(ENV) sh deployments/scripts/encrypt-env.sh

env-edit:
	@if [ -z "$(ENV)" ]; then echo "usage: make env-edit ENV=local|staging|production"; exit 64; fi
	@SOPS_MODE=$(SOPS_MODE) sh deployments/scripts/sops-run.sh edit deployments/env/$(ENV).env.enc

env-updatekeys:
	@for env in local staging production; do \
		echo "Syncing recipients for $${env}..."; \
		SOPS_MODE=$(SOPS_MODE) sh deployments/scripts/sops-run.sh updatekeys --yes --input-type dotenv deployments/env/$${env}.env.enc; \
	done

env-check:
	@sh deployments/scripts/check-env-keys.sh

env-verify:
	@SOPS_MODE=$(SOPS_MODE) ENV=$(ENV) sh deployments/scripts/verify-env-keys.sh

env-sops-test:
	@SOPS_MODE=$(SOPS_MODE) sh deployments/scripts/tests/apply-env.tests.sh
	@sh deployments/scripts/tests/merge-env-overlay.tests.sh

lint: fmt-check vet

check: fmt-check tidy-check generate-check vet test-race contract-lint build-all team-check coverage-test coverage-check env-check

build:
	$(SVC_REQ)
	@echo Building service $(SVC)...
	@$(MKDIR_BIN_CMD)
	@go build $(GO_BUILD_FLAGS) -o "$(BIN_DIR)/$(SVC)$(GO_BIN_EXT)" ./services/$(SVC)/cmd/$(SVC)
	@echo Build succeeded. Binary: $(BIN_DIR)/$(SVC)$(GO_BIN_EXT)

build-all:
	@echo Building service binaries...
	@$(MKDIR_BIN_CMD)
	@for svc in $(SERVICES); do \
		go build $(GO_BUILD_FLAGS) -o "$(BIN_DIR)/$$svc$(GO_BIN_EXT)" ./services/$$svc/cmd/$$svc || exit 1; \
	done
	@echo Build succeeded. Binaries in $(BIN_DIR)/

run: build
	$(SVC_REQ)
	@echo Starting $(SVC) service...
	@cd services/$(SVC) && $(RUN_BIN)

dev: generate build-all

clean:
	@echo Cleaning generated binaries and coverage reports...
	@$(CLEAN_BIN_CMD)
	@$(CLEAN_COVER_CMD)
	@echo Clean finished.

hash-password: PASS =
hash-password:
	@test -n "$$PASS" || { echo "usage: make hash-password PASS=..." >&2; exit 64; }
	@go run ./services/commerce/cmd/hash-password

migrate-status:
	$(SVC_REQ)
	@goose -dir ./services/$(SVC)/database/migrations postgres $(MIGRATION_DSN) status

migrate-up:
	$(SVC_REQ)
	@goose -dir ./services/$(SVC)/database/migrations postgres $(MIGRATION_DSN) up

migrate-down:
	$(SVC_REQ)
	@goose -dir ./services/$(SVC)/database/migrations postgres $(MIGRATION_DSN) down

migrate-create:
	$(SVC_REQ)
ifndef name
	$(error migrate-create requires name=xxx — e.g. make migrate-create svc=commerce name=add_feature)
endif
	@goose -dir ./services/$(SVC)/database/migrations create $(name) sql

migrate-version:
	$(SVC_REQ)
	@goose -dir ./services/$(SVC)/database/migrations postgres $(MIGRATION_DSN) version

seed-admin-local: EMAIL = admin@local.test
seed-admin-local: PASS = 123456
seed-admin-local: NAME = Local Admin
seed-admin-local:
	@sh scripts/dev/seed-admin-local.sh

docker-dev-up:
	@docker compose -f deployments/docker-compose.yml --env-file .env --profile full up -d --build

docker-infra-up:
	@docker compose -f deployments/docker-compose.yml --env-file .env --profile infra up -d

docker-dev-stop:
	@docker compose -f deployments/docker-compose.yml --env-file .env stop

docker-dev-down:
	@docker compose -f deployments/docker-compose.yml --env-file .env down -v

nginx-reload-local:
	@docker compose -f deployments/docker-compose.yml --env-file .env exec nginx nginx -t
	@docker compose -f deployments/docker-compose.yml --env-file .env exec nginx nginx -s reload

docker-prod-up:
	@docker compose -f deployments/docker-compose.prod.yml --env-file .env.production --env-file .env.deploy up -d

docker-prod-stop:
	@docker compose -f deployments/docker-compose.prod.yml --env-file .env.production --env-file .env.deploy stop

docker-prod-down:
	@docker compose -f deployments/docker-compose.prod.yml --env-file .env.production --env-file .env.deploy down

