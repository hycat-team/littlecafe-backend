# SOPS và age cho biến môi trường

Canonical cho mọi thao tác SOPS: cấp/thu hồi age key, sửa env, rotate, recovery.
Giá trị nào vào env: [`environments.md`](environments.md). Deploy/rollback:
[`../operations/deployment.md`](../operations/deployment.md). Policy:
`littlecafe-docs/deployment/environments.md`. Cài `age`/`sops`: [`bootstrap.md`](bootstrap.md) §1.

## 1. Bản đồ

| Môi trường | Nguồn chuẩn | Ai giải mã |
| --- | --- | --- |
| Local | `deployments/env/local.env.enc` | Dev |
| Staging | `deployments/env/staging.env.enc` | Dev, VPS staging |
| Production | `deployments/env/production.env.enc` | Dev, VPS production, recovery key |

- Local chỉ chứa giá trị sandbox/local dùng chung; không đặt credential production.
- `.env` local là file sinh tự động (`make env-local`), không sửa tay; override riêng máy ở `.env.local` (gitignored).
- SOPS mã hóa value; key và comment vẫn đọc được để review diff. Comment/thứ tự runtime lấy từ example tương ứng (`deployments/env/local.env.example`, `deployments/env/<env>.env.example`), không lấy từ `.enc`.
- `.enc` có metadata `sops_*` và MAC; sửa tay sẽ hỏng file.
- Plaintext runtime: `.env` (600) trên máy dev; `.env.{staging,production}` (600) chỉ trên VPS.

## 2. Cấp quyền

`make env-updatekeys` decrypt file để re-encrypt, nên người chạy phải đang giữ key
của môi trường đó. Dev mới cần một người như vậy; máy thứ hai của chính bạn thì
tự thêm được.

| Bước | Làm |
| --- | --- |
| 1 | Dev mới: `pwsh scripts/env/init-dev-key.ps1` (Linux/macOS: `sh scripts/env/init-dev-key.sh`) → gửi handle + tên máy + `age1...` |
| 2 | Người đang giữ key: thêm `age1...` vào rule tương ứng trong `.sops.yaml`, kèm comment tên; rule `local` không nhận key VPS/recovery |
| 3 | Người đang giữ key: `make env-updatekeys` → commit/PR (1 reviewer) |
| 4 | Dev mới: sau merge `git pull` → `make env-verify` → `make env-local-refresh` |

| Key | Nơi lưu |
| --- | --- |
| Dev | `~/.config/sops/age/keys.txt` |
| VPS production | `/opt/littlecafe-secrets/age/keys.txt` (600) |
| VPS staging | `/opt/littlecafe-staging-secrets/age/keys.txt` (600) |
| Recovery production | password manager hoặc giấy in offline |

- Chỉ gửi public key `age1...`; private key (`AGE-SECRET-KEY-1...`) không commit, không chat, không dán vào log.
- Windows: SOPS chỉ tự đọc `%AppData%\sops\age\keys.txt`; script set `SOPS_AGE_KEY_FILE` trỏ `~/.config/sops/age/keys.txt` (mở terminal mới). Linux/macOS tự đọc `~/.config/...`.
- Backup key trong password manager và bật full-disk encryption.
- Thu hồi quyền: §6.

## 3. Dev dùng hằng ngày (local)

```powershell
make env-local            # decrypt local.env.enc + .env.local -> .env
make env-local-refresh    # sau git pull hoặc khi sửa .env.local
make env-local-check      # so key với deployments/env/local.env.example
make env-decrypt          # .env, .env.staging, .env.production
make env-decrypt ENV=staging
make env-encrypt ENV=staging
make env-verify           # môi trường nào máy hiện tại giải mã được
make env-check            # cấu trúc/thứ tự key
```

- Chưa có key: `make env-local` tạo `.env` từ `deployments/env/local.env.example` với placeholder, vẫn chạy local được.
- Sửa riêng máy: thêm `KEY=VALUE` vào `.env.local` rồi `make env-local-refresh`; key không có trong `local.env.example` sẽ bị từ chối.
- Đổi giá trị dùng chung: `make env-edit ENV=local` rồi commit ciphertext như §4.

## 4. Sửa env local/staging/production

1. Phân loại giá trị theo [`environments.md`](environments.md) §2. Key mới phải thêm vào đúng section/thứ tự trong example tương ứng cùng PR; không append cuối file.
2. Mở editor cho ciphertext: `$env:EDITOR = "code --wait"` (hoặc `notepad`), rồi `make env-edit ENV=local|staging|production`. Chèn key đúng vị trí như example.
   Hoặc sửa qua file root: `make env-decrypt ENV=staging` → sửa `.env.staging` → `make env-encrypt ENV=staging` (script validate key/order trước khi mã hóa).
