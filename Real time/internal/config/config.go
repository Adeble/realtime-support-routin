package config

import "os"

type Config struct {
  Brokers          string
  TopicIn          string
  TopicOutPrefix   string
  Strategy         string
  EnableCassandra  bool
}

func getenv(k, def string) string {
  if v := os.Getenv(k); v != "" { return v }
  return def
}

func Load() Config {
  return Config{
    Brokers:         getenv("KAFKA_BROKERS", "localhost:9092"),
    TopicIn:         getenv("KAFKA_TOPIC_IN", "tickets.incoming"),
    TopicOutPrefix:  getenv("KAFKA_TOPIC_PREFIX_OUT", "agent.queues."),
    Strategy:        getenv("ROUTING_STRATEGY", "priority_skills"),
    EnableCassandra: getenv("ENABLE_CASSANDRA", "false") == "true",
  }
}
