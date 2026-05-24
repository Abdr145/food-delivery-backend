FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG APP_PATH=.
RUN go build -o /bin/app ${APP_PATH}

FROM alpine:3.21

WORKDIR /app
COPY --from=builder /bin/app /app/app
COPY --from=builder /app/frontend /app/frontend

EXPOSE 8080 8081

CMD ["/app/app"]
