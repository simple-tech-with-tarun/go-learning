package main

import (
	"context"
	"fmt"
	"time"
)

func deployResource(ctx context.Context) {
	select {
	case <-ctx.Done():
		fmt.Println("Deployment Cancelled")
		return
	default:
		fmt.Println("Deployment in Progress")
	}
}
func deployWithTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	select {
	case <-time.After(5 * time.Second):
		fmt.Println("Deployment Completed")
	case <-ctx.Done():
		fmt.Println("Deployment Failed:", ctx.Err())
	}
}
