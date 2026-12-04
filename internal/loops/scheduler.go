package loops

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

// TaskClaimer забирает задачу в БД до отправки в jobs.
// Пока строка залочена, SyncLoop не видит её старый next_run_at.
type TaskClaimer interface {
	ClaimTask(ctx context.Context, taskID int64) (domain.Task, bool, error)
	ReleaseClaim(ctx context.Context, taskID int64) error
}

// SchedulerLoop
// отвечает за:
// выбор ближайшей задачи из heap
// ожидание её времени
// отправку в jobs
// next_run_at в БД и повторная постановка в heap делаются только после завершения.
// Иначе SyncLoop читает старый next_run_at и ставит тот же запуск ещё раз.
// На время выполнения задача залочена в БД и помечена in-flight.
type SchedulerLoop struct {
	heap       *schedule.TaskQueue
	logger     *logger.Logger
	jobs       chan *domain.Task
	claimer    TaskClaimer
	done       chan struct{}
	claimFails int
}

func NewSchedulerLoop(
	heap *schedule.TaskQueue,
	logger *logger.Logger,
	jobs chan *domain.Task,
	claimer TaskClaimer,
) *SchedulerLoop {
	return &SchedulerLoop{
		heap:    heap,
		logger:  logger,
		jobs:    jobs,
		claimer: claimer,
		done:    make(chan struct{}),
	}
}

func (sl *SchedulerLoop) Start(ctx context.Context) {
	defer close(sl.done)
	sl.logger.Info("starting scheduler loops")

	for {
		select {
		case <-ctx.Done():
			sl.logger.Info("scheduler loops stopped")
			return
		default:
			sl.processNextTask(ctx)
		}
	}
}

func (sl *SchedulerLoop) Wait() {
	<-sl.done
}

func (sl *SchedulerLoop) processNextTask(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		nextTask := sl.heap.Peek()
		if nextTask == nil {
			// Куча пуста: таймер не нужен, новая задача сама придёт по Changed().
			select {
			case <-ctx.Done():
				return
			case <-sl.heap.Changed():
				continue
			}
		}

		wait := time.Until(time.Unix(nextTask.NextRunAt, 0))
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				stopTimer(timer)
				return
			case <-sl.heap.Changed():
				stopTimer(timer)
				continue
			case <-timer.C:
			}
		}
		break
	}

	task := sl.heap.PopDueAndMarkInFlight(time.Now().Unix())
	if task == nil {
		return
	}
	sl.dispatch(ctx, task)
}

func (sl *SchedulerLoop) dispatch(ctx context.Context, task *domain.Task) {
	claimed, ok, err := sl.claimer.ClaimTask(ctx, task.ID)
	if err != nil {
		sl.logger.Error("failed to claim task",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
		sl.heap.ClearInFlight(task.ID)
		sl.heap.PushTask(task)
		sl.claimFails++
		// Экспоненциальный backoff при недоступной БД: фиксированная секунда
		// при длительном сбое превращалась в бессмысленный шумный цикл.
		select {
		case <-ctx.Done():
		case <-time.After(sl.claimBackoff()):
		}
		return
	}
	sl.claimFails = 0
	if !ok {
		sl.heap.ClearInFlight(task.ID)
		sl.logger.Debug("task was not claimed",
			zap.Int64("task_id", task.ID),
			zap.String("task_name", task.Name),
		)
		return
	}

	select {
	case sl.jobs <- &claimed:
		sl.logger.Debug("executing task",
			zap.Int64("task_id", claimed.ID),
			zap.String("task_name", claimed.Name),
		)
	case <-ctx.Done():
		sl.heap.ClearInFlight(task.ID)
		if err := sl.claimer.ReleaseClaim(context.Background(), task.ID); err != nil {
			sl.logger.Error("failed to release task claim",
				zap.Int64("task_id", task.ID),
				zap.Error(err),
			)
		}
		sl.heap.PushTask(task)
	}
}

func stopTimer(timer *time.Timer) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}

const (
	claimBackoffBase = time.Second
	claimBackoffMax  = 30 * time.Second
)

// claimBackoff растёт с числом подряд идущих ошибок claim и сбрасывается
// после первого успешного обращения к БД.
func (sl *SchedulerLoop) claimBackoff() time.Duration {
	wait := claimBackoffBase << (sl.claimFails - 1)
	if wait > claimBackoffMax {
		wait = claimBackoffMax
	}
	return wait
}
