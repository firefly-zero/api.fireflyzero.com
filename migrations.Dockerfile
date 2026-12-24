FROM golang:1.27.5-alpine3.25 AS build
ADD . /app
WORKDIR /app
RUN CGO_ENABLED=0 go build -o migrations-bin ./migrations

FROM alpine:3.25 AS prod
COPY --from=build /app/migrations-bin .
COPY migrations ./migrations
CMD ["./migrations-bin", "up"]
