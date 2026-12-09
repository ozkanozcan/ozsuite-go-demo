package feature_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/webpush"
	core "github.com/ozkanozcan/ozsuite-go/webpush"

	pushpage "github.com/ozkanozcan/ozsuite-go-demo/handlers/webpush"
	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"github.com/ozkanozcan/ozsuite-go-demo/tests"
)

// An endpoint on a real push service host: the subscribe route accepts it and
// the tests never send to it.
const browserEndpoint = "https://fcm.googleapis.com/fcm/send/demo-subscription-1"

// pushKeys is a browser's key pair: the demo encrypts for the public key and
// the test decrypts with the private one.
type pushKeys struct {
	private *ecdh.PrivateKey
	auth    []byte
}

func newPushKeys(t *testing.T) pushKeys {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}

	return pushKeys{private: key, auth: auth}
}

// strings returns the p256dh and auth values as the browser reports them.
func (k pushKeys) strings() (p256dh, auth string) {
	return base64.RawURLEncoding.EncodeToString(k.private.PublicKey().Bytes()), base64.RawURLEncoding.EncodeToString(k.auth)
}

// body returns the subscription as the page's script posts it.
func (k pushKeys) body(endpoint string) map[string]any {
	p256dh, auth := k.strings()

	return map[string]any{
		"endpoint":        endpoint,
		"keys":            map[string]string{"p256dh": p256dh, "auth": auth},
		"contentEncoding": "aes128gcm",
	}
}

