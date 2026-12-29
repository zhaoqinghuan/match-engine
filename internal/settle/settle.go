package settle

import (
	"encoding/json"
	"log"
	"match-engine/internal/order"
	"match-engine/internal/x_kafka"
)

func StartSettlement(brokers []string) {
	x_kafka.StartConsumer(brokers, "settle-topic", "settle-group", func(msg []byte) {
		var o order.Order
		if err := json.Unmarshal(msg, &o); err != nil {
			log.Printf("❌ Decode match result: %v", err)
			return
		}
		log.Printf("💰 清算完成: %s 已撮合，金额=%.2f", o.OrderID, o.Price*o.Quantity)
		order.MoveToCold(o.OrderID)
	})
}
