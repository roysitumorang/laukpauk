// Receives push notifications for the seller app while it is closed or in the background.
// The Firebase config comes from the query string set by js/push.js.
// A tap on a notification with a link (e.g. "/transactions/<id>") opens that page of the app, in a window of the app
// when one is open. Added before Firebase's own handler, which would only open the app.
self.addEventListener('notificationclick', (event) => {
  const link = event.notification?.data?.FCM_MSG?.data?.link;
  if (!link) return;
  event.stopImmediatePropagation();
  event.notification.close();
  const url = new URL(`./#${link}`, self.registration.scope).href;
  event.waitUntil((async () => {
    const windows = await clients.matchAll({ type: 'window', includeUncontrolled: true });
    const open = windows.find((w) => w.url.startsWith(self.registration.scope));
    if (!open) return clients.openWindow(url);
    await open.focus();
    return open.navigate(url);
  })());
});

importScripts('vendor/firebase/firebase-app-compat.js', 'vendor/firebase/firebase-messaging-compat.js');

firebase.initializeApp(Object.fromEntries(new URL(self.location.href).searchParams));
firebase.messaging();
