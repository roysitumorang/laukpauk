# E2E tests

`test.mjs` tests the backend and the seller app ([laukpauk-seller](https://github.com/roysitumorang/laukpauk-seller))
together. It drives every seller page in headless Chromium (Playwright) and calls the buyer API the Android app uses.
It also runs some backend commands (`./laukpauk product embed`, `transaction autocomplete`, …) and reads the database
with `psql` to check what was stored.

Third parties are faked by the tests on local ports, so nothing real is called. The fakes are Kasera, Xendit, DOKU,
Google Maps and Routes, the embedding model, Telegram and WhatsApp webhooks. The only exception is Firebase: the push
step lets the seller app register with Google, as it does in production.

## In CI

`.github/workflows/e2e.yml` runs two jobs:

- **go**: `go build`, `go vet` and `go test` for the backend.
- **e2e**: this suite, against laukpauk-seller's `dev`.

It runs:

- on every pull request to `dev` in this repository;
- on every push to `dev` in laukpauk-seller, against this repository's `dev`;
- by hand: *Actions → e2e → Run workflow*. Use **only** to run some steps, and **seller_ref** to test another seller
  app branch.

When something fails, the run uploads an `e2e-failure` artifact. It holds a screenshot of each failed step, the browser
problems (`problems.txt`) and the backend log. The job summary shows the coverage: which backend operations (from
`docs/swagger.json`) no step called, and which seller pages no step opened.

## Running it locally

You need PostgreSQL with pgvector (`pgvector/pgvector:pg18`), Valkey, Go, Node 22, `psql` and `libwebp-dev`. Use a
database you can throw away: the tests fill it.

```sh
export DB_WRITE_URL=postgres://postgres:postgres@localhost:5432/laukpauk?sslmode=disable

# the backend, from this repository's root: build it, write its test .env, start it on port 19000
go build -ldflags "-X github.com/roysitumorang/laukpauk/config.AppName=laukpauk" -o laukpauk .
bash e2e/env.sh          # overwrites .env: keep yours somewhere else first
./laukpauk run > /tmp/backend.log 2>&1 &

# the seller app on port 8080, from a laukpauk-seller checkout
cp config.js.example config.js && python3 -m http.server 8080 &

# the tests, from this folder
npm init -y && npm i playwright && npx playwright install --with-deps chromium
PHOTO_FILE=/path/to/any.png node test.mjs
node coverage.mjs /path/to/laukpauk-seller
```

The suite expects a fresh database: the migrations' seed data plus nothing else. Start from an empty database for
each full run.

To run some steps only, set `E2E_ONLY` to a regular expression matched against step names (case-insensitive):

```sh
E2E_ONLY='vouchers|payouts' PHOTO_FILE=/path/to/any.png node test.mjs
```

Each line of output is `PASS <step>` or `FAIL <step>: <reason>`, followed by what the step logged. The last line is
`RESULT failures=… problems=…`, and the exit code is 1 when a step failed.

## Adding a step

Steps run in the order they are written. Each one can use what the steps before it made: the signed-in seller, the
categories and products, the seeded orders (`seed.sql`).

```js
step('vouchers: a voucher for new buyers only (API)', async () => {
  const token = await sellerToken();
  const r = await apiAs(token, 'POST', '/v1/seller/vouchers', { /* … */ });
  expect(r.status === 201, `voucher: ${r.status} ${r.json?.message}`);
}, { needs: ['vouchers: validates, adds with a photo, rejects a duplicate code, edits, deletes'] });
```

- `step(name, fn, { setup, needs })`
  - Names must be unique.
  - `setup: true` marks a step that `E2E_ONLY` always runs, because most steps depend on it: signing in, the first
    categories, the product `Bayam` with its variants (ready stock), settings, seeding orders.
  - `needs` names the earlier steps this one depends on, beyond the setup steps. `E2E_ONLY` runs those too, and
    their own `needs`.
  - Every step declares what it needs, and runs alone with `E2E_ONLY` (each was checked that way). A new step that
    uses a record an earlier step makes (a buyer like `rina` or `tamuref`, an order, a ready product) names that step
    in `needs`. Check it alone: `E2E_ONLY='^your step name$'`.
- `until(check, message, { deadline, every })` polls for something a background job or webhook does, instead of
  sleeping. It throws `message` when the deadline passes; with `message` null, it just returns false.
- Write the step name in the app's terms, and add `(API)` when the step only calls the API.
- Log what was checked with `console.log('   …')`. A failure then shows the values, not just "failed".
- Use the API statuses as documented in Swagger: 201 created, 200 changed, 204 deleted.
- Make the records the step changes or deletes itself. Records another step made can be gone by then.
