# syntax=docker/dockerfile:1

FROM liquibase/liquibase:5.0.2 AS migrations
RUN lpm add postgresql --global
COPY backend/db/changelog/ /liquibase/changelog/db/changelog/

FROM node:24-bookworm-slim AS web-build
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-bookworm AS go-build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/cmd/ ./cmd/
COPY backend/internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /build/paddling ./cmd/paddling

FROM scratch AS api
COPY --from=go-build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-build /build/paddling /paddling
COPY --from=web-build /web/dist/ /srv/static/
USER 65532:65532
ENV STATIC_DIR=/srv/static
EXPOSE 8081
ENTRYPOINT ["/paddling"]
