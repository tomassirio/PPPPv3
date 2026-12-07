# Built for linux/arm64 (the Turing Pi) from any machine: Go cross-compiles, so the build stage runs
# natively and skips QEMU. When libmgba joins (cgo), this becomes a native arm64 build stage.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS TARGETARCH PPPP_VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$PPPP_VERSION" -o /pppp3 ./cmd/pppp3

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pppp3 /pppp3
EXPOSE 8080
ENTRYPOINT ["/pppp3"]
CMD ["brain"]
