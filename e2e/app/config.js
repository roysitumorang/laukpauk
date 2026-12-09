// Deployment settings. Edit these to point at the laukpauk backend (no trailing slashes).
window.APP_CONFIG = Object.freeze({
  apiBaseUrl: 'http://localhost:19000',
  // Where the backend serves uploaded photos: its PHOTO_DIRECTORY under the API address.
  photoBaseUrl: 'http://localhost:19000/images',
  // Push notifications (Firebase Cloud Messaging). Leave firebase out to turn them off.
  firebase: {
    apiKey: 'AIzaSyBob-5BSzx71suls2th1WpXpmw5gozG-Mk',
    authDomain: 'laukpauk-53b39.firebaseapp.com',
    databaseURL: 'https://laukpauk-53b39.firebaseio.com',
    projectId: 'laukpauk-53b39',
    storageBucket: 'laukpauk-53b39.firebasestorage.app',
    messagingSenderId: '605038317389',
    appId: '1:605038317389:web:767b27e1b3c33226d43104',
  },
  vapidKey: 'BMNjy4x4XOVtSplXSxg4Xq8ZAlc-6pTZRI-tAMDcYn5in5jrOd5yAEuOMn6I92QEDsrZYicsXNklWjwAFjl5CLk',
});
