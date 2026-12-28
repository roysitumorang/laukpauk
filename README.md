# laukpauk

The backend of laukpauk: the API of the buyer app ([laukpauk-mobile](https://github.com/roysitumorang/laukpauk-mobile)) and the seller app ([laukpauk-seller](https://github.com/roysitumorang/laukpauk-seller)), with its scheduled jobs. The endpoints the buyer app calls are listed in [ENDPOINTS.md](ENDPOINTS.md).

## Start here

New to the project? Read these first:

1. **The API, route by route:** Swagger. Run the backend with `ENV=development` and open `http://localhost:<PORT>/swagger/index.html`. Its introduction explains the words used throughout (order, variant, code, gateway, …), signing in, the response envelope and paging. Every route has a description, its parameters, its request and response models and its errors. The files are `docs/swagger.json` and `docs/swagger.yaml`; after changing a handler's `// @...` comments, regenerate them with `make doc` (needs `go install github.com/swaggo/swag/cmd/swag@v1.16.6`).
2. **The buyer's journey:** [BUYER_FLOW.md](https://github.com/roysitumorang/laukpauk-mobile/blob/dev/docs/BUYER_FLOW.md) in the Android repository. It covers sign-up to a received order, screen by screen, with the calls each screen makes.
3. **What the Android app sends and reads:** [ENDPOINTS.md](ENDPOINTS.md), call by call with examples.
4. **The tests:** [e2e/README.md](e2e/README.md). The E2E suite runs the backend with the seller app on every pull request to `dev`; it explains how to run it locally and how to add a step.

## Requirements

| What | Version | For |
|---|---|---|
| Go | the version in `go.mod` (1.27.3) | building, with cgo |
| libwebp | `libwebp-dev` | photo conversion (cgo) |
| PostgreSQL | 18, with ICU | the database |
| pgvector | for PostgreSQL 18 | similar products |
| Valkey (or Redis) | 8 | cache, counters |
| Kafka | 3.x or 4.x (4.2+ for `KAFKA_CONSUMER=share`) | the job queue, unless `JOB_QUEUE_DRIVER=postgres` |
| Ollama | recent, with `embeddinggemma` | the embedding model of similar products (optional) |

The steps below are for Ubuntu 24.04 on one server.

## 1. System packages

```sh
sudo apt-get update
sudo apt-get install -y build-essential git curl libwebp-dev
```

Install Go from [go.dev/dl](https://go.dev/dl/) (the version in `go.mod`), then check `go version`.

## 2. PostgreSQL 18 and pgvector

From the PostgreSQL apt repository (PGDG):

```sh
sudo apt-get install -y postgresql-common
sudo /usr/share/postgresql-common/pgdg/apt.postgresql.org.sh
sudo apt-get install -y postgresql-18 postgresql-18-pgvector
```

Create the database and its owner, then the extensions the migrations use. Creating `vector` may need a superuser, so it's done here once:

```sh
sudo -u postgres psql <<'SQL'
CREATE ROLE laukpauk LOGIN PASSWORD 'change-me';
CREATE DATABASE laukpauk OWNER laukpauk;
\c laukpauk
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS vector;
SQL
```

`DB_WRITE_URL` and `DB_READ_URL` are then `postgres://laukpauk:change-me@localhost:5432/laukpauk?sslmode=disable` (the read URL may point to a replica).

`DB_MAX_CONNECTIONS` caps each connection pool of the server: one pool when both URLs are the same string, two when they differ. 10 to 20 is plenty; requests wait for a free connection rather than fail. The server refuses to start when its pools could take more than PostgreSQL's `max_connections` (100 by default) minus 10 kept for commands, psql and backups. Commands (`./laukpauk migration run`, `product embed`, ...) open 2 connections per pool and show as `laukpauk-cli` in `pg_stat_activity`:

```sql
SELECT application_name, state, count(*) FROM pg_stat_activity GROUP BY 1, 2 ORDER BY 3 DESC;
```

## 3. Valkey and the job queue

Valkey (or Redis) on `localhost:6379`: `REDIS_URL=redis://localhost:6379`.

Push notifications and WhatsApp messages go through a job queue, picked by `JOB_QUEUE_DRIVER`. Either way a failed job runs again after 10s, 40s, 1m30s and 2m40s, and a job cut off by a stop or a crash runs again:

- `postgres`: a `jobs` table in the database above, nothing else to install. After 5 attempts a job stays in the table as failed for 7 days (`failed_at`, `last_error`); a job claimed by a worker that stopped is due again after 5 minutes.
- `kafka` (the default when empty): a failed job waits on the topics `job-retry-1` to `job-retry-4`; after 5 attempts it goes to `job-dead` (with `attempts` and `error`), kept for the broker's retention (7 days by default). Records are committed once handled, so the ones in hand at a stop are consumed again at the next start. Kafka as a single KRaft node is enough; with Docker, for example:

  ```sh
  docker run -d --name kafka --restart unless-stopped -p 9092:9092 apache/kafka:latest
  ```

  `KAFKA_BROKERS=localhost:9092` (comma-separated for more brokers).

  `KAFKA_CONSUMER` picks how the servers share the job topics (any other value refuses to start):

  - `group` (the default when empty): a consumer group (`laukpauk`). Each partition goes to one server, so more servers than partitions sit idle, and a server joining or leaving pauses the others briefly.
  - `share`: a share group (`laukpauk-share`, [KIP-932](https://cwiki.apache.org/confluence/display/KAFKA/KIP-932%3A+Queues+for+Kafka), Kafka 4.2 or later). Every server takes jobs from every partition; a job is locked to the server that took it until it acknowledges it, and handed to another one if that server stops or doesn't acknowledge it within the broker's `share.record.lock.duration.ms` (30 seconds by default). A server holds 20 jobs at a time and handles `KAFKA_SHARE_WORKERS` of them at once (1 to 20, 4 by default), so the jobs of a batch run in any order.

    Share groups must be on in the cluster (the `share.version` feature: on in a new cluster of a recent Kafka, as in the `apache/kafka` image, but a cluster upgraded from an older Kafka keeps it off until it's upgraded). The server checks when it connects and stops without it. To look, and to turn it on:

    ```sh
    docker exec kafka /opt/kafka/bin/kafka-features.sh --bootstrap-server localhost:9092 describe
    docker exec kafka /opt/kafka/bin/kafka-features.sh --bootstrap-server localhost:9092 upgrade --feature share.version=1
    ```

  The retry topics use consumer groups either way, as their jobs wait their delay in order. Before the share group's first member joins, the server sets its `share.auto.offset.reset`: `earliest` on a new install, `latest` when the consumer group read the topics before. So switching from `group` to `share` is a restart of every server, after letting the queue empty, like switching drivers. To look at the share group:

  ```sh
  docker exec kafka /opt/kafka/bin/kafka-share-groups.sh --bootstrap-server localhost:9092 --describe --group laukpauk-share
  ```

  Kafka may be down, also when the server starts: the API works on, and requests don't wait for it. The `jobs` table is its outbox. A job is stored there in the transaction of the change it is about (an order, a notification), and deleted once it is done; `published_at` says since when Kafka has it:

  | What fails | What happens |
  |---|---|
  | Kafka is down, or crashes before it has the job | the job stays in the table; the server tries every 5 seconds and sends the waiting jobs, oldest first, once Kafka is back |
  | Kafka has the job but crashes before confirming it | the job is sent again; the second record does nothing |
  | The server stops before publishing | any server publishes the job |
  | A failed job can't reach its retry topic | it is sent again when its next attempt is due |
  | Kafka comes back without its data | the server connects again and creates the topics; the jobs that Kafka had confirmed are sent again 10 minutes after they were due |
  | The server is killed during a job | the job runs again after 5 minutes |

  So a job arrives at least once and runs once: a server locks its row first. Only a push may be sent twice, when the server is killed right after sending it. A job failed for good stays in the table for 7 days, as with `postgres`. An outage is reported once. To see what is waiting: `SELECT count(*) FROM jobs WHERE failed_at IS NULL`.

  To look at the failed jobs:

  ```sh
  docker exec kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server localhost:9092 --topic job-dead --from-beginning
  ```

Switching is a restart. The jobs in the `jobs` table go on with the other driver.

## 4. Ollama and the embedding model

"Produk Serupa" (similar products on the product detail) has three sources, picked by `SIMILAR_PRODUCTS_SOURCE` and switched with a restart:

| `SIMILAR_PRODUCTS_SOURCE` | Similar products | Needs |
|---|---|---|
| `embedding` (the default when empty) | the closest products by embedding, topped up with the same category | the model below |
| `postgres` | products whose names are alike (pg_trgm), whose words match the name (full-text), of the same category, and often bought with it ("Sering dibeli bersamaan") | nothing more |
| `category` | products of the same category | nothing more |

Only `embedding` embeds products (every minute) and refreshes their similarities (daily); with the others, skip this step and `product embed`.


Similar products ("Produk Serupa" on the product detail) come from product embeddings made by a model on this server: product names, categories and descriptions never leave it. Without the model the backend still runs, and the product detail lists products of the same category instead.

Install Ollama; its installer adds a systemd service listening on `127.0.0.1:11434` only:

```sh
curl -fsSL https://ollama.com/install.sh | sh
ollama pull embeddinggemma
```

Pulling downloads the model once (about 600 MB); embedding needs no internet afterwards. Check it answers with 768 numbers:

```sh
curl -s http://localhost:11434/v1/embeddings \
  -d '{"model": "embeddinggemma", "input": ["Bayam segar"]}' | head -c 200
```

Keep Ollama on `127.0.0.1` unless the backend runs on another machine (then set `OLLAMA_HOST` and firewall the port). Any server with the OpenAI-compatible `/v1/embeddings` API works too (Hugging Face Text Embeddings Inference, llama.cpp's server), as long as the model returns 768 dimensions.

## 5. Build

```sh
git clone https://github.com/roysitumorang/laukpauk.git
cd laukpauk
make build release   # builds ./laukpauk
```

The release build needs a CPU with x86-64-v3 (Intel since 2013, AMD since 2015). `make build` alone builds for development, with the race detector and without optimisations. `make run` and `make run release` build the same way, then start the service in place of the one that is running. Builds never change `go.mod`: run `go mod tidy` yourself after changing dependencies.

## 6. Configure

```sh
cp .env.sample .env
```

Fill `.env`; `.env.sample` explains each variable. The ones to generate:

```sh
# RSA key pair for JWTs, base64 of the PEM files
openssl genrsa -out jwt.pem 2048
openssl rsa -in jwt.pem -pubout -out jwt.pub.pem
echo "RSA_PRIVATE_KEY=$(base64 -w0 jwt.pem)"
echo "RSA_PUBLIC_KEY=$(base64 -w0 jwt.pub.pem)"

# AES key for encrypted columns: 16, 24 or 32 bytes
echo "ENCRYPTION_SECRET_KEY=$(openssl rand -hex 16)"

# the password of the first seller account (username bigben), base64
echo "DEFAULT_PASSWORD=$(printf 'a-strong-password' | base64)"

# /metrics: basic auth, the password as {SHA256}<base64 of its SHA-256>
echo "BASIC_AUTH_PASSWORD={SHA256}$(printf 'another-password' | openssl dgst -sha256 -binary | base64)"
```

For similar products:

```sh
EMBEDDING_API_ENDPOINT=http://localhost:11434/v1/embeddings
EMBEDDING_MODEL=embeddinggemma
```

Also set at least `ENV`, `PORT`, `TZ=Asia/Jakarta`, `DOMAIN` (the backend's own public address with `https://`, e.g. `https://api.laukpauk.id`: see below), `PHOTO_DIRECTORY`, the WhatsApp Cloud API (or a Telegram bot, below), Firebase (`GOOGLE_APPLICATION_CREDENTIALS`, the service account JSON file, and `FIREBASE_PROJECT_ID`), `GOOGLE_API_KEY` (Routes, Geocoding and Places (New) APIs) and the payment gateway of `PAYMENT_GATEWAY`.

### WhatsApp or Telegram

Users send their sign-in, unlock, password reset and deletion codes, and get the account-locked warning, through `MESSAGING_CHANNEL`: `whatsapp` (the default, the WhatsApp Cloud API) or `telegram`, switched with a restart. For Telegram, create a bot with @BotFather, set `TELEGRAM_BOT_TOKEN`, `TELEGRAM_BOT_USERNAME` and `TELEGRAM_WEBHOOK_SECRET_TOKEN`, then, once the backend runs at `DOMAIN`:

```sh
./laukpauk telegram set_webhook   # points the bot at DOMAIN/v1/telegram/webhook
```

The first time, the bot asks the user to share their contact; only their own number counts, and it must be the account's. Set the store's Telegram number for "Hubungi Kami" in the seller app's settings (`telegram_phone_number`).

## 7. Migrate and prepare

Run from the folder holding `.env`:

```sh
./laukpauk migration run         # tables, settings and the first seller account
./laukpauk payment_channel sync  # the payment gateway's payment methods
./laukpauk product embed         # embed the products and compute their similar products (SIMILAR_PRODUCTS_SOURCE=embedding)
```

`product embed` can run any time; the backend also embeds changed products every minute. After changing `EMBEDDING_MODEL`, run `./laukpauk product reembed`.

## 8. Run

```sh
./laukpauk run
```

`GET /ping` answers when it's up. `run` also runs the scheduled jobs (expired tokens, unpaid orders, account cleanup, embeddings, similar products and others), so run one instance only.

To profile the running service, set `PORT_PROFILE` (e.g. `6060`): pprof then listens on `127.0.0.1` at that port, never on `PORT`. On the server, `make profile` records 30 seconds of CPU into `default.pgo`; from elsewhere, tunnel first with `ssh -L 6060:127.0.0.1:6060 <server>`. Empty means off. Keep the port out of the reverse proxy's configuration.

`run` is one process (Go uses every core), so the scheduled jobs, the job consumers and the database pools exist once. It stops gracefully on SIGTERM or Ctrl-C (`systemctl stop`, `docker stop`, `make stop`):
- the HTTP server takes no new connections and lets the running requests finish;
- the job consumers start no new job: the running one finishes, and the jobs claimed but not started go back to the queue;
- the scheduled tasks start no new run, and the running ones finish;
- then the pools and clients close.

All of that waits at most `SHUTDOWN_TIMEOUT` (default `20s`). Keep it below the stop timeout of whatever stops the service: systemd waits 90 s by default; Docker waits 10 s unless you set `stop_grace_period: 30s`.

As a systemd service, `/etc/systemd/system/laukpauk.service`:

```ini
[Unit]
Description=laukpauk backend
After=network-online.target postgresql.service ollama.service

[Service]
User=laukpauk
WorkingDirectory=/opt/laukpauk
ExecStart=/opt/laukpauk/laukpauk run
Restart=always
RestartSec=5
# SIGTERM, then up to SHUTDOWN_TIMEOUT to finish requests and jobs
KillSignal=SIGTERM
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now laukpauk
```

Put a reverse proxy with TLS (nginx, Caddy) in front of `PORT`, serving `DOMAIN`, and add the webhooks in the payment gateway's and Meta's dashboards (see `.env.sample`). `DOMAIN` must be the host the proxy sends to the backend, not one that redirects: a webhook doesn't follow redirects. With a bare domain redirected to `www` and the backend on `api.`, `DOMAIN=https://example.com` sends the Telegram webhook into the redirect (`getWebhookInfo` shows `Wrong response from the webhook: 301 Moved Permanently`), so set `DOMAIN=https://api.example.com`, restart, and run `./laukpauk telegram set_webhook` again. To see where Telegram sends the updates and its last error:

```sh
curl -s "https://api.telegram.org/bot$(sed -n 's/^TELEGRAM_BOT_TOKEN=//p' .env)/getWebhookInfo"
```

## Migrations

| Command | Does |
|---|---|
| `make migration name=add_language_to_users` | creates `migrations/<version>_add_language_to_users.go`, an empty migration. It needs a name that says what the migration does |
| `make migration-status` | lists the migrations: `up` ran, `down` didn't, and `(no file)` ran but isn't in this version of the code. It uses `.env`, like the server |
| `./laukpauk migration run` | only migrates, without starting the server |

The version is the time the file was created, in nanoseconds since 1970, and never changes afterwards. The server runs every migration that is missing when it starts, in version order, also one that is older than the last one that ran. So a branch that is merged late still gets its migration, but that migration must not depend on running before the newer ones.

Every table has its own migration, which creates it with its indexes and first rows. Tables come after the ones they refer to. Once production has run a migration, it never changes: a new one changes the table instead, and only that table. Migrations are Go functions, so they can also change data in ways SQL alone can't. `Up` makes the change and `Down` undoes it. `Down` runs when `Up` fails; it matters for databases such as MariaDB, which can't roll back changes of tables. PostgreSQL rolls everything back by itself, and logs an extra error because it refuses `Down` in a failed transaction.

The table `migrations` keeps the version, the description and the time of each one that ran. To change a description, rename the file with it; a test compares the two. A database made before the versions had descriptions must be created again (step 2).

## Commands

| Command | Does |
|---|---|
| `laukpauk run` | the API and the scheduled jobs |
| `laukpauk migration run` / `status` / `new NAME` | runs the missing migrations / lists them, and whether each one ran / creates a migration file (see [Migrations](#migrations)) |
| `laukpauk payment_channel sync` | saves the active gateway's payment methods |
| `laukpauk product embed` / `reembed` / `similar` / `popularity` / `pairs` | embeds changed products / every product / recomputes similar products / counts orders of the last 30 days / recomputes products often bought together (the last three also daily) |
| `laukpauk search cleanup` | deletes buyers' searches not repeated for 12 months and searches that found nothing not repeated for 90 days (also daily) |
| `laukpauk account cleanup` | ends what deleted accounts keep, once allowed (also daily) |
| `laukpauk transaction autocomplete` / `accumulate_points` | completes orders due / adds the points of finished periods to buyers |
| `laukpauk statistics rebuild [YYYY-MM-DD]` | recomputes the seller dashboard's daily statistics from that day (default: the first order's day) to today; `run` refreshes today and yesterday every 10 minutes. Run it once after deploying the dashboard |
| `laukpauk telegram set_webhook` | points the Telegram bot at `DOMAIN/v1/telegram/webhook` (`MESSAGING_CHANNEL=telegram`) |
| `laukpauk delivery_plan update` | moves the delivery plans' dates forward |
| `laukpauk version` | prints the version |
