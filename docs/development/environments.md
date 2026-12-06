# Môi trường phát triển và triển khai

Canonical cho: phân loại config/env/secret, bảng môi trường, provider và pitfall. Cài đặt local: [`bootstrap.md`](bootstrap.md). Quy trình SOPS: [`sops-keys.md`](sops-keys.md). Deploy/rollback: [`../operations/deployment.md`](../operations/deployment.md). Policy: `littlecafe-docs/deployment/environments.md`.

## 1. Bảng môi trường

| Môi trường | Mục đích | Trigger | URL | Thư mục VPS | Compose |
| --- | --- | --- | --- | --- | --- |
| Local | Phát triển, test nhanh | bất kỳ | `http://localhost:8080` | — | `deployments/docker-compose.yml` |
| Staging | Frontend test, UAT | push `develop` / dispatch | `https://staging-api.littlecafe.kids:8443` | `/opt/littlecafe-staging` | `deployments/docker-compose.staging.yml` |
| Production | Người dùng thật | tag `v*` / dispatch | `https://api.littlecafe.kids:8444` | `/opt/littlecafe` | `deployments/docker-compose.prod.yml` |

- Cùng VPS, tách compose project, volume, network, secret, JWT và CA.
- 80/443 thuộc stack khác; littlecafe dùng 8081/8443 (staging), 8082/8444 (prod).
- Local có thể chạy không mTLS khi `GRPC_MTLS_REQUIRED=false`; Platform dùng service-name metadata fallback chỉ trong `SERVER_ENV=development`. Staging/production bắt buộc mTLS.
- Trong Compose, Platform dùng `IDENTITY_GRPC_ADDRESS=commerce:9090`; host-run dùng `localhost:9090`.

## 2. Đặt giá trị ở đâu

| Loại giá trị | Nơi đặt | Ví dụ |
| --- | --- | --- |
| Hằng số ứng dụng | `configs/base.yaml` hoặc `configs/<service>.yaml` | port, timeout, rate limit, batch size |
| Host/endpoint khác theo môi trường | env hoặc Compose `environment` | `DB_HOST`, `REDIS_HOST`, `RABBITMQ_HOST` |
| Secret | env ciphertext trong Git (local/staging/prod) | DB password, provider key, key path |
| Flag vận hành | env | `APP_MODE`, `SERVER_ENV`, `LOG_LEVEL`, `EMAIL_ENABLED` |
| CORS frontend | `FRONTEND_ORIGINS` (CSV) | `https://a.example.com,https://b.example.com` |
| Chỉ Compose dùng | Compose hoặc env | `TZ`, mount path, `APP_UID`/`APP_GID` |

- Giá trị giống nhau ở mọi môi trường là literal trong `configs/`; chỉ secret và giá trị thực sự khác môi trường mới vào env.
- Không hardcode host, port, URL, credential trong code.
- Không rẽ nhánh business logic theo môi trường; dùng config hoặc feature flag.
- Không `os.Getenv` trong `domain`/`application`/`presentation`; đi qua `shared/config`, validation fail fast khi khởi động.
- CORS xử lý duy nhất ở OpenResty gateway; service Go không set CORS. `*` chỉ hợp lệ ngoài production.

Thêm hoặc đổi một setting:

1. Phân loại theo bảng trên.
2. Hằng số/policy → literal trong `configs/`; chỉ secret hoặc giá trị thực sự khác môi trường mới dùng env.
3. Env mới phải thêm vào đúng section trong cả 3 file `deployments/env/<env>.env.example`; không append cuối file.
4. `.env.enc` chỉ sửa qua SOPS: decrypt → chèn đúng vị trí → encrypt; không chỉnh ciphertext bằng tay.
5. Cập nhật Compose/CI nếu đổi `environment`, `ports`, `volumes`, `command`, `user`.
6. Chạy `docker compose config` cho cả 3 môi trường và `make env-check`.

### Cấu trúc file env

- Thứ tự section canonical: Runtime → Config paths → Postgres bootstrap → Database → Redis → RabbitMQ → JWT → Identity → Google → Email → Notification → Payment → Cloudinary.
- `deployments/env/<env>.env.example` là template thứ tự chuẩn; `.env.enc` phải có cùng thứ tự key. `make env-check` fail khi thiếu, thừa, trùng hoặc sai thứ tự.
- Không append key mới vào cuối. Key thuộc section nào phải nằm trong section đó.
- Không đưa TTL, timeout, limit hoặc policy giống nhau ở mọi môi trường vào env; các giá trị đó thuộc `configs/`.

Lệnh env:

