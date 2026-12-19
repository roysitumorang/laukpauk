import { api, setUnauthorizedHandler, setUnconfirmedHandler } from './api.js';
import { clearSession, getSession, isSignedIn, updateUser } from './auth.js';
import { currentPath, fallback, guard, navigate, route, start } from './router.js';
import { $, $$, html, mount, toast } from './ui.js';
import { renderLogin } from './pages/login.js';
import { renderDashboard } from './pages/dashboard.js';
import { renderTransactions, renderTransaction } from './pages/transactions.js';
import { renderProducts, renderProduct } from './pages/products.js';
import { renderCategories } from './pages/categories.js';
import { renderSettings } from './pages/settings.js';
import { renderBanners } from './pages/banners.js';
import { renderContentDetail } from './pages/content-detail.js';
import { renderContents } from './pages/contents.js';
import { renderVouchers } from './pages/vouchers.js';
import { renderGifts } from './pages/gifts.js';
import { renderPromotions } from './pages/promotions.js';
import { renderPromotionDetail } from './pages/promotion-detail.js';
import { renderPointEarningCaps, renderPointSpendingCaps } from './pages/points.js';
import { renderDeliveryPlans } from './pages/delivery-plans.js';
import { renderRecipes } from './pages/recipes.js';
import { renderRecipeDetail } from './pages/recipe-detail.js';
import { renderNotifications } from './pages/notifications.js';
import { renderInbox } from './pages/inbox.js';
import { setBadge, watchBadge } from './badge.js';
import { startEvents, stopEvents } from './events.js';
import { renderBuyerPoints } from './pages/buyer-points.js';
import { renderSearchMisses, renderSearchSynonyms } from './pages/search.js';
import { renderPayouts } from './pages/payouts.js';
import { ownPasswordForm, ownProfileForm, renderUsers } from './pages/users.js';
import { renderPasswordReset } from './pages/password-reset.js';
import { renderMobilePhone } from './pages/mobile-phone.js';
import { renderUnlock } from './pages/unlock.js';
import { forgetPush, startPush, stopPush } from './push.js';

const PUBLIC_ROUTES = new Set(['/login', '/unlock', '/password_reset']);
let pushStarted = false;

function showChrome(signedIn) {
  $('#topbar').classList.toggle('d-none', !signedIn);
  if (!signedIn) return;
  const user = getSession()?.user;
  $('#currentUser span').textContent = user?.name || user?.username || '';
  const section = currentPath().split('/')[1] || '';
  for (const link of $$('[data-nav]')) {
    const active = link.dataset.nav.split(' ').includes(section);
    link.classList.toggle('active', active);
    if (active) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  }
  for (const open of $$('#mainNav .dropdown-menu.show')) bootstrap.Dropdown.getOrCreateInstance(open.previousElementSibling).hide();
  // collapse the mobile menu after navigating
  const menu = $('#mainNav');
  if (menu.classList.contains('show')) bootstrap.Collapse.getOrCreateInstance(menu).hide();
}

function redirectToLogin() {
  const from = currentPath();
  navigate(from && !PUBLIC_ROUTES.has(from) && from !== '/' ? `/login?next=${encodeURIComponent(from)}` : '/login', { replace: true });
}

guard((path) => {
  const signedIn = isSignedIn();
  if (!signedIn && !PUBLIC_ROUTES.has(path)) {
    showChrome(false);
    redirectToLogin();
    return false;
  }
  if (signedIn && (path === '/login' || path === '/unlock' || path === '/password_reset' || path === '/')) {
    navigate('/dashboard', { replace: true });
    return false;
  }
  // a new account, or a number the owner changed, is confirmed before anything else
  if (signedIn && path !== '/mobile_phone' && !getSession()?.user?.mobile_phone_confirmed_at) {
    navigate(`/mobile_phone?next=${encodeURIComponent(path)}`, { replace: true });
    return false;
  }
  showChrome(signedIn);
  if (signedIn && !pushStarted) {
    pushStarted = true;
    startPush();
    watchBadge();
    startEvents();
  }
  document.getElementById('app').focus({ preventScroll: true });
  return true;
});

