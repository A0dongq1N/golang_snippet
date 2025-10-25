package context

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestContextWithDeadline(t *testing.T) {
	d := time.Now().Add(2 * time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), d)
	defer cancel()
	select {
	case <-time.After(1 * time.Second):
		t.Errorf("The deadline expired before the cancel function was called!")
	case <-ctx.Done():
		fmt.Println(ctx.Err()) // prints "context deadline exceeded"
	}

}

func TestContextWithDeadlineCause(t *testing.T) {
	d := time.Now().Add(2 * time.Second)
	ctx, cancel := context.WithDeadlineCause(context.Background(), d, errors.New("deadlinecause test"))
	defer cancel()
	select {
	case <-time.After(3 * time.Second):
		t.Errorf("The deadline expired before the cancel function was called!")
	case <-ctx.Done():
		fmt.Println(context.Cause(ctx)) // prints "context deadline exceeded"
	default:
		fmt.Println("default")
	}

}
