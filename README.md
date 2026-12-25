# OzSuite Go demo

A small showcase application for **OzSuite for Go**, a family of open-source packages for
[Laravel Go](https://laravel.com/go) by Özkan Özcan. It installs all 45 Laravel Go adapters of
[ozkanozcan/ozsuite-go](https://github.com/ozkanozcan/ozsuite-go) in one real application, proves they work
together, and shows how to use each of them: services, validation rules, view functions, middleware, route
helpers, model hooks, notification channels, a mail transport, console commands and database tables.

OzSuite packages are community packages, not official Laravel packages. The Laravel Rust counterpart of this
application is [ozkanozcan/ozsuite-rust-demo](https://github.com/ozkanozcan/ozsuite-rust-demo).

> Laravel Go (`go.laravel.com` v0.5.0) and the OzSuite packages are in beta. APIs may change before 1.0.

Live demo: [https://godemo.ozkanozcan.com](https://godemo.ozkanozcan.com)

## Screenshots

| Home | Access (bouncer, laratrust) |
| --- | --- |
| ![All 45 packages on the home page](docs/screenshots/all-packages.png) | ![Roles and abilities matrix](docs/screenshots/access.png) |

| Insights (trend) | QR codes and barcodes |
| --- | --- |
| ![Posts and views per month as SVG charts](docs/screenshots/insights.png) | ![QR code and barcode page](docs/screenshots/codes.png) |

| GraphQL (lighthouse) | Visitor (agent, browserdetect, geoip, avatar) |
| --- | --- |
| ![GraphQL example queries](docs/screenshots/graphql.png) | ![Visitor page](docs/screenshots/visitor.png) |

## Running it

You need Go 1.27 or later. There is no frontend build step: the pages are Go `html/template` views with plain
CSS and a few lines of JavaScript in `public/`. The database is SQLite in `storage/app`.

```shell
cp .env.example .env
go run . key:generate
go run . migrate --seed   # demo users, posts, categories, roles and abilities
go run .
```

Then open <http://127.0.0.1:8000>. If you have the Laravel CLI, `laravel dev` and `laravel migrate --seed` work
too.

`go run . list` shows every command, including the ones the packages add (`holidays:list`, `iseed`,
`migrate:generate`, `geoip:update`, `nestedset:check`, `disposable:update`, `cloudflare:reload` and so on).

## Pages

| Page | URL | Packages |
| --- | --- | --- |
| Home: every package with a one-line description, its pkg.go.dev page and its demo | `/` | all |
| Address: il and ilçe selects, plate code and postal code rules | `/address` | turkiye |
| Validation: image captcha, Turnstile verified on the server, disposable email, HTML before and after sanitizing, XSS input cleaning | `/validation` | captcha, disposableemail, purifier, xssprotection |
| QR codes and barcodes (eight types, 1D and 2D), SVG and PNG | `/codes` | qrcode, barcode |
| Public holidays per year, Türkiye by default, business-day calculator | `/calendar` | holidays |
| Blog: Turkish slugs, Hashids URLs, breadcrumbs with JSON-LD, sortable columns, filters, cached queries, revisions, cross-model search, a category tree, `/en` and `/tr` URLs | `/posts`, `/tr/posts` | slug, hashids, breadcrumbs, columnsortable, modelfilter, querycache, revisionable, crosssearch, nestedset, localization |
| Insights: posts and views per month as server-side SVG charts | `/insights` | trend |
| Excel: export posts as XLSX or CSV, read an uploaded sheet | `/excel` | fastexcel |
| Redirect rules, a runtime rule form and the log of missing URLs | `/admin/redirects` | redirects |
| Visitor: user agent, browser and device, Cloudflare real IP, GeoIP of any address, initials avatars | `/visitor` | agent, browserdetect, cloudflare, geoip, avatar |
| Access: abilities and roles of the demo users side by side, with middleware examples | `/access` | bouncer, laratrust |
| GraphQL: example queries against the `/graphql` endpoint and their results | `/graphql-examples` | lighthouse |
| Payments and APIs: a Mollie payment, a PayPal order, an OpenAI request, geocoding | `/payments` | mollie, paypal, openai, geocoder |
| Notifications and mail: a demo message through each channel, a demo email through SendGrid | `/notifications` | telegram, whatsapp, twilio, netgsm, iletimerkezi, mutlucell, sendgrid |
| Web Push: subscribe this browser, send it an encrypted test notification through the `webpush` channel, unsubscribe | `/webpush` | webpush |
| Developer: a seeder and a migration generated from the live database, the log viewer, the fake logger | `/developer` | seedgen, migrationgen, logviewer, logfake |

Every page also uses breadcrumbs: the layout calls the `breadcrumbs` and `breadcrumbsJsonLd` view functions,
which render the trail of the matched route as HTML and as a JSON-LD `<script>`. Try
<http://127.0.0.1:8000/old-post> (a 301 from a seeded redirect rule) and any unknown URL (it shows up on
`/admin/redirects`).

## Nothing is sent by default

Providers without credentials are still installed, with placeholder credentials and their API URL pointed at a
dry-run recorder: a loopback HTTP server inside the application. The packages build and send their real
requests to it, and the pages show exactly what the provider would receive (method, path, headers with secrets
redacted, body). Nothing leaves your machine. To send for real, fill in the matching variables in `.env` (never
commit `.env`; only `.env.example` is in the repository). A page then sends only when you submit its form.

| Package | Variables |
| --- | --- |
| captcha | `CAPTCHA_SITE_KEY`, `CAPTCHA_SECRET` (and `CAPTCHA_DRIVER`) |
| mollie | `MOLLIE_KEY` |
| paypal | `PAYPAL_SANDBOX_CLIENT_ID`, `PAYPAL_SANDBOX_CLIENT_SECRET`, or `PAYPAL_LIVE_CLIENT_ID`, `PAYPAL_LIVE_CLIENT_SECRET` with `PAYPAL_MODE=live` |
| openai | `OPENAI_API_KEY` |
| geocoder | `NOMINATIM_USER_AGENT`, or one of `GOOGLE_MAPS_API_KEY`, `MAPBOX_ACCESS_TOKEN`, `OPENCAGE_API_KEY`, `HERE_API_KEY`, `BING_MAPS_API_KEY` |
| telegram | `TELEGRAM_BOT_TOKEN` (and `TELEGRAM_CHAT_ID` or a chat id in the form) |
| whatsapp | `WHATSAPP_PHONE_NUMBER_ID`, `WHATSAPP_ACCESS_TOKEN` |
| twilio | `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN` (or an API key pair), `TWILIO_FROM` |
| netgsm | `NETGSM_USERCODE`, `NETGSM_PASSWORD`, `NETGSM_HEADER` |
| iletimerkezi | `ILETIMERKEZI_KEY`, `ILETIMERKEZI_HASH`, `ILETIMERKEZI_SENDER` |
| mutlucell | `MUTLUCELL_USERNAME`, `MUTLUCELL_PASSWORD`, `MUTLUCELL_ORIGINATOR` |
| sendgrid | `SENDGRID_API_KEY` |
| webpush | `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` (create them with `go run . webpush:vapid`), optionally `VAPID_SUBJECT` |

Web Push is the one package without a dry-run recorder: a push subscription belongs to a real browser and its
vendor's push service, so the Web Push page sends nothing until you subscribe your own browser and press its send
button. Without VAPID keys the page explains how to create them and its buttons stay disabled.

Cloudflare's IP ranges come from the list bundled with the package; nothing is downloaded at startup.

## Public demo

The demo runs publicly at <https://godemo.ozkanozcan.com>. It is the same application with `DEMO_PUBLIC=true`
(off by default, so a local run behaves as described above):

- Every provider runs against the dry-run recorder, even if credentials were set, and the pages say that sending
  is disabled. The Web Push page refuses to subscribe or send, because the server would post to endpoints that
  visitors choose. GeoIP stays on the embedded test database; the log viewer and the scheduled downloads of the
  Cloudflare ranges and the disposable domain list are off.
- Inputs have maximum lengths, bodies are capped (64 KB, 1 MB spreadsheets of at most 200 rows checked by name
  and content, 16 KB GraphQL requests, 2 KB query strings) and GraphQL queries have depth and complexity limits.
  Visitors keep at most 50 posts (the oldest go first), 500 revisions and 50 redirect rules, and redirect targets
  must be paths on this site.
- The framework's throttle limits each client to 10 writes a minute, 30 image, export, generator or GraphQL
  requests a minute and 300 requests a minute in all. A client is its address as the framework resolves it
  (`r.IPNetwork()`: an IPv4 address, or the `/64` network of an IPv6 one): the demo trusts only private networks and Cloudflare's ranges as proxies, so a client cannot choose
  its address with an `X-Forwarded-For` header.
- Every response carries a Content-Security-Policy and the usual security headers, and every page shows a banner.
- Search engines may index the home page and the pages of the top navigation, on the canonical host only: the
  first entry of `DEMO_HOSTS` (otherwise `APP_URL`). Every other response, such as another host, a post, an
  image, an error or a form result, carries `X-Robots-Tag: noindex, follow`. `/robots.txt` allows the canonical
  host except the GraphQL endpoint and disallows everything on other hosts; `/sitemap.xml` and `/llms.txt` list
  the pages. Every page has a canonical link and Open Graph and Twitter tags; the home page also has JSON-LD.
- Cloudflare Web Analytics (cookieless) loads when `DEMO_ANALYTICS_TOKEN` is set; the CSP then also allows its beacon.
- The SQLite database lives on the container's ephemeral disk (a tmpfs). `demo:start` migrates it fresh, seeds it
  and starts the server on every start, and the server resets it in process every 6 hours.

It runs in a Docker container behind nginx and Cloudflare (visitor, Cloudflare proxy, nginx on the host,
container on `127.0.0.1`). The `Dockerfile` builds the static binary
(`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`) and runs it as `./app demo:start` on a distroless
`static` image, as the non-root user `65532`. Views, the GraphQL schema, the GeoIP test database, the migrations
and the time zone data are inside the binary; the only files read from disk are `public/` (in the image). The
image has no shell, so it has no `HEALTHCHECK`: probe `/up` from outside, which answers before the host check, the
rate limits and any database query.

```sh
docker build -t ozsuite-go-demo .
docker run -d --name ozsuite-go-demo --restart unless-stopped \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  --tmpfs /tmp --tmpfs /app/storage/app:uid=65532,gid=65532,mode=0700 \
  -p 127.0.0.1:8080:8080 --env-file /etc/ozsuite-go-demo.env \
  ozsuite-go-demo
```

Writable paths: `/app/storage/app` (the SQLite database and its `-wal` and `-shm` files; the directory must
exist and belong to uid 65532, which the tmpfs options do) and `/tmp` (upload spool and the files the packages
read from a path). Nothing else is written; the logs go to stderr (`LOG_CHANNEL` defaults to `stderr`). Instead of
the tmpfs, `-v <volume>:/app/storage` also works, as the image holds the `storage/` skeleton owned by 65532.

The framework reads `PORT` only on Laravel Cloud, and otherwise listens on `127.0.0.1:8000`. The image therefore
sets `SERVER_HOST=0.0.0.0` and `SERVER_PORT=8080` (`EXPOSE 8080`); publish the port on loopback for nginx.

Environment file, with a key made by `openssl rand -base64 32` (prefixed `base64:`) and never stored in the
repository:

```ini
APP_KEY=base64:<32 random bytes>
APP_ENV=production
APP_URL=https://godemo.ozkanozcan.com
DEMO_PUBLIC=true
DEMO_HOSTS=godemo.ozkanozcan.com
DEMO_ANALYTICS_TOKEN=<token>
DATABASE_URL=sqlite:storage/app/demo.sqlite
SESSION_DRIVER=database
SESSION_LIFETIME=60
CACHE_STORE=database
QUEUE_CONNECTION=sync
BROADCAST_CONNECTION=log
MAIL_MAILER=log
```

`DEMO_HOSTS` lists the hosts the application answers next to the host of `APP_URL`, comma separated (an entry may
be `*.example.com`); the first entry is the canonical host.

Trusted proxies: `DEMO_TRUSTED_PROXIES` (comma separated addresses and CIDR networks) sets the proxies whose
`X-Forwarded-*` headers are trusted. Left empty, the default is the private and loopback networks, which include
the Docker bridge gateway nginx connects through, plus Cloudflare's ranges, so no setting is needed here. nginx
must pass the chain on with `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;` and
`proxy_set_header X-Forwarded-Proto $scheme;`. The client is then the last address in the chain that is not a
trusted proxy, which is the address Cloudflare saw.

## Test keys and test data

- **Captcha.** Without keys the app uses Cloudflare's documented Turnstile
  [test keys](https://developers.cloudflare.com/turnstile/troubleshooting/testing/) and verifies tokens against
  the dry-run recorder, so the form works offline. Cloudflare's widget script is loaded only when real keys are
  set. The image captcha is drawn by the package itself.
- **GeoIP.** `resources/geoip/GeoIP2-City-Test.mmdb` is MaxMind's tiny test database (fake records), embedded in
  the binary; see `resources/geoip/README.md`. Try `81.2.69.142` or `89.160.20.112`. For real lookups run
  `go run . geoip:update` with a MaxMind account and set `GEOIP_DATABASE_PATH`.
- **GraphQL.** The schema is `resources/graphql/schema.graphql`, embedded in the binary.
- **Log viewer.** It is on in the `local` and `testing` environments. `LOG_CHANNEL=stderr,daily` writes the files
  it reads to `storage/logs`. In production it stays off unless `LOGVIEWER_ENABLED=true`, and then only the demo
  admin may open it.

## Packages from the Go module proxy

Every adapter comes from the Go module proxy by its tagged version (`laravelgo/<package>/vX.Y.Z`), listed in
`go.mod`. To try local changes to a package, add a temporary `replace` directive or a `go.work` file that points
at a checkout; do not commit it.

## Tests and checks

```shell
go test ./...
go vet ./...
gofmt -l .
```

The feature tests boot the application with the framework's testing client (`laraveltest`) on an in-memory
SQLite database. They check that every page answers 200 and that each of the 45 packages works through its page
or its service: Turkish slugs (`Çalışma Şekli` becomes `calisma-sekli`), Hashids round trips, the Turkish
holidays of 2026 (including 2026-03-20), captcha answers, the 301 of `/old-post`, the GeoIP test addresses, the
role matrix, GraphQL queries, the exact provider request of every payment, API and notification call, log lines
through logfake, and more. No test touches the network: providers answer from the dry-run recorder.

## Project layout

- `bootstrap/app.go`: the application options (packages, middleware, views, SQLite, migrations, seeders).
- `ozsuite/`: the package list (`packages.go` and one `area_*.go` per group of pages), the catalog of the home
  page, the breadcrumb definitions, the navigation and the dry-run recorder with the demo defaults.
- `routes/`: one file per group of pages; `handlers/`: one package per resource.
- `models/`: `User`, `Post` (slug hooks, revisions), `Category` (nested set) and `Visitor` (the notifiable of the Web
  Push page, kept in the session).
- `notifications/`, `integrations/`: the demo notification and mail, and the capture of recorded requests.
- `database/`: migrations and the demo seeders.
- `resources/views/`: the views; `resources/geoip/`, `resources/graphql/`: embedded test data; `public/`: CSS and
  JavaScript.

The application started from the official Laravel Go application skeleton (v0.1.1), with the Inertia and React
frontend removed and SQLite instead of PostgreSQL.

## Support and collaboration

I build and maintain these packages. If you need support, a custom port of a Laravel package, or help moving a
project to Laravel Go, I am available for consulting and collaboration: [get in touch](https://ozkanozcan.com/#contact).

## License

MIT, see [LICENSE.md](LICENSE.md). Author: Özkan Özcan.
