package worker

import (
	"fmt"
	"sync/atomic"
	"time"

	"assignment2/internal/store"
)

func StartWorker(
	store *store.Store[string, string],
	requests *int64,
	stop <-chan struct{},
) {
	ticker := time.NewTicker(5 * time.Second)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fmt.Printf(
					"[Worker] requests=%d keys=%d\n",
					atomic.LoadInt64(requests),
					store.Count(),
				)
			case <-stop:
				fmt.Println("[Worker] stopped")
				return
			}
		}
	}()
}
