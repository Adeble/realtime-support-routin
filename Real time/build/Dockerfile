FROM golang:1.21 as builder
WORKDIR /app
COPY . .
RUN go mod download && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /router ./cmd/router

FROM gcr.io/distroless/base-debian12
COPY --from=builder /router /router
ENV KAFKA_BROKERS=localhost:9092 \
    KAFKA_TOPIC_IN=tickets.incoming \
    KAFKA_TOPIC_PREFIX_OUT=agent.queues.
ENTRYPOINT ["/router"]
