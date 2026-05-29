FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY . ./
RUN go test ./... && go build -o orders-api .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/orders-api /app/orders-api
EXPOSE 8080
ENTRYPOINT ["/app/orders-api"]
