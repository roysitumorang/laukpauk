// Receives push notifications for the seller app while it is closed or in the background.
// The Firebase config comes from the query string set by js/push.js.
importScripts('vendor/firebase/firebase-app-compat.js', 'vendor/firebase/firebase-messaging-compat.js');

firebase.initializeApp(Object.fromEntries(new URL(self.location.href).searchParams));
firebase.messaging();
