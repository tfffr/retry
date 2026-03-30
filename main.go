package retry

import (
	"fmt"
	"log"
	"time"
)

func Do(attempts int, delay time.Duration, f func() error) error {
	var err error
	
	for i := 0; i < attempts; i++ {
		if err = f(); err == nil {
			return nil
		}

		log.Printf("Попытка %d не удалась: %v. Повторная попытка через %s", i+1, err, delay)
		if i < attempts-1 {
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("Все %d попыток завершились ошибкой. Последняя: %w", attempts, err)
}
