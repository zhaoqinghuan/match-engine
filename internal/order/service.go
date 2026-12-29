package order

import (
	"context"
	pb "match-engine/match-engine/proto"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	Handler *OrderHandler
}

func (s *OrderService) PlaceOrder(ctx context.Context, req *pb.OrderRequest) (*pb.OrderResponse, error) {
	orderID, _ := s.Handler.PlaceOrder(ctx, req.UserId, req.Symbol, req.Side, req.Price, req.Quantity)
	return &pb.OrderResponse{OrderId: orderID, Status: "RECEIVED"}, nil
}
