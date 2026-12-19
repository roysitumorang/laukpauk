// The signed-in seller's event stream (GET /v1/seller/events): the backend says at once when a transaction changes
// (a new paid order, a cancellation request, a receipt, a complaint, ...). The pages showing transactions or the
// inbox reload, and the bell badge follows each event's unread_notifications.
//
// An EventSource can't send the JWT, so each stream opens with a single-use ticket (POST /v1/seller/events/ticket).
// A dropped stream can't reconnect with a spent ticket, so it is opened again with a new one: after 3 seconds, then
// twice as long each time, up to a minute. Once it is back the pages reload, as events may have been missed. The
// backend ends a stream after 30 minutes, which reopens it the same way.
import { api, apiUrl } from './api.js';
import { isSignedIn } from './auth.js';
import { setBadge } from './badge.js';

const FIRST_RETRY_MS = 3000;
const MAX_RETRY_MS = 60000;

let source = null;
let retryTimer = null;
let retryMs = FIRST_RETRY_MS;
let running = false;
let dropped = false;
// counts the streams asked for, so a stream closed meanwhile is ignored
let generation = 0;
const listeners = new Set();

// onEvents calls listener.transaction(data) for each transaction event, and listener.reconnected() when the stream
// came back after a gap, while keep() is true (the page is still shown); answers a function that stops it.
export function onEvents(listener, keep = () => true) {
  const entry = { listener, keep };
  listeners.add(entry);
  return () => listeners.delete(entry);
}

function dispatch(kind, data) {
  for (const entry of [...listeners]) {
    if (!entry.keep()) {
      listeners.delete(entry);
      continue;
    }
    try {
      entry.listener[kind]?.(data);
    } catch (error) {
      console.error(error);
    }
  }
}

// startEvents opens the stream after sign-in; safe to call repeatedly
export function startEvents() {
  if (running || !window.EventSource) return;
  running = true;
  retryMs = FIRST_RETRY_MS;
  dropped = false;
  open();
}

// stopEvents closes the stream at sign-out
export function stopEvents() {
  running = false;
  generation++;
  clearTimeout(retryTimer);
  retryTimer = null;
  source?.close();
  source = null;
}

async function open() {
  if (!running || !isSignedIn()) return;
  const asked = ++generation;
  let ticket;
  try {
    ticket = (await api.post('/v1/seller/events/ticket'))?.ticket;
  } catch (error) {
    // signed out meanwhile: the unauthorized handler stops everything
    if (error.status === 401) return;
  }
  if (asked !== generation) return;
  if (!ticket) {
    retry();
    return;
  }
  source = new EventSource(apiUrl(`/v1/seller/events?ticket=${encodeURIComponent(ticket)}`));
  source.onopen = () => {
    if (asked !== generation) return;
    retryMs = FIRST_RETRY_MS;
    if (dropped) {
      dropped = false;
      dispatch('reconnected');
    }
  };
  source.addEventListener('transaction', (event) => {
    if (asked !== generation) return;
    let data;
    try { data = JSON.parse(event.data); } catch { return; }
    if (data?.unread_notifications !== undefined) setBadge(data.unread_notifications);
    dispatch('transaction', data);
  });
  // the ticket is spent: never let the EventSource reconnect with it
  source.onerror = () => {
    if (asked !== generation) return;
    source.close();
    source = null;
    dropped = true;
    retry();
  };
}

function retry() {
  if (!running) return;
  const asked = ++generation;
  clearTimeout(retryTimer);
  retryTimer = setTimeout(() => {
    if (asked === generation) open();
  }, retryMs);
  retryMs = Math.min(retryMs * 2, MAX_RETRY_MS);
}

const watched = new WeakSet();

// reloadOnEvents reloads a page while it is shown (isCurrent, the router's) when a transaction event matches
// (matches(data), all by default) or the stream came back after a gap. Rendering the page again calls it again: it
// registers once per showing.
export function reloadOnEvents(isCurrent, reload, matches = () => true) {
  if (watched.has(isCurrent)) return;
  watched.add(isCurrent);
  onEvents({
    transaction: (data) => { if (matches(data)) reload(); },
    reconnected: reload,
  }, isCurrent);
}
