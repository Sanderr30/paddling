# syntax=docker/dockerfile:1

FROM liquibase/liquibase:5.0.2 AS migrations
RUN lpm add postgresql --global
COPY --from=schema /changelog/ /liquibase/changelog/db/changelog/

FROM node:24-bookworm-slim AS web-build
WORKDIR /web
COPY --from=frontend /package.json /package-lock.json ./
RUN npm ci
COPY --from=frontend /index.html /vite.config.js ./
COPY --from=frontend /src/ ./src/
RUN npm run build -- --outDir /build/static

FROM golang:1.26-bookworm AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /build/paddling ./cmd/paddling

FROM scratch AS api
COPY --from=go-build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-build /build/paddling /paddling
COPY --from=web-build /build/static/ /srv/static/
USER 65532:65532
ENV STATIC_DIR=/srv/static
EXPOSE 8081
ENTRYPOINT ["/paddling"]
