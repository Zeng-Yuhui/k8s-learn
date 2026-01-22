# 构建阶段
FROM golang:1.21-bookworm AS builder
WORKDIR /src
COPY . .
RUN go build -o main main.go

# 运行阶段
FROM debian:bookworm-slim
COPY --from=builder /src/main /main
EXPOSE 3000
ENTRYPOINT ["/main"]
