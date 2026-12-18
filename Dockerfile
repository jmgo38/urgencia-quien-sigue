# Multi-stage: misma imagen con bins api y camas-sim (Compose / Railway).
FROM golang:1.22-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/camas-sim ./cmd/camas-sim

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget \
 && adduser -D -H -u 10001 app
USER app
WORKDIR /home/app
COPY --from=build /out/api /usr/local/bin/api
COPY --from=build /out/camas-sim /usr/local/bin/camas-sim
# Railway inyecta PORT; los bins leen $PORT y $CAMAS_URL.
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
# Sin args: api usa $PORT y $CAMAS_URL (o defaults locales).
CMD []
