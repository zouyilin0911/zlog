package zlog

import (
	"context"
	"testing"
)

func TestLogID(t *testing.T) {
	log_id := LogID{}
	t.Logf("%s", log_id.Str())
	t.Log(log_id.Str())
}

func TestConext(t *testing.T) {
	ctx:= context.TODO()
	ctx = CtxWithLogID(ctx)
	
	t.Log(ctx.Value(LOG_ID).(string))
}
