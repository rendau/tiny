package apikeytouch

import (
	"context"
	"time"
)

// Tracker записывает время последнего использования ключа доступа в фоне, не задерживая ответы
// публичного сервера /rest/* и обновляя строку в БД не чаще раза в минуту.
type Tracker interface {
	Start(ctx context.Context)
	Wait()

	// Used сообщает, что по ключу id прошёл успешный запрос. Не ждёт и ошибок не возвращает.
	Used(id int64, lastUsedAt *time.Time)
}
