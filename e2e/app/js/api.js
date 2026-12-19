// Thin client for the laukpauk backend. Every response is an envelope
// { status_code, status, message, data, ... }; requests return its data.
import { getToken } from './auth.js';

const BASE_URL = (window.APP_CONFIG?.apiBaseUrl ?? '').replace(/\/+$/, '');

// apiUrl is the backend's full address of path, for what doesn't go through request() (an EventSource)
export function apiUrl(path) {
  return new URL(BASE_URL + path, window.location.href).toString();
}

export class ApiError extends Error {
  // data: the error envelope's data, when it carries some (e.g. the orders blocking a deactivation)
  constructor(status, message, data = null) {
    super(message || `HTTP ${status}`);
    this.name = 'ApiError';
    this.status = status;
    this.data = data;
  }
}

let onUnauthorized = () => {};

export function setUnauthorizedHandler(handler) {
  onUnauthorized = handler;
}

// the backend refuses a seller with an unconfirmed mobile phone anything but confirming it
let onUnconfirmed = () => {};
export function setUnconfirmedHandler(handler) {
  onUnconfirmed = handler;
}

function buildUrl(path, query) {
  const url = new URL(BASE_URL + path, window.location.href);
  if (query) {
    for (const [key, value] of Object.entries(query)) {
      if (value === undefined || value === null || value === '') continue;
      url.searchParams.set(key, String(value));
    }
  }
  return url;
}

/**
 * @param {string} method
 * @param {string} path e.g. "/v1/seller/products"
 * @param {{query?: object, json?: unknown, file?: File, auth?: boolean}} [options]
 *   json is sent as application/json; file is sent as the raw body with its own type.
 */
// With withStatus, it answers { status, data }, for answers that differ by status alone (200 and 202 without data).
// With text, it answers the body as text (an HTML page); errors are still the JSON envelope's.
export async function request(method, path, { query, json, file, auth = true, withStatus = false, text = false } = {}) {
  const headers = { Accept: text ? 'text/html, application/json' : 'application/json', 'X-Request-Id': crypto.randomUUID() };
  let body;
  if (file) {
    headers['Content-Type'] = file.type || 'application/octet-stream';
    body = file;
  } else if (json !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(json);
  }
  let sentToken = null;
  if (auth) {
    sentToken = getToken();
    if (sentToken) headers.Authorization = `Bearer ${sentToken}`;
  }

  let response;
  try {
    response = await fetch(buildUrl(path, query), { method, headers, body });
  } catch {
    throw new ApiError(0, 'Tidak dapat terhubung ke server. Periksa koneksi internet Anda.');
  }

  if (response.status === 204) return withStatus ? { status: 204, data: null } : null;
  let envelope = null;
  if ((response.headers.get('Content-Type') || '').includes('json')) {
    envelope = await response.json().catch(() => null);
  }
  if (!response.ok) {
    // the backend's JWT check ("missing or invalid API key", "JWT is expired", ...): the session is over. The
    // handler runs once per session (later refusals of the same token find it gone); the request never settles,
    // so the page being left shows no error of its own.
    if (response.status === 401 && auth) {
      if (!sentToken || sentToken === getToken()) onUnauthorized();
      return new Promise(() => {});
    }
    if (response.status === 403 && envelope?.message === 'mobile phone not confirmed') {
      onUnconfirmed();
    }
    throw new ApiError(response.status, envelope?.message || response.statusText, envelope?.data ?? null);
  }
  if (text) return response.text();
  return withStatus ? { status: response.status, data: envelope?.data ?? null } : envelope?.data ?? null;
}

// The backend's default request body limit.
const MAX_PHOTO_BYTES = 4 * 1024 * 1024;

export const api = {
  get: (path, query) => request('GET', path, { query }),
  // An HTML page (e.g. an invoice), as text.
  page: (path) => request('GET', path, { text: true }),
  // Paged lists. The app counts pages from 1, the API from 0.
  list: async (path, { page = 1, ...query } = {}) => {
    const data = await request('GET', path, { query: { ...query, page: Math.max(page, 1) - 1 } });
    if (data?.info) data.info = { ...data.info, page: data.info.page + 1 };
    return data;
  },
  post: (path, json) => request('POST', path, { json }),
  put: (path, json) => request('PUT', path, { json }),
  del: (path) => request('DELETE', path),
  // Uploads a photo for a table (e.g. "product_categories") before the record is saved; resolves to the photo,
  // whose filename then goes in the record's JSON.
  uploadPhoto: async (table, photo) => {
    if (photo.size > MAX_PHOTO_BYTES) throw new ApiError(413, 'Foto maksimal 4 MB.');
    return request('POST', `/v1/seller/photos/${encodeURIComponent(table)}`, { file: photo });
  },
  // The photo filename a record is saved with: a newly chosen file is uploaded for the table first; otherwise the
  // record keeps its current photo, or a new record gets the setting's default (or none when there is no default).
  photoFor: async (table, file, { current, defaultKey } = {}) => {
    if (file) return (await api.uploadPhoto(table, file)).filename;
    if (current !== undefined) return current;
    return defaultKey ? defaultPhoto(defaultKey) : null;
  },
};

let setting;
// A default photo filename from the setting, e.g. defaultPhoto('banner_default_photo').
export async function defaultPhoto(key) {
  setting ??= await request('GET', '/v1/seller/setting');
  return setting?.[key] ?? null;
}

export function forgetSetting() {
  setting = undefined;
}

