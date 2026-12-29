package order

import (
	"context"
	"encoding/json"
	"fmt"
	"match-engine/internal/x_kafka"
	"math/rand"
)

type OrderHandler struct {
	Kafka *x_kafka.Producer
}

func (h *OrderHandler) PlaceOrder(ctx context.Context, userID, symbol, side string, price, qty float64) (string, error) {
	orderID := fmt.Sprintf("ORD-%d", rand.Intn(99999999))
	o := Order{
		OrderID:  orderID,
		UserID:   userID,
		Symbol:   symbol,
		Price:    price,
		Quantity: qty,
		Side:     side,
		Status:   "PENDING",
	}
	SaveToHot(o)

	data, _ := json.Marshal(o)
	_ = h.Kafka.Publish(ctx, data) // 异步发给撮合服务

	return orderID, nil
}
