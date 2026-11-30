// The signed-in seller's session: the JWT (id_token), when it expires, and the user it belongs to.
const STORAGE_KEY = 'laukpauk.seller.session';

let session = load();

function load() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const value = JSON.parse(raw);
    return value && value.token ? value : null;
  } catch {
    return null;
  }
}

export function getSession() {
  if (session && session.expiredAt && Date.parse(session.expiredAt) <= Date.now()) {
    clearSession();
  }
  return session;
}

export function getToken() {
  return getSession()?.token ?? null;
}

export function isSignedIn() {
  return getToken() !== null;
}

export function saveSession({ id_token: token, expired_at: expiredAt, user }) {
  session = { token, expiredAt, user };
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(session));
  } catch {
    // private mode or full storage: the session still lasts until the page is closed
  }
}

export function updateUser(user) {
  if (!session) return;
  saveSession({ id_token: session.token, expired_at: session.expiredAt, user });
}

export function clearSession() {
  session = null;
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    // nothing stored
  }
}

// The backend expects the password base64-encoded (UTF-8 bytes).
export function encodePassword(password) {
  const bytes = new TextEncoder().encode(password);
  let binary = '';
  for (const b of bytes) binary += String.fromCharCode(b);
  return btoa(binary);
}
