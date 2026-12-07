package constant

import "time"

const (
	// MinInterval — не чаще этого обновлять last_used_at одного ключа, чтобы беречь диск БД
	MinInterval = time.Minute
	// QueueSize — буфер очереди фоновых обновлений
	QueueSize = 64
	// TouchTimeout — предел на одно обновление last_used_at
	TouchTimeout = 5 * time.Second
)
