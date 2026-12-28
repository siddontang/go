package time2

import (
	"testing"
	"time"
)

var testWheel = NewWheel(1 * time.Millisecond)

func TestTimer(t *testing.T) {
	t1 := testWheel.NewTimer(500 * time.Millisecond)

	before := time.Now()
	<-t1.C

	after := time.Now()

	println(after.Sub(before).String())
}

func TestTicker(t *testing.T) {
	ticks := make(chan struct{}, 10)
	ticker := testWheel.TickFunc(10*time.Millisecond, func() {
		select {
		case ticks <- struct{}{}:
		default:
		}
	})
	defer ticker.Stop()

	timeout := time.After(5 * time.Second)
	for i := 0; i < 10; i++ {
		select {
		case <-ticks:
		case <-timeout:
			t.Fatalf("received only %d ticks", i)
		}
	}
}

func TestCascadeSkipsStoppedTimer(t *testing.T) {
	w := &Wheel{tv1: make([][]*timer, tvr_size), tv2: make([][]*timer, tvn_size)}
	w.tv2[1] = make([]*timer, 0, defaultTimerSize)
	stopped := &timer{w: w, expires: tvr_size}
	active := &timer{w: w, expires: tvr_size}
	w.addTimerInternal(stopped)
	w.addTimerInternal(active)
	w.delTimer(stopped)

	w.jiffies = tvr_size
	w.cascade(w.tv2, 1)
	if len(w.tv1[0]) != 1 || w.tv1[0][0] != active {
		t.Fatal("only the active timer should be moved to the current slot")
	}
}

func TestResetDuringTicks(t *testing.T) {
	w := NewWheel(time.Hour)
	defer w.Stop()
	timer := w.NewTimer(time.Hour)
	defer timer.Stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 1000; i++ {
			w.onTick()
		}
	}()
	for i := 0; i < 1000; i++ {
		timer.Reset(time.Hour)
	}
	<-done
}
