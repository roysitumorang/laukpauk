// The signed-in seller's own notifications (paid orders, cancellation requests, receipts, complaints, auto-completed
// orders), newest first. Opening one marks it read and goes to its link (an order's page); "Tandai semua dibaca"
// marks them all read. The bell badge follows.
import { api } from '../api.js';
import { refreshBadge } from '../badge.js';
import { reloadOnEvents } from '../events.js';
import { dateTime } from '../format.js';
import { currentQuery, navigate, setQuery } from '../router.js';
import { html, loading, mount, onPageClick, pageError, pagination, runAction } from '../ui.js';

const PATH = '/v1/seller/notifications';

export async function renderInbox(_params, _query, isCurrent) {
  // a new notification shows at once (isCurrent: the router's, while this showing lasts)
  if (typeof isCurrent === 'function') reloadOnEvents(isCurrent, () => renderInbox(_params, currentQuery(), isCurrent));
  const query = currentQuery();
  const unreadOnly = query.get('unread') === 'true';
  const page = Number(query.get('page')) || 1;
  mount(loading());
  let data;
  try {
    data = await api.list(PATH, { page, limit: 25, ...(unreadOnly ? { unread: 'true' } : {}) });
  } catch (error) {
    mount(pageError(error, renderInbox));
    return;
  }
  const rows = data?.rows ?? [];
  const anyUnread = rows.some((n) => !n.read_at);
  mount(html`<div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
      <h1 class="h4 mb-0"><i class="fa-solid fa-bell me-2"></i>Notifikasi Saya</h1>
      ${anyUnread ? html`<button class="btn btn-sm btn-outline-success" id="readAll" type="button"><i class="fa-solid fa-check-double me-1"></i>Tandai semua dibaca</button>` : ''}
    </div>
    <ul class="nav nav-tabs mb-3">
      <li class="nav-item"><a class="nav-link ${unreadOnly ? '' : 'active'}" href="#/inbox">Semua</a></li>
      <li class="nav-item"><a class="nav-link ${unreadOnly ? 'active' : ''}" href="#/inbox?unread=true">Belum dibaca</a></li>
    </ul>
    ${rows.length ? html`<div class="list-group mb-3" id="inbox">${rows.map((n) => html`
      <button type="button" class="list-group-item list-group-item-action ${n.read_at ? '' : 'list-group-item-success'}" data-id="${n.id}">
        <div class="d-flex justify-content-between gap-2">
          <span class="${n.read_at ? '' : 'fw-semibold'}">${n.subject}</span>
          <small class="text-secondary text-nowrap">${dateTime(n.created_at)}</small>
        </div>
        ${n.body ? html`<div class="small text-secondary">${n.body}</div>` : ''}
      </button>`)}</div>` : html`<p class="text-secondary">${unreadOnly ? 'Tidak ada notifikasi yang belum dibaca.' : 'Belum ada notifikasi.'}</p>`}
    <div id="pager">${pagination(data?.info)}</div>`);

  document.getElementById('inbox')?.addEventListener('click', async (event) => {
    const item = event.target.closest('[data-id]');
    if (!item) return;
    const n = rows.find((r) => r.id === item.dataset.id);
    if (!n) return;
    if (!n.read_at) {
      await api.post(`${PATH}/${n.id}/read`).catch(() => {});
      refreshBadge();
    }
    const link = n.params?.link;
    if (link?.startsWith('/')) navigate(link);
    else renderInbox();
  });
  document.getElementById('readAll')?.addEventListener('click', (event) =>
    runAction(event.currentTarget, async () => {
      await api.put(`${PATH}/read`);
      refreshBadge();
      renderInbox();
    }, 'Semua notifikasi ditandai dibaca.'));
  onPageClick(document.getElementById('pager'), (n) => setQuery({ page: n }));
}
