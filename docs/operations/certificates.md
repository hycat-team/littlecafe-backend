# Certificate và private CA

## 1. Mô hình

- Mỗi môi trường có **một private CA ổn định** (10 năm), nằm ngoài Git trong `CERTS_DIR`.
- Leaf certificate có thời hạn 90 ngày; `ensure-certs.sh` tự cấp/renew khi thiếu, hết hạn hoặc còn dưới 30 ngày.
- CA **không** bị rotate trong deploy thường. `rotate-mtls-certs.sh` chỉ dùng cho sự cố/CA hết hạn, có maintenance window.
- `service-client` dùng chung đã bị bỏ; mỗi service có client cert riêng (`<service>-client.crt/.key`) để xác thực caller qua mTLS.

| Script | Vai trò |
| --- | --- |
| `bootstrap-ca.sh` | Tạo CA 10 năm cho môi trường mới; không ghi đè CA đã có |
| `ensure-certs.sh` | Idempotent: đọc compose JSON, cấp/renew leaf cert thiếu/hết hạn/sai CN; không đổi CA |
| `certs-check.sh` | Preflight read-only: kiểm tra file, CN/EKU/SAN, issuer, expiry, key match, quyền file |
| `cert-rollout.sh` | Restart đúng service bị đổi cert, recreate nginx, health check; rollback cert cũ khi lỗi |
| `certs-maintenance.sh` | Wrapper cho scheduled job: ensure + check + rollout, dùng chung deploy lock |
| `rotate-mtls-certs.sh` | Full CA rotation/emergency; không dùng trong deploy thường |

## 2. Bootstrap môi trường mới

Chỉ chạy một lần khi `CERTS_DIR` chưa có CA:

```bash
sh deployments/scripts/bootstrap-ca.sh /opt/littlecafe-secrets/certs
sh deployments/scripts/bootstrap-ca.sh /opt/littlecafe-staging-secrets/certs
```

Sau bootstrap, chạy `ensure-certs.sh` với compose config để cấp toàn bộ server/client cert. Không commit private key; CA key phải là `600` và thuộc user deploy.

## 3. Ensure và preflight

`deploy-release.sh` tự chạy trước khi rollout:

```bash
docker compose --env-file .env.production --env-file .env.deploy \
  -f deployments/docker-compose.prod.yml config --format json > /tmp/littlecafe-compose.json

bash deployments/scripts/ensure-certs.sh \
  --config-json /tmp/littlecafe-compose.json \
  --apply \
  --changes-file /tmp/littlecafe-cert-changes.tsv

bash deployments/scripts/certs-check.sh --config-json /tmp/littlecafe-compose.json
```

`ensure-certs.sh` tìm mọi service có `GRPC_TLS_*` hoặc `GRPC_CLIENT_TLS_*`, map path `/run/littlecafe/certs/<name>` sang `CERTS_DIR`, và chỉ cấp lại khi cần. Nó giữ bản cũ `.prev` để rollback. `certs-check.sh` chạy trước rollout và fail closed nếu còn lỗi; health check đơn thuần không phát hiện thiếu client cert.

## 4. Service nào cần certificate nào

mTLS chỉ áp dụng cho gRPC. Cả 4 service chạy gRPC server (`internal/bootstrap/grpc.go` + `NewGRPCServer` + `grpcx.ServerOptionsFromEnv`):

| Service | gRPC server | Cert cần |
| --- | --- | --- |
| Commerce | có | `commerce.crt/.key` + `ca.crt`, client `commerce-client.crt/.key` |
| Experience | có | `experience.crt/.key` + `ca.crt`, client `experience-client.crt/.key` |
| AI | có | `ai.crt/.key` + `ca.crt`, client `ai-client.crt/.key` |
| Platform | có | `platform.crt/.key` + `ca.crt`, client `platform-client.crt/.key` |

- Client cert dùng `<service>-client.crt/.key`; CN `<service>-client` được `grpcx.ServiceNameFromContext` normalize thành `<service>`.
- Mỗi service khai báo cả server và client cert theo quy ước identity ở `docs/system-design/security.md` §2, kể cả khi chưa có outbound call; cùng một client cert dùng được cho nhiều target.
- Contact RPC (`GetAccountContact`, `GetAccountInviteContact`, `GetRegistrationContact`) chỉ cho caller `platform`; các RPC đọc khác chỉ cho 4 service đã đăng ký.
- `ca.crt` là CA tin cậy, cần cho cả server và client.

## 5. Certificate env cho service gRPC

- Server: `GRPC_TLS_CA_FILE`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`.
- Client: `GRPC_CLIENT_TLS_CA_FILE`, `GRPC_CLIENT_TLS_CERT_FILE`, `GRPC_CLIENT_TLS_KEY_FILE`.
- Mount `${CERTS_DIR}:/run/littlecafe/certs:ro`.
- `ensure-certs.sh` tự cấp `<service>.crt/.key` và `<service>-client.crt/.key` từ CA hiện có; `certs-check.sh` chặn deploy nếu thiếu/sai cert.
- Client identity/server-name: xem `docs/system-design/security.md` §2. Checklist onboarding đầy đủ ở `docs/system-design/architecture.md` §7.

## 6. Scheduled maintenance

Workflow `.github/workflows/certs-maintenance.yml` chạy hàng tuần (và `workflow_dispatch`):

- Chạy `certs-maintenance.sh` trên staging/production.
- Nếu cert còn dưới 30 ngày hoặc thiếu: cấp lại từ CA, restart đúng service, recreate nginx.
- `cert-rollout.sh` health check; nếu lỗi, restore `.prev` và restart lại.
- Production dùng GitHub environment `production`; nếu team muốn auto hoàn toàn, không đặt required reviewers. Full CA rotation vẫn là thao tác riêng.

## 7. CA rotation

`rotate-mtls-certs.sh` tạo CA mới và toàn bộ leaf mới, dùng khi CA hết hạn/compromise:

```bash
sh deployments/scripts/rotate-mtls-certs.sh /opt/littlecafe-secrets/certs
sh deployments/scripts/rotate-mtls-certs.sh /opt/littlecafe-staging-secrets/certs
```

Sau đó restart client trước, server sau, kiểm tra kết nối rồi mới xóa backup. Không chạy script này trong deploy thường vì nó đổi CA trust của toàn bộ stack.

## 8. Bảo mật

- Không commit private key; CA key chỉ nằm trên VPS, mode `600`, owner deploy.
- `ensure-certs.sh` chạy trên VPS; CI scheduled job SSH vào VPS, không copy CA key ra ngoài.
- Cert `644`, key `600`, thư mục `700`; script không log key material.
- Không dùng lại `service-client`; file cũ chỉ giữ để archive sau khi xác nhận không còn reference.

## 9. JWT và TLS nginx

- JWT ES256 nằm trong `JWT_DIR` (mặc định `/opt/littlecafe-secrets/jwt` và `/opt/littlecafe-staging-secrets/jwt`). Chỉ Commerce mount private key; các service khác mount public key.
- TLS của nginx đọc từ `TLS_DIR/<API_DOMAIN>/`, cấp/gia hạn bằng `issue-certs.sh` và `renew-certs.sh` (lego, DNS-01 Vercel), tách khỏi mTLS. Xem [deployment.md](deployment.md) §5 và §7.
