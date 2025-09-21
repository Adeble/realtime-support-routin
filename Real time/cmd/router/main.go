package main

import (
  "context"
  "fmt"
  "log"
  "os/signal"
  "strings"
  "syscall"

  icfg "github.com/adeola-akinsiku/monzo-realtime-support-routing/internal/config"
  ikaf "github.com/adeola-akinsiku/monzo-realtime-support-routing/internal/kafka"
  iroute "github.com/adeola-akinsiku/monzo-realtime-support-routing/internal/routing"
)

func main() {
  cfg := icfg.Load()
  brokers := strings.Split(cfg.Brokers, ",")

  prod, err := ikaf.NewProducer(brokers)
  if err != nil { log.Fatalf("producer: %v", err) }
  defer prod.Close()

  cons, err := ikaf.NewConsumer(brokers, "router-service")
  if err != nil { log.Fatalf("consumer: %v", err) }

  ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
  defer stop()

  log.Printf("router-service up; brokers=%s in=%s outPrefix=%s", cfg.Brokers, cfg.TopicIn, cfg.TopicOutPrefix)

  handler := func(ctx context.Context, key, value []byte) error {
    t, err := iroute.UnmarshalTicket(value)
    if err != nil { return fmt.Errorf("bad ticket: %w", err) }
    a := iroute.Route(t)
    outTopic := cfg.TopicOutPrefix + a.Queue
    payload, _ := iroute.MarshalAssignment(a)
    if err := prod.Send(outTopic, []byte(a.TicketID), payload); err != nil { return err }
    log.Printf("assigned ticket=%s -> queue=%s agent=%s score=%.2f", a.TicketID, a.Queue, a.Agent, a.Score)
    return nil
  }

  if err := cons.Run(ctx, []string{cfg.TopicIn}, handler); err != nil {
    if ctx.Err() == nil { log.Printf("consume error: %v", err) }
  }
}
