package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	func() {
		defer cancel()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	fmt.Println()
	switch sig {
	case syscall.SIGINT:
		fmt.Println("Received SIGINT, shutting down...")
	case syscall.SIGTERM:
		fmt.Println("Received SIGTERM, shutting down...")
	default:
		fmt.Println("Received unknown signal, shutting down...")
	}
	fmt.Println(context.Cause(ctx))
	<-ctx.Done()
}
