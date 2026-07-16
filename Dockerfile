FROM golang:1.25-alpine AS builder

WORKDIR /src

ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn
ENV GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bill-app .

############################################

FROM alpine:3.20

RUN apk add --no-cache \
    ca-certificates \
    tzdata

WORKDIR /

COPY --from=builder /bill-app /usr/local/bin/bill-app

# 这一句必须有！！！！！
COPY web /web

EXPOSE 8080

ENTRYPOINT ["bill-app"]
