package x_kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string, topic string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *Producer) Publish(ctx context.Context, msg []byte) error {
	err := p.writer.WriteMessages(ctx, kafka.Message{Value: msg})
	if err != nil {
		log.Printf("❌ Kafka publish failed: %v", err)
	}
	return err
}
