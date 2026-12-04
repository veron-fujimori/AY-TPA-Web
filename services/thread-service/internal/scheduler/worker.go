package scheduler

import (
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
)

const (
	checkInterval = 1 * time.Minute
	batchSize     = 50
)

type ThreadScheduler struct {
	repo   domain.ThreadRepository
	ticker *time.Ticker
	quit   chan struct{}
}

func NewThreadScheduler(repo domain.ThreadRepository) *ThreadScheduler {
	return &ThreadScheduler{
		repo: repo,
		quit: make(chan struct{}),
	}
}

func (s *ThreadScheduler) Start() {
	log.Println("INFO [Scheduler]: Starting thread scheduling worker...")
	s.ticker = time.NewTicker(checkInterval)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				log.Println("INFO [Scheduler]: Checking for due scheduled threads...")
				s.processDueThreads()
			case <-s.quit:
				s.ticker.Stop()
				log.Println("INFO [Scheduler]: Thread scheduling worker stopped.")
				return
			}
		}
	}()
}

func (s *ThreadScheduler) Stop() {
	log.Println("INFO [Scheduler]: Stopping thread scheduling worker...")
	close(s.quit)
}

func (s *ThreadScheduler) processDueThreads() {

	threads, err := s.repo.FindDueScheduledThreads(batchSize)
	if err != nil {
		log.Printf("ERROR [Scheduler]: Failed to find due threads: %v", err)
		return
	}

	if len(threads) == 0 {
		log.Println("INFO [Scheduler]: No due scheduled threads found.")
		return
	}

	log.Printf("INFO [Scheduler]: Found %d due threads to process.", len(threads))
	processedCount := 0
	errorCount := 0

	for _, thread := range threads {

		postTime := time.Now()

		err := s.repo.MarkThreadAsPosted(thread.ID, postTime)
		if err != nil {
			log.Printf("ERROR [Scheduler]: Failed to mark thread %s as posted: %v", thread.ID, err)
			errorCount++

		} else {
			processedCount++

		}
	}

	log.Printf("INFO [Scheduler]: Finished processing batch. Processed: %d, Errors: %d", processedCount, errorCount)
}
