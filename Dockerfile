FROM golang:1.27.5-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/orleon-receptionist ./cmd/receptionist

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /out/orleon-receptionist /usr/local/bin/orleon-receptionist
COPY examples ./examples
COPY web ./web
RUN mkdir -p /data && chown appuser:appuser /data
USER appuser
ENV PORT=8080 CONFIG_PATH=/app/examples/auto-dealer.json LEADS_PATH=/data/leads.jsonl
EXPOSE 8080
ENTRYPOINT ["orleon-receptionist"]
