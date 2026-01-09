package context

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestContextVariables(t *testing.T) {
	var Canceld = errors.New("context canceled")
	t.Log(reflect.TypeOf(Canceld)) // *errors.errorString
}

type ctxKey string

func TestContextWithValue(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKey("mykey"), "myvalue")
	t.Log(ctx.Value(ctxKey("key2"))) // nil
	t.Log(ctx.Value(ctxKey("mykey")))
}
