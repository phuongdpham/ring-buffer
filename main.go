package main

import (
	"runtime"
	"time"
)

type Order struct {
	ID    int64
	Price float64
}

func main() {
	ring := NewRingBuffer[Order](1024)

	go func() {
		for {
			order, ok := ring.Read()
			if !ok {
				runtime.Gosched()

				continue
			}
			processOrder(order)
		}
	}()

	for i := 0; i < 10_000; i++ {
		order := Order{
			ID:    int64(i),
			Price: float64(i) * 1.5,
		}
		for !ring.Write(order) {
			runtime.Gosched()
		}
	}

	time.Sleep(1 * time.Second)
}

func processOrder(order Order) {
	println("Processing order:", order.ID, "with price:", order.Price)
}
