# ── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.21-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /orgnotes .

# ── Final stage ──────────────────────────────────────────────────────────────
FROM debian:bookworm-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends pandoc \
 && rm -rf /var/lib/apt/lists/*

COPY --from=builder /orgnotes /orgnotes

EXPOSE 8080
ENTRYPOINT ["/orgnotes"]
CMD ["--addr", ":8080", "--dir", "/notes"]
