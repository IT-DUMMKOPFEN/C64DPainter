package muf

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// parallel computes f(0..n-1) on all processors.
func parallel(n int, f func(i int) uint64) []uint64 {
	out := make([]uint64, n)
	w := min(runtime.NumCPU(), n)
	if w <= 1 {
		for i := range out {
			out[i] = f(i)
		}
		return out
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for k := 0; k < w; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				out[i] = f(i)
			}
		}()
	}
	wg.Wait()
	return out
}
