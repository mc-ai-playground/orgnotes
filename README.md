# orgnotes

A minimal, self-contained web application for taking notes in **org-mode** format.

- Single static Go binary — no runtime dependencies, no database
- Notes stored as plain `.org` files on disk (human-friendly filenames derived from title)
- Each note has a stable, title-derived URL (`/note/my-note-title`)
- Live split-pane preview with org-mode rendering
- Uses **pandoc** for rendering when available, falls back to a built-in renderer
- Dark and light themes, mobile-friendly UI

---

## Build

```bash
# Fetch dependencies (once, after cloning or after go.mod changes)
make deps

# Build for current platform
make build

# Cross-compile
make build-linux        # Linux amd64
make build-mac-arm      # macOS Apple Silicon
make build-mac-amd      # macOS Intel
```

Requires **Go 1.21+**.

---

## Run

```bash
./orgnotes
# Listening on :8080, notes stored in ./notes/

./orgnotes --addr :3000 --dir /home/user/org-notes
```

### Flags

| Flag     | Default   | Description                   |
|----------|-----------|-------------------------------|
| `--addr` | `:8080`   | TCP address to listen on      |
| `--dir`  | `./notes` | Directory to store note files |

---

## Note storage

Each note is a single `.org` file. The filename is derived from the note title
(e.g. `meeting_notes.org`). Metadata is inferred from the file:

| Source              | Used for                         |
|---------------------|----------------------------------|
| `#+TITLE:`          | Title shown in UI and sidebar    |
| `#+CREATED:`        | Creation timestamp (written once on first save) |
| File mtime          | Last-updated timestamp           |
| Filename stem       | URL slug (`meeting_notes` → `/note/meeting-notes`) |

Notes are plain text — back them up with `cp`, `rsync`, or `git`.

---

## Optional: pandoc

Install [pandoc](https://pandoc.org/installing.html) for higher-fidelity org-mode rendering.
If `pandoc` is not in `$PATH`, orgnotes uses its built-in renderer automatically.

```bash
sudo apt install pandoc   # Debian / Ubuntu
brew install pandoc       # macOS
```

---

## URLs

| Route          | Description             |
|----------------|-------------------------|
| `/`            | Home / note list        |
| `/new`         | Create new note         |
| `/note/<slug>` | Read a note             |
| `/edit/<slug>` | Edit a note             |
| `/api/save`    | POST — create or update |
| `/api/delete`  | POST — delete a note    |
| `/api/preview` | POST — render preview   |

---

## Keyboard shortcuts

| Key              | Action    |
|------------------|-----------|
| `Ctrl+S` / `⌘S` | Save note |

---

## Deployment

orgnotes is a single binary that speaks plain HTTP. It is designed to run behind
a reverse proxy that handles TLS termination. The app uses only relative URLs
internally, so no domain configuration is required.

### Reverse proxy notes

- **Client body size** — the `/api/save` endpoint POSTs the full note body.
  Raise your proxy's limit to at least **10 MB** to avoid 413 errors on large notes.
- **Timeouts** — `/api/preview` may invoke pandoc, which can be slow.
  Set `proxy_read_timeout` / equivalent to at least **60 s**.
- **WebSockets** — not used; no special configuration needed.
- **Subpath deployment** — not currently supported. Deploy at the root path
  (`https://notes.example.com/`, not `https://example.com/notes/`).

---

### Docker Compose + Traefik

The recommended production setup. Traefik handles TLS via Let's Encrypt
automatically.

**`docker-compose.yml`**

```yaml
services:
  traefik:
    image: traefik:v3.0
    restart: unless-stopped
    command:
      - --providers.docker=true
      - --providers.docker.exposedbydefault=false
      - --entrypoints.web.address=:80
      - --entrypoints.websecure.address=:443
      - --entrypoints.web.http.redirections.entrypoint.to=websecure
      - --entrypoints.web.http.redirections.entrypoint.scheme=https
      - --certificatesresolvers.letsencrypt.acme.tlschallenge=true
      - --certificatesresolvers.letsencrypt.acme.email=you@example.com
      - --certificatesresolvers.letsencrypt.acme.storage=/letsencrypt/acme.json
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - letsencrypt:/letsencrypt

  orgnotes:
    image: orgnotes:latest   # build locally — see below
    restart: unless-stopped
    volumes:
      - notes:/notes
    command: ["--addr", ":8080", "--dir", "/notes"]
    labels:
      - traefik.enable=true
      - traefik.http.routers.orgnotes.rule=Host(`notes.example.com`)
      - traefik.http.routers.orgnotes.entrypoints=websecure
      - traefik.http.routers.orgnotes.tls.certresolver=letsencrypt
      - traefik.http.services.orgnotes.loadbalancer.server.port=8080
      # Raise body limit for large notes
      - traefik.http.middlewares.orgnotes-limit.buffering.maxRequestBodyBytes=10485760
      - traefik.http.routers.orgnotes.middlewares=orgnotes-limit

volumes:
  notes:
  letsencrypt:
```

**`Dockerfile`**

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /src
COPY . .
RUN go mod download && \
    CGO_ENABLED=0 go build -ldflags "-s -w" -o /orgnotes .

FROM scratch
COPY --from=builder /orgnotes /orgnotes
ENTRYPOINT ["/orgnotes"]
```

Build and start:

```bash
docker build -t orgnotes:latest .
docker compose up -d
```

Replace `notes.example.com` and `you@example.com` with your actual domain and
email. Make sure port 80 and 443 are open in your firewall — Let's Encrypt
requires port 80 for the initial HTTP challenge redirect.

---

### nginx

```nginx
server {
    listen 443 ssl;
    server_name notes.example.com;

    ssl_certificate     /etc/letsencrypt/live/notes.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/notes.example.com/privkey.pem;

    # Raise limit for large notes
    client_max_body_size 10m;

    location / {
        proxy_pass         http://127.0.0.1:8080;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
        # Allow time for pandoc rendering
        proxy_read_timeout 60s;
    }
}

# Redirect HTTP → HTTPS
server {
    listen 80;
    server_name notes.example.com;
    return 301 https://$host$request_uri;
}
```

---

### Caddy

Caddy handles TLS automatically with no extra configuration.

**`Caddyfile`**

```
notes.example.com {
    reverse_proxy localhost:8080 {
        # Allow time for pandoc rendering
        transport http {
            response_header_timeout 60s
        }
    }

    # Raise limit for large notes (Caddy default is 0 = unlimited, shown for clarity)
    request_body {
        max_size 10MB
    }
}
```
