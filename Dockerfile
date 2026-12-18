# Multi-stage: construye api y camas-sim en la misma imagen.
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
EXPOSE 8080 8081
# Por defecto arranca la API; compose sobrescribe el comando para camas-sim.
ENTRYPOINT ["/usr/local/bin/api"]
CMD ["-addr", ":8080", "-camas", "http://camas-sim:8081"]
