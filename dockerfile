FROM golang:1.26-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o server

FROM alpine
RUN apk add --no-cache curl iputils
COPY --from=build /app/net-watchdog /net-watchdog
CMD ["/server"]
