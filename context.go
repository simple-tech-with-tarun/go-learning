package main

import (
	"context"
	"fmt"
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
