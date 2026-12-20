#!/usr/bin/env bash
# writes the backend .env the E2E tests run with (run it in the backend folder, DB_WRITE_URL set): fake third
# parties on local ports (the tests start them), job queue in PostgreSQL
set -e
openssl genrsa -out /tmp/key.pem 2048 2>/dev/null
openssl rsa -in /tmp/key.pem -pubout -out /tmp/pub.pem 2>/dev/null
mkdir -p images
cat > .env <<ENV
ENV=development
PORT=19000
DB_WRITE_URL=$DB_WRITE_URL
DB_READ_URL=$DB_WRITE_URL
DB_MAX_CONNECTIONS=10
REDIS_URL=redis://localhost:6379
TZ=Asia/Jakarta
SENTRY_ENABLED=false
SENTRY_DSN=
BASIC_AUTH_USERNAME=admin
BASIC_AUTH_PASSWORD={SHA256}$(printf admin | openssl dgst -sha256 -binary | base64)
ACCESS_TOKEN_AGE=24h
JWT_ISSUER=laukpauk
RSA_PRIVATE_KEY=$(base64 -w0 /tmp/key.pem)
RSA_PUBLIC_KEY=$(base64 -w0 /tmp/pub.pem)
JOB_QUEUE_DRIVER=postgres
LOGIN_MAX_FAILED_ATTEMPTS=5
LOGIN_LOCKOUT_DURATION=1h
WHATSAPP_CODE_AGE=10m
SQIDS_MIN_LENGTH=6
PHOTO_DIRECTORY=images
SELLER_DEFAULT_PHOTO=seller-default.png
BUYER_DEFAULT_PHOTO=buyer-default.png
BANNER_DEFAULT_PHOTO=banner-default.png
PRODUCT_CATEGORY_DEFAULT_PHOTO=product-category-default.png
PRODUCT_DEFAULT_PHOTO=product-default.png
VOUCHER_DEFAULT_PHOTO=voucher-default.png
RECIPE_DEFAULT_PHOTO=recipe-default.png
EXTERNAL_API_CALL_TIMEOUT_DURATION=10s
WHATSAPP_BASE_URL=http://localhost:1
WHATSAPP_API_VERSION=v27.0
WHATSAPP_PHONE_NUMBER_ID=1
WHATSAPP_ACCESS_TOKEN=x
WHATSAPP_APP_SECRET=x
WHATSAPP_WEBHOOK_VERIFY_TOKEN=x
GOOGLE_APPLICATION_CREDENTIALS=
FIREBASE_PROJECT_ID=test
GOOGLE_API_KEY=x
ROUTES_API_ENDPOINT=http://localhost:18994/routes
DEFAULT_PASSWORD=c2VjcmV0LXBhc3N3b3Jk
PAYMENT_GATEWAY=kasera
KASERA_PAY_BASE_URL=http://localhost:18998
KASERA_PAY_KEY=kp_test_e2e
KASERA_PAY_WEBHOOK_SECRET=whsec_e2e_secret
XENDIT_BASE_URL=http://localhost:18999
XENDIT_API_KEY=x
XENDIT_WEBHOOK_TOKEN=e2e-xendit-token
DOKU_BASE_URL=http://localhost:18997
GOOGLE_GEOCODING_API_ENDPOINT=http://localhost:18996/geocode
GOOGLE_PLACES_API_ENDPOINT=http://localhost:18996/places
EMBEDDING_API_ENDPOINT=http://localhost:18995/v1/embeddings
EMBEDDING_MODEL=fake-embedding
DOKU_CLIENT_ID=BRN-E2E
DOKU_SECRET_KEY=doku-e2e-secret
OTP_DURATION=5m
OTP_MAX_ATTEMPTS=3
ENCRYPTION_SECRET_KEY=0123456789abcdef0123456789abcdef
DOMAIN=http://localhost:19000
ENV
openssl genrsa -out /tmp/doku_merchant.pem 2048 2>/dev/null
openssl genrsa -out /tmp/doku.pem 2048 2>/dev/null
openssl rsa -in /tmp/doku.pem -pubout -out /tmp/doku_pub.pem 2>/dev/null
python3 -c "f=lambda k,p:print(k+'='+open(p).read().strip().replace(chr(10),chr(92)+'n'));f('DOKU_PRIVATE_KEY','/tmp/doku_merchant.pem');f('DOKU_PUBLIC_KEY','/tmp/doku_pub.pem')" >> .env
