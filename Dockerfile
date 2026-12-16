FROM golang:1.27.5-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pul-food ./cmd/pul-food

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/pul-food /pul-food

EXPOSE 50051

USER nonroot:nonroot

ENTRYPOINT ["/pul-food"]
