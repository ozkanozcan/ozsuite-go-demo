package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/captcha"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/holidays"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/tests"
)

func TestAddressAcceptsADistrictOfTheProvince(t *testing.T) {
	tests.New(t).From("/address").Post("/address", url.Values{
		"street":      {"Istiklal Caddesi 1"},
		"province":    {"34"},
		"district":    {"besiktas"},
		"postal_code": {"34353"},
		"plate":       {"06"},
	}).AssertValid().AssertSee("Accepted address").AssertSee("Beşiktaş").AssertSee("Marmara").AssertSee("Ankara")
}

func TestAddressRejectsWhatDoesNotBelongTogether(t *testing.T) {
	res := tests.New(t).From("/address").Post("/address", url.Values{
		"street":      {"Main street"},
		"province":    {"34"},
		"district":    {"Cankaya"}, // a district of Ankara
		"postal_code": {"06100"},   // a postal code of Ankara
		"plate":       {"99"},
	})

	res.AssertRedirectBackWithErrors("district", "postal_code", "plate")
	res.AssertValid("province", "street")
}

func TestAddressRejectsAnUnknownProvince(t *testing.T) {
	tests.New(t).From("/address").Post("/address", url.Values{
		"street": {"x"}, "province": {"Atlantis"}, "district": {"x"}, "postal_code": {"34000"},
	}).AssertInvalid("province")
}

func TestAddressListsTheDistrictsWithoutJavaScript(t *testing.T) {
	client := tests.New(t)

	client.Get("/address?province=06").AssertOK().AssertSee("Çankaya").AssertDontSee("Beşiktaş")
	client.Get("/address").AssertOK().AssertSee("Pick a province first")
}

func TestDistrictsEndpointAnswersJSON(t *testing.T) {
	client := tests.New(t)

	client.Get("/address/districts?province=istanbul").AssertOK().AssertSee("Beşiktaş").AssertSee(`"area_codes"`)
	client.Get("/address/districts?province=nowhere").AssertNotFound()
}

// imageCaptchaClient builds an app whose captcha images only draw the letter
// "a", so the test knows the answer without reading the image.
func imageCaptchaClient(t *testing.T) (*laraveltest.Client, string) {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"CAPTCHA_IMAGE_CHARACTERS": "a"}))
	preset, ok := captcha.ImagesFrom(client.Context()).Preset("default")
	if !ok {
		t.Fatal("the default captcha preset is missing")
	}

	return client, strings.Repeat("a", preset.Length)
}

func TestImageCaptchaChecksTheAnswerOfTheSession(t *testing.T) {
	client, answer := imageCaptchaClient(t)

	client.Get("/validation").AssertOK().AssertSee("/captcha/default")
	client.Get("/captcha/default").AssertOK().AssertHeader("Content-Type", "image/jpeg")
	client.From("/validation").Post("/validation/image-captcha", url.Values{"captcha": {"zzzzz"}}).
		AssertInvalidMessage("captcha", captcha.ImageMessage)

	// A wrong try burns the image, so the right answer needs a fresh one.
	client.Get("/captcha/default").AssertOK()
	client.From("/validation").Post("/validation/image-captcha", url.Values{"captcha": {answer}}).
		AssertValid().AssertSee("The captcha answer was right")
}

func TestTurnstileTokenIsVerifiedThroughTheRecorder(t *testing.T) {
	client := tests.New(t)

	client.Get("/validation").AssertOK().AssertDontSee("challenges.cloudflare.com")
	client.From("/validation").Post("/validation/turnstile", url.Values{"cf-turnstile-response": {"XXXX.DUMMY.TOKEN.XXXX"}}).
		AssertValid().AssertSee("The token was verified server side").AssertSee("Recorded siteverify request")

	exchange, ok := ozsuite.DemoFrom(client.Context()).Recorder.Last("captcha")
	if !ok {
		t.Fatal("the recorder got no siteverify request")
	}
	for _, want := range []string{"response=XXXX.DUMMY.TOKEN.XXXX", "secret=" + ozsuite.TurnstileTestSecret} {
		if !strings.Contains(exchange.Body, want) {
			t.Errorf("the siteverify body %q lacks %q", exchange.Body, want)
		}
	}
}

func TestTurnstileNeedsAToken(t *testing.T) {
	tests.New(t).From("/validation").Post("/validation/turnstile", url.Values{"cf-turnstile-response": {""}}).
		AssertInvalid("cf-turnstile-response")
}

func TestDisposableEmailsAreRejected(t *testing.T) {
	client := tests.New(t)

	client.From("/validation").Post("/validation/email", url.Values{"email": {"jo@mailinator.com"}}).AssertInvalid("email")
	client.From("/validation").Post("/validation/email", url.Values{"email": {"jo@gmail.com"}}).
		AssertValid().AssertSee("jo@gmail.com").AssertSee("is accepted")
}

