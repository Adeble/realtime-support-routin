package main

import (
  "encoding/json"
  "log"
  "math/rand"
  "time"

  "github.com/IBM/sarama"
)

type Ticket struct {
  ID           string  `json:"id"`
  CustomerTier string  `json:"customerTier"`
  Lang         string  `json:"lang"`
  Category     string  `json:"category"`
  Sentiment    float64 `json:"sentiment"`
  Priority     int     `json:"priority"`
}

func main() {
  brokers := []string{"localhost:9092"}
  topic := "tickets.incoming"
  cfg := sarama.NewConfig()
  cfg.Producer.Return.Successes = true
  prod, err := sarama.NewSyncProducer(brokers, cfg)
  if err != nil { panic(err) }
  defer prod.Close()

  rand.Seed(time.Now().UnixNano())
  langs := []string{"en","es","fr"}
  cats := []string{"payments","cards","kyc"}
  tiers := []string{"standard","premium"}

  for i := 0; i < 20; i++ {
    t := Ticket{
      ID:           randomID(),
      CustomerTier: tiers[rand.Intn(len(tiers))],
      Lang:         langs[rand.Intn(len(langs))],
      Category:     cats[rand.Intn(len(cats))],
      Sentiment:    rand.Float64(),
      Priority:     1 + rand.Intn(5),
    }
    b, _ := json.Marshal(t)
    _, _, err := prod.SendMessage(&sarama.ProducerMessage{Topic: topic, Key: sarama.StringEncoder(t.ID), Value: sarama.ByteEncoder(b)})
    if err != nil { log.Printf("send err: %v", err) }
    time.Sleep(300 * time.Millisecond)
  }
}

func randomID() string {
  const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
  b := make([]byte, 8)
  for i := range b { b[i] = letters[rand.Intn(len(letters))] }
  return string(b)
}
