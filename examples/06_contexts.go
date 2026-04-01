package main

import (
	"context"
	"fmt"
	"time"
)

func doWork(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err() // context canceled / deadline exceeded
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := doWork(ctx)
	fmt.Println("result:", err)
}

