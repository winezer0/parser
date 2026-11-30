package crashpool

import (
	"testing"
	"time"
)

// TestCloseJoinsLateReplacement verifies both concurrent closers await late process cleanup.
func TestCloseJoinsLateReplacement(t *testing.T) {
	p := newTestPool(t, "crash", Config{Workers: 1})
	dead := <-p.free
	entered, release := make(chan struct{}), make(chan struct{})
	var lateDone <-chan struct{}
	p.spawnFn = func() (*procWorker, error) {
		close(entered)
		<-release
		worker, err := p.spawn()
		if err == nil {
			lateDone = worker.handle.Done()
		}
		return worker, err
	}
	replaced := make(chan struct{})
	go func() { p.replace(dead, "injected failure"); close(replaced) }()
	<-entered
	closed := make(chan struct{}, 2)
	go func() { p.Close(); closed <- struct{}{} }()
	deadline := time.Now().Add(time.Second)
	for {
		p.mu.Lock()
		closing := p.closed
		p.mu.Unlock()
		if closing {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Close did not start")
		}
		time.Sleep(time.Millisecond)
	}
	go func() { p.Close(); closed <- struct{}{} }()
	select {
	case <-closed:
		t.Fatal("Close returned before replacement cleanup")
	default:
	}
	close(release)
	for range 2 {
		select {
		case <-closed:
		case <-time.After(20 * time.Second):
			t.Fatal("Close stuck")
		}
	}
	<-replaced
	if lateDone == nil {
		t.Fatal("replacement did not start")
	}
	select {
	case <-lateDone:
	default:
		t.Fatal("late replacement survived Close")
	}
}
