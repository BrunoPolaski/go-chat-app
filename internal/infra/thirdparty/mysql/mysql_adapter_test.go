package mysql

import (
	"sync"
	"testing"
)

func TestConnectConcurrent(t *testing.T) {
	t.Setenv("DB_DSN", "root:root@tcp(127.0.0.1:1)/x")
	a := NewMySQLAdapter()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.Connect()
		}()
	}
	wg.Wait()
}
