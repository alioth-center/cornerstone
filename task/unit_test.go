package task_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alioth-center/cornerstone/task"
	"github.com/alioth-center/cornerstone/trace"
)

// ==================== Mock Task ====================

type mockTask struct {
	interval task.TickInterval
	executed int32
}

func (m *mockTask) Execute(ctx context.Context) {
	atomic.AddInt32(&m.executed, 1)
}

func (m *mockTask) Interval() task.TickInterval {
	return m.interval
}

func (m *mockTask) GetExecutedCount() int32 {
	return atomic.LoadInt32(&m.executed)
}

// ==================== Helper ====================

func newTestTracer() trace.Tracer {
	return trace.NewTracer("test-instance", "test-service")
}

func newTestScheduler(tick task.TickInterval) task.Scheduler {
	return task.NewScheduler(newTestTracer(), tick)
}

// ==================== Unit Tests ====================

func TestNewScheduler(t *testing.T) {
	scheduler := newTestScheduler(task.TickIntervalFast)

	if scheduler == nil {
		t.Error("NewScheduler() returned nil")
	}
}

func TestScheduler_Register(t *testing.T) {
	scheduler := newTestScheduler(task.TickIntervalFast)

	mock := &mockTask{
		interval: task.TickIntervalMedium,
	}

	scheduler.Register(mock)
}

func TestScheduler_StartStop(t *testing.T) {
	scheduler := newTestScheduler(task.TickInterval(time.Millisecond * 100))

	go scheduler.Start()

	// Wait for the scheduler to start
	time.Sleep(50 * time.Millisecond)

	// Stop the scheduler
	scheduler.Stop()
}

func TestScheduler_TaskExecution(t *testing.T) {
	scheduler := newTestScheduler(task.TickInterval(time.Millisecond * 50))

	mock := &mockTask{
		interval: task.TickInterval(time.Millisecond * 50),
	}

	scheduler.Register(mock)

	go scheduler.Start()

	// Wait for task to execute
	time.Sleep(150 * time.Millisecond)

	scheduler.Stop()

	// Verify task was executed at least once
	if mock.GetExecutedCount() < 1 {
		t.Errorf("Task should have been executed at least once, got %d", mock.GetExecutedCount())
	}
}

func TestScheduler_MultipleTasks(t *testing.T) {
	scheduler := newTestScheduler(task.TickInterval(time.Millisecond * 50))

	mock1 := &mockTask{interval: task.TickInterval(time.Millisecond * 50)}
	mock2 := &mockTask{interval: task.TickInterval(time.Millisecond * 50)}
	mock3 := &mockTask{interval: task.TickInterval(time.Millisecond * 50)}

	scheduler.Register(mock1)
	scheduler.Register(mock2)
	scheduler.Register(mock3)

	go scheduler.Start()

	time.Sleep(150 * time.Millisecond)

	scheduler.Stop()

	if mock1.GetExecutedCount() < 1 {
		t.Errorf("Task1 should have been executed, got %d", mock1.GetExecutedCount())
	}
	if mock2.GetExecutedCount() < 1 {
		t.Errorf("Task2 should have been executed, got %d", mock2.GetExecutedCount())
	}
	if mock3.GetExecutedCount() < 1 {
		t.Errorf("Task3 should have been executed, got %d", mock3.GetExecutedCount())
	}
}

func TestScheduler_DifferentIntervals(t *testing.T) {
	scheduler := newTestScheduler(task.TickInterval(time.Millisecond * 30))

	fastTask := &mockTask{interval: task.TickInterval(time.Millisecond * 30)}
	slowTask := &mockTask{interval: task.TickInterval(time.Millisecond * 100)}

	scheduler.Register(fastTask)
	scheduler.Register(slowTask)

	go scheduler.Start()

	time.Sleep(250 * time.Millisecond)

	scheduler.Stop()

	// Fast task should have been executed more times than slow task
	if fastTask.GetExecutedCount() <= slowTask.GetExecutedCount() {
		t.Errorf("Fast task should have been executed more times. Fast: %d, Slow: %d",
			fastTask.GetExecutedCount(), slowTask.GetExecutedCount())
	}
}

