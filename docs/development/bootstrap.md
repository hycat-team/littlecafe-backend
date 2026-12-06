# Bootstrap dự án

Làm §1→§5 theo thứ tự; §6–§8 để tra cứu. Chi tiết sâu ở bảng §8.

## 0. Bạn là ai?

| Vai trò | Đọc |
| --- | --- |
| Dev mới | §1 → §5; quyền env ở §2 |
| Chỉ sửa docs/contract | §1, `make check` |

## 1. Chuẩn bị máy

- Go `>= 1.26`, Docker + Docker Compose, GNU Make (Windows: Git Bash/Chocolatey), `openssl`.
- SOPS/age để đọc shared env:

```powershell
winget install --id FiloSottile.age -e
winget install --id SecretsOPerationS.SOPS -e
```

- `make install-tools` khi cần đổi protobuf (Buf, Wire).

## 2. Quyền env và `.env` local

1. `make env-local` — chạy được ngay với placeholder.
2. `pwsh scripts/env/init-dev-key.ps1` (Linux/macOS: `sh scripts/env/init-dev-key.sh`) → in ra `age1...`.
3. Gửi `age1...` cho một thành viên đã có key của môi trường đó.
4. Người đó thêm `age1...` vào rule trong `.sops.yaml` kèm comment tên (rule `local` không nhận key VPS/recovery), chạy `make env-updatekeys` → commit.
5. Sau merge: `git pull` → `make env-verify` → `make env-local-refresh`.

`make env-updatekeys` cần decrypt được file, nên người chạy phải đang giữ key của môi trường đó. Máy thứ hai của chính bạn thì tự thêm được. Sửa riêng máy: thêm dòng vào `.env.local` rồi `make env-local-refresh`. Lỗi: [`sops-keys.md`](sops-keys.md) §8.

## 3. JWT keys

JWT ES256 cần cho login local; key nằm trong `CERTS_DIR` ngoài repo. Chạy từ repo root:

```bash
mkdir -p ../littlecafe-secrets/certs
openssl ecparam -name prime256v1 -genkey -noout -out ../littlecafe-secrets/certs/jwt-private.pem
openssl ec -in ../littlecafe-secrets/certs/jwt-private.pem -pubout -out ../littlecafe-secrets/certs/jwt-public.pem
chmod 600 ../littlecafe-secrets/certs/jwt-private.pem
```

Không commit `jwt-*.pem`; file đã tồn tại thì giữ nguyên.

## 4. Chạy stack

```powershell
make docker-infra-up    # Postgres, Redis, RabbitMQ
make generate
make test
make build-all
make docker-dev-up      # infra + services + nginx
curl -fsS http://localhost:8080/api/v1/health
```

Dừng: `make docker-dev-down`; chỉ `down -v` khi muốn xóa DB local. mTLS chỉ khi cần: xem [`../operations/certificates.md`](../operations/certificates.md).

### 4.1 Admin local (tuỳ chọn)

Tạo admin cho DB local bằng CLI chuẩn; cần `.env` có `COMMERCE_DB_PASSWORD` và migration Commerce đã chạy:

```powershell
make seed-admin-local
# default: admin@local.test / 123456 / Local Admin
make seed-admin-local EMAIL=admin@team.test PASS='S3cret$$!' NAME='Team Admin'
```

Target chỉ kết nối `127.0.0.1`; chạy lại là no-op nếu DB đã có active admin. Khi password có `$`, viết `$$`; single quote chỉ chặn shell, không chặn Make. Staging/production dùng CLI `seed-admin` với `SEED_ADMIN_*` theo runbook deploy, không dùng target này.

Lấy hash Argon2id để debug/SQL local:

```powershell
make hash-password PASS='S3cret$$!'
```

## 5. Trước khi push

`make check` (fmt, tidy, vet, race, build, coverage, env parity). Nguồn chuẩn: [`gates.md`](gates.md).

## 6. Lỗi thường gặp

| Lỗi | Xử lý |
| --- | --- |
| Trùng port | dừng stack khác hoặc đổi port trong `deployments/docker-compose.yml` |
| DB local sai password | volume giữ password cũ: `down -v` rồi `make docker-infra-up` |
| Login thiếu key | kiểm tra `jwt-*.pem` trong `CERTS_DIR` (§3) |
| mTLS lỗi | local mặc định tắt; xem [`../operations/certificates.md`](../operations/certificates.md) |
| Docker build lỗi context | chạy từ repo root |

Lỗi SOPS: [`sops-keys.md`](sops-keys.md) §8.

## 7. Không commit

`.env`, `.env.local`, `.env.prev`, `jwt-*.pem`, cert/key, `keys.txt`/`*.agekey`, private key. Chỉ ciphertext `deployments/env/*.env.enc` được commit.

## 8. Đọc tiếp

| Chủ đề | File |
| --- | --- |
| Phân loại config/env/secret, pitfall | [`environments.md`](environments.md) |
| SOPS/age: cấp quyền, sửa env, rotate | [`sops-keys.md`](sops-keys.md) |
| Deploy/rollback | [`../operations/deployment.md`](../operations/deployment.md) |
| Certificate/JWT/mTLS | [`../operations/certificates.md`](../operations/certificates.md) |
| Gate kỹ thuật | [`gates.md`](gates.md) |
| Git/PR/release | [`git-workflow.md`](git-workflow.md) |

## 9. Checklist

- [ ] §1 prerequisites
- [ ] §2 `make env-local` + thêm key vào `.sops.yaml`
- [ ] §3 JWT keys
- [ ] §4 `make docker-infra-up` → `make docker-dev-up` → health
- [ ] (Khi cần) `make seed-admin-local`
- [ ] §5 `make check`
- [ ] (Khi cần) mTLS
