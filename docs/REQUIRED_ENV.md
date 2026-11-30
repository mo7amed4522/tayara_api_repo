# Required environment variables

Every credential in `config.yaml`, `config.release.yaml` and `config.release.large.yaml`
is a `${VAR}` / `${VAR:-default}` placeholder. `core/viper.go` expands these from the
process environment before unmarshalling, so **no secret value belongs in a tracked file**.

Set the variables below in your shell, your orchestrator (Compose/Kubernetes) or your
secret manager. Values are never committed to this repository.

## Core (required in every non-local deployment)

| Variable | Purpose |
| --- | --- |
| `JWT_SIGNING_KEY` | HMAC key used to sign/verify access tokens. Must be >= 32 characters. |
| `MYSQL_HOST` / `MYSQL_PORT` / `MYSQL_USERNAME` / `MYSQL_PASSWORD` / `MYSQL_DB` | Primary MySQL/RDS connection. |
| `REDIS_PASSWORD` | Redis AUTH password (leave unset when Redis has no auth). |
| `MONGO_PASSWORD` | MongoDB password (only when `system.use-mongo` is true). |
| `PGSQL_PASSWORD` | PostgreSQL password (only when `system.db-type` is `pgsql`). |
| `SMTP_PASSWORD` | Outbound SMTP authentication password for transactional mail. |
| `AES_KEY` | AES-256 key for `utils.EncryptAES` / `utils.DecryptAES`. **Must be exactly 32 bytes.** The process panics at boot when it is missing or the wrong length. |
| `FIREBASE_CREDENTIALS_FILE` | Path to the Firebase service-account JSON (the file itself is never committed). |
| `FIREBASE_API_KEY` | Firebase Web API key. Required when `firebase.enabled` is true. |
| `ENABLE_SWAGGER` | Set to `true` to serve `/swagger/*any` outside development. Unset in production. |

## Payments

| Variable | Purpose |
| --- | --- |
| `STRIPE_SECRET_KEY` / `STRIPE_PUBLISHABLE_KEY` / `STRIPE_WEBHOOK_SECRET` | Stripe API and webhook signing. |
| `PAYPAL_CLIENT_ID` / `PAYPAL_CLIENT_SECRET` / `PAYPAL_WEBHOOK_ID` | PayPal REST app and webhook verification. |
| `TABBY_SECRET_KEY` / `TABBY_WEBHOOK_SECRET` | Tabby BNPL credentials. |
| `TAMARA_SECRET_KEY` / `TAMARA_WEBHOOK_SECRET` | Tamara BNPL credentials. |

## Object storage

| Variable | Purpose |
| --- | --- |
| `R2_ACCOUNT_ID` / `R2_ACCESS_KEY_ID` / `R2_SECRET_ACCESS_KEY` / `R2_BUCKET` / `R2_PUBLIC_URL` | Cloudflare R2 (S3-compatible) media storage. |
| `QINIU_ACCESS_KEY` / `QINIU_SECRET_KEY` | Qiniu object storage. |
| `ALIYUN_ACCESS_KEY_ID` / `ALIYUN_ACCESS_KEY_SECRET` | Aliyun OSS. |
| `TENCENT_SECRET_ID` / `TENCENT_SECRET_KEY` | Tencent COS. |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | AWS S3. |
| `HUAWEI_ACCESS_KEY` / `HUAWEI_SECRET_KEY` | Huawei OBS. |

## Messaging and AI

| Variable | Purpose |
| --- | --- |
| `KAFKA_BROKERS` / `KAFKA_ENABLED` | Kafka (Redpanda) bootstrap for support chat. |
| `KAFKA_SASL_USERNAME` / `KAFKA_SASL_PASSWORD` | Kafka SASL credentials. |
| `KAFKA_TLS_CA_FILE` / `KAFKA_TLS_CERT_FILE` / `KAFKA_TLS_KEY_FILE` | Kafka TLS material paths. |
| `LLM_PROVIDER` / `LLM_MODEL` / `LLM_API_KEY` / `LLM_BASE_URL` | Recommendation engine LLM provider. |
| `FCM_CREDENTIALS_FILE` / `FCM_PROJECT_ID` | Firebase Cloud Messaging for offline support push. |

## Local development note

`config.yaml` ships non-secret development defaults so `go run .` works against the
Compose stack. `AES_KEY` and `FIREBASE_API_KEY` have no default and must be exported
before starting the server, otherwise boot fails by design.