func TestScheduler_StopWithoutStart(t *testing.T) {
	scheduler := newTestScheduler(task.TickIntervalFast)

	// Stop without start should not panic
	scheduler.Stop()
}

func TestScheduler_DoubleStop(t *testing.T) {
	scheduler := newTestScheduler(task.TickIntervalFast)

	go scheduler.Start()
	time.Sleep(50 * time.Millisecond)

	// Double stop should not cause issues
	scheduler.Stop()
	scheduler.Stop()
}

// ==================== Default Scheduler Tests ====================

func TestDefaultSchedulerLifecycle(t *testing.T) {
	t.Run("SetDefaultScheduler before InitDefaultScheduler", func(t *testing.T) {
		customScheduler := newTestScheduler(task.TickIntervalFast)

		task.SetDefaultScheduler(customScheduler)

		defaultScheduler := task.DefaultScheduler()
		if defaultScheduler == nil {
			t.Error("DefaultScheduler() should not return nil")
		}
	})

	t.Run("InitDefaultScheduler after SetDefaultScheduler", func(t *testing.T) {
		oldScheduler := task.DefaultScheduler()

		task.InitDefaultScheduler(newTestTracer(), task.TickIntervalMedium)

		newScheduler := task.DefaultScheduler()

		if newScheduler != oldScheduler {
			t.Error("InitDefaultScheduler should not override an already-set scheduler")
		}
	})
}

func TestSetDefaultScheduler_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("SetDefaultScheduler(nil) should panic")
		}
	}()
	task.SetDefaultScheduler(nil)
}

// ==================== Constants Tests ====================

func TestTickIntervalConstants(t *testing.T) {
	if task.TickIntervalVeryFast != task.TickInterval(time.Second*15) {
		t.Error("TickIntervalVeryFast should be 15 seconds")
	}
	if task.TickIntervalFast != task.TickInterval(time.Minute) {
		t.Error("TickIntervalFast should be 1 minute")
	}
	if task.TickIntervalMedium != task.TickInterval(time.Minute*15) {
		t.Error("TickIntervalMedium should be 15 minutes")
	}
	if task.TickIntervalLong != task.TickInterval(time.Hour) {
		t.Error("TickIntervalLong should be 1 hour")
	}
	if task.TickIntervalVeryLong != task.TickInterval(time.Hour*24) {
		t.Error("TickIntervalVeryLong should be 24 hours")
	}
}

// ==================== Performance Tests ====================

func BenchmarkScheduler_Register(b *testing.B) {
	scheduler := newTestScheduler(task.TickIntervalFast)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mock := &mockTask{interval: task.TickIntervalFast}
		scheduler.Register(mock)
	}
}

func BenchmarkNewScheduler(b *testing.B) {
	tracer := newTestTracer()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = task.NewScheduler(tracer, task.TickIntervalFast)
	}
}

// ==================== Concurrent Tests ====================

func TestScheduler_ConcurrentAccess(t *testing.T) {
	scheduler := newTestScheduler(task.TickIntervalFast)

	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func() {
			mock := &mockTask{interval: task.TickIntervalFast}
			scheduler.Register(mock)
			done <- true
		}()
	}

	for i := 0; i < 100; i++ {
		<-done
	}
}

// ==================== Integration Tests ====================

func TestScheduler_FullWorkflow(t *testing.T) {
	scheduler := newTestScheduler(task.TickInterval(time.Millisecond * 30))

	task1 := &mockTask{interval: task.TickInterval(time.Millisecond * 50)}
	task2 := &mockTask{interval: task.TickInterval(time.Millisecond * 80)}

	scheduler.Register(task1)
	scheduler.Register(task2)

	go scheduler.Start()

	time.Sleep(200 * time.Millisecond)

	scheduler.Stop()

	if task1.GetExecutedCount() < 1 {
		t.Error("Task1 should have been executed")
	}
	if task2.GetExecutedCount() < 1 {
		t.Error("Task2 should have been executed")
	}

	t.Logf("Task1 executed %d times, Task2 executed %d times",
		task1.GetExecutedCount(), task2.GetExecutedCount())
}
