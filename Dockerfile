FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/ ./web/

RUN CGO_ENABLED=0 go build -o /app/web_lab3 ./cmd

FROM scratch
WORKDIR /app

COPY --from=builder /app/web_lab3 ./web_lab3
COPY web/static/ ./web/static/
COPY db/ ./db/

EXPOSE 8080
CMD ["/app/web_lab3"]
