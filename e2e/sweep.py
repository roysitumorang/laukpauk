"""Calls every GET route (e2e/routes.txt) once as a seeded buyer and as the seller, with ids of seeded rows and the
list filters the apps use, so auto_explain logs each query's plan on year-one data. Prints one line per call."""
import base64, json, os, subprocess, sys, urllib.error, urllib.request

BASE = 'http://localhost:19000'
DB = os.environ['DB_WRITE_URL']


def sql(query):
    return subprocess.run(['psql', DB, '-Atc', query], capture_output=True, text=True, check=True).stdout.strip()


def call(method, path, token=None, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header('Content-Type', 'application/json')
    req.add_header('X-Version-Code', '999')
    if token:
        req.add_header('Authorization', 'Bearer ' + token)
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, resp.read()
    except urllib.error.HTTPError as e:
        return e.code, e.read()
    except Exception as e:  # timeouts, event streams
        return 0, str(e).encode()


# a known password: a buyer signed up here, whose password hash goes to a seeded buyer and the seller
password = base64.b64encode(b'rahasia123').decode()
sql("UPDATE setting SET otp_required_for_login = false")
status, body = call('POST', '/users/v1/buyer', body={'name': 'Sapu Bersih', 'username': 'sapubersih',
                                                     'mobile_phone': '085799990001', 'password': password})
print(f'SWEEP: sign up {status} {body[:120]!r}')
sql("UPDATE users SET encrypted_password = (SELECT encrypted_password FROM users WHERE username = 'sapubersih'), "
    "failed_attempts = 0, locked_at = NULL, status = 'active' WHERE username IN ('pembeli1', 'bigben')")
tokens = {}
for role, login in (('buyer', 'pembeli1'), ('seller', 'bigben')):
    status, body = call('POST', f'/users/v1/{role}/sign_in', body={'login': login, 'password': password})
    try:
        tokens[role] = json.loads(body)['data']['id_token']
    except Exception:
        print(f'SWEEP: sign in {role} failed {status} {body[:200]!r}')
buyer = sql("SELECT id FROM users WHERE username = 'pembeli1'")

ids = {
    'banners': "SELECT id FROM banners ORDER BY id DESC LIMIT 1",
    'contents': "SELECT id FROM contents WHERE record_status = 0 ORDER BY id LIMIT 1",
    'delivery_addresses/v1/buyer': f"SELECT id FROM delivery_addresses WHERE user_id = '{buyer}' LIMIT 1",
    'delivery_plans': "SELECT id FROM delivery_plans ORDER BY id LIMIT 1",
    'gifts': "SELECT id FROM gifts ORDER BY id DESC LIMIT 1",
    'notifications/v1/buyer': f"SELECT id FROM notifications WHERE user_id = '{buyer}' ORDER BY id DESC LIMIT 1 OFFSET 20",
    'notifications/v1/seller': "SELECT id FROM notifications WHERE user_id = (SELECT id FROM users WHERE username = 'bigben') "
                               "ORDER BY id DESC LIMIT 1",
    'payouts/v1/buyer': f"SELECT id FROM payouts WHERE user_id = '{buyer}' LIMIT 1",
    'payouts/v1/seller': "SELECT id FROM payouts ORDER BY id DESC LIMIT 1 OFFSET 100",
    'point_earning_caps': "SELECT id FROM point_earning_caps LIMIT 1",
    'point_spending_caps': "SELECT id FROM point_spending_caps LIMIT 1",
    'points': "SELECT id FROM points ORDER BY id DESC LIMIT 1 OFFSET 1000",
    'product_categories': "SELECT id FROM product_categories WHERE record_status = 0 ORDER BY id LIMIT 1",
    'product_variants': "SELECT id FROM product_variants WHERE record_status = 0 ORDER BY id LIMIT 1 OFFSET 500",
    'products': "SELECT id FROM products WHERE record_status = 0 ORDER BY id LIMIT 1 OFFSET 500",
    'promotions': "SELECT id FROM promotions WHERE promotion_type = 1 ORDER BY id LIMIT 1",
    'recipe_guides': "SELECT id FROM recipe_guides ORDER BY id LIMIT 1",
    'recipe_items': "SELECT id FROM recipe_items ORDER BY id LIMIT 1",
    'recipes': "SELECT id FROM recipes WHERE record_status = 0 ORDER BY id LIMIT 1 OFFSET 50",
    'search/v1/seller/synonyms': "SELECT id FROM search_synonyms LIMIT 1",
    'transactions/v1/buyer': f"SELECT id FROM transactions WHERE user_id = '{buyer}' ORDER BY id DESC LIMIT 1",
    'transactions/v1/seller': "SELECT id FROM transactions ORDER BY id DESC LIMIT 1 OFFSET 5000",
    'users/v1/seller': f"SELECT '{buyer}'",
    'vouchers': "SELECT id FROM vouchers WHERE code LIKE 'HEMAT%' ORDER BY id LIMIT 1",
}
skip = ('/events/', '/maps/', '/whatsapp/')
product = sql(ids['products'])
category = sql(ids['product_categories'])
newest_notification = sql(f"SELECT id FROM notifications WHERE user_id = '{buyer}' ORDER BY id DESC LIMIT 1 OFFSET 15")
# list filters the apps send, on top of the bare routes
extras = [
    ('buyer', '/products/v1/buyer?q=bayam'), ('buyer', '/products/v1/buyer?q=ayam%20segar&limit=20'),
    ('buyer', f'/products/v1/buyer?product_category_id={category}'), ('buyer', '/products/v1/buyer?sort_by=lowest_selling_price:asc'),
    ('buyer', '/products/v1/buyer?sort_by=orders_30_days:desc'), ('buyer', '/products/v1/buyer?sort_by=hits:desc'),
    ('buyer', '/products/v1/buyer?next_row_no=41&limit=20'),
    ('buyer', f'/products/v1/buyer/bought_together?product_ids={product}'),
    ('buyer', '/transactions/v1/buyer?status=7'), ('buyer', '/transactions/v1/buyer?page=2'),
    ('buyer', '/notifications/v1/buyer?unread=true'), ('buyer', f'/notifications/v1/buyer?before_id={newest_notification}'),
    ('buyer', '/notifications/v1/buyer?notification_type=transaction'),
    ('buyer', '/wallets/v1/buyer?limit=20'), ('buyer', '/points/v1/buyer?limit=20'),
    ('buyer', '/contents/v1/buyer?screen=0'), ('buyer', '/contents/v1/buyer?screen=1'),
    ('seller', '/transactions/v1/seller?status=1'), ('seller', '/transactions/v1/seller?status=0&page=3'),
    ('seller', '/transactions/v1/seller?q=LP0000150000'), ('seller', '/transactions/v1/seller?page=500'),
    ('seller', '/products/v1/seller?q=bayam'), ('seller', '/products/v1/seller?page=100'),
    ('seller', '/users/v1/seller?role=buyer&q=Pembeli%201234'), ('seller', '/users/v1/seller?role=buyer&page=500'),
    ('seller', '/payouts/v1/seller?status=0'), ('seller', '/points/v1/seller?page=100'),
    ('seller', '/notifications/v1/seller/outbox'), ('seller', '/search/v1/seller/misses?page=50'),
    ('seller', '/statistics/v1/seller/dashboard?period_start=2026-01-01T00:00:00%2B07:00&period_end=2026-12-31T23:59:59%2B07:00'),
    ('seller', '/statistics/v1/seller/dashboard?period_start=2026-12-01T00:00:00%2B07:00&period_end=2026-12-31T23:59:59%2B07:00&interval=day'),
]
calls = []
for line in open(os.path.join(os.path.dirname(__file__), 'routes.txt')):
    method, path = line.split()
    if method != 'GET' or any(s in path for s in skip):
        continue
    role = 'seller' if '/v1/seller' in path else 'buyer'
    if ':id' in path:
        key = next((k for k in ids if path.startswith('/' + k)), None)
        if key is None:
            print(f'SWEEP: no id for {path}')
            continue
        value = sql(ids[key])
        if not value:
            print(f'SWEEP: no row for {path}')
            continue
        path = path.replace(':id', value)
    calls.append((role, path))
calls += extras
slow = 0
import time
for role, path in calls:
    started = time.monotonic()
    status, body = call('GET', path, tokens.get(role))
    took = (time.monotonic() - started) * 1000
    slow += took > 100
    print(f'SWEEP: {status} {took:7.1f} ms {role:6} {path}')
print(f'SWEEP: {len(calls)} calls, {slow} over 100 ms')
