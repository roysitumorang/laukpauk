// Rendering and Bootstrap helpers. html`...` escapes every interpolated value unless it is raw(...) or another html`...`,
// so text from the API can never become markup.
import { ApiError } from './api.js';

class Safe {
  constructor(value) {
    this.value = value;
  }
  toString() {
    return this.value;
  }
}

export const raw = (value) => new Safe(String(value));

const ESCAPES = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };

export function escapeHtml(value) {
  return String(value ?? '').replace(/[&<>"']/g, (c) => ESCAPES[c]);
}

function interpolate(value) {
  if (value instanceof Safe) return value.value;
  if (Array.isArray(value)) return value.map(interpolate).join('');
  if (value === false || value === null || value === undefined) return '';
  return escapeHtml(value);
}

export function html(strings, ...values) {
  let out = strings[0];
  for (let i = 0; i < values.length; i++) out += interpolate(values[i]) + strings[i + 1];
  return new Safe(out);
}

export const $ = (selector, root = document) => root.querySelector(selector);
export const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];

// Replaces the page with new content and returns its root element: event handlers go on that root, so they are
// dropped with the page instead of piling up on #app.
export function mount(content) {
  const page = document.createElement('div');
  page.innerHTML = String(content);
  document.getElementById('app').replaceChildren(page);
  return page;
}

export function loading() {
  mount(html`<div class="text-center text-secondary py-5"><span class="spinner-border" role="status"><span class="visually-hidden">Memuat…</span></span></div>`);
}

export function errorMessage(error) {
  if (error instanceof ApiError) return error.message;
  return 'Terjadi kesalahan. Silakan coba lagi.';
}

export function alertBox(message, variant = 'danger') {
  return html`<div class="alert alert-${raw(variant)} d-flex align-items-start gap-2" role="alert">
    <i class="fa-solid ${raw(variant === 'danger' ? 'fa-circle-exclamation' : 'fa-circle-info')} mt-1"></i><div>${message}</div></div>`;
}

export function pageError(error, retry) {
  mount(html`${alertBox(errorMessage(error))}
    <button class="btn btn-outline-secondary" id="retry" type="button"><i class="fa-solid fa-rotate-right me-1"></i>Coba lagi</button>`);
  $('#retry').addEventListener('click', retry);
}

export function toast(message, variant = 'success') {
  const container = document.getElementById('toasts');
  const wrapper = document.createElement('div');
  wrapper.innerHTML = String(html`<div class="toast align-items-center text-bg-${raw(variant)} border-0" role="status" aria-live="polite" aria-atomic="true">
    <div class="d-flex"><div class="toast-body">${message}</div>
    <button type="button" class="btn-close btn-close-white me-2 m-auto" data-bs-dismiss="toast" aria-label="Tutup"></button></div></div>`);
  const el = wrapper.firstElementChild;
  container.appendChild(el);
  el.addEventListener('hidden.bs.toast', () => el.remove());
  new bootstrap.Toast(el, { delay: 4000 }).show();
}

function showModal(content, { size = '' } = {}) {
  const holder = document.getElementById('modals');
  const wrapper = document.createElement('div');
  wrapper.innerHTML = String(html`<div class="modal fade" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-dialog-scrollable ${raw(size)}"><div class="modal-content">${content}</div></div></div>`);
  const el = wrapper.firstElementChild;
  holder.appendChild(el);
  const modal = new bootstrap.Modal(el);
  el.addEventListener('hidden.bs.modal', () => {
    modal.dispose();
    el.remove();
  });
  modal.show();
  return { el, modal };
}

export function confirmDialog({ title, body, confirmText = 'Ya', variant = 'danger' }) {
  return new Promise((resolve) => {
    let confirmed = false;
    const { el, modal } = showModal(html`
      <div class="modal-header"><h1 class="modal-title fs-5">${title}</h1>
        <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Tutup"></button></div>
      <div class="modal-body">${body}</div>
      <div class="modal-footer">
        <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Batal</button>
        <button type="button" class="btn btn-${raw(variant)}" data-confirm>${confirmText}</button>
      </div>`);
    el.querySelector('[data-confirm]').addEventListener('click', () => {
      confirmed = true;
      modal.hide();
    });
    el.addEventListener('hidden.bs.modal', () => resolve(confirmed));
  });
}

/**
 * A modal with a form. onSubmit(form) runs on submit; while it runs the button shows a spinner. If it throws, the
 * error is shown in the modal and the form stays open; otherwise the modal closes and the promise resolves with its
 * result.
 */
export function formModal({ title, body, submitText = 'Simpan', size = '', onSubmit, onOpen }) {
  return new Promise((resolve) => {
    let result;
    const { el, modal } = showModal(html`
      <form novalidate>
        <div class="modal-header"><h1 class="modal-title fs-5">${title}</h1>
          <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Tutup"></button></div>
        <div class="modal-body"><div data-error></div>${body}</div>
        <div class="modal-footer">
          <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Batal</button>
          <button type="submit" class="btn btn-success">${submitText}</button>
        </div>
      </form>`, { size });
    const form = el.querySelector('form');
    const submit = form.querySelector('[type=submit]');
    const errorHolder = form.querySelector('[data-error]');
    if (onOpen) onOpen(form);
    el.addEventListener('shown.bs.modal', () => form.querySelector('input:not([type=hidden]),select,textarea')?.focus());
    form.addEventListener('submit', async (event) => {
      event.preventDefault();
      if (!form.checkValidity()) {
        form.classList.add('was-validated');
        return;
      }
      errorHolder.innerHTML = '';
      setBusy(submit, true);
      try {
        result = await onSubmit(form);
        modal.hide();
      } catch (error) {
        errorHolder.innerHTML = String(alertBox(errorMessage(error)));
        errorHolder.scrollIntoView({ block: 'nearest' });
      } finally {
        setBusy(submit, false);
      }
    });
    el.addEventListener('hidden.bs.modal', () => resolve(result));
  });
}

export function setBusy(button, busy) {
  if (busy) {
    button.dataset.label = button.innerHTML;
    button.disabled = true;
    button.innerHTML = '<span class="spinner-border spinner-border-sm" aria-hidden="true"></span><span class="visually-hidden">Memproses…</span>';
  } else if (button.dataset.label !== undefined) {
    button.disabled = false;
    button.innerHTML = button.dataset.label;
    delete button.dataset.label;
  }
}

// Runs an action from a button with a spinner, a toast on success and on failure.
export async function runAction(button, action, successMessage) {
  setBusy(button, true);
  try {
    const result = await action();
    if (successMessage) toast(successMessage);
    return result;
  } catch (error) {
    toast(errorMessage(error), 'danger');
    return undefined;
  } finally {
    setBusy(button, false);
  }
}

// Page links from the backend's pagination info { page, pages, total, limit }.
export function pagination(info) {
  if (!info || info.pages <= 1) {
    return html`<p class="text-secondary small mb-0">${info?.total ?? 0} data</p>`;
  }
  const page = info.page || 1;
  const pages = [];
  const add = (n) => pages.push(n);
  for (let n = 1; n <= info.pages; n++) {
    if (n === 1 || n === info.pages || Math.abs(n - page) <= 2) add(n);
    else if (pages[pages.length - 1] !== '…') add('…');
  }
  const item = (n, label, disabled, active) => html`<li class="page-item ${disabled ? 'disabled' : ''} ${active ? 'active' : ''}">
    ${disabled || active ? html`<span class="page-link">${label}</span>` : html`<a class="page-link" href="#" data-page="${n}">${label}</a>`}</li>`;
  return html`<div class="d-flex flex-wrap justify-content-between align-items-center gap-2">
    <p class="text-secondary small mb-0">${info.total} data · halaman ${page} dari ${info.pages}</p>
    <nav aria-label="Halaman"><ul class="pagination pagination-sm mb-0">
      ${item(page - 1, raw('&laquo;'), page <= 1, false)}
      ${pages.map((n) => (n === '…' ? item(0, '…', true, false) : item(n, n, false, n === page)))}
      ${item(page + 1, raw('&raquo;'), page >= info.pages, false)}
    </ul></nav></div>`;
}

export function onPageClick(root, handler) {
  root.addEventListener('click', (event) => {
    const link = event.target.closest('[data-page]');
    if (!link) return;
    event.preventDefault();
    handler(Number(link.dataset.page));
  });
}

export function photo(url, alt, size = '') {
  if (!url) return html`<div class="thumb ${raw(size)} d-flex align-items-center justify-content-center text-secondary"><i class="fa-regular fa-image"></i></div>`;
  return html`<img class="thumb ${raw(size)}" src="${photoUrl(url)}" alt="${alt}" loading="lazy">`;
}

// Seller endpoints return bare file names; anything with a scheme or a leading slash is used as is.
export function photoUrl(name) {
  if (!name || /^([a-z]+:|\/)/i.test(name)) return name;
  const base = window.APP_CONFIG?.photoBaseUrl || `${window.APP_CONFIG?.apiBaseUrl || ''}/images`;
  return `${base}/${encodeURIComponent(name)}`;
}

// Form values by input name, with checkboxes as booleans and number inputs as numbers.
export function formValues(form) {
  const values = {};
  for (const input of form.elements) {
    if (!input.name || input.type === 'file' || input.disabled) continue;
    if (input.type === 'checkbox') values[input.name] = input.checked;
    else if (input.type === 'number') values[input.name] = input.value === '' ? 0 : Number(input.value);
    else values[input.name] = input.value.trim();
  }
  return values;
}

export function fileOf(form, name = 'photo') {
  const input = form.elements[name];
  return input && input.files && input.files[0] ? input.files[0] : null;
}

export function debounce(fn, wait = 350) {
  let timer;
  return (...args) => {
    clearTimeout(timer);
    timer = setTimeout(() => fn(...args), wait);
  };
}
