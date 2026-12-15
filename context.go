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
func deployWithContext(ctx context.Context) {
	fmt.Println("Starting Deployment")
	validateResource(ctx)
}
func validateResource(ctx context.Context) {
	select {
	case <-ctx.Done():
		fmt.Println("Validation Cancelled", ctx.Err())
		return
	default:
		fmt.Println("Validating Resource")
	}
}
func deployWhileRunning(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Deployment Stopped:", ctx.Err())
			return
		case <-ticker.C:
			fmt.Println("Deployment Still Running...")
		}
	}
}
