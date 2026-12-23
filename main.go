// @title			Laukpauk API
// @version		1.0
// @description	The backend of Laukpauk, a fresh-groceries shop: the buyers' Android app and the seller web app use it.
// @description	**Words used throughout**
// @description	- **Buyer**: a customer using the Android app. **Seller**: the shop's staff using the seller web app; an **owner** is a seller who also manages the other seller accounts.
// @description	- **Order** and **transaction** mean the same thing: what a buyer checks out. Its `reference_number` (starting with `LP`) is what people quote.
// @description	- **Product** and **variant**: a product (e.g. "Ayam Potong") is sold in one or more variants, each with its own `stock_unit` (e.g. "1 kg") and price. Carts and orders hold variants.
// @description	- **Ready stock**: a product a buyer can order now. Out-of-stock products are hidden from buyers.
// @description	- **Payment channel** and **gateway**: a channel is how the buyer pays (QRIS, a bank's virtual account, an e-wallet); the gateway (Xendit, Kasera or DOKU, chosen by the server) runs the payment and tells the backend through a webhook when it is paid.
// @description	- **Code** (OTP): instead of receiving an SMS, the user *sends* a 6-digit code from their own WhatsApp (or Telegram, in testing) to the shop's number. The app shows the code with a link that opens the chat, then polls (or listens on `GET /v1/events/codes/{challenge}`) until the backend got it.
// @description	- **Points** and **wallet**: points are earned by referrals and shopping and spent at checkout; the wallet holds refunds in rupiah, spent at checkout or paid out to a bank (**payout**).
// @description	- **Record status**: soft deletion. Deleted rows keep `record_status` 1 and disappear from lists.
// @description
// @description	**Requests**
// @description	- JSON in, JSON out. Passwords are sent **base64-encoded** (`"password": "cmFoYXNpYTEyMw=="` for `rahasia123`).
// @description	- Sign in with `POST /v1/buyer/users/sign_in` or `POST /v1/seller/users/sign_in`, then send `Authorization: Bearer <id_token>` (click **Authorize** above). The token belongs to one role: a buyer token gets 401 on seller routes.
// @description	- The Android app sends `X-Version-Code` (its build number) and `X-Request-Id` (a random UUID, echoed in the response and the logs).
// @description	- Every response has the same envelope (`helper.Response`): `status_code`, `status`, `message` (the reason on errors, e.g. `name: is required`), `data`, `request_id`, `latency`.
// @description	- Times are RFC 3339 strings in UTC. Money is whole rupiah (integers).
// @description	- Lists page in one of three ways, each giving the next page's full URL so clients never build it:
// @description	- `page` and `limit` (seller lists): `data.info` has `total` and `pages`, `data.links.next` the next page.
// @description	- `before_id` (buyer histories: notifications, wallet, points, payouts): `data.links.next` until it is null.
// @description	- `next_row_no` (buyer products): `data.next` until it is null.
// @description	- `limit` is 1–100, 10 when missing; anything else answers 400.
// @description	- 401: no token, an expired or signed-out one, or one of the other role. 422: the request breaks a rule (`message` says which), or the server couldn't finish it.
// @description
// @description				**More**: [ENDPOINTS.md](https://github.com/roysitumorang/laukpauk/blob/dev/ENDPOINTS.md) maps the Android app's screens to these endpoints; [BUYER_FLOW.md](https://github.com/roysitumorang/laukpauk-mobile/blob/dev/docs/BUYER_FLOW.md) walks through the buyer's journey.
//
// @contact.name				Roy Situmorang
// @contact.email				roy.situmorang@gmail.com
//
// @BasePath					/
// @schemes					https http
// @accept						json
// @produce					json
//
// @tag.name					Auth
// @tag.description			Sign up, sign in, codes sent from WhatsApp, unlocking and password reset (buyers and sellers).
// @tag.name					Account
// @tag.description			The signed-in user's own profile, password, mobile phone, sign-out and account deletion.
// @tag.name					Addresses
// @tag.description			A buyer's delivery addresses, and the address search and pin-on-map helpers.
// @tag.name					Products
// @tag.description			The catalogue as buyers see it: lists, search, detail, and personal lists (recently viewed, buy again, for you).
// @tag.name					Categories
// @tag.description			Product categories as buyers see them.
// @tag.name					Search
// @tag.description			A buyer's search history.
// @tag.name					Cart
// @tag.description			The buyer's cart.
// @tag.name					Checkout
// @tag.description			What checkout needs: payment channels, delivery schedule, vouchers, promotion codes, gifts and point caps.
// @tag.name					Orders
// @tag.description			A buyer's orders: create (checkout), list, detail, cancel, receive and invoice.
// @tag.name					Promotions
// @tag.description			Running product promotions (the Promo tab) and promotion codes.
// @tag.name					Vouchers
// @tag.description			Vouchers a buyer can use.
// @tag.name					Wallet
// @tag.description			A buyer's wallet history and payouts to a bank.
// @tag.name					Points
// @tag.description			A buyer's points history.
// @tag.name					Notifications
// @tag.description			Notifications (the inbox) and the devices that get push messages.
// @tag.name					Content
// @tag.description			The home and search screens' banners and sections, and recipes.
// @tag.name					Settings
// @tag.description			The shop settings both apps read.
// @tag.name					Photos
// @tag.description			Photo upload: upload first, then save the returned filename on the record.
// @tag.name					Events
// @tag.description			Live updates over Server-Sent Events: order changes and code confirmations.
// @tag.name					Seller: Dashboard
// @tag.description			The shop's numbers for a period.
// @tag.name					Seller: Orders
// @tag.description			Process, ship, complete or cancel orders.
// @tag.name					Seller: Products
// @tag.description			Products and their variants.
// @tag.name					Seller: Categories
// @tag.description			Product categories.
// @tag.name					Seller: Promotions
// @tag.description			Product promotions and promotion codes.
// @tag.name					Seller: Vouchers
// @tag.description			Vouchers.
// @tag.name					Seller: Gifts
// @tag.description			Gifts given with orders above a minimum purchase.
// @tag.name					Seller: Points
// @tag.description			Point rules (earning and spending caps) and buyers' points history.
// @tag.name					Seller: Payouts
// @tag.description			Buyers' payout requests: approve after transferring, or reject.
// @tag.name					Seller: Users
// @tag.description			Buyer and seller accounts.
// @tag.name					Seller: Notifications
// @tag.description			Notifications to buyers (draft, then send) and the seller's own inbox.
// @tag.name					Seller: Content
// @tag.description			Banners, the home and search screens' sections, and recipes.
// @tag.name					Seller: Search
// @tag.description			Searches that found nothing, and synonyms that fix them.
// @tag.name					Seller: Delivery
// @tag.description			Delivery plans: when orders are delivered.
// @tag.name					Seller: Settings
// @tag.description			Shop settings.
// @tag.name					Webhooks
// @tag.description			Called by payment gateways, WhatsApp (Meta) and Telegram, never by the apps.
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				"Bearer <id_token>" from sign_in
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/roysitumorang/laukpauk/cli"
	"github.com/roysitumorang/laukpauk/helper"
)

func main() {
	ctx := context.Background()
	if err := cli.Run(ctx, os.Args); err != nil {
		helper.Capture(ctx, slog.LevelError, err, "Main", "ErrRun")
		// a failed command or startup check exits non-zero, so systemd, cron and scripts see the failure
		os.Exit(1)
	}
}
