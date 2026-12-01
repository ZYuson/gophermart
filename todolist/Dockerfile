# ---------- 第 1 阶段：构建 ----------
FROM golang:1.26-alpine AS build

ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/todolist .

# ---------- 第 2 阶段：运行 ----------
FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -H -u 10001 app

ENV TZ=Asia/Shanghai
WORKDIR /app

COPY --from=build /out/todolist /app/todolist
COPY etc/todolist-api.yaml /app/etc/todolist-api.yaml

USER app
EXPOSE 8888

ENTRYPOINT ["/app/todolist"]
CMD ["-f", "etc/todolist-api.yaml"]