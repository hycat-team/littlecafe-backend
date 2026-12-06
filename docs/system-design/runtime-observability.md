# Runtime & Observability

## 1. Môi trường chạy

| Môi trường | Cách chạy | Ghi chú |
|---|---|---|
| Local dev | `deployments/docker-compose.yml` (profiles `infra`, `full`, `observability`) | Postgres, Redis, RabbitMQ; 4 service; Nginx 8080 |
| Production | Một VPS, `deployments/docker-compose.prod.yml` | Image GHCR pin digest, migration job trước rollout, Nginx |

- `make docker-infra-up`: chỉ hạ tầng (Postgres/Redis/RabbitMQ).
- `make docker-dev-up`: full stack (infra + 4 service + Nginx).
- Chạy service trên host: `make run svc=<service>`; port HTTP 8101-8104, gRPC 9101-9104 (xem `architecture.md`). Route protected chỉ gọi được qua Nginx vì service không tự verify JWT; dùng `make docker-dev-up` cho luồng end-to-end.
- Compose nạp env vào container qua `env_file`: dev dùng `.env`, production dùng `.env.production`; key canonical nằm trong `deployments/env/local.env.example` / `deployments/env/production.env.example`.
- Certificate local nằm ngoài repo (`CERTS_DIR`), mount read-only `/run/littlecafe/certs`; chi tiết `docs/operations/certificates.md`.
- `APP_MODE=http|worker|all` chọn thành phần chạy trong một binary.

## 2. CI (`.github/workflows/ci.yml`)

Chạy khi PR vào `main`/`develop` và push `develop` (bỏ qua `docs/**` và `*.md`); `main` không có push CI — promotion bằng fast-forward từ `develop`.

| Job | Chạy trên | Nội dung |
|---|---|---|
| static | PR + push `develop` | `make fmt-check`, `make tidy-check`, `make generate`, drift generated + `go.work.sum`, `make env-check`, `bash -n`, actionlint |
| test | PR + push `develop` | `make coverage-test`, `make coverage-check` (global + layer; diff coverage on PR), `make vet`, `check-boundaries.sh` |
| test-race | push `develop` | `make test-race TEST_FLAGS=-short` |
| infra | PR + push `develop` | `make env-sops-test`, validate Compose local/production/staging |

Workflow phụ:

- `contracts.yml`: chỉ chạy khi `contracts/**`, `buf.yaml`, `buf.gen.yaml`, `.redocly.yaml` hoặc `Makefile` đổi — buf/OpenAPI/AsyncAPI lint và drift generated.
- `docker.yml`: chỉ chạy khi `services/*/Dockerfile`, `go.work`, `.dockerignore` hoặc chính workflow đổi — build image `linux/amd64` (không push).

Image staging/production do CD build và push (`cd-staging.yml`, `cd.yml`); PR CI không build lại image.

## 3. CD (`.github/workflows/cd.yml`)

- Trigger: push tag `v*` hoặc `workflow_dispatch` với input `services` (`all` hoặc danh sách).
- Luồng: resolve plan → build/push GHCR (`:<sha>` + `:latest`, cache registry) → SSH upload compose/nginx → resolve digest immutable → cập nhật `/opt/littlecafe/.env.deploy` (`<SERVICE>_IMAGE=...@sha256:...`) → `compose pull` → chạy `migrate-<service>` (`--profile migrate`) → `up -d <service>` → recreate Nginx.
- Smoke: health container từng service + `https://api.littlecafe.kids/api/v1/health`.
- Rollback: dispatch lại với commit/tag cũ hoặc sửa digest trong `.env.deploy` rồi `up -d <service>`; chi tiết `docs/operations/deployment.md`.
- Secret (`DEPLOY_*`, `GHCR_*`) nằm trong GitHub Environment `production`; `/opt/littlecafe/.env.production` quản lý ngoài Git.

## 4. Logging

- `shared/pkg/logger`: Zap console (màu, dev) hoặc JSON (môi trường khác); file rotation qua lumberjack khi `logger.log_to_file`.
- `shared/observability/workerlog`: log chuẩn cho worker với `worker`, `triggerType`, `runId`, `durationMs`, counters và `result`.
- Error handler log Zap kèm `status`, `title`, `message`, `path`, `source` (stack frame nội bộ đã lọc), `cause` khi khác message.
- PII không được ghi log.

## 5. Metrics hiện có

`shared/infrastructure/messaging/metrics.go`:

- Counters: `publish_total`, `publish_failed`, `consume_ack_total`, `consume_nack_total`, `reconnect_total`.
- Gauges: `outbox_pending`, `queue_depth`, `dlq_depth` — cập nhật 30s bởi `OutboxWorker` qua `OutboxGaugeProbe` (đọc RabbitMQ management API).

**Trạng thái:** metrics chưa expose qua HTTP `/metrics`; hiện đọc qua `GetMetrics()` cho health/log. Không có Prometheus client instrumentation trong service.

## 6. OpenTelemetry & Prometheus (profile `observability`)

- `otel-collector` (contrib 0.138.0): nhận OTLP gRPC 4317/HTTP 4318, exporter `debug`.
- `prometheus` (v3.7.1): scrape chính collector (8888).
- **Trạng thái:** chỉ là scaffold; chưa có service nào gửi trace/metric, exporter mới ở mức debug. Bật profile này không ảnh hưởng runtime mặc định.

## 7. Vận hành

- Runbook triển khai/rollback: `docs/operations/deployment.md`.
- Certificate/mTLS: `docs/operations/certificates.md`.
- Setup local: `docs/development/bootstrap.md`.
- Không dùng `docker compose down -v` trên production (xoá volume database); backup phải phủ cả 4 database trước thay đổi hạ tầng lớn.
- Deploy: app service chỉ `depends_on` Postgres; Redis/RabbitMQ dùng startup retry. Nginx được recreate sau cùng bởi `deploy-release.sh`; không dựa vào `depends_on` của Compose.

## 8. Chưa triển khai

- App-level tracing/metrics qua OTel; endpoint `/metrics`; alerting.
- Health/readiness chi tiết theo dependency (hiện health trả `ok` tĩnh + gRPC health serving).
