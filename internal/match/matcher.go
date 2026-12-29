package match

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"match-engine/internal/order"
	"match-engine/internal/x_kafka"
)

func StartMatcher(brokers []string) {
	producer := x_kafka.NewProducer(brokers, "settle-topic")
	x_kafka.StartConsumer(brokers, "order-topic", "match-group", func(msg []byte) {
		var o order.Order
		if err := json.Unmarshal(msg, &o); err != nil {
			log.Printf("❌ Decode order: %v", err)
			return
		}

		log.Printf("⚙️ 撮合引擎处理中: %s %s %.2f@%.2f", o.Side, o.Symbol, o.Quantity, o.Price)

		o.Status = "MATCHED"
		data, _ := json.Marshal(o)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := producer.Publish(ctx, data); err != nil {
			log.Printf("❌ Publish settlement event: %v", err)
		}
	})
}
