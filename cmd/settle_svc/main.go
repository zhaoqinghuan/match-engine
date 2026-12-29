package main

import "match-engine/internal/settle"

func main() {
	settle.StartSettlement([]string{"localhost:9092"})
}
