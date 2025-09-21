package kafka

import "github.com/IBM/sarama"

type Producer struct { p sarama.SyncProducer }

func NewProducer(brokers []string) (*Producer, error) {
  cfg := sarama.NewConfig()
  cfg.Producer.Return.Successes = true
  p, err := sarama.NewSyncProducer(brokers, cfg)
  if err != nil { return nil, err }
  return &Producer{p: p}, nil
}

func (pr *Producer) Send(topic string, key, value []byte) error {
  msg := &sarama.ProducerMessage{Topic: topic, Key: sarama.ByteEncoder(key), Value: sarama.ByteEncoder(value)}
  _, _, err := pr.p.SendMessage(msg)
  return err
}

func (pr *Producer) Close() error { return pr.p.Close() }
