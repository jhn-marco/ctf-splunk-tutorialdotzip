# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ticketing ./cmd/ticketing \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/syncportfolio ./cmd/syncportfolio \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/writeup ./cmd/writeup

FROM alpine:3.20
RUN apk add --no-cache ca-certificates git openssh-client \
    && adduser -D -u 1000 -h /home/app app
WORKDIR /app
COPY --from=build /out/ticketing /out/syncportfolio /out/writeup /usr/local/bin/
COPY --from=build /src/docs/templates ./docs/templates
COPY --from=build /src/samples ./samples
COPY --from=build /src/tickets ./tickets
RUN mkdir -p /writeups && chown -R app:app /app /writeups

ENV TICKETS_DIR=/app/tickets \
    PORTFOLIO_DIR=/writeups \
    CTF_CONTENT_DIR=/app/samples/ctf \
    HOST=0.0.0.0 \
    PORT=8080 \
    HOME=/home/app

USER app
EXPOSE 8080
CMD ["ticketing"]
