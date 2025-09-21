package kafka

import (
  "context"
  "log"
  "github.com/IBM/sarama"
)

type Handler func(ctx context.Context, key, value []byte) error

type Consumer struct { group sarama.ConsumerGroup }

func NewConsumer(brokers []string, groupID string) (*Consumer, error) {
  cfg := sarama.NewConfig()
  cfg.Version = sarama.V3_5_0_0
  cfg.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRange
  cg, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
  if err != nil { return nil, err }
  return &Consumer{group: cg}, nil
}

type consumerGroupHandler struct{ h Handler }

func (consumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (consumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }
func (cgh consumerGroupHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
  for msg := range claim.Messages() {
    if err := cgh.h(sess.Context(), msg.Key, msg.Value); err != nil {
      log.Printf("handler error: %v", err)
    } else {
      sess.MarkMessage(msg, "")
    }
  }
  return nil
}

func (c *Consumer) Run(ctx context.Context, topics []string, h Handler) error {
  handler := consumerGroupHandler{h: h}
  for {
    if err := c.group.Consume(ctx, topics, handler); err != nil { return err }
    if ctx.Err() != nil { return ctx.Err() }
  }
}
