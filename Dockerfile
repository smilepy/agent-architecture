FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/claw-server ./cmd/claw-server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/claw-worker ./cmd/claw-worker
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/claw ./cmd/claw

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /bin/claw-server /bin/claw-server
COPY --from=builder /bin/claw-worker /bin/claw-worker
COPY --from=builder /bin/claw /bin/claw
USER nonroot:nonroot
ENTRYPOINT ["/bin/claw-server"]
