package worker

import (
	"context"
	"log"
	"sync"
	"time"
)

type Job struct {
	TaskID int64
	Title  string
	Action string // "created" o "updated"
}

type Result struct {
	TaskID  int64
	Success bool
	Err     error
}

type Pool struct {
	jobs    chan Job
	results chan Result
	wg      sync.WaitGroup
	stats   Stats
}

// Mutex
type Stats struct {
	mu       sync.Mutex
	Success  int
	Failures int
}

func (s *Stats) recordSuccess() {
	s.mu.Lock()         // cierra el candado
	defer s.mu.Unlock() // abre el candado al terminar la función
	s.Success++
}

func (s *Stats) recordFailure() {
	s.mu.Lock()         // cierra el candado
	defer s.mu.Unlock() // abre el candado al terminar la función
	s.Failures++
}

func (s *Stats) report() (int, int) {
	s.mu.Lock()         // cierra el candado
	defer s.mu.Unlock() // abre el candado al terminar la función
	return s.Success, s.Failures
}

// ////
func NewPool(bufferSize int) *Pool {
	return &Pool{
		jobs:    make(chan Job, bufferSize),
		results: make(chan Result, bufferSize),
	}
}

func (p *Pool) Start(ctx context.Context, numWorkers int) {
	for i := range numWorkers {
		p.wg.Add(1)
		go p.worker(ctx, i+1)
	}

	go p.collectResults(ctx)
}

func (p *Pool) worker(ctx context.Context, id int) {
	defer p.wg.Done()

	for {
		select {
		case job, ok := <-p.jobs:
			if !ok {
				log.Printf("Worker %d: canal cerrado, terminando\n", id)
				return
			}
			result := p.process(job)
			p.results <- result

		case <-ctx.Done():
			log.Printf("Worker %d: contexto cancelado, terminando\n", id)
			return
		}
	}
}

func (p *Pool) process(job Job) Result {
	log.Printf("Procesando notificación — tarea %d (%s): %s\n", job.TaskID, job.Action, job.Title)

	time.Sleep(1 * time.Second) // simula trabajo real

	return Result{TaskID: job.TaskID, Success: true}
}

func (p *Pool) collectResults(ctx context.Context) {
	for {
		select {
		case result, ok := <-p.results:
			if !ok {
				return
			}
			/*
				if result.Success {
					log.Printf("Notificación enviada correctamente — tarea %d\n", result.TaskID)
				} else {
					log.Printf("Error en notificación — tarea %d: %v\n", result.TaskID, result.Err)
				}*/
			if result.Success {
				p.stats.recordSuccess()
			} else {
				p.stats.recordFailure()
			}
			success, failures := p.stats.report()
			log.Printf("Notificación tarea %d — exitosas: %d | fallidas: %d\n", result.TaskID, success, failures)

		case <-ctx.Done():
			return
		}
	}
}

func (p *Pool) Send(job Job) {
	p.jobs <- job
}

func (p *Pool) Shutdown() {
	close(p.jobs)
	p.wg.Wait()
	close(p.results)
	//log.Println("Worker pool detenido correctamente")
	success, failures := p.stats.report()
	log.Printf("Worker pool detenido — total exitosas: %d | total fallidas: %d\n", success, failures)

}
