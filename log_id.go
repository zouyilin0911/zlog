package zlog

import (
	"context"
	"time"

	"github.com/google/uuid"
)

func CtxWithLogID(ctx context.Context) context.Context {
	log_id := LogID{}
	return context.WithValue(ctx, LOG_ID, log_id.Str())
}

func CtxGetLogID(ctx context.Context) string {
	val := ctx.Value(LOG_ID)
	if val == nil {
		return ""
	}
	return val.(string)
}

type LogID struct {
	log_id string
}

func (l *LogID) Str() string {
	now := time.Now()

	u1 := uuid.New().String()

	l.log_id = now.Format("20060102150405000000") + u1
	return l.log_id
}
