package namecount

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func CountOne(potName string, countByName *sync.Map) error {
	err := CheckName(potName)
	if err != nil {
		return fmt.Errorf("CheckName: %w", err)
	}

	already, loaded := (*countByName).LoadOrStore(potName, newAtomicInt64(1))
	if loaded {
		number := already.(*atomic.Int64)
		number.Add(1)

		return nil
	}

	return nil
}

func newAtomicInt64(v int64) *atomic.Int64 {
	c := &atomic.Int64{}
	c.Store(v)
	return c
}
