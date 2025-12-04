package constant

import "time"

// 请求重试时间
const (
	RequestRetryCount    = 3
	RequestRetryInterval = time.Millisecond * 30
)

// redis操作重试时间
const (
	// RedisRetryCount 向 Redis 发送命令失败时重试的次数
	RedisRetryCount = 3
	// RedisRetryInterval 重试向 Redis 发送命令时等待的间隔时间（毫秒）
	RedisRetryInterval = time.Millisecond * 10
)
