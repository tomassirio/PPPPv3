# Built natively on the target's arch (CI: an arm64 runner for the Turing Pi): libmgba is C and
# linked through cgo, so no cross-compiling. The binary is static (musl), so distroless/static runs it.
FROM golang:1.26-alpine AS build
ARG PPPP_VERSION=dev
RUN apk add --no-cache build-base cmake curl
WORKDIR /src
COPY third_party/mgba.sh third_party/
RUN third_party/mgba.sh
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath \
    -ldflags "-s -w -linkmode external -extldflags -static -X main.version=$PPPP_VERSION" \
    -o /pppp3 ./cmd/pppp3

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pppp3 /pppp3
EXPOSE 8080
ENTRYPOINT ["/pppp3"]
CMD ["brain"]