// decrypt reads an aes128gcm push body (RFC 8291) the way the browser does.
func (k pushKeys) decrypt(t *testing.T, body []byte) string {
	t.Helper()
	salt, idlen := body[:16], int(body[20])
	keyID, ciphertext := body[21:21+idlen], body[21+idlen:]
	sender, err := ecdh.P256().NewPublicKey(keyID)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := k.private.ECDH(sender)
	if err != nil {
		t.Fatal(err)
	}
	info := append(append([]byte("WebPush: info\x00"), k.private.PublicKey().Bytes()...), keyID...)
	ikm, _ := hkdf.Key(sha256.New, secret, k.auth, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain = bytes.TrimRight(plain, "\x00")

	return string(bytes.TrimSuffix(plain, []byte{0x02}))
}

// pushHit is one request the fake push service received.
type pushHit struct {
	Path   string
	Header http.Header
	Body   []byte
}

// fakePushService plays the browser vendor's push service: it answers 201, or
// the status that statuses names for the path, and keeps what it received.
type fakePushService struct {
	*httptest.Server
	mu   sync.Mutex
	hits []pushHit
}

func newFakePushService(t *testing.T, statuses map[string]int) *fakePushService {
	t.Helper()
	s := &fakePushService{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.hits = append(s.hits, pushHit{Path: r.URL.Path, Header: r.Header.Clone(), Body: body})
		s.mu.Unlock()
		status := http.StatusCreated
		if custom, ok := statuses[r.URL.Path]; ok {
			status = custom
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(s.Close)

	return s
}

func (s *fakePushService) received() []pushHit {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]pushHit(nil), s.hits...)
}

// webpushClient builds the app with a fresh VAPID key pair, or none, and a
// visitor the session remembers.
func webpushClient(t *testing.T, withKeys bool) (*laraveltest.Client, models.Visitor) {
	t.Helper()
	env := map[string]string{
		"VAPID_PUBLIC_KEY": "", "VAPID_PRIVATE_KEY": "", "VAPID_PEM_FILE": "",
		"VAPID_SUBJECT": "mailto:demo@example.com",
	}
	if withKeys {
		keys, err := core.GenerateVAPIDKeys()
		if err != nil {
			t.Fatal(err)
		}
		env["VAPID_PUBLIC_KEY"], env["VAPID_PRIVATE_KEY"] = keys.PublicKey(), keys.PrivateKey()
	}
	visitor := models.Visitor{ID: 77}
	c := tests.New(t, laraveltest.Env(env)).WithSession(map[string]any{pushpage.VisitorKey: visitor.ID})

	return c, visitor
}

func TestWebPushPageExplainsMissingKeysAndDisablesTheButtons(t *testing.T) {
	c, _ := webpushClient(t, false)

	c.Get("/webpush").AssertOK().
		AssertSee("VAPID keys missing").
		AssertSee("go run . webpush:vapid").
		AssertSee(`data-ready="false"`).
		AssertSee(`id="webpush-subscribe" disabled`).
		AssertSee(`id="webpush-send" class="secondary button" disabled`)
	if key := webpush.From(c.Context()).PublicKey(); key != "" {
		t.Fatalf("the package has the public key %q without keys", key)
	}

	// Nothing is stored or sent without keys, and the app answers instead of failing.
	c.PostJSON("/webpush/subscriptions", newPushKeys(t).body(browserEndpoint)).AssertConflict().AssertSee("not configured")
	c.PostJSON("/webpush/send", nil).AssertConflict()
}

func TestWebPushPageRendersWithKeys(t *testing.T) {
	c, _ := webpushClient(t, true)

	c.Get("/webpush").AssertOK().
		AssertSee("VAPID keys set").
		AssertSee(`data-ready="true"`).
		AssertSee(`data-public-key="` + webpush.From(c.Context()).PublicKey() + `"`).
		AssertSee("No subscription yet").
		AssertDontSee("VAPID keys missing")
}

func TestWebPushSubscribeStoresARowForTheVisitor(t *testing.T) {
	c, visitor := webpushClient(t, true)
	keys := newPushKeys(t)

	c.PostJSON("/webpush/subscriptions", keys.body(browserEndpoint)).AssertCreated()

	subs, err := webpush.PushSubscriptions(c.Context(), &visitor)
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 1 || subs[0].Endpoint != browserEndpoint || subs[0].SubscribableType != "visitor" || subs[0].SubscribableID != 77 {
		t.Fatalf("the visitor's subscriptions are %+v", subs)
	}
	p256dh, auth := keys.strings()
	if subs[0].PublicKey == nil || *subs[0].PublicKey != p256dh || subs[0].AuthToken == nil || *subs[0].AuthToken != auth {
		t.Fatalf("the keys were not stored: %+v", subs[0])
	}

	// The page lists it without the secret part of the endpoint.
	c.Get("/webpush").AssertOK().AssertSee("fcm.googleapis.com/...tion-1").AssertDontSee("demo-subscription-1")
}

func TestWebPushSubscribeRefusesEndpointsThatAreNotHTTPS(t *testing.T) {
	c, visitor := webpushClient(t, true)

	c.PostJSON("/webpush/subscriptions", newPushKeys(t).body("http://127.0.0.1:9/push")).AssertUnprocessable()
	c.PostJSON("/webpush/subscriptions", newPushKeys(t).body("not a url")).AssertUnprocessable()

	if subs, _ := webpush.PushSubscriptions(c.Context(), &visitor); len(subs) != 0 {
		t.Fatalf("a refused endpoint was stored: %+v", subs)
	}
}

func TestWebPushSubscribingTheSameEndpointUpdatesTheRow(t *testing.T) {
	c, visitor := webpushClient(t, true)
	first, second := newPushKeys(t), newPushKeys(t)

	c.PostJSON("/webpush/subscriptions", first.body(browserEndpoint)).AssertCreated()
	c.PostJSON("/webpush/subscriptions", second.body(browserEndpoint)).AssertCreated()

	subs, err := webpush.PushSubscriptions(c.Context(), &visitor)
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 1 {
		t.Fatalf("the same endpoint made %d rows, want 1", len(subs))
	}
	p256dh, _ := second.strings()
	if subs[0].PublicKey == nil || *subs[0].PublicKey != p256dh {
		t.Fatalf("the keys were not updated: %+v", subs[0])
	}
}

func TestWebPushUnsubscribeDeletesOnlyTheVisitorsRow(t *testing.T) {
	c, visitor := webpushClient(t, true)
	other := models.Visitor{ID: 78}
	keys := newPushKeys(t)

	c.PostJSON("/webpush/subscriptions", keys.body(browserEndpoint)).AssertCreated()
	p256dh, auth := keys.strings()
	if _, err := webpush.UpdatePushSubscription(c.Context(), &other, "https://fcm.googleapis.com/fcm/send/other", p256dh, auth, ""); err != nil {
		t.Fatal(err)
	}

	c.DeleteJSON("/webpush/subscriptions", map[string]string{"endpoint": browserEndpoint}).AssertNoContent()

	if subs, _ := webpush.PushSubscriptions(c.Context(), &visitor); len(subs) != 0 {
		t.Fatalf("the subscription is still there: %+v", subs)
	}
	if subs, _ := webpush.PushSubscriptions(c.Context(), &other); len(subs) != 1 {
		t.Fatalf("another visitor has %d subscriptions, want 1", len(subs))
	}
}

// pushResponse is the answer of the send route.
type pushResponse struct {
	Results []struct {
		Sent    bool   `json:"sent"`
		Status  int    `json:"status"`
		Expired bool   `json:"expired"`
		Error   string `json:"error"`
	} `json:"results"`
}

func TestWebPushSendDeliversAnEncryptedNotificationToTheVisitorsBrowsers(t *testing.T) {
	c, visitor := webpushClient(t, true)
	service := newFakePushService(t, nil)
	mine, theirs := newPushKeys(t), newPushKeys(t)

	p256dh, auth := mine.strings()
	if _, err := webpush.UpdatePushSubscription(c.Context(), &visitor, service.URL+"/push/mine", p256dh, auth, ""); err != nil {
		t.Fatal(err)
	}
	// Another visitor's browser is not reached.
	other := models.Visitor{ID: 78}
	p256dh, auth = theirs.strings()
	if _, err := webpush.UpdatePushSubscription(c.Context(), &other, service.URL+"/push/theirs", p256dh, auth, ""); err != nil {
		t.Fatal(err)
	}

	res := c.PostJSON("/webpush/send", nil).AssertOK()
	var got pushResponse
	if err := json.Unmarshal([]byte(res.Body), &got); err != nil {
		t.Fatalf("the answer is not JSON: %v\n%s", err, res.Body)
	}
	if len(got.Results) != 1 || !got.Results[0].Sent || got.Results[0].Status != http.StatusCreated {
		t.Fatalf("the results are %+v", got.Results)
	}

	hits := service.received()
	if len(hits) != 1 || hits[0].Path != "/push/mine" {
		t.Fatalf("the push service got %+v, want one request to /push/mine", hits)
	}
	if got := hits[0].Header.Get("Content-Encoding"); got != "aes128gcm" {
		t.Errorf("Content-Encoding is %q", got)
	}
	if got := hits[0].Header.Get("Authorization"); !strings.HasPrefix(got, "vapid t=") || !strings.Contains(got, ", k=") {
		t.Errorf("Authorization is %q, want a VAPID header", got)
	}
	var message map[string]any
	if err := json.Unmarshal([]byte(mine.decrypt(t, hits[0].Body)), &message); err != nil {
		t.Fatal(err)
	}
	if message["title"] != "OzSuite Go demo" || !strings.Contains(message["body"].(string), "webpush channel") {
		t.Fatalf("the browser decrypted %+v", message)
	}
}

func TestWebPushSendDeletesASubscriptionThePushServiceReportsGone(t *testing.T) {
	c, visitor := webpushClient(t, true)
	service := newFakePushService(t, map[string]int{"/push/gone": http.StatusGone})
	keys := newPushKeys(t)

	p256dh, auth := keys.strings()
	for _, path := range []string{"/push/gone", "/push/alive"} {
		if _, err := webpush.UpdatePushSubscription(c.Context(), &visitor, service.URL+path, p256dh, auth, ""); err != nil {
			t.Fatal(err)
		}
	}

	var got pushResponse
	res := c.PostJSON("/webpush/send", nil).AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 {
		t.Fatalf("the results are %+v, want one per subscription", got.Results)
	}
	var sent, expired int
	for _, r := range got.Results {
		if r.Sent {
			sent++
		}
		if r.Expired && r.Status == http.StatusGone {
			expired++
		}
	}
	if sent != 1 || expired != 1 {
		t.Fatalf("%d sent and %d expired in %+v, want 1 and 1", sent, expired, got.Results)
	}

	subs, err := webpush.PushSubscriptions(c.Context(), &visitor)
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 1 || subs[0].Endpoint != service.URL+"/push/alive" {
		t.Fatalf("the gone subscription was not deleted: %+v", subs)
	}
}

func TestWebPushSendWithoutASubscriptionAsksToSubscribeFirst(t *testing.T) {
	c, _ := webpushClient(t, true)

	c.PostJSON("/webpush/send", nil).AssertUnprocessable().AssertSee("subscribe this browser first")
}

func TestWebPushIsOffOnThePublicDemo(t *testing.T) {
	keys, err := core.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	c := publicClient(t, map[string]string{
		"VAPID_PUBLIC_KEY": keys.PublicKey(), "VAPID_PRIVATE_KEY": keys.PrivateKey(), "VAPID_SUBJECT": "mailto:demo@example.com",
	})
	visitor := models.Visitor{ID: 77}
	c = c.WithSession(map[string]any{pushpage.VisitorKey: visitor.ID})

	c.Get("/webpush").AssertOK().AssertSee("Subscribing and sending are disabled on the public demo").AssertSee(`data-ready="false"`)
	from(c, 1).PostJSON("/webpush/subscriptions", newPushKeys(t).body(browserEndpoint)).AssertForbidden()
	from(c, 2).PostJSON("/webpush/send", nil).AssertForbidden()
	from(c, 3).DeleteJSON("/webpush/subscriptions", map[string]string{"endpoint": browserEndpoint}).AssertForbidden()

	if subs, _ := webpush.PushSubscriptions(c.Context(), &visitor); len(subs) != 0 {
		t.Fatalf("the public demo stored %+v", subs)
	}
}

func TestWebPushServiceWorkerIsServedFromTheSiteRoot(t *testing.T) {
	c, _ := webpushClient(t, false)

	c.Get("/webpush-sw.js").AssertOK().AssertSee("addEventListener('push'")
	c.Get("/js/webpush.js").AssertOK().AssertSee("/webpush-sw.js")
}
