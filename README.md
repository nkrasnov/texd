# texd

A lightweight, single-binary blog engine. Start the binary, open `/cms`, write
an article, hit publish — it's live.

## Features

- Single static Go binary — no external runtime dependencies.
- Server-rendered HTML for readers; a minimal vanilla HTML/CSS/JS admin interface (no framework).
- SQLite storage (pure-Go driver, no CGO), WAL mode.
- Markdown with code syntax highlighting (goldmark + chroma).
- Drafts, publish/unpublish, categories, and tags.
- Visitor tracking (IP, page, referrer, user agent) with a filterable analytics view.
- An About page with contact links, editable from the CMS profile.
- RSS feed at `/feed.xml`.
- Image upload, served from `/assets`.
- CMS at `/cms`, protected by password (argon2id), sessions, CSRF, rate limiting.
- TLS: off (reverse proxy), manual certificates, or Let's Encrypt autocert.

## Quick start

```sh
go build -o texd ./cmd/texd
./texd --init   # creates the database and prints the admin password
./texd          # serves on :8080
```

Open `http://localhost:8080/cms`, sign in as `admin` with the printed password,
and change it under Profile.

## CLI flags

```
--addr      HTTP(S) listen address            (default ":8080")
--domain    canonical base URL, e.g. https://example.com
--tls       off | autocert | manual            (default "off")
--cert-dir  certificate directory              (default "<data-dir>/certs")
--data-dir  data directory (DB + assets)       (default "./data")
--init      create DB + admin and exit
```

## Deployment

Point your domain's A record at the machine running texd.

- **Reverse proxy (recommended):** `./texd --domain https://example.com` behind
  Caddy/Nginx/Cloudflare, which terminate TLS.
- **Autocert:** `./texd --tls autocert --domain https://example.com` (binds
  ports 80 and 443).
- **Manual certs:** place `cert.pem` and `key.pem` in `--cert-dir`, run with
  `--tls manual`.

For multiple domains, run one texd instance per domain and route with a reverse
proxy.

## Building

Requires Go 1.26+ (the pure-Go SQLite driver) and, for frontend changes, Node 18+.

The built CMS (vanilla HTML/CSS/JS) is committed in `internal/cmsui/dist`, so `go build` works out
of the box. To rebuild it after frontend changes:

```sh
cd web/cms
npm install
npm run build   # outputs to internal/cmsui/dist
```

## Development

```sh
go test ./...
```

Frontend dev server (Vite, serves the frontend only):

```sh
cd web/cms
npm run dev
```

For a full local stack, run `./texd` — the binary serves the API and the
embedded CMS on `:8080`.

## License

MIT
