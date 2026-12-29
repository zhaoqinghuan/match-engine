package main

import "match-engine/internal/match"

func main() {
	match.StartMatcher([]string{"localhost:9092"})
}
