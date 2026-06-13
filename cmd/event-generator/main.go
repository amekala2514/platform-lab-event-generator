package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amekala2514/platform-lab-event-generator/internal/handlers"
	"github.com/amekala2514/platform-lab-event-generator/internal/producer"
)

func main() {
	brokers := getenv("KAFKA_BROKERS", "kafka.data-streaming.svc.cluster.local:9092")
	topic := getenv("KAFKA_TOPIC", "raw-events")
	addr := getenv("LISTEN_ADDR", ":8080")

	p, err := producer.New(brokers, topic)
	if err != nil {
		log.Fatalf("producer init: %v", err)
	}
	defer p.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handlers.Healthz)
	mux.HandleFunc("/events", handlers.Events(p))
	mux.HandleFunc("/generate", handlers.Generate(p))

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Printf("event-generator listening on %s, brokers=%s topic=%s", addr, brokers, topic)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