3. Kiểm tra: `git diff -- deployments/env/*.env.enc`, `make env-check`, `make env-verify`.
4. PR trên nhánh `chore/env-*` từ `develop`; quy tắc branch/PR: [`git-workflow.md`](git-workflow.md).
5. Merge → CD staging apply env + rollout + smoke; kiểm tra health/CORS staging.
6. Merge `develop` → `main`, tag `v*` (hoặc dispatch CD) → CD production.
7. Kiểm tra health/container/log production. Không `docker compose down -v`.

## 5. Thêm, xóa, rotate

| Tình huống | Làm |
| --- | --- |
| Thêm key | sửa example + ciphertext của môi trường đó trong cùng PR, đúng section/thứ tự; `make env-check` fail nếu thiếu/thừa/sai thứ tự |
| Xóa key | `grep` trong `deployments/`, `configs/`, `services/` để chắc không còn dùng; xóa khỏi example và ciphertext (`make env-edit`, local: `make env-edit ENV=local`) |
| Rotate provider key | sửa env → deploy service dùng key (`commerce`, `platform`...) |
| Rotate `REDIS_PASSWORD`/`RABBITMQ_PASSWORD` | sửa env → recreate service tương ứng |
| Rotate `*_DB_PASSWORD` | sửa env → deploy; `db-init` chạy `ALTER ROLE` trước rollout |
| Rollback env | copy `.env.<env>.prev` trở lại rồi recreate; xa hơn: `git revert` commit ciphertext |

`sops unset` không hỗ trợ dotenv flat key; xóa trực tiếp trong editor.

## 6. Vòng đời key

| Tình huống | Làm |
| --- | --- |
| Thêm dev | §2 |
| Dev đổi máy/mất key | dev sinh identity mới, thêm public key (giữ hoặc xóa key cũ) → `make env-updatekeys` |
| Máy mất cắp | coi như lộ key production → làm offboarding |
| Offboarding/nghi lộ | xóa key khỏi cả 3 rule → `make env-updatekeys` → rotate data key (lệnh dưới) → rotate credential thật: Google, payOS, Brevo, Cloudinary, RabbitMQ/Redis/DB password → ghi ngày vào ADR |
| Key VPS | sinh keypair mới trên máy tin cậy, đẩy private key đúng path (`umask 077`, 600, owner `deploy`); thêm public key mới, xóa key cũ, `updatekeys`, deploy, kiểm tra health |
| Recovery | recovery key chỉ là recipient production, private key cất offline; diễn tập mỗi năm trên máy sạch (lệnh dưới) |

```bash
# rotate data key
SOPS_MODE=binary sops rotate --input-type dotenv --output-type dotenv -i deployments/env/production.env.enc
SOPS_MODE=binary sops rotate --input-type dotenv --output-type dotenv -i deployments/env/staging.env.enc
SOPS_MODE=binary sops rotate --input-type dotenv --output-type dotenv -i deployments/env/local.env.enc
make env-updatekeys

# diễn tập recovery
SOPS_AGE_KEY_FILE=/duong/dan/recovery-prod.txt \
  sops decrypt --input-type dotenv --output-type dotenv \
    deployments/env/production.env.enc > /dev/null
```

Mất toàn bộ key (dev + VPS + recovery) = không khôi phục được ciphertext.

## 7. VPS và CD

- CD upload `.enc`, `.env.example`, `sops-run.sh`, `apply-env.sh`, chạy "Apply … env from SOPS" trước `deploy-release.sh`.
- `apply-env.sh`: decrypt → validate (CR, `sops_`, parity) → render theo `deployments/env/<env>.env.example` → giữ `.prev` → ghi atomic 600.
- `sops-run.sh`: image pinned digest, `--network none --read-only --cap-drop ALL`, mount key read-only; không `sops edit` trên VPS.
- Nâng cấp SOPS: đổi digest trong `sops-run.sh`, pull trên VPS, deploy staging trước.
- Hotfix khi CD không chạy: `scp` file `.enc` lên đúng thư mục, chạy `apply-env.sh` với `SOPS_AGE_KEY_FILE` của VPS; sau đó vẫn phải đưa thay đổi vào Git.

## 8. Troubleshooting

| Lỗi | Xử lý |
| --- | --- |
| `sops: command not found` | mở terminal mới/cài lại; hoặc `SOPS_MODE=docker` |
| `no matching creation rules found` | chạy từ repo root; kiểm tra `path_regex` trong `.sops.yaml` |
| `no key could decrypt` | identity chưa được cấp hoặc sai `SOPS_AGE_KEY_FILE` |
| Windows không tìm thấy key | set user env `SOPS_AGE_KEY_FILE`, mở terminal mới |
| `invalid dotenv input line` | nguồn CRLF hoặc dòng thiếu `=`; chuyển LF |
| `invalid character '#'` | thiếu `--input-type dotenv`; dùng `make env-verify`/`env-edit` |
| `sops edit` không mở editor | đặt `EDITOR` (`code --wait`, `notepad`) |
