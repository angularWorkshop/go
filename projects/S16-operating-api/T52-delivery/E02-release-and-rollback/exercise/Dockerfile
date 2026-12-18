FROM golang:1.27.4-bookworm@sha256:ce59b41415e2524ae99926fe1f37ce48ba8c194dcbd2a56a65436cdcefa2bd34 AS build
WORKDIR /src
COPY go.mod go.sum main.go version.go ./
COPY vendor/ ./vendor/
RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -mod=vendor -trimpath -o /app .
FROM scratch
COPY --from=build /app /app
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/app"]
