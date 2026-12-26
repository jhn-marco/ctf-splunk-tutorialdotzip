# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ticketing ./cmd/ticketing \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/syncportfolio ./cmd/syncportfolio \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/writeup ./cmd/writeup

FROM alpine:3.20
RUN apk add --no-cache ca-certificates git openssh-client su-exec \
    && adduser -D -u 1000 -h /home/app app
WORKDIR /app
COPY --from=build /out/ticketing /out/syncportfolio /out/writeup /usr/local/bin/
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh
COPY --from=build /src/.gitignore ./
COPY --from=build /src/docs/templates ./docs/templates
COPY --from=build /src/samples ./samples
COPY --from=build /src/ctf ./ctf
COPY --from=build /src/tickets ./tickets
RUN mkdir -p /writeups && chown -R app:app /app /writeups

ENV TICKETS_DIR=/app/tickets \
    PORTFOLIO_DIR=/writeups \
    CTF_CONTENT_DIR=/app/ctf \
    HOST=0.0.0.0 \
    PORT=8080 \
    HOME=/home/app \
    APP_UID=1000 \
    APP_GID=1000

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["ticketing"]
