// Deployment settings. Edit these to point at the laukpauk backend (no trailing slashes).
window.APP_CONFIG = Object.freeze({
  apiBaseUrl: 'http://localhost:19000',
  // Where the backend serves uploaded photos: its PHOTO_DIRECTORY under the API address.
  photoBaseUrl: 'http://localhost:19000/images',
});
