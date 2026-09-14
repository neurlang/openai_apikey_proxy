## Stage 1: Build the Go binary in Alpine
FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /build/openaiapikeyproxy ./cmd/openaiapikeyproxy

## Stage 2: Minimal scratch image
FROM scratch

COPY --from=builder /build/openaiapikeyproxy /openaiapikeyproxy

COPY ./configs/prod_config.json /configs/config.json

EXPOSE 18585
EXPOSE 28585

ENTRYPOINT ["/openaiapikeyproxy"]
CMD ["--configfile", "/configs/config.json"]
