FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags="-s -w" -o /out/event-generator ./cmd/event-generator

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/event-generator /usr/local/bin/event-generator
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/event-generator"]
