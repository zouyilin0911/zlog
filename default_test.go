package zlog

import (
	"context"
	"testing"
)

func TestLog(t *testing.T) {
	// SetLogger(NewLogger(WithWriter(os.Stdout)))
	ctx := context.TODO()
	ctx = CtxWithLogID(ctx)
	t.Log(CtxGetLogID(ctx))
	CtxInfof(ctx, "test")
	CtxInfof(ctx, "test1")
	sysLogger.CtxInfof(ctx, "test")
}
