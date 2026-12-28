package scheduler

import (
	"context"
	"maps"
	"testing"
	"testing/synctest"
	"time"

	"github.com/robfig/cron/v3"

	"learnify/server/internal/config"
	"learnify/server/internal/services/aitask"
)

func TestSchedules(t *testing.T) {
	t.Cleanup(func() { config.SetCurrent(nil) })
	for _, tc := range []struct {
		origin  string
		workers int
	}{
		{"", 0},
		{"https://player.example.com", 3},
	} {
		config.SetCurrent(
			&config.Config{Scorm: config.ScormConfig{PlayerOrigin: tc.origin, Workers: 3}},
		)
		c := newScheduler(t.Context(), nil)
		want := map[time.Duration]int{
			time.Second:     1,
			2 * time.Second: 1 + tc.workers,
			5 * time.Second: 1,
			5 * time.Minute: 1,
			time.Hour:       2,
		}
		got := make(map[time.Duration]int)
		start := time.Unix(0, 0)
		for _, entry := range c.Entries() {
			got[entry.Schedule.Next(start).Sub(start)]++
		}
		if !maps.Equal(got, want) {
			t.Errorf("origin %q: got %v, want %v", tc.origin, got, want)
		}
	}
}

func TestSlowJobSkipsOverlappingRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel() // Disable database work on the regular schedule.
		c := newScheduler(ctx, nil)
		block := make(chan struct{})
		calls := make(chan struct{}, 5)
		c.Schedule(cron.Every(time.Second), cron.FuncJob(func() {
			calls <- struct{}{}
			<-block
		}))
		c.Start()
		time.Sleep(3500 * time.Millisecond)
		synctest.Wait()
		if len(calls) != 1 {
			t.Errorf("got %d starts while blocked, want 1", len(calls))
		}
		close(block)
		synctest.Wait()
		time.Sleep(time.Second)
		<-c.Stop().Done()
		if len(calls) != 2 {
			t.Errorf("got %d starts after recovery, want 2", len(calls))
		}
	})
}

func TestSweep(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	c := newScheduler(ctx, nil)
	var periodic cron.Job
	for _, entry := range c.Entries() {
		if entry.Schedule == cron.Every(5*time.Minute) {
			periodic = entry.Job
		}
	}
	if periodic == nil {
		t.Fatal("missing periodic cleanup")
	}
	calls := 0
	sweep(ctx, func() {
		calls++
		switch calls {
		case 1:
			aitask.NotifyRelease()
		case 2:
			periodic.Run()
		case 3:
			cancel()
		}
	})
	if calls != 3 {
		t.Fatalf("got %d cleanup runs, want startup, release and periodic", calls)
	}
}