route('/login', renderLogin);
route('/unlock', renderUnlock);
route('/password_reset', renderPasswordReset);
route('/dashboard', renderDashboard);
route('/transactions', renderTransactions);
route('/transactions/:id', renderTransaction);
route('/products', renderProducts);
route('/products/:id', renderProduct);
route('/categories', renderCategories);
route('/settings', renderSettings);
route('/banners', renderBanners);
route('/contents', renderContents);
route('/contents/:id', renderContentDetail);
route('/vouchers', renderVouchers);
route('/gifts', renderGifts);
route('/promotions', renderPromotions);
route('/promotions/:id', renderPromotionDetail);
route('/point-earning-caps', renderPointEarningCaps);
route('/point-spending-caps', renderPointSpendingCaps);
route('/delivery-plans', renderDeliveryPlans);
route('/recipes', renderRecipes);
route('/recipes/:id', renderRecipeDetail);
route('/notifications', renderNotifications);
route('/inbox', renderInbox);
route('/buyer-points', renderBuyerPoints);
route('/search-synonyms', renderSearchSynonyms);
route('/search-misses', renderSearchMisses);
route('/payouts', renderPayouts);
route('/users', renderUsers);
route('/mobile_phone', renderMobilePhone);
fallback(() => mount(html`<div class="text-center py-5"><h1 class="h4">Halaman tidak ditemukan</h1>
  <a class="btn btn-success mt-2" href="#/transactions">Ke daftar transaksi</a></div>`));

// the backend refused the session: cleared like a sign-out, then Login (back to this page after signing in)
setUnauthorizedHandler(() => {
  const onLogin = PUBLIC_ROUTES.has(currentPath());
  if (!onLogin) forgetPush();
  clearSession();
  setBadge(0);
  stopEvents();
  pushStarted = false;
  if (onLogin) return;
  showChrome(false);
  redirectToLogin();
  toast('Sesi Anda sudah berakhir. Silakan masuk lagi.', 'warning');
});
// the session's user may predate the owner changing the number: refresh it, and the guard takes over
setUnconfirmedHandler(async () => {
  const me = await api.get('/v1/seller/users/me').catch(() => null);
  if (me) updateUser(me);
  const from = currentPath();
  if (from !== '/mobile_phone') navigate(`/mobile_phone?next=${encodeURIComponent(from)}`, { replace: true });
});

$('#editProfile').addEventListener('click', async () => {
  const saved = await ownProfileForm();
  if (!saved) return;
  updateUser(saved);
  $('#currentUser span').textContent = saved.name || saved.username || '';
  toast('Profil disimpan.');
});

$('#changePassword').addEventListener('click', async () => {
  if (!(await ownPasswordForm())) return;
  clearSession();
  setBadge(0);
  stopEvents();
  pushStarted = false;
  navigate('/login');
  toast('Kata sandi Anda diganti. Silakan masuk lagi dengan kata sandi baru.');
});

$('#signOut').addEventListener('click', async () => {
  await Promise.race([
    stopPush().then(() => api.del('/v1/seller/users/sign_out')).catch(() => {}),
    new Promise((resolve) => setTimeout(resolve, 3000)),
  ]);
  clearSession();
  setBadge(0);
  stopEvents();
  pushStarted = false;
  navigate('/login');
});

start();

// A photo that fails to load (missing file, blocked) becomes the same placeholder as no photo.
document.addEventListener('error', (event) => {
  const img = event.target;
  if (!(img instanceof HTMLImageElement) || !img.classList.contains('thumb')) return;
  const placeholder = document.createElement('div');
  placeholder.className = `${img.className} d-flex align-items-center justify-content-center text-secondary`;
  placeholder.title = img.alt;
  placeholder.innerHTML = '<i class="fa-regular fa-image"></i>';
  img.replaceWith(placeholder);
}, true);
