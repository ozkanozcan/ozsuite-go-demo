// The service worker of the Web Push page. It sits at the site root so its scope covers the whole demo.
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

// The webpush package sends the message as JSON: title, body, data and the other showNotification options.
self.addEventListener('push', (event) => {
  if (!event.data) return;
  const message = event.data.json();
  event.waitUntil(self.registration.showNotification(message.title || 'OzSuite Go demo', message));
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const path = (event.notification.data && event.notification.data.url) || '/webpush';
  event.waitUntil(self.clients.openWindow(new URL(path, self.location.origin).href));
});
