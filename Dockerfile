FROM sqlc/sqlc:latest AS sqlc
WORKDIR /app
COPY . .
RUN ["/workspace/sqlc", "generate", "--no-remote"]

FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /app
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o api-bin ./bin/serve

FROM alpine:3.25 AS prod
RUN apk add --no-cache tzdata && \
    addgroup -S appgroup && \
    adduser -S appuser -G appgroup
USER appuser
COPY --from=build /app/api-bin /app/api-bin
ARG BUILD_TIME
ENV API_BUILD_TIME=$BUILD_TIME
WORKDIR /app
CMD ["./api-bin"]