| Lệnh | Việc |
| --- | --- |
| `make env-local` / `env-local-refresh` | giải mã local và merge `.env.local` vào `.env` |
| `make env-decrypt` | giải mã cả 3 môi trường ra `.env`, `.env.staging`, `.env.production` |
| `make env-decrypt ENV=staging` | giải mã một môi trường |
| `make env-encrypt ENV=staging` | mã hóa `.env.staging` trở lại `staging.env.enc` |
| `make env-edit ENV=local\|staging\|production` | mở SOPS editor |
| `make env-check` | kiểm tra thiếu/thừa/trùng/sai thứ tự/CR/SOPS metadata |
| `make env-verify` | báo môi trường nào máy hiện tại giải mã được |


## 3. Secret ở đâu

- Local: `deployments/env/local.env.enc` (SOPS, sandbox-only) → `make env-local` sinh `.env`; override riêng máy ở `.env.local`. Quy trình: [`sops-keys.md`](sops-keys.md).
- Staging/production: ciphertext `deployments/env/{staging,production}.env.enc`; plaintext `.env.<env>` chỉ trên VPS, do CD giải mã.
- Vị trí trên VPS:
  - Production: `/opt/littlecafe-secrets/{certs,jwt,acme,age}` + `vercel.token`.
  - Staging: `/opt/littlecafe-staging-secrets/{certs,jwt,age}`.
  - TLS nginx: `/opt/littlecafe-tls/<domain>/{fullchain.pem,privkey.pem}`.
  - `age/` (700, key 600) chứa identity giải mã env, không mount vào container.
- `APP_UID`/`APP_GID` khớp user deploy (mặc định 1000) để container đọc secret 700/600 mà không mở quyền toàn hệ thống.
- JWT ES256: mỗi service mount public key; chỉ Commerce mount private key. mTLS: 4 service gRPC cần server cert; mỗi service dùng `<service>-client` cert riêng khi gọi service khác (`GRPC_CLIENT_TLS_*`), không dùng chung `service-client`.
- Token Vercel và GHCR read token chỉ nằm trên VPS/CI secret; không log secret.

## 4. Database và migration

- Mỗi stack có Postgres riêng với 4 database/role: `littlecafe_<service>`.
- Local dùng `database/init/00-init.sql`; staging/production dùng `deployments/scripts/init-db.sh` qua service `db-init` (idempotent).
- Goose chạy qua `migrate-<service>` với `command: ["-migrate-only"]`.
- Migration phải chạy trên DB rỗng, idempotent, không đọc DB service khác; không kết nối chéo môi trường.
- Thay đổi phá hủy schema phải backup trước; ưu tiên forward-fix.
- Chi tiết schema/Goose: [`../system-design/data-and-migrations.md`](../system-design/data-and-migrations.md).

## 5. Provider bên thứ ba

| Provider | Local | Staging | Production |
| --- | --- | --- | --- |
| Google OAuth | trống | test client | client thật |
| payOS | trống | sandbox | thật |
| Brevo email | `EMAIL_ENABLED=false` | sandbox hoặc tắt | key thật |
| Cloudinary | trống | test account | thật |

- Không dùng credential production ở staging/local.
- Callback/return/cancel/webhook URL trỏ đúng môi trường.
- Staging không gửi email thật và không tạo giao dịch thật.

## 6. Kiểm tra theo môi trường

- Gate kỹ thuật: [`gates.md`](gates.md) — nguồn chuẩn duy nhất.
- Local: `docker compose ... config` khi sửa Compose; chạy full stack khi đổi runtime, kiểm tra health/CORS.
- Staging: push `develop`, kiểm tra container/health/CORS/log trước khi xét production. Production: merge `main` + tag/dispatch, backup DB nếu rủi ro, smoke health/container/log/tài nguyên.
- Không `docker compose down -v`; rollback theo [`../operations/deployment.md`](../operations/deployment.md) §6–§7.

## 7. Pitfall đã gặp

- **Credential trong URL**: base64 có `/` hoặc `+` phải URL-encode khi build DSN (AMQP dùng `url.UserPassword`).
- **`-migrate-only`**: image có `ENTRYPOINT ["/app/app"]`, Compose `command` chỉ được là `["-migrate-only"]`.
- **SQL migration**: không để literal `\n`; psql meta-command là `\connect`.
- **Quyền secret**: container distroless nonroot không đọc được thư mục 700 và key 600; dùng `APP_UID/APP_GID` khớp user deploy.
- **Smoke từ GitHub runner**: firewall VPS có thể chặn IP runner ở 8443/8444.
- **Nginx static upstream**: upstream chết có thể làm nginx không start; kiểm tra container trước khi recreate nginx.

## 8. Liên kết

- Deploy/rollback: [`../operations/deployment.md`](../operations/deployment.md).
- Certificate/JWT/mTLS: [`../operations/certificates.md`](../operations/certificates.md).
- SOPS/age và vòng đời key: [`sops-keys.md`](sops-keys.md).
- Branch/release: [`git-workflow.md`](git-workflow.md); policy: `.specify/memory/constitution.md`.
- Runbook VPS: runbook nội bộ, ngoài repo.
