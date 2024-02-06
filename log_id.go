package zlog

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"time"
)

var Addrs string = getLoadIp()

func getGoroutineID() int {
	b := make([]byte, 64)
	return runtime.Stack(b, false)
}
func getLoadIp() string {
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		return addr.String()
	}
	return ""
}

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
	logId string
}

func (l *LogID) Str() string {
	now := time.Now()

	// hash := sha256.Sum256([]byte(str)) // 计算字符串的SHA256哈希值

	// // 将哈希值的前8个字节转换成一个uint64类型的数字
	// h := fnv.New32a()
	// h.Write([]byte(s))
	
	hashStr := fmt.Sprintf("%09d%05d",now.Nanosecond(), fnv32(Addrs+fmt.Sprintf("%v", getGoroutineID())))
	l.logId = now.Format("20060102150405")  + hashStr
	return l.logId
}

func fnv32(key string) uint32 {

	hash := uint32(2166136261)
	prime32 := uint32(16777619)
	for i := 0; i < len(key); i++ {
		hash *= prime32
		hash ^= uint32(key[i])
	}
	return hash

}
