# Endpoints used by laukpauk-mobile

> This file is the Android app's view: the calls it makes and the fields it reads. For every route the backend serves (seller and webhooks included) with its models and errors, see Swagger (`/swagger/index.html` with `ENV=development`; `docs/swagger.yaml`). For the buyer's journey screen by screen, see [BUYER_FLOW.md](https://github.com/roysitumorang/laukpauk-mobile/blob/dev/docs/BUYER_FLOW.md).

Every backend call the Android app ([roysitumorang/laukpauk_mobile](https://github.com/roysitumorang/laukpauk_mobile), branch `dev`) makes, taken from its Retrofit interfaces in `android/app/src/main/java/id/laukpauk/data/remote/`. The list reflects the app after its seller and market code was removed (all products belong to a single seller) and after every call moved to JSON bodies, JWT auth and the `X-Version-Code` / `X-Request-Id` headers ([laukpauk_mobile#12](https://github.com/roysitumorang/laukpauk_mobile/pull/12)). Sign-in is `POST buyer/users/sign_in` and buyer registration is `POST buyer/users` ([laukpauk_mobile#13](https://github.com/roysitumorang/laukpauk_mobile/pull/13), [#14](https://github.com/roysitumorang/laukpauk_mobile/pull/14), [#26](https://github.com/roysitumorang/laukpauk_mobile/pull/26)), the home banners come from `GET buyer/banners` ([laukpauk_mobile#21](https://github.com/roysitumorang/laukpauk_mobile/pull/21)), the product lists and product search use `GET buyer/products` ([laukpauk_mobile#22](https://github.com/roysitumorang/laukpauk_mobile/pull/22)), the product category screen lists `GET buyer/product_categories` and a category's products with `GET buyer/products?product_category_id=<id>` ([laukpauk-mobile#77](https://github.com/roysitumorang/laukpauk-mobile/pull/77)), the product detail screen uses `GET buyer/products/{id}` ([laukpauk_mobile#23](https://github.com/roysitumorang/laukpauk_mobile/pull/23)) and the cart uses `GET` / `POST buyer/cart` ([laukpauk_mobile#25](https://github.com/roysitumorang/laukpauk_mobile/pull/25), [#27](https://github.com/roysitumorang/laukpauk_mobile/pull/27)), checkout's delivery address comes from `buyer/delivery_addresses` ([laukpauk_mobile#28](https://github.com/roysitumorang/laukpauk_mobile/pull/28), [#38](https://github.com/roysitumorang/laukpauk_mobile/pull/38)) and its delivery schedule options from `GET buyer/delivery_plans/now` ([laukpauk_mobile#29](https://github.com/roysitumorang/laukpauk_mobile/pull/29)), and its delivery cost is the address's `distance_km` times `delivery_cost_per_km` of `GET buyer/setting` ([laukpauk_mobile#39](https://github.com/roysitumorang/laukpauk_mobile/pull/39)), and push notifications register the app's Firebase Installation ID with `POST buyer/notification_targets` and remove it on sign-out with `DELETE buyer/notification_targets/{fid}`, after which `DELETE buyer/users/sign_out` deletes the JWT ([laukpauk-mobile#64](https://github.com/roysitumorang/laukpauk-mobile/pull/64), [#65](https://github.com/roysitumorang/laukpauk-mobile/pull/65), [#67](https://github.com/roysitumorang/laukpauk-mobile/pull/67)), the profile screen changes the password with `PUT buyer/users/password` ([laukpauk-mobile#68](https://github.com/roysitumorang/laukpauk-mobile/pull/68)) and the mobile phone with `POST buyer/users/mobile_phone/change`, then `POST buyer/users/mobile_phone/change/confirm` polled while the buyer sends the code from the new number's WhatsApp ([laukpauk-mobile#75](https://github.com/roysitumorang/laukpauk-mobile/pull/75)), and codes are sent by the buyer from the account's WhatsApp, then polled for, to confirm the mobile phone (`POST buyer/users/mobile_phone/confirmation`, `POST buyer/users/mobile_phone/confirm`), unlock a locked account (`POST buyer/users/unlock/request`, `POST buyer/users/unlock`), reset a forgotten password (`POST buyer/users/password_reset`, `POST buyer/users/password_reset/confirm`) and sign in when setting `otp_required_for_login` is on (`POST buyer/users/sign_in/whatsapp`) ([laukpauk-mobile#70](https://github.com/roysitumorang/laukpauk-mobile/pull/70), [#72](https://github.com/roysitumorang/laukpauk-mobile/pull/72), [#73](https://github.com/roysitumorang/laukpauk-mobile/pull/73), [#74](https://github.com/roysitumorang/laukpauk-mobile/pull/74)). These are the endpoints the app calls, not the endpoints this repository serves; use this list to map the app onto the current API.

## Conventions

- **Base URL:** paths are relative to `API_BASE_URL` (a build setting, e.g. `https://<host>/api/`).
- **Headers on every backend request** (the examples below leave the first two out):
  - `X-Version-Code`: the app's version code (build number).
  - `X-Request-Id`: a random UUID v4, new for each request.
  - `Accept: application/json`.
- **Auth:** JWT. While a user is signed in, every backend request carries `Authorization: Bearer <JWT>` (the `id_token` returned by `POST buyer/users/sign_in`, until its `expired_at` passes). The examples show the header on the calls that need a signed-in user; no call sends the token in the URL or the body.
- **Bodies:** every `POST` and `PUT` sends `Content-Type: application/json` with a JSON object, except `buyer/photos/users`, which sends the image's raw bytes. Keys whose value is null are left out. Most values are JSON strings, because the app holds them as text.
- **Path parameters** are shown as `{name}`; placeholder values as `<name>`.
- **Errors:** a failed call answers a non-2xx status; the app takes the reason from the `message` of the JSON error body when there is one.
- **Responses** are JSON. The examples list only the fields the app reads (from its response classes), with type placeholders: `"string"`, `0`, `0.0`, `true`.
- **Photos:** every photo comes twice: `photo` is the stored file name (what a save sends back, e.g. `PUT buyer/users/me`) and `photo_url` its full URL, which the app shows. A product's photo copied into a row (cart, order, promotion and recipe items) comes as `product_photo` + `product_photo_url`. An optional photo (content items, notifications) has `photo_url: null` when there is none. `photo_url` is `PHOTO_BASE_URL` (else `DOMAIN`) + `/` + `PHOTO_DIRECTORY` + `/` + the file name ([laukpauk#177](https://github.com/roysitumorang/laukpauk/pull/177)).
- **Overloads:** where the app calls a path both with and without a trailing `/{id}`, both forms are listed.
- **WhatsApp or Telegram:** the backend's `MESSAGING_CHANNEL` decides where users send their codes, either `whatsapp` (the default) or `telegram` ([laukpauk#215](https://github.com/roysitumorang/laukpauk/pull/215)). Every code answer carries `channel` and `link`; the app's code panel names that app and opens `link` ([laukpauk-mobile#114](https://github.com/roysitumorang/laukpauk-mobile/pull/114)). `link` is a wa.me message holding the code, or `https://t.me/<bot>?start=<code>`. `whatsapp` holds the same link, for older apps. The first time someone uses Telegram, the store's bot asks them to share their own contact. That proves the number, and from then on the codes they send count as soon as they arrive. `GET buyer/setting` answers `messaging_channel` and `telegram_phone_number` for screens with no code yet.

## Contents

- [AccountApi](#accountapi) (4)
- [AddressApi](#addressapi) (4)
- [AuthApi](#authapi) (9)
- [CartApi](#cartapi) (2)
- [CheckoutApi](#checkoutapi) (1)
- [DeliveryApi](#deliveryapi) (3)
- [EventApi](#eventapi) (1)
- [EventStream](#eventstream) (2)
- [GiftApi](#giftapi) (1)
- [HomeApi](#homeapi) (5)
- [NotificationApi](#notificationapi) (4)
- [PaymentApi](#paymentapi) (2)
- [ProductApi](#productapi) (10)
- [SearchApi](#searchapi) (4)
- [PromoApi](#promoapi) (2)
- [PushApi](#pushapi) (2)
- [RecipeApi](#recipeapi) (3)
- [SettingApi](#settingapi) (1)
- [TransactionApi](#transactionapi) (4)
- [UserApi](#userapi) (9)
- [VoucherApi](#voucherapi) (2)

61 endpoint definitions in total.

## Index

| Method | Path | JWT required | App method |
|---|---|---|---|
| DELETE | `buyer/users/sign_out` | yes | `AccountApi.signOut` |
| DELETE | `buyer/users/me` | yes | `AccountApi.deleteAccount` |
| PUT | `buyer/users/password` | yes | `AccountApi.changePassword` |
| POST | `buyer/users/mobile_phone/change` | yes | `AccountApi.changeMobilePhone` |
| POST | `buyer/users/mobile_phone/change/confirm` | yes | `AccountApi.confirmMobilePhoneChange` |
| GET | `buyer/delivery_addresses` | yes | `AddressApi.list` |
| GET | `data.links.next` of `buyer/delivery_addresses` | yes | `AddressApi.page` |
| POST | `buyer/delivery_addresses` | yes | `AddressApi.create` |
| PUT | `buyer/delivery_addresses/{id}` | yes | `AddressApi.update` |
| POST | `buyer/users/sign_in` | no | `AuthApi.signIn` |
| POST | `buyer/users/sign_in/whatsapp` | no | `AuthApi.signInWhatsapp` |
| POST | `buyer/users` | no | `AuthApi.signUp` |
| POST | `buyer/users/mobile_phone/confirmation` | yes | `AuthApi.requestMobilePhoneConfirmation` |
| POST | `buyer/users/mobile_phone/confirm` | yes | `AuthApi.confirmMobilePhone` |
| POST | `buyer/users/unlock/request` | no | `AuthApi.requestUnlock` |
| POST | `buyer/users/unlock` | no | `AuthApi.unlock` |
| POST | `buyer/users/password_reset` | no | `AuthApi.requestPasswordReset` |
| POST | `buyer/users/password_reset/confirm` | no | `AuthApi.resetPassword` |
| GET | `buyer/cart` | yes | `CartApi.buyerCart` |
| POST | `buyer/cart` | yes | `CartApi.saveBuyerCart` |
| GET | `buyer/promotions/{promo_code}` | yes | `CheckoutApi.buyerPromotion` |
| GET | `buyer/delivery_plans/now` | yes | `DeliveryApi.deliveryPlanNow` |
| GET | `buyer/geocode` | yes | `DeliveryApi.reverseGeocode` |
| GET | `buyer/places` | yes | `DeliveryApi.searchPlaces` |
| POST | `buyer/events/ticket` | yes | `EventApi.buyerTicket` |
| GET | `events/codes/{challenge}` | no | `EventStream.open` (`WhatsappCodePanel`) |
| GET | `buyer/events` | no (a ticket) | `EventStream.open` (`EventRepository`) |
| GET | `buyer/banners` | no | `HomeApi.getBanner` |
| GET | `buyer/contents` | no | `HomeApi.getContents` |
| GET | `buyer/contents/{id}` | no | `HomeApi.getContent` |
| GET | `buyer/product_categories` | no | `HomeApi.getProductCategories` |
| GET | `data.links.next` of `buyer/product_categories` | no | `HomeApi.getProductCategoriesPage` |
| GET | `buyer/notifications` | yes | `NotificationApi.notifications` |
| GET | `data.links.next` of `buyer/notifications` | yes | `NotificationApi.notificationsPage` |
| GET | `buyer/notifications/{id}` | yes | `NotificationApi.notification` |
| PUT | `buyer/notifications/read` | yes | `NotificationApi.readAll` |
| GET | `buyer/payment_channels` | yes | `PaymentApi.buyerPaymentChannels` |
| POST | `buyer/transactions` | yes | `PaymentApi.createTransaction` |
| GET | `buyer/products` | no | `ProductApi.buyerProducts` |
| GET | `buyer/products?product_category_id={id}` | no | `ProductApi.buyerProductsInCategory` |
| GET | `data.next` of `buyer/products` | no | `ProductApi.buyerProductsPage` |
| GET | `buyer/products/{id}` | no | `ProductApi.buyerProduct` |
| POST | `buyer/products/{id}/views` | yes | `ProductApi.view` |
| GET | `buyer/products/recently_viewed` | yes | `ProductApi.recentlyViewed` |
| DELETE | `buyer/products/recently_viewed` | yes | `ProductApi.clearRecentlyViewed` |
| GET | `buyer/products/buy_again` | yes | `ProductApi.buyAgain` |
| GET | `buyer/products/for_you` | yes | `ProductApi.forYou` |
| GET | `buyer/products/bought_together` | no | `ProductApi.boughtTogether` |
| GET | `buyer/search_histories` | yes | `SearchApi.histories` |
| POST | `buyer/search_histories` | yes | `SearchApi.keep` |
| DELETE | `buyer/search_histories` | yes | `SearchApi.clear` |
| DELETE | `buyer/search_histories/{id}` | yes | `SearchApi.remove` |
| GET | `buyer/promotions` | yes | `PromoApi.promotions` |
| GET | `buyer/promotions/{id}` | yes | `PromoApi.promotion` |
| POST | `buyer/notification_targets` | yes | `PushApi.saveNotificationTarget` |
| DELETE | `buyer/notification_targets/{fid}` | yes | `PushApi.deleteNotificationTarget` |
| GET | `buyer/recipes` | no | `RecipeApi.buyerRecipes` |
| GET | `data.links.next` of `buyer/recipes` | no | `RecipeApi.buyerRecipesPage` |
| GET | `buyer/recipes/{id}` | no | `RecipeApi.buyerRecipe` |
| GET | `buyer/setting` | no | `SettingApi.buyerSetting` |
| GET | `buyer/transactions` | yes | `TransactionApi.buyerTransactions` |
| GET | `data.links.next` of `buyer/transactions` | yes | `TransactionApi.buyerTransactionsPage` |
| GET | `buyer/transactions/{id}` | yes | `TransactionApi.buyerTransaction` |
| GET | `buyer/transactions/{id}/invoice` | yes | `TransactionApi.invoice` |
| PUT | `buyer/transactions/{id}/receive` | yes | `TransactionApi.receive` |
| GET | `buyer/users/me` | yes | `UserApi.me` |
| GET | `buyer/wallets` | yes | `UserApi.wallets` |
| GET | `data.links.next` of `buyer/wallets` | yes | `UserApi.walletsPage` |
| POST | `buyer/payouts` | yes | `UserApi.requestPayout` |
| GET | `buyer/payouts` | yes | `UserApi.payouts` |
| GET | `buyer/points` | yes | `UserApi.points` |
| GET | `data.links.next` of `buyer/points` | yes | `UserApi.pointsPage` |
| POST | `buyer/photos/users` | yes | `UserApi.uploadPhoto` |
| PUT | `buyer/users/me` | yes | `UserApi.updateMe` |
| GET | `buyer/vouchers` | yes | `VoucherApi.buyerVouchers` |
| GET | `buyer/vouchers/{id}` | yes | `VoucherApi.buyerVoucher` |
| GET | `buyer/gifts` | yes | `GiftApi.buyerGifts` |

## AccountApi

### `DELETE buyer/users/sign_out`

App method: `AccountApi.signOut`.

"Keluar" on the profile screen, right after the push target is removed (`DELETE buyer/notification_targets/{fid}`) and before the session is cleared: deletes the signed-in buyer's JWT, so it no longer authenticates. Answers `204` with no body. The app clears the session on the device even when the call fails.

Request:

```http
DELETE buyer/users/sign_out
Authorization: Bearer <JWT>
```

Response: `204 No Content`.

### `DELETE buyer/users/me`

App method: `AccountApi.deleteAccount`.

"Hapus Akun" in Profil Saya's menu (Google Play's account deletion, [laukpauk#179](https://github.com/roysitumorang/laukpauk/pull/179)). The dialog says:
- what is deleted: name, number, username, photo, saved addresses, sessions;
- what is kept as transaction records, without personal data: orders, wallet, points, payouts;
- the conditions;
- that the number can't sign up again for a while.

It then asks for the password. Body: `password`, the base64 of the password's UTF-8 bytes, like sign-in's.

| Answer | When | The app shows |
|---|---|---|
| `204` | deleted: the account is anonymized, and every JWT of it deleted (the device's push target with them) | "Akun Anda sudah dihapus.", then clears the session like sign-out and opens Home |
| `422 password: invalid` | a wrong password (no lockout, like the password change) | "Password Anda salah." |
| `422 password: not set` | an account without a password | to delete it on the web page |
| `422 transactions: an order is still open` | an order not completed or cancelled | to wait until every order is done |
| `422 payouts: a payout is still pending` | a payout waiting for the seller | to wait for it |
| `422 wallet: not empty, request a payout first` | money in the wallet | to pay it out first (Histori Dompet) |

"Hapus lewat situs" opens the backend's web page `/hapus-akun`, which needs no app or password: the number or username, then a code sent from the account's WhatsApp. That page is also the deletion link in Play Console. A deleted account's number can't sign up (`POST buyer/users`) or become a buyer's new number (`POST buyer/users/mobile_phone/change`) for the setting's `deleted_mobile_phone_block_in_days`: `422 mobile_phone: blocked after account deletion`.

Request:

```http
DELETE buyer/users/me
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "password": "cmFoYXNpYTEyMw=="
}
```

Response: `204 No Content`.

### `PUT buyer/users/password`

App method: `AccountApi.changePassword`.

"Simpan Password Baru" on Profil Saya. Body: `current_password` and `new_password`, each the standard base64 (with padding) of the password's UTF-8 bytes, like sign-in's `password`; the repeated new password is only checked on the device. The backend checks `current_password` only when the buyer already has a password, and the new one needs at least 8 characters and must differ from the current one. Answers `204` with no body and deletes every JWT of the buyer. So the app removes the device's push target first (`DELETE buyer/notification_targets/{fid}`, while the JWT still works) and saves it again when the change fails; on success it clears the session like sign-out, shows "Berhasil memperbaharui password anda ! Silakan masuk lagi dengan password baru." and opens the login screen. Failures: `422` `current_password: invalid` shows "Password lama anda salah !", `422` `new_password: current password reuse prohibited` shows "Password baru harus berbeda dari password lama !", and anything else (for example `400` `new_password: requires at least 8 characters`) shows "Pembaharuan password gagal diproses !". Replaces `User/gantiPassword`.

Request:

```http
PUT buyer/users/password
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "current_password": "cmFoYXNpYTEyMw==",
  "new_password": "YmFydTEyMzQ1"
}
```

Response: `204 No Content`.

### `POST buyer/users/mobile_phone/change`

App method: `AccountApi.changeMobilePhone`.

Asks to change the signed-in buyer's mobile phone, from the profile screen. Body: `mobile_phone` (the new number, e.g. `0812...`; the backend stores it in E.164) and `current_password` (base64 of the UTF-8 password).

| Answer | When |
|---|---|
| `200` with the code in `data` | the buyer sends it from the **new** number's WhatsApp; the screen polls `POST buyer/users/mobile_phone/change/confirm` |
| `422 current_password: invalid` | a wrong password |
| `422 mobile_phone: is the current one` | the number is the buyer's own |
| `422 mobile_phone: already exists` | another account has the number |
| `422 mobile_phone: blocked after account deletion` | the number of an account deleted within the setting's `deleted_mobile_phone_block_in_days` |
| `400 mobile_phone: is invalid` | not a valid phone number |

Request:

```http
POST buyer/users/mobile_phone/change
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "mobile_phone": "081298765432",
  "current_password": "cmFoYXNpYTEyMw=="
}
```

Response:

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "send the code from the account's whatsapp",
  "data": {
    "code": "691886",
    "challenge": "<43 random characters>",
    "channel": "whatsapp",
    "link": "https://wa.me/628116099887?text=Halo+Laukpauk%2C+ini+kode+saya%3A+691886",
    "whatsapp": "https://wa.me/628116099887?text=Halo+Laukpauk%2C+ini+kode+saya%3A+691886",
    "expired_at": "2026-12-09T10:42:00+07:00"
  }
}
```

### `POST buyer/users/mobile_phone/change/confirm`

App method: `AccountApi.confirmMobilePhoneChange`.

Polled every 2 seconds (every 15 seconds while the [code's event stream](#get-eventscodeschallenge) is open, and at once when it says the code came) after `POST buyer/users/mobile_phone/change`. Body: `challenge`.

| Answer | When |
|---|---|
| `202 waiting for the code from whatsapp` | the message hasn't come from the new number yet |
| `200` with the updated user in `data` | the message came; the new number is the account's, confirmed (the app stores the user) |
| `410 code expired`, or `422 mobile phone change failed` for a stale challenge | the code can't be used: ask again |
| `422 mobile_phone: already exists` | another account took the number meanwhile |

Request:

```http
POST buyer/users/mobile_phone/change/confirm
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "challenge": "<challenge>"
}
```

Response:

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "role": 2,
    "status": 1,
    "name": "string",
    "username": "string",
    "mobile_phone": "+6281298765432",
    "mobile_phone_confirmed_at": "2026-12-09T10:35:00+07:00"
  }
}
```

## AddressApi

### `GET buyer/delivery_addresses`

App method: `AddressApi.list`.

The signed-in buyer's delivery addresses, listed when the buyer taps Checkout. The app asks `limit=100`; the backend always lists the main address first. Page-based: `data.info` and `data.links` (`next` is empty on the last page); the addresses are `data.rows`. The app shows `label` (+ "UTAMA" when `main`), `street_address` and `street_address_note`; choosing one sets the delivery latitude and longitude (`destination_latitude`, `destination_longitude`) and `street_address`. `distance_km` is read but not shown. An empty list goes straight to adding an address.

Request:

```http
GET buyer/delivery_addresses?limit=100
Authorization: Bearer <JWT>
```

Response (`AddressResponses.AddressList`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "first": "https://sadia.id/v1/buyer/delivery_addresses?limit=100&page=1",
      "previous": "",
      "current": "https://sadia.id/v1/buyer/delivery_addresses?limit=100&page=1",
      "next": "",
      "last": "https://sadia.id/v1/buyer/delivery_addresses?limit=100&page=1"
    },
    "info": {
      "limit": 100,
      "page": 1,
      "pages": 1,
      "total": 1
    },
    "rows": [
      {
        "id": "string",
        "record_status": 0,
        "user_id": "string",
        "origin_longitude": "98.6600",
        "origin_latitude": "3.5800",
        "destination_longitude": "98.6722",
        "destination_latitude": "3.5952",
        "distance_km": 3,
        "street_address": "Jl. Merdeka No. 1, Medan",
        "street_address_note": "Pagar hijau",
        "label": "Rumah",
        "main": true
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/delivery_addresses`

App method: `AddressApi.page`.

The next page, requested as is when a page came back full. Same response as `GET buyer/delivery_addresses`.

### `POST buyer/delivery_addresses`

App method: `AddressApi.create`.

"Tambah Alamat Baru" (or the first address) at checkout, after the location was detected (activation popup, permission, turn location on, GPS) and the reverse-geocoded address was confirmed or picked on the map. `destination_longitude` / `destination_latitude` come from that location, the other fields from the form; required: `destination_longitude`, `destination_latitude`, `street_address`, `label`. `main: true` makes it the main address. The backend sets the origin from the setting and computes `distance_km`. Answers `201` with the saved address in `data`; a validation error answers `400`, and a point out of the coverage area or already saved answers `422`, with the reason in `message`, shown on the form.

Request:

```http
POST buyer/delivery_addresses
Content-Type: application/json
Authorization: Bearer <JWT>

{
  "destination_longitude": "98.6722",
  "destination_latitude": "3.5952",
  "street_address": "Jl. Merdeka No. 1, Medan",
  "street_address_note": "Pagar hijau",
  "label": "Rumah",
  "main": true
}
```

Response (`AddressResponses.Saved`):

```json
{
  "status_code": 201,
  "status": "Created",
  "message": "",
  "data": {
    "id": "string",
    "record_status": 0,
    "user_id": "string",
    "origin_longitude": "98.6600",
    "origin_latitude": "3.5800",
    "destination_longitude": "98.6722",
    "destination_latitude": "3.5952",
    "distance_km": 3,
    "street_address": "Jl. Merdeka No. 1, Medan",
    "street_address_note": "Pagar hijau",
    "label": "Rumah",
    "main": true
  }
}
```

### `PUT buyer/delivery_addresses/{id}`

App method: `AddressApi.update`.

"Ubah" of an address at checkout: the location is detected again and the form starts from the address's label, note and main flag. Same body and response as `POST buyer/delivery_addresses` (`200`, "delivery address updated successfully"); the backend keeps the saved coordinates and changes only the text fields and `main`. `404` when the address is not the buyer's.

## AuthApi

### `POST buyer/users/sign_in`

App method: `AuthApi.signIn`.

Sign-in. Body: `login` (string) and `password` (string, base64 of the UTF-8 password). The backend matches `login` exactly against `username` and `mobile_phone` (stored in E.164), so the app sends a phone number typed as `0812…`, `62812…` or `812…` as `+62812…`, and a username lower-cased. Answers `201` with `id_token` (the JWT), `expired_at` (RFC 3339 date-time) and `user` (the signed-in user) inside the backend's `data` envelope. Wrong credentials answer `400 login failed`. After `LOGIN_MAX_FAILED_ATTEMPTS` wrong passwords in a row the account locks for `LOGIN_LOCKOUT_DURATION`: the attempt before that answers `400 you have one more attempt before your account is locked`, shown as "Kombinasi nomor telepon dan password tidak sesuai !" plus "Satu kali lagi gagal, akun anda akan terkunci. …", and a locked account answers `400 your account has been locked due to too many failed attempts`, shown as "Akun anda terkunci karena terlalu banyak percobaan masuk yang gagal." ([laukpauk-mobile#69](https://github.com/roysitumorang/laukpauk-mobile/pull/69)). The app matches these messages exactly. When the account locks the backend warns the owner over WhatsApp (an approved template message), and the locked alert offers "Buka Kunci", which opens the unlock screen (`POST buyer/users/unlock/request`).

When setting `otp_required_for_login` is on, a right password answers `202 otp required` with a code in `data` instead of the JWT ([laukpauk-mobile#74](https://github.com/roysitumorang/laukpauk-mobile/pull/74)):
- **The code:** `code` (6 digits), `challenge`, `whatsapp` and `expired_at`. `whatsapp` is a `wa.me` link that opens WhatsApp with "Halo Laukpauk, ini kode saya: 123456" to the store's number.
- **The login screen:** hides the number and password and shows the code with "Kirim lewat WhatsApp", which opens the link. The buyer sends the message from the account's WhatsApp.
- **Polling:** meanwhile the app polls `POST buyer/users/sign_in/whatsapp` every 2 seconds (every 15 seconds while the [code's event stream](#get-eventscodeschallenge) is open, and at once when it says the code came), which answers the JWT once the message came.
- **Expiry:** an expired code offers "Minta Kode Baru", the same sign-in again.
- **Failed attempts:** a right password alone doesn't reset them.

Request:

```http
POST buyer/users/sign_in
Content-Type: application/json

{
  "login": "+6281234567890",
  "password": "<base64 of the password>"
}
```

Response to a right password when a code is needed:

```json
{
  "status_code": 202,
  "status": "Accepted",
  "message": "otp required",
  "data": {
    "code": "691886",
    "challenge": "<43 random characters>",
    "channel": "whatsapp",
    "link": "https://wa.me/628116099887?text=Halo+Laukpauk%2C+ini+kode+saya%3A+691886",
    "whatsapp": "https://wa.me/628116099887?text=Halo+Laukpauk%2C+ini+kode+saya%3A+691886",
    "expired_at": "2026-12-09T10:42:00+07:00"
  }
}
```

Response (`id_token`, `expired_at`, `user`):

```json
{
  "data": {
    "id_token": "<JWT>",
    "expired_at": "2026-11-15T21:09:00+07:00",
    "user": {
      "id": "<uuid>",
      "role": "buyer",
      "name": "string",
      "mobile_phone": "string",
      "mobile_phone_confirmed_at": "2026-11-14T21:09:00+07:00",
      "username": "string",
      "photo": "string",
      "photo_url": "string",
      "user_level": "string",
      "referral_code": "string"
    }
  }
}
```

The app reads the three attributes from `data` (the backend's response envelope) when it is present, and from the top level otherwise. It stores `id_token` as the session JWT, `expired_at` (RFC 3339 date-time) as its expiry, and `user` as the current user. From `user` it reads `id` (the user id) and `mobile_phone_confirmed_at` (null opens the phone confirmation screen, `POST buyer/users/mobile_phone/confirmation`); the other `user` fields shown are the ones the backend's user model sends, and are stored as they come. After `expired_at` the app treats the session as signed out and stops sending the token. A 4xx status means the login or password is wrong. In the request, `password` is always the standard base64 (with padding) of the password's UTF-8 bytes, for example `cmFoYXNpYTEyMw==` for `rahasia123`; registration (`POST buyer/users`) and the password change (`PUT buyer/users/password`) encode their passwords the same way.

### `POST buyer/users/sign_in/whatsapp`

App method: `AuthApi.signInWhatsapp`.

Polled every 2 seconds (every 15 seconds while the [code's event stream](#get-eventscodeschallenge) is open, and at once when it says the code came) after sign-in answered `202` with a code, without a JWT, until the buyer sent the code from the account's WhatsApp. Body: `login` (normalized like sign-in's) and `challenge` (from the `202`).

| Answer | When | App |
|---|---|---|
| `202 waiting for the code from whatsapp` | the message hasn't come yet | keeps polling |
| `201` like sign-in | the message came; the code is cleared and an unconfirmed mobile phone is confirmed too | saves the session |
| `410 code expired` or `422 login otp failed` (a challenge that isn't the account's current one) | the code can't be used | offers "Minta Kode Baru" |
| `400 your account has been locked due to too many failed attempts` | the account locked meanwhile | shows the locked alert |

The app stops polling at `expired_at` or when the screen goes.

Request:

```http
POST buyer/users/sign_in/whatsapp
Content-Type: application/json

{
  "login": "+6281234567890",
  "challenge": "<challenge>"
}
```

Response while waiting:

```json
{
  "status_code": 202,
  "status": "Accepted",
  "message": "waiting for the code from whatsapp"
}
```

### `POST buyer/users`

App method: `AuthApi.signUp`.

Buyer registration. Body: `name`, `username`, `mobile_phone`, `password` (base64 of the UTF-8 password) and `referral_code` (all strings). Answers `201` with the new user, shaped like `user` of sign-in, inside the backend's `data` envelope; the app then signs in with the same phone number and password. A 4xx status carries the reason in `message` (e.g. a taken mobile phone or username, or `422 mobile_phone: blocked after account deletion` for the number of an account deleted within the setting's `deleted_mobile_phone_block_in_days`).

Request:

```http
POST buyer/users
Content-Type: application/json

{
  "name": "<name>",
  "username": "<username>",
  "mobile_phone": "<phone number>",
  "password": "<base64 of the password>",
  "referral_code": "<referral code>"
}
```

Response (the new user, shaped like `user` of sign-in):

```json
{
  "data": {
    "id": "<uuid>",
    "role": "buyer",
    "name": "string",
    "mobile_phone": "string",
    "mobile_phone_confirmed_at": "2026-11-14T21:09:00+07:00",
    "username": "string",
    "photo": "string",
    "photo_url": "string",
    "user_level": "string",
    "referral_code": "string"
  }
}
```

The app reads the user from `data` (the backend's response envelope) when it is present, and from the top level otherwise. The app signs the new buyer in (`POST buyer/users/sign_in`) and opens the phone confirmation screen (`POST buyer/users/mobile_phone/confirmation`); sign-up itself sends nothing. A new user's `mobile_phone_confirmed_at` is null. In the request, `password` is the standard base64 of the password's UTF-8 bytes, `referral_code` is left out when empty, and the password confirmation is checked in the app, not sent. A 4xx status means the registration was refused; the app shows the `message` of the error body.

### `POST buyer/users/mobile_phone/confirmation`

App method: `AuthApi.requestMobilePhoneConfirmation`.

Asks for a code for the signed-in buyer to send from their WhatsApp, to confirm the mobile phone. No body. The phone confirmation screen asks right away. It opens:
- after registering (the new buyer is signed in first);
- after a sign-in while `user.mobile_phone_confirmed_at` is null;
- at checkout's "verify your number" step.

It answers `200` with the code in `data` (as for sign-in), or `200 mobile phone already confirmed` without `data`. The screen shows the code with "Kirim lewat WhatsApp" and polls `POST buyer/users/mobile_phone/confirm`. "Lewati" keeps the buyer signed in, and an expired code offers "Minta Kode" again.

Request:

```http
POST buyer/users/mobile_phone/confirmation
Authorization: Bearer <JWT>
```

Response:

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "send the code from the account's whatsapp",
  "data": {
    "code": "691886",
    "challenge": "<43 random characters>",
    "channel": "whatsapp",
    "link": "https://wa.me/628116099887?text=Halo+Laukpauk%2C+ini+kode+saya%3A+691886",
    "whatsapp": "https://wa.me/628116099887?text=Halo+Laukpauk%2C+ini+kode+saya%3A+691886",
    "expired_at": "2026-12-09T10:42:00+07:00"
  }
}
```

### `POST buyer/users/mobile_phone/confirm`

App method: `AuthApi.confirmMobilePhone`.

Polled every 2 seconds (every 15 seconds while the [code's event stream](#get-eventscodeschallenge) is open, and at once when it says the code came) after `POST buyer/users/mobile_phone/confirmation`. Body: `challenge`.

| Answer | When |
|---|---|
| `202 waiting for the code from whatsapp` | the message hasn't come yet |
| `200` with the updated user in `data` | the message came from the buyer's WhatsApp (the app stores the user) |
| `200 mobile phone already confirmed` without `data` | the phone already was confirmed |
| `410 code expired`, or `422 mobile phone confirmation failed` for a stale challenge | the code can't be used: ask again |

Request:

```http
POST buyer/users/mobile_phone/confirm
Content-Type: application/json
Authorization: Bearer <JWT>

{
  "challenge": "<challenge>"
}
```

Response:

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "role": 2,
    "status": 1,
    "name": "string",
    "username": "string",
    "mobile_phone": "+6281234567890",
    "mobile_phone_confirmed_at": "2026-11-21T16:30:00+07:00"
  }
}
```

### `POST buyer/users/unlock/request`

App method: `AuthApi.requestUnlock`.

Asks for a code to send from the account's WhatsApp to unlock an account that sign-in locked after too many failed attempts, without a JWT. Body: `login` (normalized like sign-in's). The unlock screen opens from the login screen's locked alert ("Buka Kunci") with the number typed there, and "Minta Kode" asks.
- **Answer:** `200` with the code in `data` (as for sign-in).
- **Hiding which accounts exist:** an unknown login, or an account that isn't locked, gets a code that never confirms, so the answer looks the same.

The screen then shows the code with "Kirim lewat WhatsApp" and polls `POST buyer/users/unlock`.

Request:

```http
POST buyer/users/unlock/request
Content-Type: application/json

{
  "login": "+6281234567890"
}
```

### `POST buyer/users/unlock`

App method: `AuthApi.unlock`.

Polled every 2 seconds (every 15 seconds while the [code's event stream](#get-eventscodeschallenge) is open, and at once when it says the code came) after `POST buyer/users/unlock/request`, without a JWT. Body: `login` and `challenge`.
- **Waiting:** `202 waiting for the code from whatsapp`. This is also the answer for an unknown login or a stale challenge, so polling doesn't tell which logins exist.
- **Unlocked:** `200 account unlocked successfully` (no `data`) once the message came. The app shows "Akun anda sudah dibuka. Silahkan login kembali." and returns to the login screen.
- **Expired:** `410 code expired`. The app shows the form again with "Minta Kode" and stops polling at `expired_at` anyway.

Request:

```http
POST buyer/users/unlock
Content-Type: application/json

{
  "login": "+6281234567890",
  "challenge": "<challenge>"
}
```

Response:

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "account unlocked successfully"
}
```

### `POST buyer/users/password_reset`

App method: `AuthApi.requestPasswordReset`.

Asks for a code to send from the account's WhatsApp to reset a forgotten password, without a JWT. Body: `login` (normalized like sign-in's).
- **Screen:** the forgot password screen ("Lupa Password") opens from the login screen's link, or from its login failed alert, which carries the typed number over. It takes the number and the new password twice, checks the length (at least 8 characters) and the repeat, then "Minta Kode" asks.
- **Answer:** `200` with the code in `data` (as for sign-in). An unknown login gets a code that never confirms.
- **Next:** the screen shows the code with "Kirim lewat WhatsApp" and polls `POST buyer/users/password_reset/confirm` with the new password.

Request:

```http
POST buyer/users/password_reset
Content-Type: application/json

{
  "login": "+6281234567890"
}
```

### `POST buyer/users/password_reset/confirm`

App method: `AuthApi.resetPassword`.

Polled every 2 seconds (every 15 seconds while the [code's event stream](#get-eventscodeschallenge) is open, and at once when it says the code came) after `POST buyer/users/password_reset`, without a JWT. Body: `login` (normalized like sign-in's), `challenge` and `password` (the standard base64 of the new password, at least 8 characters).
- **Waiting:** `202 waiting for the code from whatsapp`. This is also the answer for an unknown login or a stale challenge.
- **Reset:** `200 password reset successfully` (no `data`) once the message came. The password is set, the account unlocked and all its JWTs deleted. The app shows "Password anda sudah diganti. Silahkan login dengan password baru." and opens the login screen.
- **Expired:** `410 code expired`. The app shows the form again.
- **Short password:** `400`.

Request:

```http
POST buyer/users/password_reset/confirm
Content-Type: application/json

{
  "login": "+6281234567890",
  "challenge": "<challenge>",
  "password": "cmFoYXNpYTEyMw=="
}
```

Response:

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "password reset successfully"
}
```

## CartApi

### `GET buyer/cart`

App method: `CartApi.buyerCart`.

The signed-in buyer's cart. The Keranjang screen shows it (signed out: an empty cart without a request), the header badge shows its `quantity`, and every change ("Beli" on the product detail, a new quantity, delete, "Bersihkan Keranjang") reads it before `POST buyer/cart`. Each item carries its product variant's attributes. The app shows `product_photo`, `product_name` (opens the product `product_id`), `quantity` and `stock_unit`, the unit price — `sale_price` when `quantity` ≥ `discount_minimum_quantity` and there is a discount (`selling_price` struck through), otherwise `selling_price` — the line total (unit price × quantity), and a warning when `product_ready_stock` is false; the subtotal is the sum of the line totals. A buyer without a cart gets an empty one (all-zero `id`, no `items`).

`gift` is the gift the cart reached (`gift_id` its id), or null. The backend checks it on every `POST buyer/cart`, as the legacy backend did: a cart without a gift gets the oldest gift valid now whose `minimum_purchase` its shopping cost reaches; a cart's gift stays while the cost still reaches it and it is still valid, otherwise it goes (another one only at the next change). The order takes the cart's gift. While `gift_enabled` of `GET buyer/setting` is false, carts neither get nor show one. Keranjang shows it under the items as "Kamu dapat hadiah": its `photo_url` (a gift icon when null), `name` and `description`.

Request:

```http
GET buyer/cart
Authorization: Bearer <JWT>
```

Response (`CartResponses.BuyerCartEnvelope`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "user_id": "string",
    "quantity": 3,
    "items": [
      {
        "id": "string",
        "product_variant_id": "string",
        "product_category_id": "string",
        "product_category_name": "Sayur",
        "product_id": "string",
        "product_name": "Bayam",
        "product_photo": "bayam.webp",
        "product_photo_url": "https://sadia.id/images/bayam.webp",
        "product_ready_stock": true,
        "stock_unit": "ikat",
        "selling_price": 5000,
        "discount_type": 1,
        "discount_type_name": "persentase",
        "discount_rate": 10,
        "discount_minimum_quantity": 3,
        "discount_amount": 500,
        "sale_price": 4500,
        "description": "string",
        "quantity": 3
      }
    ],
    "gift_id": "string",
    "gift": {
      "id": "string",
      "record_status": 0,
      "name": "Payung Lipat",
      "photo": "payung.webp",
      "photo_url": "https://sadia.id/images/payung.webp",
      "description": "Untuk musim hujan",
      "minimum_purchase": 150000,
      "valid_from": "2026-12-01T00:00:00+07:00",
      "valid_until": "2026-12-31T23:59:59+07:00",
      "quota": 25
    }
  }
}
```

### `POST buyer/cart`

App method: `CartApi.saveBuyerCart`.

Saves the buyer's whole cart: every listed variant gets the given `quantity` and the cart's other items are deleted. The app always sends the items of `GET buyer/cart` with one change: "Beli" on the product detail (a signed-out buyer logs in first) increases the chosen variant by 1 or appends it with 1; the Keranjang quantity dialog sets a variant's quantity; delete leaves the variant out; "Bersihkan Keranjang" sends `"items": []`; Repeat Order's "Masukkan ke keranjang" adds each item of the old transaction (`GET buyer/transactions/{id}`) with its `quantity`, and gives it its old `buyer_note` as `note` unless the cart item already has one. It sends `"skip_unavailable": true`, so the items that are gone or out of stock are left out instead of the 400 below, and the answer lists them in `skipped_product_variant_ids`. The snack names them ("Berhasil menambahkan ke keranjang! Yang sudah tidak tersedia: Bayam, Tahu."), or says "Semua belanjaan ini sudah tidak tersedia atau stoknya habis." when none was added ([laukpauk#146](https://github.com/roysitumorang/laukpauk/pull/146)). `id` is the cart's id, left out while the cart has none. A variant that is missing or out of stock answers 400 with `items[<i>].product_variant_id: not found or out of stock`. Answers the saved cart, shaped like `GET buyer/cart`; the Keranjang screen shows it and the badge shows its `quantity`.

Request:

```http
POST buyer/cart
Content-Type: application/json
Authorization: Bearer <JWT>

{
  "id": "string",
  "items": [
    {
      "product_variant_id": "string",
      "quantity": 1
    }
  ]
}
```

Response (`CartResponses.BuyerCartEnvelope`): same as `GET buyer/cart`, plus `"skipped_product_variant_ids": ["string"]` when `skip_unavailable` left any out. "Kosongkan keranjang" sends `items` as an empty array; a created transaction takes its items out of the cart on the backend (the cart is closed when nothing is left), so the app has no other way to clear it ([laukpauk-mobile#80](https://github.com/roysitumorang/laukpauk-mobile/pull/80), [laukpauk#241](https://github.com/roysitumorang/laukpauk/pull/241)).

## CheckoutApi

### `GET buyer/promotions/{promo_code}`

App method: `CheckoutApi.buyerPromotion`.

The checkout's "Kode Promo" field. Each edit (trimmed) checks the code, and only the latest answer counts. A code outside `^[a-zA-Z0-9-]+$` is rejected without a request. The code matches exactly (case-sensitive) and only code promotions (`promotion_type` 0) answer to a code; the path also accepts a promotion id.

- **Valid (200):** the promotion is active, within its dates and under the buyer's `quota_per_buyer`. Its `discount`, a flat amount, comes off the shopping cost (at most what is left after the shopping voucher and category discount). The amount shows as "Potongan Kode Promo", and the order sends `id` as `promotion_id`.
- **Not valid (404 `promotion not found`):** shows "Kode promo tidak berlaku". Any other error shows `message`.

Request:

```http
GET buyer/promotions/{promo_code}
Authorization: Bearer <JWT>
```

Response (`BuyerPromotionResponses.One`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "record_status": 1,
    "promotion_type": 0,
    "name": "string",
    "code": "HEMAT-10",
    "deleted_code": null,
    "description": "string",
    "discount": 10000,
    "quota_per_buyer": 2,
    "effective_start_date": "2026-11-01T00:00:00+07:00",
    "effective_end_date": "2026-12-01T00:00:00+07:00",
    "created_by": "string",
    "created_at": "2026-11-01T00:00:00+07:00",
    "updated_by": "string",
    "updated_at": "2026-11-01T00:00:00+07:00",
    "deleted_by": null,
    "deleted_at": null,
    "deletion_reason": null,
    "usages": 1
  }
}
```

## DeliveryApi

### `GET buyer/delivery_plans/now`

App method: `DeliveryApi.deliveryPlanNow`.

The delivery schedule options for a signed-in buyer at checkout: the delivery plan whose transaction window covers now, in the backend's `data` envelope. Each `delivery_times` entry (RFC 3339) is one option: the app shows its day ("Hari ini", "Besok", "Lusa", or e.g. "Sel, 24 Nov"), a session from its hour (Pagi < 11, Siang < 15, Sore < 18, otherwise Malam) and its hours (start to start + `delivery_time_interval`, a Go duration such as `1h0m0s`). A time that has already started cannot be chosen. The chosen option keeps the `delivery_time` text exactly (the transaction is checked against the plan's delivery times by instant) together with `delivery_plan_id`; it expires once that time has passed. No plan for now answers `404 delivery plan not found`: no options. Buyers log in before saving the cart, so there is no signed-out schedule request.

The app reads it again before checkout: the saved schedule is still open when its `delivery_time` is one of the `delivery_times` and that slot hasn't started; otherwise (a 404 included) the buyer is asked to pick another schedule ([laukpauk-mobile#81](https://github.com/roysitumorang/laukpauk-mobile/pull/81)).

Request:

```http
GET buyer/delivery_plans/now
Authorization: Bearer <JWT>
```

Response (`DeliveryResponses.PlanNow`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "record_status": 0,
    "name": "Weekday pagi",
    "weekday": 1,
    "transaction_window_min": "2026-11-20T00:00:00+07:00",
    "transaction_window_max": "2026-11-20T08:00:00+07:00",
    "delivery_time_interval": "1h0m0s",
    "same_day": true,
    "same_day_window_min": "2026-11-20T10:00:00+07:00",
    "same_day_window_max": "2026-11-20T11:00:00+07:00",
    "next_day": true,
    "next_day_window_min": "2026-11-21T08:00:00+07:00",
    "next_day_window_max": "2026-11-21T08:00:00+07:00",
    "next_two_day": false,
    "next_two_day_window_min": null,
    "next_two_day_window_max": null,
    "delivery_times": [
      "2026-11-20T10:00:00+07:00",
      "2026-11-20T11:00:00+07:00",
      "2026-11-21T08:00:00+07:00"
    ]
  },
  "app": "laukpauk"
}
```

### `GET buyer/geocode`

App method: `DeliveryApi.reverseGeocode`.

The address at the point pinned on the location screen ([laukpauk#183](https://github.com/roysitumorang/laukpauk/pull/183)). The backend asks Google's Geocoding API with its own key (the app's Maps key is only the Maps SDK's). `data.address` is the first result in Indonesian, `""` when Google knows none; the app then shows "Alamat Tidak diketahui". `400 latitude: is invalid` / `longitude: is invalid`, `502` when Google fails. Replaces the app's direct call to `maps.googleapis.com/maps/api/geocode/json`.

Request:

```http
GET buyer/geocode?latitude=-6.2&longitude=106.816666
Authorization: Bearer <JWT>
```

Response (`DeliveryResponses.Geocode`):

```json
{
  "data": {
    "address": "Jl. Jend. Sudirman No.1, Jakarta"
  }
}
```

### `GET buyer/places`

App method: `DeliveryApi.searchPlaces`.

The location screen's search box: up to 10 places matching `q` (coordinates as decimal strings, like a delivery address's), from Google's Places API (New) text search, with the backend's key, in Indonesian and biased to Indonesia. An empty `q` answers `[]` (the app doesn't call it then); `400 q: is too long` over 200 characters; `502` when Google fails. Replaces the app's direct call to the legacy `maps.googleapis.com/maps/api/place/textsearch/json`.

Request:

```http
GET buyer/places?q=pasar%20baru
Authorization: Bearer <JWT>
```

Response (`DeliveryResponses.PlaceSearch`):

```json
{
  "data": [
    {
      "name": "Pasar Baru",
      "address": "Jl. Pasar Baru, Jakarta",
      "latitude": "-6.1659849",
      "longitude": "106.8285261"
    }
  ]
}
```

## EventApi

### `POST buyer/events/ticket`

App method: `EventApi.buyerTicket`, from `EventRepository`.

A ticket that opens one [`GET buyer/events`](#get-buyerevents) within a minute. An event stream can't carry the JWT the way other requests do, and a JWT in a URL would end up in logs. The ticket opens one stream only, so a dropped stream needs a new ticket. Answers `201` with `ticket` (43 characters) and `expired_at`.

Response:

```json
{
  "data": {
    "ticket": "7Gk2pQx9mN4vR8sT1wY6zB3cD5fH2jK9LmNpQrStUvW",
    "expired_at": "2026-12-15T10:31:00+07:00"
  }
}
```

## EventStream

Not a Retrofit interface: `data/remote/EventStream.java` opens server-sent event streams with the app's OkHttp client (okhttp-sse) and hands their events to the main thread. A stream only says that something changed; the screen then calls its usual endpoint, and keeps polling now and then in case an event is lost. When a stream can't be opened (an older backend answers `404`, or the connection fails), the screen polls as often as before ([laukpauk-mobile#119](https://github.com/roysitumorang/laukpauk-mobile/pull/119)).

### `GET buyer/events`

App method: `EventStream.open`, from `EventRepository`.

The signed-in buyer's event stream, opened with `?ticket=` from [`POST buyer/events/ticket`](#post-buyereventsticket) ([laukpauk-mobile#120](https://github.com/roysitumorang/laukpauk-mobile/pull/120)).

- **Events:** `transaction`, with data `id` (the order), `event` (what happened: `paid`, `processed`, `shipped`, `completed`, `cancelled`, `late_payment_refunded`, ...) and `unread_notifications` (the buyer's count after it). One comes with each notification about the buyer's order, and also when the sellers were notified: a payment, a cancellation request, a receipt or a complaint.
- **Who listens:**
  - `EventRepository` keeps one stream open while a listening screen is started.
  - Detail Transaksi reloads its order when the order changes. This replaced the payment simulation's reload loop.
  - The order success screen shows the payment again.
  - Pesanan Saya reloads its list.
  - The bell badge takes `unread_notifications`.
- **Reconnecting:**
  - A dropped or ended stream is opened again with a new ticket: after 3 seconds, then twice as long each time, up to a minute.
  - Once the stream is back, the screens reload, as events may have been missed.
  - The backend ends a stream after 30 minutes, so a signed-out buyer's stream doesn't last.
- **Errors:**
  - `401`: the ticket is unknown, expired or spent, or the account is no longer an active buyer.
  - `429`: the buyer has 5 streams open already.
  - `503`: the backend is stopping.

Response:

```
HTTP/1.1 200 OK
Content-Type: text/event-stream

retry: 3000

event: transaction
data: {"id":"0193e8a0-5c3b-7c1e-9a51-2f4d6b8e0a17","event":"paid","unread_notifications":4}

:
```

### `GET events/codes/{challenge}`

App method: `EventStream.open`, from `WhatsappCodePanel`.

A code's event stream (`text/event-stream`), opened with every code the code panel shows: sign-in, unlock, password reset, phone confirmation, phone change and account deletion. There is no JWT: the `challenge` the code came with, known only to the screen showing it, is the key.

- **Events:** `code`, with data `{"state": "waiting" | "confirmed" | "expired" | "mismatch"}`. The code's state comes at once, then its change: `confirmed` when the message arrived, or `expired` at `expired_at`. The stream ends after any state but `waiting`.
- **On `confirmed` or `expired`:** the panel polls its endpoint at once (`POST buyer/users/sign_in/whatsapp` and the like), which signs in, resets the password and so on.
- **While the stream is open:** the panel polls every 15 seconds instead of 2, and never later than the code's `expired_at`.
- **Heartbeat:** a comment line every 20 seconds keeps the connection open through proxies. The backend sets `X-Accel-Buffering: no`, so nginx passes events on at once.
- **Errors:** `404` when no code has the challenge (none asked, or replaced by a newer one), `429` when the code already has 3 streams open, `503` while the backend stops. The panel then just polls every 2 seconds.

Request:

```
GET /v1/events/codes/haw3SHJ5QNE7rH0y2Yb8pQ1kVf0bZ7c9mN4xT6wLs2D HTTP/1.1
Accept: text/event-stream
```

Response:

```
HTTP/1.1 200 OK
Content-Type: text/event-stream
Cache-Control: no-cache

retry: 3000

event: code
data: {"state":"waiting"}

:

event: code
data: {"state":"confirmed"}
```

## GiftApi

### `GET buyer/gifts`

App method: `GiftApi.buyerGifts`.

The home page's gift alert (legacy `GiftAlert`): once per app launch, 3 seconds after Beranda shows, a signed-in buyer sees the gifts valid now in a dialog, one page per gift (`photo_url` or a gift icon, `name`, `description`, "Belanja minimal" `minimum_purchase`), closed with "Tutup". Nothing shows when `data` is empty. The gifts are those valid now (`valid_from` ≤ now ≤ `valid_until`), the lowest `minimum_purchase` first; `[]` while `gift_enabled` is false. `GET buyer/gifts/{id}` answers one of them (404 otherwise); the app doesn't call it.

Request:

```http
GET buyer/gifts
Authorization: Bearer <JWT>
```

Response (`GiftResponses.Gifts`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": [
    {
      "id": "string",
      "record_status": 0,
      "name": "Payung Lipat",
      "photo": null,
      "photo_url": null,
      "description": "Untuk musim hujan",
      "minimum_purchase": 150000,
      "valid_from": "2026-12-01T00:00:00+07:00",
      "valid_until": "2026-12-31T23:59:59+07:00",
      "quota": 25,
      "created_by": "string",
      "created_at": "2026-11-30T10:00:00+07:00",
      "updated_by": "string",
      "updated_at": "2026-11-30T10:00:00+07:00",
      "deleted_by": null,
      "deleted_at": null
    }
  ]
}
```

## HomeApi

### `GET buyer/banners`

App method: `HomeApi.getBanner`.

Home page hero banners. The list is in the backend's `data` envelope; each banner has `id`, `name`, `description`, `photo` (the file name), `photo_url` (its full URL) and `visible`. The app skips banners with `visible: false`, shows `name` / `description` only when not empty; an `http://` `photo_url` is still loaded over `https://`. The other fields are ignored.

Request:

```http
GET buyer/banners
```

Response (`HomeResponses.Banners`):

```json
{
  "request_id": "19ecbcb8-2456-4f56-996b-b1ae2cb74abd",
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": [
    {
      "id": "01a1f1aa-ca52-7972-b7dc-d9ea83a10903",
      "record_status": 0,
      "name": "",
      "description": "",
      "photo": "01a1f1aa-ca1f-71b6-9944-975656e8022d.webp",
      "photo_url": "https://sadia.id/images/01a1f1aa-ca1f-71b6-9944-975656e8022d.webp",
      "visible": true,
      "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
      "created_at": "2021-11-19T16:07:41+07:00",
      "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
      "updated_at": "2021-11-19T16:07:41+07:00",
      "deleted_by": null,
      "deleted_at": null,
      "deletion_reason": null
    }
  ],
  "app": "laukpauk"
}
```

### `GET buyer/contents`

App method: `HomeApi.getContents`.

The home screen's (`screen=0`) or search screen's (`screen=1`) visible sections, in `position` order, each with its newest items, in one request. This replaces `Konten/getKonten` plus one `Konten/getKontenItemFromThisKonten` per section. Query:
- `screen`: 0 (the default) or 1; any other value answers `400 screen: not found`.
- `limit`: items per section, default 8, at most 100. The app sends 8 on the home screen and 100 on the search screen.

Out-of-stock products are left out, and so are sections left with no items. No JWT needed.

A section's `content_type` is 0 for products (each item has its `product`, as in `GET buyer/products`) or 1 for banners. A banner item has a `photo` with its `photo_url` (the picture the app shows) and opens the section's `link` (products, recipes, promotions or vouchers) at its `link_id`; the app routes these to `produk`, `resep`, `promo` and `voucher`. A banner without a `link_id` opens nothing. `caption` is the item's text (legacy `keterangan`).

Request:

```http
GET buyer/contents?screen=0&limit=8
```

Response (`HomeResponses.ContentList`):

```json
{
  "request_id": "4b5d08bd-deca-4edb-bb05-2375f66fd208",
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": [
    {
      "id": "01a26a0c-3a88-7b4c-a0e1-0c7f2d9e1b55",
      "record_status": 0,
      "screen": 0,
      "content_type": 1,
      "title": "Resep Pilihan",
      "position": 0,
      "link": "recipes",
      "visible": true,
      "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
      "created_at": "2026-12-10T16:46:57+07:00",
      "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
      "updated_at": "2026-12-10T16:46:57+07:00",
      "deleted_by": null,
      "deleted_at": null,
      "deletion_reason": null,
      "items": [
        {
          "id": "01a26a0c-3c44-7d01-8f6a-6b2e9e0c7b30",
          "record_status": 0,
          "content_id": "01a26a0c-3a88-7b4c-a0e1-0c7f2d9e1b55",
          "product_id": null,
          "photo": "fb0324a9-e1b1-4856-a3e2-13bc5b9a5e5a.webp",
          "photo_url": "https://sadia.id/images/fb0324a9-e1b1-4856-a3e2-13bc5b9a5e5a.webp",
          "link_id": "01a1f1ab-1e2f-7a10-b4d4-3c9a8e7f6d01",
          "caption": "Resep minggu ini",
          "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
          "created_at": "2026-12-10T16:46:57+07:00",
          "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
          "updated_at": "2026-12-10T16:46:57+07:00",
          "deleted_by": null,
          "deleted_at": null,
          "deletion_reason": null
        }
      ]
    },
    {
      "id": "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612",
      "record_status": 0,
      "screen": 0,
      "content_type": 0,
      "title": "Pilihan Hari Ini",
      "position": 1,
      "link": null,
      "visible": true,
      "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
      "created_at": "2026-12-10T16:46:57+07:00",
      "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
      "updated_at": "2026-12-10T16:46:57+07:00",
      "deleted_by": null,
      "deleted_at": null,
      "deletion_reason": null,
      "items": [
        {
          "id": "01a26a0c-3b1e-7c55-a3b2-1f0e8d6c4a21",
          "record_status": 0,
          "content_id": "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612",
          "product_id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
          "photo": null,
          "photo_url": null,
          "link_id": null,
          "caption": "Segar tiap pagi",
          "product": {
            "id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
            "record_status": 0,
            "category_id": "01a1f1a9-ec59-7f0c-ab72-6be87c24cc24",
            "category_name": "Sayur",
            "product_type": 0,
            "product_type_name": "satuan",
            "name": "Bayam",
            "photo": "01a1f1aa-ca1f-71b6-9944-975656e8022d.webp",
            "photo_url": "https://sadia.id/images/01a1f1aa-ca1f-71b6-9944-975656e8022d.webp",
            "description": "string",
            "ready_stock": true,
            "pinned": false,
            "hits": 0,
            "lowest_selling_price": 5000,
            "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
            "created_at": "2021-11-25T10:15:48+07:00",
            "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
            "updated_at": "2021-11-25T10:15:48+07:00",
            "deleted_by": null,
            "deleted_at": null,
            "deletion_reason": null
          },
          "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
          "created_at": "2026-12-10T16:46:57+07:00",
          "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
          "updated_at": "2026-12-10T16:46:57+07:00",
          "deleted_by": null,
          "deleted_at": null,
          "deletion_reason": null
        }
      ]
    }
  ],
  "app": "laukpauk"
}
```

### `GET buyer/contents/{id}`

App method: `HomeApi.getContent`.

A visible section with all its items ("Lihat Semua"), the same shape as one section of `GET buyer/contents`. An unknown or hidden section answers `404`. No JWT needed.

Request:

```http
GET buyer/contents/01a26a0c-3a90-7f12-9d3e-55c1b0a7e612
```

Response (`HomeResponses.ContentOne`):

```json
{
  "request_id": "b27c8250-ce5c-4afe-a32c-508412a56cd8",
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
        "id": "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612",
        "record_status": 0,
        "screen": 0,
        "content_type": 0,
        "title": "Pilihan Hari Ini",
        "position": 1,
        "link": null,
        "visible": true,
        "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
        "created_at": "2026-12-10T16:46:57+07:00",
        "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
        "updated_at": "2026-12-10T16:46:57+07:00",
        "deleted_by": null,
        "deleted_at": null,
        "deletion_reason": null,
        "items": [
          {
            "id": "01a26a0c-3b1e-7c55-a3b2-1f0e8d6c4a21",
            "record_status": 0,
            "content_id": "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612",
            "product_id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
            "photo": null,
            "photo_url": null,
            "link_id": null,
            "caption": "Segar tiap pagi",
            "product": {
              "id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
              "record_status": 0,
              "category_id": "01a1f1a9-ec59-7f0c-ab72-6be87c24cc24",
              "category_name": "Sayur",
              "product_type": 0,
              "product_type_name": "satuan",
              "name": "Bayam",
              "photo": "01a1f1aa-ca1f-71b6-9944-975656e8022d.webp",
              "photo_url": "https://sadia.id/images/01a1f1aa-ca1f-71b6-9944-975656e8022d.webp",
              "description": "string",
              "ready_stock": true,
              "pinned": false,
              "hits": 0,
              "lowest_selling_price": 5000,
              "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
              "created_at": "2021-11-25T10:15:48+07:00",
              "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
              "updated_at": "2021-11-25T10:15:48+07:00",
              "deleted_by": null,
              "deleted_at": null,
              "deletion_reason": null
            },
            "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
            "created_at": "2026-12-10T16:46:57+07:00",
            "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
            "updated_at": "2026-12-10T16:46:57+07:00",
            "deleted_by": null,
            "deleted_at": null,
            "deletion_reason": null
          }
        ]
      },
  "app": "laukpauk"
}
```

### `GET buyer/product_categories`

App method: `HomeApi.getProductCategories`.

The product category screen ("Semua Kategori Produk"): every active category. Query: `limit` (the app sends 100). The page is in the backend's `data` envelope: `links` (`next` is the full URL of the next page, empty on the last), `info` and `rows`. The app requests `data.links.next` until it is empty and uses `id`, `name` and `photo_url` (`http://` is loaded over `https://`). The other fields are ignored. A tap lists the category's products with `GET buyer/products?product_category_id={id}`.

Request:

```http
GET buyer/product_categories?limit=100
```

Response (`HomeResponses.CategoryList`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "first": "https://sadia.id/v1/buyer/product_categories?limit=100",
      "previous": "",
      "current": "https://sadia.id/v1/buyer/product_categories?limit=100",
      "next": "",
      "last": "https://sadia.id/v1/buyer/product_categories?limit=100"
    },
    "info": {
      "limit": 100,
      "page": 1,
      "pages": 1,
      "total": 1
    },
    "rows": [
      {
        "id": "01a1f1a9-ec59-7f0c-ab72-6be87c24cc24",
        "record_status": 0,
        "name": "Sayuran",
        "description": "string",
        "photo": "sayuran.webp",
        "photo_url": "https://sadia.id/images/product_categories/sayuran.webp"
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/product_categories`

App method: `HomeApi.getProductCategoriesPage`.

The next page of categories: the app requests the full URL in `data.links.next` as is, until it is empty. Same response as `GET buyer/product_categories`.

Request:

```http
GET https://sadia.id/v1/buyer/product_categories?limit=100&page=2
```

## NotificationApi

The buyer's notifications: order updates (`notification_type` `transaction`, sent when an order is processed, shipped, completed or cancelled) and messages a seller wrote to the buyer. They replace `User/getNotifikasi`, `User/getNotifikasiKhusus` (and `/{idUser}`), `User/getJumlahNotifikasi`, `User/getJumlahNotifikasiKhusus`, `Notifikasi/getNotifikasi/{idNotifikasi}` and `Notifikasi/setAs`: the Notifikasi screen is one list instead of the "Info" and "Notifikasi" tabs. The bell badge is `unread_notifications` of `GET buyer/users/me`, a counter the backend keeps in step with the notifications, so there is no count call.

### `GET buyer/notifications`

App method: `NotificationApi.notifications`.

The Notifikasi screen: the buyer's notifications, newest first (a seller's drafts never show). Query: `limit` (the app sends 100); `unread=true` leaves the read ones out; `notification_type` (`transaction`, `wallet`, `voucher`, `feedback`, `other`; repeatable) narrows the list, another value answers `422 notification_type: not found`. The app requests `data.links.next` until it is null and shows each row's `photo_url` (or the app icon when null), `subject`, the start of `body` and `created_at`; unread ones (`read_at` null) are tinted, and "Tandai semua dibaca" shows while any is. Tapping one opens it (`GET buyer/notifications/{id}`), then its `params.link`: `/transactions/<id>` opens that order's Detail Transaksi, the same as a tapped push; one without a link opens its own detail (picture, subject, body, time). Cursor paging: `data.links.next` repeats the request with `before_id` set to the page's last `id` and is null on the last page, so a row added while the buyer scrolls never shifts the next page; an invalid `before_id` answers `422 before_id: is invalid`.

Request:

```http
GET buyer/notifications?limit=100
Authorization: Bearer <JWT>
```

Response (`BuyerNotification.Envelope`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "current": "https://sadia.id/v1/buyer/notifications?limit=100",
      "next": null
    },
    "limit": 100,
    "rows": [
      {
        "id": "string",
        "user_id": "string",
        "notification_type": "transaction",
        "link": "transactions",
        "link_id": "string",
        "subject": "Pesanan dikirim",
        "body": "Pesanan LP26334201ABCD sedang dikirim.",
        "photo": null,
        "photo_url": null,
        "params": {
          "id": "string",
          "event": "shipped",
          "link": "/transactions/<id>"
        },
        "created_by": "string",
        "created_at": "2026-12-10T09:00:00+07:00",
        "queued_at": "2026-12-10T09:00:00+07:00",
        "sent_at": "2026-12-10T09:00:01+07:00",
        "read_at": null
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/notifications`

App method: `NotificationApi.notificationsPage`.

The next page, requested as is while `data.links.next` isn't null. Same response as `GET buyer/notifications`.

### `GET buyer/notifications/{id}`

App method: `NotificationApi.notification`.

One of the buyer's notifications; the backend marks it read (taking one off `unread_notifications`), and reading it again changes nothing. A notification that isn't the buyer's, or a draft, answers `404`. The app then reloads the list and the badge.

Request:

```http
GET buyer/notifications/{id}
Authorization: Bearer <JWT>
```

Response (`BuyerNotification.Single`): one row of `GET buyer/notifications` in `data`, with `read_at` set.

### `PUT buyer/notifications/read`

App method: `NotificationApi.readAll`.

"Tandai semua dibaca": marks every unread notification of the buyer read; `unread_notifications` goes down by as many (to 0). `data.read` is how many it marked.

Request:

```http
PUT buyer/notifications/read
Authorization: Bearer <JWT>
```

Response (`BuyerNotification.ReadAll`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "notifications marked as read successfully",
  "data": {
    "read": 4
  }
}
```

## PaymentApi

### `GET buyer/payment_channels`

App method: `PaymentApi.buyerPaymentChannels`.

The "Metode Pembayaran" sheet at checkout. `amount` is the total to pay (the checkout grand total); the backend lists only the channels of the payment gateway new orders go to (`PAYMENT_GATEWAY`: Xendit, Kasera Pay or DOKU) whose minimum and maximum amount allow it, so the app shows every channel it gets. `payment_type` says how a channel is paid: 0 a code to copy (a virtual account), 1 a QRIS code to scan, 2 a page to open. The channels are in `data` (`null` when none). Each row shows `name` (no logo for now); the list is loaded again when the total changes.

Request:

```http
GET buyer/payment_channels?amount=<totalToPay>
Authorization: Bearer <JWT>
```

Response (`PaymentChannelsResponse`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": [
    {
      "id": "string",
      "name": "BCA Virtual Account",
      "channel_code": "BCA_VIRTUAL_ACCOUNT",
      "payment_type": 0
    }
  ]
}
```

### `POST buyer/transactions`

App method: `PaymentApi.createTransaction`.

"Buat Pesanan" in the "Metode Pembayaran" sheet, after a channel is picked. The body (`PaymentRepository.transactionBody`): `cart_id` and `items[]` (`cart_item_id`, `buyer_note`) of the `GET buyer/cart` items checked on Keranjang (in stock only; the unchecked stay in the cart, and the cart's gift goes with the order only when the ordered items reach its minimum purchase, [laukpauk#241](https://github.com/roysitumorang/laukpauk/pull/241)); `recipient_name`, `recipient_mobile_phone` and `buyer_note` from the checkout form; `delivery_address_id` of the chosen delivery address; `delivery_datetime`, the chosen slot's `delivery_time` exactly as `GET buyer/delivery_plans/now` sent it; `points_discounted`, or `voucher_id` when a voucher is chosen; `promotion_id` when a valid promo code is entered; `wallet_discounted` and `wallet_amount` (`wallet` of `GET buyer/users/me`); `payment_channel_id`, the `id` of the picked channel. On `201` the order success screen shows `reference_number`, `payment_amount` and `payment_channel_name` ("Pesanan sudah lunas." when `payment_amount` is 0), then how to pay, the same for every payment gateway: by `payment_type` the `payment_code` with "Salin" (0, a virtual account or store code), a QRIS code drawn from `payment_code` (1), or "Bayar sekarang" opening `payment_url` (2, or whenever there is one); the gateway's steps (`payment_instructions`, numbered) and "Bayar sebelum" `payment_due_date`. Detail Transaksi shows the same while the order is pending. An error shows `message` in a dialog.

Request:

```http
POST buyer/transactions
Content-Type: application/json
Authorization: Bearer <JWT>

{
  "cart_id": "string",
  "items": [
    {
      "cart_item_id": "string",
      "buyer_note": "Potong kecil"
    }
  ],
  "recipient_name": "Budi",
  "recipient_mobile_phone": "081234567890",
  "buyer_note": "Titip satpam",
  "delivery_address_id": "string",
  "delivery_datetime": "2026-11-26T07:00:00+07:00",
  "points_discounted": false,
  "voucher_id": "string",
  "promotion_id": "string",
  "wallet_discounted": true,
  "wallet_amount": 10000,
  "payment_channel_id": "string"
}
```

Response (`TransactionResponses.Created`), the fields the app reads:

```json
{
  "status_code": 201,
  "status": "Created",
  "message": "transaction created successfully",
  "data": {
    "id": "string",
    "reference_number": "26330-1-ABCD",
    "status": 0,
    "payment_amount": 54321,
    "payment_due_date": "2026-11-26T00:34:00+07:00",
    "payment_channel_id": "string",
    "payment_channel_name": "QRIS",
    "payment_gateway": 1,
    "payment_reference": "payreq_01a26b2c-7d3e-7f40-9a51-6b7c8d9e0f12",
    "payment_type": 1,
    "payment_code": "00020101021226680016ID.CO.QRIS.WWW0215ID10232583905810303UMI5204541153033605405543215802ID5909LAUK PAUK6005MEDAN6304B1C2",
    "payment_url": "https://pay.kasera.id/c/ck_7f3a9b2c",
    "payment_instructions": {
      "title": "Cara bayar dengan QRIS",
      "steps": [
        "Buka aplikasi m-banking atau e-wallet.",
        "Pindai kode QR.",
        "Periksa nominal, lalu konfirmasi pembayaran."
      ]
    },
    "payment_status": 0
  }
}
```

## ProductApi

### `GET buyer/products`

App method: `ProductApi.buyerProducts`.

Products for the home page "Produk" block, the product grid ("Lihat semua") and the product search (the grid's search box and the header search screen). Query: `limit` (products per page, the app sends 10) and `q` (search text, only when searching). The backend lowercases `q`, collapses its spaces and caps it at 100 characters; a product matches by the words of its name, category or description (stemmed for Indonesian), by a part of its name, or by a name close in spelling ("bayem" finds "Bayam"), and a search lists the best matches first (exact name, name starting with `q`, name containing it, then word and spelling matches; ties go to pinned, then most bought lately, then most viewed products). `sort_by` can override that order: `relevance`, `lowest_selling_price:asc` (cheapest first), `orders_30_days:desc` (most bought in the last 30 days first, "Terlaris"), `hits:desc` (most viewed first), `id:desc` (newest first) or `name`. Every product carries `orders_30_days`, the completed orders of the last 30 days holding it, refreshed daily ([laukpauk#197](https://github.com/roysitumorang/laukpauk/pull/197)). The product grid ("Lihat semua") sends `sort_by` for its order chips: none for "Rekomendasi", `orders_30_days:desc` for "Terlaris", `lowest_selling_price:asc` for "Termurah" and `id:desc` for "Terbaru"; its tiles show `orders_30_days` as "N pesanan dalam 30 hari" ([laukpauk-mobile#111](https://github.com/roysitumorang/laukpauk-mobile/pull/111)). The home page and the search screen send none. The page is in the backend's `data` envelope: `rows`, `next` (full URL of the next page, `null` on the last page), `current` and `limit`. The app uses `id`, `name`, `photo_url` (`http://` is loaded over `https://`), `category_name`, `description`, `ready_stock`, `product_type` (1 = paket, opens the pack detail) and `lowest_selling_price` (the tile price; 0 = no price). The other fields are ignored.


A signed-in buyer's JWT is optional here: with it, the default (relevance) order lifts the products the buyer bought (+0.5) or viewed (+0.3) and products of their categories (+0.2), on top of a search's relevance, or alone without `q`; an explicit `sort_by` is unchanged. A missing, invalid or expired JWT is a guest, never 401. Listing keeps no search history: the app posts a submitted search to `POST buyer/search_histories` ([laukpauk#195](https://github.com/roysitumorang/laukpauk/pull/195)).
Request:

```http
GET buyer/products?limit=10&q=<q>
```

Response (`ProductResponses.BuyerProducts`):

```json
{
  "request_id": "86609e54-c094-4ce5-aaf7-0a1b0d14c4d0",
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "current": "https://sadia.id/v1/buyer/products?limit=10",
    "next": "https://sadia.id/v1/buyer/products?limit=10&next_row_no=11",
    "limit": 10,
    "rows": [
      {
        "id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
        "record_status": 0,
        "category_id": "01a1f1a9-ec59-7f0c-ab72-6be87c24cc24",
        "category_name": "Paket",
        "product_type": 1,
        "product_type_name": "paket",
        "name": "Belanja hemat 2 Hari Cuma 30 Ribuan!",
        "photo": "bundle-default.png",
        "photo_url": "https://sadia.id/images/bundle-default.png",
        "description": "string",
        "ready_stock": true,
        "pinned": false,
        "hits": 0,
        "lowest_selling_price": 37000,
        "created_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
        "created_at": "2021-11-25T10:15:48+07:00",
        "updated_by": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
        "updated_at": "2021-11-25T10:15:48+07:00",
        "deleted_by": null,
        "deleted_at": null,
        "deletion_reason": null,
        "variants": []
      }
    ]
  },
  "app": "laukpauk"
}
```

### `GET buyer/products?product_category_id={id}`

App method: `ProductApi.buyerProductsInCategory`.

The products of a category tapped on the product category screen. Query: `limit` (the app sends 100) and `product_category_id`; an id that isn't a UUID answers `400 product_category_id: is invalid`. The app requests `data.next` until it is `null` and shows every product as a tile, like the home page "Produk" block. Same response as `GET buyer/products`; the pagination links keep the filter.

Request:

```http
GET buyer/products?limit=100&product_category_id=01a1f1a9-ec59-7f0c-ab72-6be87c24cc24
```

### `GET` `data.next` of `buyer/products`

App method: `ProductApi.buyerProductsPage`.

The next page of a product list or search: the app requests the full URL in `data.next` as is when the list is scrolled to its end, and stops when `data.next` is `null`. A category's products follow `data.next` straight to the last page. Same response as `GET buyer/products`.

Request:

```http
GET https://sadia.id/v1/buyer/products?limit=10&next_row_no=11
```

### `GET buyer/products/{id}`

App method: `ProductApi.buyerProduct`.

The product detail screen, for every `product_type` (paket included: packs are products, [laukpauk-mobile#78](https://github.com/roysitumorang/laukpauk-mobile/pull/78)). The same answer backs the "Pilihan Satuan" sheet of every "Beli" button (its `variants` are the units and prices; the chosen one is added with `POST buyer/cart`), the price of a tile that no list priced (`lowest_selling_price`), and "Produk Serupa" (`other_products`: up to 10 ready-stock products most similar to this one by their name, category and description, as embedded by the self-hosted model, then the newest of its category when fewer; missing when there are none) ([laukpauk-mobile#79](https://github.com/roysitumorang/laukpauk-mobile/pull/79)), and "Sering dibeli bersamaan" (`bought_together`: up to 10 ready-stock products most often in the same completed orders of the last 180 days, missing when there are none; [laukpauk#199](https://github.com/roysitumorang/laukpauk/pull/199)). The product is in the backend's `data` envelope, with its active `variants`. The app shows `photo_url`, `name`, `category_name`, `description`, `ready_stock` (false hides "Beli") and per variant `stock_unit`, `sale_price`, `selling_price` (struck through when discounted), `discount_type` (0 = fixed amount "cash", 1 = percentage "persentase"), `discount_rate`, `discount_amount`, `discount_minimum_quantity` and `description`. A missing or inactive product answers 404. The other fields are ignored.

Request:

```http
GET buyer/products/01a1f1aa-c5ff-73dc-9618-01b224bed65f
```

Response (`ProductResponses.BuyerProductDetail`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
    "record_status": 0,
    "category_id": "01a1f1a9-ec59-7f0c-ab72-6be87c24cc24",
    "category_name": "Paket",
    "product_type": 1,
    "product_type_name": "paket",
    "name": "Belanja hemat 2 Hari Cuma 30 Ribuan!",
    "photo": "bundle-default.png",
    "photo_url": "https://sadia.id/images/bundle-default.png",
    "description": "string",
    "ready_stock": true,
    "pinned": false,
    "hits": 1,
    "lowest_selling_price": 37000,
    "variants": [
      {
        "id": "string",
        "record_status": 0,
        "product_category_id": "string",
        "product_category_name": "string",
        "product_id": "string",
        "product_name": "string",
        "product_photo": "string",
        "product_photo_url": "string",
        "product_ready_stock": true,
        "stock_unit": "string",
        "selling_price": 37000,
        "discount_type": 0,
        "discount_type_name": "cash",
        "discount_rate": 0,
        "discount_minimum_quantity": 0,
        "discount_amount": 0,
        "sale_price": 37000,
        "description": "string"
      }
    ],
    "other_products": [
      {
        "id": "01a1f1aa-c6a0-7c2e-9d11-5b0e3f1c2a7d",
        "record_status": 0,
        "category_id": "01a1f1a9-ec59-7f0c-ab72-6be87c24cc24",
        "category_name": "Paket",
        "product_type": 1,
        "product_type_name": "paket",
        "name": "string",
        "photo": "bundle-default.png",
        "photo_url": "https://sadia.id/images/bundle-default.png",
        "description": "string",
        "ready_stock": true,
        "lowest_selling_price": 45000,
        "variants": null
      }
    ]
  },
  "app": "laukpauk"
}
```


### `POST buyer/products/{id}/views`

App method: `ProductApi.view`.

Counts a view of the product's detail for "Terakhir dilihat". The app sends it once per opening of the detail, and only when signed in; a failure is ignored. No body. Answers 204; 404 for a missing or inactive product, 401 without a JWT. Views are kept 12 months after the last one and deleted with the account ([laukpauk#193](https://github.com/roysitumorang/laukpauk/pull/193)).

Request:

```http
POST buyer/products/01a1f1aa-c5ff-73dc-9618-01b224bed65f/views
Authorization: Bearer <JWT>
```

Response: `204 No Content`.

### `GET buyer/products/recently_viewed`

App method: `ProductApi.recentlyViewed`.

"Terakhir dilihat" on the home page: the signed-in buyer's viewed products that are still active, last viewed first. `limit` is 1 to 50 (10 by default; the app sends 10). The products are in `data.rows`, as in `GET buyer/products` but without `next`; the app reads the same fields as there. The block is hidden when `rows` is empty.

Request:

```http
GET buyer/products/recently_viewed?limit=10
Authorization: Bearer <JWT>
```

Response (`ProductResponses.BuyerProducts`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "rows": [
      {
        "id": "string",
        "name": "string",
        "photo_url": "string",
        "ready_stock": true,
        "lowest_selling_price": 0
      }
    ]
  }
}
```

### `DELETE buyer/products/recently_viewed`

App method: `ProductApi.clearRecentlyViewed`.

"Hapus" of "Terakhir dilihat": forgets every product the signed-in buyer viewed. No body. Answers 204.

Request:

```http
DELETE buyer/products/recently_viewed
Authorization: Bearer <JWT>
```

Response: `204 No Content`.

### `GET buyer/products/buy_again`

App method: `ProductApi.buyAgain`.

"Beli lagi" on the home page: the still-active products of the signed-in buyer's completed orders (items out of stock or revised to nothing left out), last bought first. `limit` and the answer as `GET buyer/products/recently_viewed`. The history is deleted with the account.

Request:

```http
GET buyer/products/buy_again?limit=10
Authorization: Bearer <JWT>
```

Response (`ProductResponses.BuyerProducts`): as `GET buyer/products/recently_viewed`.



### `GET buyer/products/for_you`

App method: `ProductApi.forYou`.

"Untuk Anda" on the home page: products for the signed-in buyer that they haven't bought or viewed lately: paired with what they bought ("Sering dibeli bersamaan") or similar to what they bought and viewed, then the most bought in the last 30 days. Active, ready-stock products only; `limit` and the answer as `GET buyer/products/recently_viewed`. The block is hidden when `rows` is empty ([laukpauk#201](https://github.com/roysitumorang/laukpauk/pull/201)).

Request:

```http
GET buyer/products/for_you?limit=10
Authorization: Bearer <JWT>
```

Response (`ProductResponses.BuyerProducts`): as `GET buyer/products/recently_viewed`.

### `GET buyer/products/bought_together`

App method: `ProductApi.boughtTogether`.

"Sering dibeli bersamaan" of the cart: the active, ready-stock products most often bought with `product_ids` (the cart's products, comma-separated, at most 50), best first, without them; a product paired with several of them ranks by their sum. Up to 10, in `data.rows` as `GET buyer/products/recently_viewed`. No JWT needed. Invalid ids answer 400. The block is hidden when `rows` is empty.

Request:

```http
GET buyer/products/bought_together?product_ids=01a1f1aa-c5ff-73dc-9618-01b224bed65f,01a1f1ab-0d2c-7a31-8e44-5b9f2c6d7e81
```

Response (`ProductResponses.BuyerProducts`): as `GET buyer/products/recently_viewed`.

## SearchApi

The signed-in buyer's search history on the server ([laukpauk#195](https://github.com/roysitumorang/laukpauk/pull/195)); a guest's stays on the phone. Searches are kept by their normalized keyword (lowercased, spaces collapsed), 12 months after the last one, and deleted with the account.

### `GET buyer/search_histories`

App method: `SearchApi.histories`.

The last 20 searches, last first, in `data.rows`. The app shows `keyword` and `last_searched_at` (RFC 3339), and keeps `id` to remove one.

Request:

```http
GET buyer/search_histories
Authorization: Bearer <JWT>
```

Response (`SearchResponses.Histories`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "rows": [
      {
        "id": "string",
        "keyword": "string",
        "searches": 0,
        "last_searched_at": "string"
      }
    ]
  }
}
```

### `POST buyer/search_histories`

App method: `SearchApi.keep`.

Keeps a submitted search (the keyboard's search action; typing alone keeps nothing). A blank `keyword` answers 400. Answers the history as `GET buyer/search_histories`.

Request:

```http
POST buyer/search_histories
Authorization: Bearer <JWT>
Content-Type: application/json

{"keyword": "string"}
```

Response (`SearchResponses.Histories`): as `GET buyer/search_histories`.

### `DELETE buyer/search_histories`

App method: `SearchApi.clear`.

"Hapus" of the history: forgets every search. Answers 204.

Request:

```http
DELETE buyer/search_histories
Authorization: Bearer <JWT>
```

Response: `204 No Content`.

### `DELETE buyer/search_histories/{id}`

App method: `SearchApi.remove`.

The "x" of a search: forgets it. Answers 204; 404 when it isn't the buyer's.

Request:

```http
DELETE buyer/search_histories/01a1f1aa-c5ff-73dc-9618-01b224bed65f
Authorization: Bearer <JWT>
```

Response: `204 No Content`.

## PromoApi

The Promo tab: product promotions (`promotion_type` 1), whose items are product variants priced below their sale price for the promotion's dates. They replace `Promo/getPromoAroundOfThisLatLong` and `Promo/getPromoItem/{idPromoItem}`. An item's `promo_price` is its `sale_price` less `promotion_discount`. A buyer gets it in one order, for at most `max_quantity_per_buyer` units; `total_quantity` is how many units the promotion offers in all (`sold_quantity` taken so far). Checkout applies it by itself to the variant in the cart: a line holding more than `max_quantity_per_buyer` units is refused (422), and once bought, later orders are at the normal price. A variant is in one promotion at a time.

### `GET buyer/promotions`

App method: `PromoApi.promotions`.

The Promo grid: the product promotions running now (codes are never listed), each with its items that still have units and ready stock. The app shows every item as a card: `product_photo_url`, `product_name` and `stock_unit`, `selling_price` struck through, `promo_price`, and "Maks. N per pembeli", or "Sudah dibeli" when `bought`. Tapping a card opens `GET buyer/promotions/{id}` with that item; "Beli" opens the product's buy sheet.

Request:

```http
GET buyer/promotions
Authorization: Bearer <JWT>
```

Response (`BuyerPromotionResponses.Many`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": [
    {
      "id": "string",
      "record_status": 0,
      "promotion_type": 1,
      "name": "Promo Gajian Desember",
      "code": null,
      "description": "Potongan harga selama periode gajian.",
      "discount": 0,
      "quota_per_buyer": 0,
      "effective_start_date": "2026-12-10T00:00:00+07:00",
      "effective_end_date": "2026-12-17T23:59:59.999999999+07:00",
      "usages": 0,
      "items": [
        {
          "id": "string",
          "record_status": 0,
          "promotion_id": "string",
          "product_category_name": "Daging & Unggas",
          "product_id": "string",
          "product_name": "Ayam Potong Segar",
          "product_photo": "ayam-potong.jpg",
          "product_photo_url": "https://sadia.id/photos/ayam-potong.jpg",
          "product_ready_stock": true,
          "product_variant_id": "string",
          "stock_unit": "1 kg",
          "selling_price": 42000,
          "discount_amount": 2000,
          "sale_price": 40000,
          "promotion_discount": 5000,
          "promo_price": 35000,
          "description": "Selama persediaan masih ada",
          "max_quantity_per_buyer": 2,
          "total_quantity": 50,
          "sold_quantity": 12,
          "effective_start_date": "2026-12-10T00:00:00+07:00",
          "effective_end_date": "2026-12-17T23:59:59.999999999+07:00",
          "bought": false
        }
      ]
    }
  ]
}
```

### `GET buyer/promotions/{id}`

App method: `PromoApi.promotion`.

The promo detail: one product promotion running now, with its available items (the same as one entry of `GET buyer/promotions`). The app shows the tapped item, or the first one when opened from a banner's `promo`: photo, product and category, `promo_price` for the unit ("Khusus 1 kg"), the promotion's `name` and `description`, and the item's `description` as its note. An ended or unknown promotion answers `404 promotion not found`.

Request:

```http
GET buyer/promotions/{id}
Authorization: Bearer <JWT>
```

Response (`BuyerPromotionResponses.One`): one promotion of `GET buyer/promotions` in `data`.

## PushApi

### `POST buyer/notification_targets`

App method: `PushApi.saveNotificationTarget`.

Links this app instance's Firebase Installation ID (FID) to the signed-in buyer, so the backend can send the buyer personal push notifications. FCM registers the app by FID (`firebase_messaging_installation_id_enabled`), so there is no FCM token. The app sends the FID from `FirebaseInstallations.getId()` on sign-in and app start, and every FID that `FirebaseMessagingService.onRegistered` reports. Re-sending the same FID is fine; a FID saved for another user moves to this buyer (shared device). On sign-out the app removes it with `DELETE buyer/notification_targets/{fid}`. Answers `201` with the target in `data`; a missing `fid` answers `400` with `fid: is required`.

Request:

```http
POST buyer/notification_targets
Content-Type: application/json
Authorization: Bearer <JWT>

{
  "fid": "string"
}
```

Response (`PushResponses.NotificationTargetEnvelope`):

```json
{
  "status_code": 201,
  "status": "Created",
  "message": "",
  "data": {
    "id": "string",
    "user_id": "string",
    "fid": "string",
    "created_at": "2026-12-03T18:00:00+07:00",
    "updated_at": "2026-12-03T18:00:00+07:00"
  }
}
```

### `DELETE buyer/notification_targets/{fid}`

App method: `PushApi.deleteNotificationTarget`.

On sign-out, before the session is cleared: removes this app instance's FID from the signed-in buyer's notification targets, so the buyer's personal notifications stop reaching the device. Answers `204` with no body. If the call fails, the app deletes its FID on the device instead (`FirebaseInstallations.delete()`).

Request:

```http
DELETE buyer/notification_targets/<fid>
Authorization: Bearer <JWT>
```

Response: `204 No Content`.

## RecipeApi

### `GET buyer/recipes`

App method: `RecipeApi.buyerRecipes`.

The Resep page: the active recipes, newest first, 25 per page (`limit=25`). The search box sends the name as `q` (case-insensitive match). Page-based: `data.links.next` (empty on the last page) is loaded when the list is scrolled to the end; the recipes are `data.rows`. Each card shows `name`, `photo` (a full URL, used as is), `description` (cut at 30 characters) and the `instagram_link` / `facebook_link` buttons.

Request:

```http
GET buyer/recipes?limit=25&q=<q>
```

Response (`BuyerRecipeResponses.Page`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "first": "https://sadia.id/v1/buyer/recipes?limit=25&page=1",
      "previous": "",
      "current": "https://sadia.id/v1/buyer/recipes?limit=25&page=1",
      "next": "",
      "last": "https://sadia.id/v1/buyer/recipes?limit=25&page=1"
    },
    "info": {
      "limit": 25,
      "page": 1,
      "pages": 1,
      "total": 1
    },
    "rows": [
      {
        "id": "string",
        "record_status": 1,
        "photo": "r1.jpg",
        "photo_url": "https://sadia.id/photos/r1.jpg",
        "name": "Sayur Asem",
        "deleted_name": null,
        "description": "string",
        "instagram_link": "https://instagram.com/p/...",
        "facebook_link": "",
        "created_by": "string",
        "created_at": "2026-11-25T21:00:00+07:00",
        "updated_by": "string",
        "updated_at": "2026-11-25T21:00:00+07:00",
        "deleted_by": null,
        "deleted_at": null,
        "deletion_reason": null
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/recipes`

App method: `RecipeApi.buyerRecipesPage`.

The next page, requested as is when the list is scrolled to the end. Same response as `GET buyer/recipes`.

### `GET buyer/recipes/{id}`

App method: `RecipeApi.buyerRecipe`.

The recipe detail: one active recipe with its active `guides` and `items`, both in ascending order. 404 when the recipe isn't there, which shows the "not found" view. The screen shows:

- `photo_url` (used as is), `name` and `description`, plus the `instagram_link` / `facebook_link` buttons.
- The `guides` as numbered "Cara Memasak" steps.
- Each item as an ingredient row: `product_name`, then "Diperlukan `quantity` `product_variant_stock_unit`" with `note` in brackets. When `product_ready_stock` is false the row shows "Stok habis".
- A variant picker for each in-stock item, loaded from `GET buyer/products/{id}` (`ProductApi.buyerProduct`, `data.variants`). It starts on `product_variant_id` and `quantity`.

"Belanja Resep" adds the picked variants and quantities to the cart with one read-then-save on `GET buyer/cart` / `POST buyer/cart` (`CartApi`).

Request:

```http
GET buyer/recipes/{id}
```

Response (`BuyerRecipeResponses.One`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "record_status": 1,
    "photo": "r1.jpg",
    "photo_url": "https://sadia.id/photos/r1.jpg",
    "name": "Sayur Asem",
    "description": "string",
    "instagram_link": "https://instagram.com/p/...",
    "facebook_link": "",
    "guides": [
      {
        "id": "string",
        "record_status": 1,
        "recipe_id": "string",
        "instruction": "Rebus air hingga mendidih"
      }
    ],
    "items": [
      {
        "id": "string",
        "record_status": 1,
        "recipe_id": "string",
        "product_id": "string",
        "product_name": "Asam Jawa",
        "product_photo": "p1.jpg",
        "product_photo_url": "https://sadia.id/photos/p1.jpg",
        "product_ready_stock": true,
        "product_variant_id": "string",
        "product_variant_stock_unit": "gram",
        "quantity": 2,
        "note": "secukupnya"
      }
    ]
  }
}
```

## SettingApi

### `GET buyer/setting`

App method: `SettingApi.buyerSetting`.

The store settings (no sign-in needed). Checkout's delivery cost is `distance_km` of the delivery address (`GET buyer/delivery_addresses`, the address at the saved delivery point) times `delivery_cost_per_km`; it also gives ([laukpauk-mobile#82](https://github.com/roysitumorang/laukpauk-mobile/pull/82)):

- `whatsapp_phone_number`: "Hubungi Kami" and "Konfirmasi pembayaran" open `https://wa.me/<its digits>`.
- `messaging_channel` (`whatsapp` or `telegram`, the backend's `MESSAGING_CHANNEL`, not stored) and `telegram_phone_number` (E.164, or empty): when the channel is `telegram` and the store has a Telegram number, "Hubungi Kami" opens `https://t.me/+<its digits>` ("Chat Kami dari Telegram"). "Konfirmasi pembayaran" stays on WhatsApp ([laukpauk-mobile#114](https://github.com/roysitumorang/laukpauk-mobile/pull/114)).
- `bank_account_number` and `bank_account_holder`: the bank transfer screen of an order.
- `privacy_policy_url`: "Kebijakan Privasi".
- `referral_points_enabled` and `referrer_points_amount`: the points a referral code earns its owner, shown on Akun and Kode Referal.
- `referee_points`: the friend's points, named in the share text only when above 0.

The app reads those, `voucher_enabled`, `delivery_cost_per_km` and `delivery_max_distance_km`. `gift_enabled` tells whether carts get gifts; the app doesn't need it, as the backend then answers no gift.

Request:

```http
GET buyer/setting
```

Response (`SettingResponses.Buyer`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "vacation_mode": false,
    "vacation_end_date": null,
    "voucher_enabled": true,
    "gift_enabled": false,
    "referral_points_enabled": true,
    "referral_points_minimum_shopping_cost": 60000,
    "referrer_points_amount": 25000,
    "referrer_points_slots": [10000, 15000],
    "referee_points": 0,
    "points_accumulation_window_in_days": 0,
    "delivery_origin_longitude": "98.6600",
    "delivery_origin_latitude": "3.5800",
    "delivery_cost_per_km": 5000,
    "delivery_max_distance_km": 20,
    "whatsapp_phone_number": "+6281234567890",
    "telegram_phone_number": "",
    "messaging_channel": "whatsapp",
    "bank_account_number": "1234567890",
    "bank_account_holder": "PT Laukpauk",
    "privacy_policy_url": "https://laukpauk.id/kebijakan-privasi",
    "minimum_payout_amount": 50000,
    "payment_terms": "1h0m0s",
    "maximum_delivery_time": "3h0m0s",
    "transaction_auto_cancellation_window_min": null,
    "transaction_auto_cancellation_window_max": null,
    "otp_required_for_login": false
  }
}
```

## TransactionApi

### `GET buyer/transactions`

App method: `TransactionApi.buyerTransactions`.

"Pesanan Saya": the buyer's transactions, newest first, 25 per page. Query: `limit=25`; on "Hari Ini" (the first tab), `created_at_start` / `created_at_end` cover today and `status` comes from its dropdown (none for "Semua Status", else one of 0 pending, 1 paid, 3 processed, 4 shipped, 7 completed, 8 cancelled); on the other tabs `status` comes from the tab (Semua: none, Belum Bayar 0, Dibayar 1, Diproses 3, Dikirim 4, Selesai 7, Dibatalkan 8) and `created_at_start` / `created_at_end` from the date range, 00:00:00 of the start day and 23:59:59 of the end day in the phone's time zone, sent as RFC 3339 UTC (`…Z`); either may be left out. Page-based: `data.links.next` (empty on the last page) is loaded when the list is scrolled to the end; the transactions are `data.rows`. Each card shows `reference_number`, `payment_channel_name`, the delivery day and time of `delivery_datetime`, `created_at`, the status and `revised_payment_amount`. The status shown is `sub_status` when that is 2 (cancellation requested), 5 (received) or 6 (complained), which are only ever sub-statuses, else `status` ([laukpauk-mobile#87](https://github.com/roysitumorang/laukpauk-mobile/pull/87)).

Request:

```http
GET buyer/transactions?limit=25&status=<status>&created_at_start=<RFC3339>&created_at_end=<RFC3339>
Authorization: Bearer <JWT>
```

Response (`BuyerTransactionResponses.Page`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "first": "https://sadia.id/v1/buyer/transactions?limit=25&page=1",
      "previous": "",
      "current": "https://sadia.id/v1/buyer/transactions?limit=25&page=1",
      "next": "https://sadia.id/v1/buyer/transactions?limit=25&page=2",
      "last": "https://sadia.id/v1/buyer/transactions?limit=25&page=2"
    },
    "info": {
      "limit": 25,
      "page": 1,
      "pages": 2,
      "total": 30
    },
    "rows": [
      {
        "id": "string",
        "reference_number": "LP26330001ABCD",
        "status": 4,
        "sub_status": 4,
        "buyer_note": "Titip satpam",
        "shopping_cost": 50000,
        "voucher_type": 0,
        "voucher_discount": 5000,
        "points_discount": 0,
        "wallet_discount": 10000,
        "delivery_estimated_cost": 15000,
        "delivery_street_address": "Jl. Merdeka No. 1, Medan",
        "delivery_street_address_note": "Pagar hijau",
        "delivery_datetime": "2026-11-26T07:00:00+07:00",
        "payment_amount": 50000,
        "payment_due_date": null,
        "payment_channel_name": "BCA Virtual Account",
        "payment_type": 0,
        "payment_code": null,
        "payment_url": null,
        "payment_instructions": null,
        "payment_status": 1,
        "created_at": "2026-11-25T21:00:00+07:00",
        "cancellation_reason": null,
        "gift_id": "string",
        "gift_name": "Payung Lipat",
        "gift_description": "Untuk musim hujan",
        "gift_photo": "payung.webp",
        "gift_photo_url": "https://sadia.id/images/payung.webp",
        "revised_payment_amount": 45000,
        "revision_refund": 5000,
        "cancellation_refund": 0,
        "points_refund": 0,
        "items": [
          {
            "id": "string",
            "product_name": "Bayam",
            "stock_unit": "ikat",
            "selling_price": 5000,
            "quantity": 2,
            "subtotal": 10000,
            "buyer_note": "Segar",
            "revised_quantity": 1,
            "revised_subtotal": 5000,
            "revision_note": "Stok tinggal 1",
            "out_of_stock": false,
            "excluded_from_voucher": false
          }
        ]
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/transactions`

App method: `TransactionApi.buyerTransactionsPage`.

The next page, requested as is when the list is scrolled to the end. Same response as `GET buyer/transactions`.

### `GET buyer/transactions/{id}`

App method: `TransactionApi.buyerTransaction`.

"Detail Transaksi" and its "Daftar Belanjaan" (also opened from the order success screen), and Repeat Order ("Pesan Lagi" on a completed or cancelled order, in Pesanan Saya and Detail Transaksi; it replaced `Transaksi/belanjaUlang`, the cancelled order's "Belanja Ulang"), which shows its `reference_number` and, for each item with a `product_variant_id`, the name, `quantity`, `stock_unit`, `subtotal` and `buyer_note`; "Masukkan ke keranjang" adds those items with `POST buyer/cart` ([laukpauk-mobile#85](https://github.com/roysitumorang/laukpauk-mobile/pull/85), [#86](https://github.com/roysitumorang/laukpauk-mobile/pull/86)). Detail Transaksi shows the status, `reference_number`, `payment_channel_name`, `buyer_note`, the gift that came with the order under "Hadiah" (`gift_photo_url` or a gift icon, `gift_name`, `gift_description`; a copy taken from the cart at checkout, hidden when `gift_name` is null), `delivery_street_address` (+ `delivery_street_address_note`), the delivery day and time, and the breakdown: items total (`shopping_cost`), the voucher on the shopping or delivery cost (`voucher_type`), points, wallet, delivery cost, `payment_amount`, and when different the revised total and `revision_refund` ("Selisih Revisi ke Dompet": what the seller's revisions took off, credited to the wallet when the order completes); while unpaid also `payment_virtual_account_number` and `payment_due_date`. Cancelled orders show `cancellation_reason`, and what the cancellation gave back: `cancellation_refund` ("Dana dikembalikan ke dompet": the payment when paid, plus the wallet the order used) and `points_refund` ("Poin dikembalikan"), saved on the order when it is cancelled, with the wallet and points history rows they add up to, so they match Histori Dompet and Histori Poin; the box is hidden when both are 0. Each item shows its name, quantity and unit, `revised_subtotal` (struck through when `out_of_stock`), the revised quantity when it changed, and the buyer's and seller's notes. `404` shows "not found".

Request:

```http
GET buyer/transactions/{id}
Authorization: Bearer <JWT>
```

Response (`BuyerTransactionResponses.One`): one transaction, the same attributes as a row of `GET buyer/transactions`, in `data`.

### `GET buyer/transactions/{id}/invoice`

App method: `TransactionApi.invoice`.

The invoice of one of the buyer's orders, as an HTML page (`Content-Type: text/html; charset=utf-8`). It replaces the legacy web invoice `BASE_URL/transaksi/invoice/<id>`, which "Lihat Invoice" on Detail Transaksi used to open in the browser. The request needs the JWT, so the app fetches the page and shows it in a WebView. "Cetak" (and the page's own "Cetak / simpan PDF" button) prints it or saves it as PDF.

The page shows:
- order number, date and status
- recipient, delivery time and address, payment method and status, buyer note, cancellation reason or complaint
- items with quantity, unit price and subtotal; once the order is processed, changed quantities and out-of-stock items
- the amounts as ordered (shopping, delivery, promo code, points or voucher, dompet), adding up to the payment
- the totals after checking with the revision refund, and cancellation refunds

Another buyer's order answers `404 transaction not found` (JSON, like the other errors). Sellers have the same page at `GET /v1/seller/transactions/{id}/invoice` (seller app: "Invoice" on the order page).

Request:

```http
GET buyer/transactions/01a1f1ab-2c3d-7e4f-8a9b-0c1d2e3f4a5b/invoice
Authorization: Bearer <JWT>
```

Response: `200`, an HTML document (`<!DOCTYPE html>…<title>Invoice LP26344005KJEP</title>…`).

### `PUT buyer/transactions/{id}/receive`

App method: `TransactionApi.receive`.

"Pesanan Diterima" on Pesanan Saya and Detail Transaksi, shown while the order is shipped and not yet confirmed (`status` and `sub_status` both 4). The dialog has an optional complaint field; OK sends it trimmed as `complaint`. The buyer confirms once ([laukpauk-mobile#88](https://github.com/roysitumorang/laukpauk-mobile/pull/88)):

| `complaint` | Result | App |
|---|---|---|
| empty | `sub_status` 5 (received), `received_at` set; completed automatically as usual | "Berhasil menanda pesanan sebagai SUDAH DITERIMA !" |
| text | `sub_status` 6 (complained), `received_at` and `complaint` set; not completed automatically. The seller calls the buyer, then completes or cancels the order | "Komplain terkirim. Penjual akan menghubungi Anda." |

`404 transaction not found` for an order that isn't shipped or was already confirmed. Detail Transaksi shows the complaint as "Komplain Anda".

Request:

```http
PUT buyer/transactions/{id}/receive
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "complaint": "Tahunya hancur"
}
```

Response (`BuyerTransactionResponses.One`): the transaction, as `GET buyer/transactions/{id}`, with `"sub_status": 6`, `"received_at"` and `"complaint": "Tahunya hancur"`; `message` is "complaint sent successfully" (or "transaction received successfully" without a complaint).

## UserApi

### `GET buyer/users/me`

App method: `UserApi.me`.

The signed-in buyer, used by the Akun dashboard, Profil Saya, Kode Referal, the home wallet card (wallet and points), checkout (name, phone, address, wallet and points in one request) and the auth screens (phone number). The app reads `name`, `username`, `address`, `mobile_phone`, `mobile_phone_confirmed_at`, `photo_url`, `referral_code`, `created_at` (shown as "24 November 2026"), `wallet` (the dompet balance), `points` (the buyer's points) and `unread_notifications` (the bell badge: notifications sent to the buyer and not read yet); null is shown as 0. Replaces `User/getDetailUser`, `User/getTotalDompet` and `Point/getPoint`.

Request:

```http
GET buyer/users/me
Authorization: Bearer <JWT>
```

Response (`AccountResponses.Me`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "role": "buyer",
    "name": "Budi",
    "mobile_phone_confirmed_at": "2026-11-21T16:30:00+07:00",
    "mobile_phone": "+6281234567890",
    "username": "budi",
    "password_changed_at": null,
    "sign_in_count": 3,
    "current_sign_in_at": "2026-11-24T09:00:00+07:00",
    "last_sign_in_at": "2026-11-23T20:00:00+07:00",
    "current_sign_in_ip": "string",
    "last_sign_in_ip": "string",
    "failed_attempts": 0,
    "locked_at": null,
    "photo": "buyer-default.png",
    "photo_url": "https://sadia.id/images/buyer-default.png",
    "user_level": "string",
    "referral_code": "BUDI01",
    "referrer_id": null,
    "points": 10,
    "wallet": 25000,
    "unread_notifications": 2,
    "created_at": "2026-11-19T10:00:00+07:00"
  },
  "app": "laukpauk"
}
```

### `GET buyer/wallets`

App method: `UserApi.wallets`.

Histori Dompet: the signed-in buyer's wallet history, newest first. Every change to the wallet writes a signed row, so the rows add up to the `wallet` of `GET buyer/users/me`. The tabs are "Semua" (no filter), "Potongan Transaksi" (`wallet_transfer_type=0`) and "Pengembalian" (`wallet_transfer_type=1&wallet_transfer_type=2&wallet_transfer_type=4`). `wallet_transfer_type` can be repeated:

| Value | Type | Label in the app | Amount |
|---|---|---|---|
| 0 | payment: wallet spent on a transaction | Potongan Transaksi | negative |
| 1 | cancellation refund: a cancelled transaction's `payment_amount` when it was paid, plus the wallet it spent | Pengembalian Dana | positive |
| 2 | revision refund: a completed transaction's `revision_refund` | Pengembalian Revisi | positive |
| 3 | payout to the buyer's bank | Penarikan | negative |
| 4 | a rejected payout given back | Penarikan Ditolak | positive |

Another value answers `400 wallet_transfer_type: not found`. Query: `limit` (the app sends 100). The page is in the backend's `data` envelope, like `GET buyer/points`. The app requests `data.links.next` until it is null, and shows each row's type, `description`, `created_at` and `amount`. A `"jenisDompet": "potongantransaksi"` route argument opens the Potongan Transaksi tab ([laukpauk-mobile#89](https://github.com/roysitumorang/laukpauk-mobile/pull/89)). Cursor paging: `data.links.next` repeats the request with `before_id` set to the page's last `id` and is null on the last page, so a row added while the buyer scrolls never shifts the next page; an invalid `before_id` answers `422 before_id: is invalid`.

Request:

```http
GET buyer/wallets?limit=100&wallet_transfer_type=0
Authorization: Bearer <JWT>
```

Response (`BuyerWallet.Envelope`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "current": "https://sadia.id/v1/buyer/wallets?limit=100",
      "next": null
    },
    "limit": 100,
    "rows": [
      {
        "id": "string",
        "user_id": "string",
        "wallet_transfer_type": 1,
        "transaction_id": "string",
        "transaction_reference_number": "LP26334201ABCD",
        "amount": 50000,
        "description": "Pengembalian dana transaksi LP26334201ABCD yang dibatalkan",
        "created_at": "2026-12-10T09:00:00+07:00"
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/wallets`

App method: `UserApi.walletsPage`.

The next page, requested as is while `data.links.next` isn't empty. Same response as `GET buyer/wallets`.

### `POST buyer/payouts`

App method: `UserApi.requestPayout`.

"Tarik Dana" on Histori Dompet: moves wallet money to the buyer's bank account. The form asks for the amount (with "Minimal Rp …" from `minimum_payout_amount` of `GET buyer/setting`), `bank_name`, `bank_account_number` (digits; spaces are removed), `bank_account_holder` and an optional `note`, typed in for each payout. The amount leaves the wallet at once: it shows in `GET buyer/wallets` as `wallet_transfer_type` 3 (Penarikan). The seller transfers it and approves it with the bank's reference, or rejects it, which gives the amount back (`wallet_transfer_type` 4) ([laukpauk-mobile#90](https://github.com/roysitumorang/laukpauk-mobile/pull/90)).

| Answer | When | App |
|---|---|---|
| `201 payout requested successfully` with the payout in `data` | accepted | "Permintaan penarikan terkirim. Penjual akan mentransfer ke rekening Anda." |
| `422 amount: is less than the minimum of <minimum_payout_amount>` | too little | shown on the amount field |
| `422 amount: exceeds the wallet` | more than the wallet | "Melebihi saldo dompet" on the amount field |
| `422 payout: a pending one exists` | another payout waits for the seller (the button is also disabled then) | "Masih ada penarikan yang sedang diproses." |
| `400` | a missing field or a non-digit account number | (the app checks these first) |

Request:

```http
POST buyer/payouts
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "amount": 60000,
  "bank_name": "BCA",
  "bank_account_number": "1234567890",
  "bank_account_holder": "Budi Santoso",
  "note": ""
}
```

Response (`BuyerPayout.One`):

```json
{
  "status_code": 201,
  "status": "Created",
  "message": "payout requested successfully",
  "data": {
    "id": "string",
    "user_id": "string",
    "buyer_name": "Budi Santoso",
    "buyer_mobile_phone": "+6281234567890",
    "status": 0,
    "amount": 60000,
    "bank_name": "BCA",
    "bank_account_number": "1234567890",
    "bank_account_holder": "Budi Santoso",
    "note": null,
    "reviewed_by": null,
    "reviewed_at": null,
    "transfer_reference": null,
    "rejection_reason": null,
    "created_at": "2026-12-10T09:00:00+07:00",
    "updated_at": "2026-12-10T09:00:00+07:00"
  }
}
```

### `GET buyer/payouts`

App method: `UserApi.payouts`.

The card above Histori Dompet's history shows the latest payout (`limit=1`, newest first). It reads `status` (0 waiting for the seller, 1 transferred with `transfer_reference`, 2 rejected with `rejection_reason`), `amount`, `bank_name` and `bank_account_number`. `status` filters the list when given. The page is in the backend's `data` envelope, like `GET buyer/wallets`, with the payouts as in `POST buyer/payouts`.

Request:

```http
GET buyer/payouts?limit=1
Authorization: Bearer <JWT>
```

### `GET buyer/points`

App method: `UserApi.points`.

The Poin screen: the signed-in buyer's points history, newest first, in tabs "Semua" (no filter), "Referral" (`point_type=0`) and "Belanja" (`point_type=1`). Query: `limit` (the app sends 100) and `point_type`: 0 referral (a referral code's points, the owner's or the user's), 1 shopping (the points of a period), 2 spent on a transaction (a negative amount, recorded when the transaction is created), 3 given back when that transaction is cancelled (shown under "Semua"). Another `point_type` answers `400 point_type: not found`. The page is in the backend's `data` envelope: `links` (`current`, `next`), `limit` and `rows`. The app requests `data.links.next` until it is null and shows each row's `description` and `amount` ([laukpauk-mobile#83](https://github.com/roysitumorang/laukpauk-mobile/pull/83)). Cursor paging: `data.links.next` repeats the request with `before_id` set to the page's last `id` and is null on the last page, so a row added while the buyer scrolls never shifts the next page; an invalid `before_id` answers `422 before_id: is invalid`.

Request:

```http
GET buyer/points?limit=100&point_type=0
Authorization: Bearer <JWT>
```

Response (`BuyerPoint.Envelope`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "links": {
      "current": "https://sadia.id/v1/buyer/points?limit=100&point_type=0",
      "next": null
    },
    "limit": 100,
    "rows": [
      {
        "id": "01a1f1aa-c6a0-7c2e-9d11-5b0e3f1c2a7d",
        "record_status": 0,
        "point_type": 0,
        "user_id": "01a1f1a9-4f55-70b9-b339-24501657e0cc",
        "amount": 7500,
        "transaction_id": "01a1f1aa-c5ff-73dc-9618-01b224bed65f",
        "transaction_reference_number": "LP26343001ABC1",
        "description": "Poin referal transaksi LP26343001ABC1",
        "created_at": "2026-12-09T17:30:00+07:00"
      }
    ]
  }
}
```

### `GET` `data.links.next` of `buyer/points`

App method: `UserApi.pointsPage`.

The next page of the points history: the app requests the full URL in `data.links.next` as is, until it is empty. Same response as `GET buyer/points`.

Request:

```http
GET https://sadia.id/v1/buyer/points?limit=100&page=2
Authorization: Bearer <JWT>
```

### `POST buyer/photos/users`

App method: `UserApi.uploadPhoto`.

A new profile photo, uploaded when "Simpan foto" is tapped on Profil Saya, before `PUT buyer/users/me` saves it. The body is the picked JPG, PNG or WEBP file's raw bytes; it is stored as WEBP and is the buyer's from the start. Answers `201` with the photo in `data`; the app reads its `filename`. `400 photo: invalid JPG/PNG/WEBP file` for anything else ([laukpauk-mobile#84](https://github.com/roysitumorang/laukpauk-mobile/pull/84)).

Request:

```http
POST buyer/photos/users
Authorization: Bearer <JWT>
Content-Type: application/octet-stream

<the image bytes>
```

Response:

```json
{
  "status_code": 201,
  "status": "Created",
  "message": "photo created successfully",
  "data": {
    "id": "01a1f1aa-c6a0-7c2e-9d11-5b0e3f1c2a7d",
    "filename": "5b0e3f1c-2a7d-4c2e-9d11-01a1f1aac6a0.webp",
    "mimetype": "image/webp",
    "table_name": "users",
    "table_id": "01a1d0c2-7b3e-7f10-8a2b-3c4d5e6f7a8b"
  }
}
```

### `PUT buyer/users/me`

App method: `UserApi.updateMe`.

Profil Saya: "Simpan Perubahan Data Anda" sends `name` and `username` (the photo stays); "Simpan foto" sends them with the `photo` filename `POST buyer/photos/users` answered. An empty or missing `photo` keeps the current one, and the replaced photo is deleted. Answers `200` with the updated user in `data` (as `GET buyer/users/me`, `photo` a full URL; send the filename, never the URL); `422 username: already exists`, shown as "Username itu sudah dipakai akun lain.", `422 photo: not found` for a photo the buyer didn't upload, `400` for a missing name or username, or a username with spaces or `@`.

Request:

```http
PUT buyer/users/me
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "name": "Budi Santoso",
  "username": "budi",
  "photo": "5b0e3f1c-2a7d-4c2e-9d11-01a1f1aac6a0.webp"
}
```

## VoucherApi

### `GET buyer/vouchers`

App method: `VoucherApi.buyerVouchers`.

Used in three places:

- "Voucher Saya" (from the home page): without `purchase`, all the buyer's active vouchers.
- The voucher count on the home page wallet card and the account dashboard: the length of `data` with `purchase` = the cart grand total (the total of `GET buyer/cart`); `404` counts as 0.
- The "Voucher Kamu" sheet at checkout, described below.

At checkout, `purchase` is the cart grand total (the shopping total of `GET buyer/cart`); the backend lists the buyer's active vouchers whose `minimum_purchase` is at most `purchase`. The vouchers are in `data` (`404` shows the empty state). Each row shows `name`, `photo`, the type ("ongkir" for `voucher_type` 0, "belanja" for 1), `discount` and `minimum_purchase`, and "Tidak berlaku untuk N produk" when `excluded_products_count` is above 0. Dates and times are left to the backend. `voucher_type` 0 reduces the delivery cost, any other type the shopping cost, by `discount` up to that cost. Points and a voucher exclude each other, and the picker shows only when `voucher_enabled` of `GET buyer/setting` is true.

A voucher may exclude products, with all their variants (`excluded_product_ids`; `[]` when it excludes none). The cart items of those products count toward neither `minimum_purchase` nor the discount: the app checks the voucher against the other items' total, and a shopping cost voucher takes at most that total. Choosing a voucher whose eligible items don't reach `minimum_purchase` shows "Voucher Tidak Dapat Digunakan": "Produk di keranjangmu tidak termasuk voucher ini." when none of them count, otherwise the minimum "dari produk yang termasuk voucher ini". Under the used voucher, "N produk di keranjang tidak termasuk voucher ini". The backend checks the same when the order is placed (`POST buyer/transactions`): `422 voucher_id: no eligible products` or `422 voucher_id: minimum purchase not reached`, and marks each item's `excluded_from_voucher`.

Request:

```http
GET buyer/vouchers?purchase=<cartGrandTotal>
Authorization: Bearer <JWT>
```

Response (`CheckoutResponses.VoucherList`):

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": [
    {
      "id": "string",
      "record_status": 1,
      "voucher_type": 0,
      "voucher_type_name": "delivery cost",
      "target_audience": 0,
      "target_audience_name": "all buyers",
      "code": "ONGKIRHEMAT",
      "deleted_code": null,
      "photo": "...",
      "photo_url": "https://sadia.id/...",
      "name": "Gratis Ongkir",
      "discount": 10000,
      "minimum_purchase": 50000,
      "quota_per_buyer": 1,
      "effective_start_time": "0001-01-01T00:00:00Z",
      "effective_end_time": "0001-01-01T23:59:59Z",
      "effective_start_date": "2026-11-01T00:00:00Z",
      "effective_end_date": "2026-11-30T00:00:00Z",
      "description": "string",
      "created_by": "string",
      "created_at": "2026-11-01T00:00:00Z",
      "updated_by": "string",
      "updated_at": "2026-11-01T00:00:00Z",
      "deleted_by": null,
      "deleted_at": null,
      "deletion_reason": null,
      "excluded_products_count": 1,
      "excluded_product_ids": ["string"]
    }
  ]
}
```

### `GET buyer/vouchers/{id}`

App method: `VoucherApi.buyerVoucher`.

"Detail Voucher" (opened from "Voucher Saya" or a push notification): one of the buyer's active vouchers. It shows `name`, `photo`, the type, `discount`, `code`, `minimum_purchase`, `quota_per_buyer` as the maximum use, the effective dates and times with their zone (e.g. "pukul 08:00 - 17:00 WIB" for +07:00), `description`, and under "Tidak Berlaku untuk Produk" the `product_name` of each of `excluded_products` (hidden when there are none). `404` shows "Detail Voucher Tidak Ditemukan".

Request:

```http
GET buyer/vouchers/{id}
Authorization: Bearer <JWT>
```

Response (`VoucherResponses.BuyerVoucher`): one voucher, the same attributes as a row of `GET buyer/vouchers`, plus `excluded_products` (`product_id`, `product_name`, `product_photo`, `product_photo_url`, `product_record_status`; `[]` when none), in `data`.

```json
{
  "status_code": 200,
  "status": "OK",
  "message": "",
  "data": {
    "id": "string",
    "voucher_type": 0,
    "voucher_type_name": "delivery cost",
    "code": "ONGKIRHEMAT",
    "photo": "string",
    "photo_url": "string",
    "name": "Gratis Ongkir",
    "discount": 10000,
    "minimum_purchase": 50000,
    "quota_per_buyer": 1,
    "effective_start_time": "0001-01-01T08:00:00+07:00",
    "effective_end_time": "0001-01-01T17:00:00+07:00",
    "effective_start_date": "2026-11-01T00:00:00+07:00",
    "effective_end_date": "2026-11-30T00:00:00+07:00",
    "description": "string",
    "excluded_products_count": 1,
    "excluded_product_ids": ["string"],
    "excluded_products": [
      {
        "product_id": "string",
        "product_name": "Beras 5 kg",
        "product_photo": "beras.webp",
        "product_photo_url": "https://sadia.id/images/beras.webp",
        "product_record_status": 0
      }
    ]
  }
}
```
