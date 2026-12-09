// Subscribes this browser to Web Push, asks the server for a test notification and unsubscribes.
// Without the VAPID keys on the server, or in a browser without push support, the buttons stay disabled.
(() => {
  const root = document.getElementById('webpush-demo');
  if (!root) return;

  const subscribeButton = document.getElementById('webpush-subscribe');
  const sendButton = document.getElementById('webpush-send');
  const unsubscribeButton = document.getElementById('webpush-unsubscribe');
  const status = document.getElementById('webpush-status');
  const support = document.getElementById('webpush-support');
  const results = document.getElementById('webpush-results');
  const resultList = document.getElementById('webpush-result-list');

  const say = (text) => { status.textContent = text; };

  const supported = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;
  if (!supported) {
    support.hidden = false;
    return;
  }
  if (root.dataset.ready !== 'true') return;

  // The VAPID public key is base64url; the browser wants its bytes.
  const keyBytes = (value) => {
    const padded = value.replace(/-/g, '+').replace(/_/g, '/') + '='.repeat((4 - (value.length % 4)) % 4);
    return Uint8Array.from(atob(padded), (c) => c.charCodeAt(0));
  };

  const request = async (method, path, body) => {
    const res = await fetch(path, {
      method,
      headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': root.dataset.csrf },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const data = res.status === 204 ? {} : await res.json().catch(() => ({}));
    if (!res.ok) {
      const errors = data.errors ? Object.values(data.errors).flat().join(' ') : '';
      throw new Error(data.error || errors || data.message || 'The request failed with status ' + res.status + '.');
    }
    return data;
  };

  const current = async () => {
    const registration = await navigator.serviceWorker.register('/webpush-sw.js', { scope: '/' });
    await navigator.serviceWorker.ready;
    return { registration, subscription: await registration.pushManager.getSubscription() };
  };

  const refresh = async () => {
    const { subscription } = await current();
    subscribeButton.disabled = false;
    sendButton.disabled = !subscription;
    unsubscribeButton.disabled = !subscription;
    if (Notification.permission === 'denied') {
      subscribeButton.disabled = true;
      say('Notifications are blocked for this site: allow them in the browser settings, then reload.');
    }
  };

  const busy = async (button, work) => {
    button.disabled = true;
    try {
      await work();
    } catch (error) {
      say(error.message);
    } finally {
      await refresh().catch(() => {});
    }
  };

  const showResults = (list) => {
    resultList.replaceChildren();
    for (const item of list) {
      const li = document.createElement('li');
      const outcome = item.sent ? 'accepted' : item.expired ? 'expired and deleted' : 'failed';
      li.textContent = '#' + item.subscription + ' ' + item.endpoint + ': ' + outcome +
        (item.status ? ' (HTTP ' + item.status + ')' : '') + (item.error ? ', ' + item.error : '');
      resultList.append(li);
    }
    results.hidden = list.length === 0;
  };

  subscribeButton.addEventListener('click', () => busy(subscribeButton, async () => {
    const permission = await Notification.requestPermission();
    if (permission !== 'granted') throw new Error('Permission was not granted, so there is nothing to subscribe.');
    const { registration, subscription: existing } = await current();
    const subscription = existing || await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: keyBytes(root.dataset.publicKey),
    });
    await request('POST', '/webpush/subscriptions', {
      ...subscription.toJSON(),
      contentEncoding: (PushManager.supportedContentEncodings || ['aes128gcm'])[0],
    });
    say('Subscribed. Reloading to list the subscription...');
    location.reload();
  }));

  sendButton.addEventListener('click', () => busy(sendButton, async () => {
    say('Sending...');
    const data = await request('POST', '/webpush/send');
    showResults(data.results || []);
    say(data.results && data.results.some((r) => r.sent)
      ? 'The push service accepted the notification. It should appear in a moment.'
      : 'No push service accepted the notification.');
  }));

  unsubscribeButton.addEventListener('click', () => busy(unsubscribeButton, async () => {
    const { subscription } = await current();
    if (subscription) {
      await request('DELETE', '/webpush/subscriptions', { endpoint: subscription.endpoint });
      await subscription.unsubscribe();
    }
    say('Unsubscribed. Reloading...');
    location.reload();
  }));

  refresh().catch((error) => say(error.message));
})();
