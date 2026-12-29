package main

import (
	"log"
	"match-engine/internal/order"
	"match-engine/internal/x_kafka"
	pb "match-engine/match-engine/proto"
	"net"

	"google.golang.org/grpc"
)

func main() {
	brokers := []string{"localhost:9092"}
	handler := &order.OrderHandler{Kafka: x_kafka.NewProducer(brokers, "order-topic")}
	svc := &order.OrderService{Handler: handler}

	server := grpc.NewServer()
	pb.RegisterOrderServiceServer(server, svc)

	lis, _ := net.Listen("tcp", ":50051")
	log.Println("🚀 OrderService gRPC 启动 :50051")
	server.Serve(lis)
}