func TestPurifierCleansTheHTML(t *testing.T) {
	client := tests.New(t)
	dirty := `<p onclick="steal()">Hello <b>world</b></p><script>alert(1)</script>`

	client.From("/validation").Post("/validation/purify", url.Values{"html": {dirty}, "profile": {"default"}}).
		AssertValid().
		AssertSeeHTML("<p>Hello <b>world</b></p>").
		AssertDontSeeHTML("<script>alert(1)</script>").
		AssertDontSeeHTML(`onclick="steal()"`)

	client.From("/validation").Post("/validation/purify", url.Values{"html": {dirty}, "profile": {"text"}}).
		AssertDontSeeHTML("<b>world</b>")

	client.From("/validation").Post("/validation/purify", url.Values{"html": {"x"}, "profile": {"default"}, "display_name": {"<b>Jo</b>"}}).
		AssertInvalid("display_name")
}

func TestXSSMiddlewareCleansOnlyItsRoute(t *testing.T) {
	client := tests.New(t)
	form := url.Values{"comment": {`<script>alert('zzz')</script>`}}

	client.Post("/validation/xss", form).AssertOK().AssertSee("Handler received, with the middleware").AssertDontSee("zzz")
	client.Post("/validation/xss-off", form).AssertOK().AssertSee("Handler received, no middleware").AssertSee("zzz").AssertSee("malicious")
}

func TestQRCodeIsDrawnInlineAndServedAsSVGAndPNG(t *testing.T) {
	client := tests.New(t)

	client.Get("/codes?content=hello+oz").AssertOK().AssertSee("<svg").AssertSee("Download PNG")

	client.Get("/codes/qr.svg?content=hello").AssertOK().AssertHeader("Content-Type", "image/svg+xml").AssertSee("<svg")

	png := client.Get("/codes/qr.png?content=hello").AssertOK().
		AssertHeader("Content-Type", "image/png").
		AssertHeader("Content-Disposition", `attachment; filename="qrcode.png"`)
	if !strings.HasPrefix(png.Body, "\x89PNG") {
		t.Error("the qr.png body is not a PNG")
	}

	client.Get("/codes?color=nope").AssertOK().AssertSee("hex color")
	client.Get("/codes/qr.png?ec=Z").AssertStatus(422)
}

func TestBarcodesOfSeveralTypesIncludingA2DCode(t *testing.T) {
	client := tests.New(t)

	page := client.Get("/codes?text=OZSUITE&digits=5901234123457").AssertOK()
	for _, label := range []string{"Code 128", "EAN-13", "Data Matrix", "PDF417", "Aztec"} {
		page.AssertSee(label)
	}

	client.Get("/codes/barcode.svg?type=EAN13&data=5901234123457").AssertOK().
		AssertHeader("Content-Type", "image/svg+xml").AssertSee("<svg")
	client.Get("/codes/barcode.svg?type=DATAMATRIX&data=OZSUITE").AssertOK().AssertSee("<svg")
	client.Get("/codes/barcode.png?type=C128&data=OZSUITE").AssertOK().AssertHeader("Content-Type", "image/png")

	// A wrong EAN-13 check digit is never drawn.
	client.Get("/codes?digits=5901234123450").AssertOK().AssertSee("check")
	client.Get("/codes/barcode.svg?type=EAN13&data=5901234123450").AssertStatus(422)
}

func TestHolidaysOf2026IncludeRamazanBayrami(t *testing.T) {
	client := tests.New(t)

	// The package itself is the reference: it lists the feast on 2026-03-20.
	list, err := holidays.From(client.Context()).Holidays(2026)
	if err != nil {
		t.Fatal(err)
	}
	var feast string
	for _, h := range list {
		if h.Date.Format("2006-01-02") == "2026-03-20" {
			feast = h.Name
		}
	}
	if !strings.Contains(feast, "Ramadan") {
		t.Fatalf("the package names 2026-03-20 %q, want the Ramadan feast", feast)
	}

	client.Get("/calendar?year=2026").AssertOK().AssertSee("2026-03-20").AssertSee(feast).AssertSee("Ramazan Bayramı").AssertSee("2026-10-29")
	client.Get("/calendar?year=1900").AssertOK().AssertSee("The year must be between")
}

func TestBusinessDayCalculatorSkipsWeekendsAndHolidays(t *testing.T) {
	client := tests.New(t)

	// Wednesday 2026-04-22 plus 2 business days: Thursday 23 April is a holiday,
	// so the result is Monday 27 April.
	client.Get("/calendar?date=2026-04-22&days=2").AssertOK().
		AssertSee("2026-04-27").AssertSee("Monday").AssertSee("business day")

	client.Get("/calendar?date=2026-04-23&days=0").AssertOK().AssertSee("holiday")
	client.Get("/calendar?date=2026-04-25&days=1").AssertOK().AssertSee("weekend")
	client.Get("/calendar?date=nope&days=1").AssertOK().AssertSee("YYYY-MM-DD")
	client.Get("/calendar?days=99999").AssertOK().AssertSee("whole number")
}
