FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go env -w GOPROXY=https://proxy.golang.org,direct && \
    go mod tidy && \
    go mod download
RUN go build -o /agnos ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=build /agnos /agnos
EXPOSE 8080
CMD ["/agnos"]
