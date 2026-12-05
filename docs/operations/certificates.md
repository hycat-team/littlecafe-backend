# Certificate và private CA

Script `deployments/scripts/rotate-mtls-certs.sh` tạo CA riêng, certificate server cho Commerce, Experience, AI, Platform và certificate client. Bắt buộc truyền một đường dẫn tuyệt đối nằm ngoài repository; khi xoay vòng, bộ cũ được đổi tên thành bản backup có timestamp để có thể rollback:

```sh
sh deployments/scripts/rotate-mtls-certs.sh /opt/littlecafe-secrets/certs
sh deployments/scripts/rotate-mtls-certs.sh /opt/littlecafe-staging-secrets/certs
```

Thời hạn mặc định là 90 ngày cho leaf certificate và 10 năm cho CA; có thể chỉnh bằng `LITTLECAFE_CERT_DAYS` và `LITTLECAFE_CA_DAYS`. Sau khi rotate, restart tuần tự client rồi server và chỉ xóa backup sau khi xác nhận toàn bộ kết nối.

Repository chỉ định contract biến môi trường: server dùng `GRPC_TLS_CA_FILE`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`; client dùng `GRPC_CLIENT_TLS_CA_FILE`, `GRPC_CLIENT_TLS_CERT_FILE`, `GRPC_CLIENT_TLS_KEY_FILE`, `GRPC_CLIENT_TLS_SERVER_NAME`; bật bằng `GRPC_MTLS_REQUIRED=true`. Không dùng chung biến server cho client vì EKU `serverAuth` và `clientAuth` khác nhau.

Không commit private key. Production phải fail closed khi mTLS được yêu cầu mà thiếu một trong ba đường dẫn certificate.

## Service nào cần certificate nào

mTLS chỉ áp dụng cho giao tiếp **gRPC**. Cả 4 service chạy gRPC server (`internal/bootstrap/grpc.go` + `NewGRPCServer` + `grpcx.ServerOptionsFromEnv`):

| Service | gRPC server | Cert cần | Ghi chú |
| --- | --- | --- | --- |
| Commerce | có | `commerce.crt/.key` + `ca.crt` | thêm JWT private key để ký |
| Experience | có | `experience.crt/.key` + `ca.crt` | gồm Activity và Content |
| AI | có | `ai.crt/.key` + `ca.crt` | RAG/retrieval, read-only |
| Platform | có | `platform.crt/.key` + `ca.crt` | Notification và Reporting |

- `commerce-client.crt/.key`, `experience-client.crt/.key`, `ai-client.crt/.key`, `platform-client.crt/.key`: **client cert riêng từng service** cho gRPC (`grpcx.DialService`). Không dùng chung một `service-client`.
- `ca.crt`: CA tin cậy, cần cho cả phía server lẫn client.
- Contact RPC (`GetAccountContact`, `GetAccountInviteContact`, `GetRegistrationContact`) chỉ cho phép caller `platform`; các RPC đọc khác chỉ cho 4 service đã đăng ký.
- JWT: mọi service cần `jwt-public.pem` để verify; chỉ Commerce cần `jwt-private.pem` để ký (xem mục dưới).

### Khi thêm một service dùng gRPC

1. `deployments/scripts/rotate-mtls-certs.sh`: thêm tên service vào vòng lặp `for service in commerce experience ai platform` để cấp server cert `<service>.crt/.key`. Sau khi sửa, copy script lên VPS (re-scp `deployments/`) rồi chạy lại cho từng môi trường (bộ cũ tự backup):

   ```bash
   cd /opt/littlecafe
   sh deployments/scripts/rotate-mtls-certs.sh /opt/littlecafe-secrets/certs
   sh deployments/scripts/rotate-mtls-certs.sh /opt/littlecafe-staging-secrets/certs
   ```

2. `deployments/docker-compose.prod.yml` và `deployments/docker-compose.staging.yml`: thêm `GRPC_TLS_CA_FILE`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE` và mount `${CERTS_DIR}:/run/littlecafe/certs:ro` cho service đó. Service có gRPC client thêm `GRPC_CLIENT_TLS_CA_FILE`, `GRPC_CLIENT_TLS_CERT_FILE`, `GRPC_CLIENT_TLS_KEY_FILE`, `GRPC_CLIENT_TLS_SERVER_NAME` trỏ tới `<service>-client.crt/.key`.
3. Service cần `internal/bootstrap/grpc.go` dùng `grpcx.ServerOptionsFromEnv()` và được wire trong `internal/di`.
4. Nếu service chỉ **gọi** service khác (gRPC client), nó cần `<service>-client.crt/.key` + `ca.crt` và dùng `grpcx.DialService` với `GRPC_CLIENT_TLS_*`; không dùng server cert `GRPC_TLS_*` cho client.
5. Xoay vòng định kỳ/đổi cert: chạy lại `rotate-mtls-certs.sh` như bước 1, rồi restart client trước, server sau; kiểm tra kết nối rồi mới xóa backup.

## JWT key và TLS

- JWT ES256 nằm trong `JWT_DIR` (mặc định `/opt/littlecafe-secrets/jwt` và `/opt/littlecafe-staging-secrets/jwt`). Chỉ Commerce mount private key; các service khác chỉ mount `jwt-public.pem`.
- TLS của nginx đọc từ `TLS_DIR/<API_DOMAIN>/` (mặc định `/opt/littlecafe-tls`), mount read-only tại `/etc/nginx/tls`. Cert cấp/gia hạn độc lập bằng `deployments/scripts/issue-certs.sh` và `deployments/scripts/renew-certs.sh` (lego, DNS-01 Vercel), không phụ thuộc stack khác; xem [deployment.md](deployment.md) §5 và §7.
