FROM node:24-alpine AS styles
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY web/scss/ ./web/scss/
RUN npm run css:build


FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/ ./web/

RUN go generate ./web/views/...
RUN CGO_ENABLED=0 go build -o /app/web_lab3 ./cmd


FROM scratch
WORKDIR /app

COPY --from=builder /app/web_lab3 ./web_lab3
COPY web/static/ ./web/static/
COPY --from=styles /app/web/static/css/main.css ./web/static/css/main.css
COPY db/ ./db/

USER 65532:65532
EXPOSE 4000
CMD ["/app/web_lab3"]
