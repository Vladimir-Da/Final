FROM golang:1.24.4-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o tasklist ./main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/tasklist .
COPY --from=builder /app/web ./web
COPY --from=builder /app/scheduler.db ./
EXPOSE 7540
CMD ["/app/tasklist"]
