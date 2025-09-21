package routing

import (
  "encoding/json"
  "math"
  "strings"
  "time"
)

type Ticket struct {
  ID           string  `json:"id"`
  CustomerTier string  `json:"customerTier"`
  Lang         string  `json:"lang"`
  Category     string  `json:"category"`
  Sentiment    float64 `json:"sentiment"`
  Priority     int     `json:"priority"`
}

type Assignment struct {
  TicketID string  `json:"ticketId"`
  Queue    string  `json:"queue"`
  Agent    string  `json:"agent"`
  Score    float64 `json:"score"`
  TS       int64   `json:"ts"`
}

var queueMap = map[string][]string{
  "payments": {"queue.payments.uk", "queue.payments.latam"},
  "cards":    {"queue.cards.uk"},
  "kyc":      {"queue.kyc.global"},
}

func score(t Ticket, queue string) float64 {
  base := 0.5
  if t.CustomerTier == "premium" { base += 0.2 }
  if strings.Contains(queue, "latam") && t.Lang == "es" { base += 0.15 }
  base += math.Max(0, (float64(5-t.Priority))*0.05)
  base += t.Sentiment * 0.1
  if base > 1 { base = 1 }
  return base
}

func Route(t Ticket) Assignment {
  queues := queueMap[t.Category]
  bestQ, bestS := "queue.general", -1.0
  for _, q := range queues {
    s := score(t, q)
    if s > bestS { bestS, bestQ = s, q }
  }
  agent := pickAgent(bestQ)
  return Assignment{TicketID: t.ID, Queue: bestQ, Agent: agent, Score: bestS, TS: time.Now().UnixMilli()}
}

func pickAgent(queue string) string {
  switch queue {
  case "queue.payments.latam": return "carla"
  case "queue.payments.uk": return "james"
  case "queue.cards.uk": return "maria"
  case "queue.kyc.global": return "anil"
  default: return "any"
  }
}

func MarshalAssignment(a Assignment) ([]byte, error) { return json.Marshal(a) }
func UnmarshalTicket(b []byte) (Ticket, error) {
  var t Ticket
  err := json.Unmarshal(b, &t)
  return t, err
}
