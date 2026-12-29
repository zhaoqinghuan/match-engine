package order

import "sync"

type Order struct {
	OrderID  string
	UserID   string
	Symbol   string
	Price    float64
	Quantity float64
	Side     string
	Status   string
}

// 热区（内存中维护最近活跃订单）
var hotOrders sync.Map

// 冷区（长时间未更新的订单，用Redis或DB持久化）
var coldStorage = make(map[string]Order)

func SaveToHot(o Order) {
	hotOrders.Store(o.OrderID, o)
}

func MoveToCold(orderID string) {
	if val, ok := hotOrders.Load(orderID); ok {
		coldStorage[orderID] = val.(Order)
		hotOrders.Delete(orderID)
	}
}
