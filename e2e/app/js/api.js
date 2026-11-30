// Thin client for the laukpauk backend. Every response is an envelope
// { status_code, status, message, data, ... }; requests return its data.
import { clearSession, getToken } from './auth.js';

const BASE_URL = (window.APP_CONFIG?.apiBaseUrl ?? '').replace(/\/+$/, '');

export class ApiError extends Error {
  constructor(status, message) {
    super(message || `HTTP ${status}`);
    this.name = 'ApiError';
    this.status = status;
  }
}

let onUnauthorized = () => {};

export function setUnauthorizedHandler(handler) {
  onUnauthorized = handler;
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
 * @param {{query?: object, json?: unknown, form?: FormData, auth?: boolean}} [options]
 */
export async function request(method, path, { query, json, form, auth = true } = {}) {
  const headers = { Accept: 'application/json', 'X-Request-Id': crypto.randomUUID() };
  let body;
  if (form) {
    body = form; // the browser sets the multipart boundary
  } else if (json !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(json);
  }
  if (auth) {
    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  let response;
  try {
    response = await fetch(buildUrl(path, query), { method, headers, body });
  } catch {
    throw new ApiError(0, 'Tidak dapat terhubung ke server. Periksa koneksi internet Anda.');
  }

  if (response.status === 204) return null;
  let envelope = null;
  if ((response.headers.get('Content-Type') || '').includes('json')) {
    envelope = await response.json().catch(() => null);
  }
  if (!response.ok) {
    if (response.status === 401 && auth) {
      clearSession();
      onUnauthorized();
    }
    throw new ApiError(response.status, envelope?.message || response.statusText);
  }
  return envelope?.data ?? null;
}

export const api = {
  get: (path, query) => request('GET', path, { query }),
  // Paged lists. The app counts pages from 1, the API from 0.
  list: async (path, { page = 1, ...query } = {}) => {
    const data = await request('GET', path, { query: { ...query, page: Math.max(page, 1) - 1 } });
    if (data?.info) data.info = { ...data.info, page: data.info.page + 1 };
    return data;
  },
  post: (path, json) => request('POST', path, { json }),
  put: (path, json) => request('PUT', path, { json }),
  del: (path) => request('DELETE', path),
  // JSON when there is no file to upload, multipart otherwise.
  send: (method, path, fields, file) => {
    if (!file) return request(method, path, { json: fields });
    const form = new FormData();
    for (const [key, value] of Object.entries(fields)) {
      if (value === undefined || value === null) continue;
      form.append(key, typeof value === 'object' ? JSON.stringify(value) : String(value));
    }
    form.append('photo', file);
    return request(method, path, { form });
  },
};
