package zlog

import (
	"context"
	"fmt"
	"testing"
)

func TestLogID(t *testing.T) {
	log_id := LogID{}
	t.Logf("%s", log_id.Str())
	t.Log(log_id.Str())
}

func TestConext(t *testing.T) {
	ctx := context.TODO()
	ctx = CtxWithLogID(ctx)

	t.Log(ctx.Value(LOG_ID).(string))

}

func TestHash(t *testing.T) {
	str := "Hello, World!"
    num:=  fnv32(str)
	fmt.Printf("The hash number is: %d\n", num)
	
}
