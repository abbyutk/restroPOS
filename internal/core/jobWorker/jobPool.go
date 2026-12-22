package jobWorker

import (
	"context"
	"errors"
	"fmt"
	"restro-pos/internal/core/response"
	"sync"
)

type JobWorkerTask func(context.Context) response.Response

type WorkerJob struct {
	Context context.Context
	Task    JobWorkerTask
	Payload chan response.Response
}

type JobWorkerPool struct {
	JobList         chan WorkerJob
	WorkerWaitGroup sync.WaitGroup
	SubmitWaitGroup sync.WaitGroup
	WorkerMutext    sync.Mutex
	IsPoolClosed    bool
	StopOnce        sync.Once
}

var (
	jobWorkerPool *JobWorkerPool
	poolOnce      sync.Once
)

func execute(context context.Context, task JobWorkerTask) (result response.Response) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = response.Response{Success: false, Message: fmt.Sprintf("Job Worker task panicked : %v", recovered)}
		}
	}()
	return task(context)
}

func JobWorker() {
	defer jobWorkerPool.WorkerWaitGroup.Done()

	for job := range jobWorkerPool.JobList {
		if contextError := job.Context.Err(); contextError != nil {
			job.Payload <- response.Response{Success: false, Message: "", Data: map[string]any{"error": contextError}}
			continue
		}

		result := execute(job.Context, job.Task)
		job.Payload <- result
	}
}

func Submit(workerContext context.Context, task JobWorkerTask) response.Response {
	if task == nil {
		return response.Response{Success: false, Message: "Task is empty.", StatusCode: "TASK_ENOENT"}
	}
	if contextError := workerContext.Err(); contextError != nil {
		return response.Response{Success: false, Message: "Context error received.", Data: map[string]any{"contextError": contextError}, StatusCode: "CONTEXT_ERROR"}
	}
	jobWorkerPool.WorkerMutext.Lock()

	if jobWorkerPool.IsPoolClosed {
		jobWorkerPool.WorkerMutext.Unlock()
		return response.Response{Success: false, Message: "Pool is closed.", Data: nil, StatusCode: "POOL_CLOSED"}
	}
	jobWorkerPool.SubmitWaitGroup.Add(1)
	jobWorkerPool.WorkerMutext.Unlock()
	defer jobWorkerPool.SubmitWaitGroup.Done()
	workerJob := WorkerJob{
		Context: workerContext,
		Task:    task,
		Payload: make(chan response.Response, 1),
	}

	select {
	case jobWorkerPool.JobList <- workerJob:
	case <-workerContext.Done():
		return response.Response{Success: false, Message: "Context have error", Data: map[string]any{"error": workerContext.Err()}, StatusCode: "CONTEXT_CLOSED"}
	}

	select {
	case result := <-workerJob.Payload:
		return result
	case <-workerContext.Done():
		return response.Response{Success: false, Message: "Context have error", Data: map[string]any{"error": workerContext.Err()}, StatusCode: "CONTEXT_CLOSED"}
	}
}

func Shutdown() {
	if jobWorkerPool == nil {
		return
	}
	jobWorkerPool.StopOnce.Do(func() {
		jobWorkerPool.WorkerMutext.Lock()
		jobWorkerPool.IsPoolClosed = true
		jobWorkerPool.WorkerMutext.Unlock()

		jobWorkerPool.SubmitWaitGroup.Wait()
		close(jobWorkerPool.JobList)
		jobWorkerPool.WorkerWaitGroup.Wait()
	})
}

func NewPool(workerCount int, queueSize int) (*JobWorkerPool, response.Response) {
	if workerCount < 1 || queueSize < 1 {
		return nil, response.Response{Success: false, Message: "Worker count and queue size is mandatory must be greater than 0."}
	}
	workerPoolInstance := &JobWorkerPool{
		JobList: make(chan WorkerJob, queueSize),
	}
	for i := 0; i < workerCount; i++ {
		workerPoolInstance.WorkerWaitGroup.Add(1)
		go JobWorker()
	}
	return workerPoolInstance, response.Response{Success: true}
}

func Init(workerCount int, queueSize int) error {
	var initError error
	poolOnce.Do(func() {
		pool, poolResponse := NewPool(workerCount, queueSize)
		if !poolResponse.Success {
			initError = errors.New(poolResponse.Message)
			return
		}
		jobWorkerPool = pool
	})
	return initError
}

func GetPoolInstance() *JobWorkerPool {
	return jobWorkerPool
}
