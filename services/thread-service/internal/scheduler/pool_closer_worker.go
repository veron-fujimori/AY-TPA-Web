package scheduler

import (
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
)

const (
	pollCheckInterval = 1 * time.Minute
	pollBatchSize     = 100
)

type PollCloserWorker struct {
	pollRepo domain.PollRepository
	ticker   *time.Ticker
	quit     chan struct{}
}

func NewPollCloserWorker(pollRepo domain.PollRepository) *PollCloserWorker {
	if pollRepo == nil {
		log.Fatal("FATAL [Scheduler]: PollRepository is nil in NewPollCloserWorker")
	}
	return &PollCloserWorker{
		pollRepo: pollRepo,
		quit:     make(chan struct{}),
	}
}

func (w *PollCloserWorker) Start() {
	log.Println("INFO [PollCloser]: Starting poll closing worker...")
	w.ticker = time.NewTicker(pollCheckInterval)
	go func() {
		for {
			select {
			case <-w.ticker.C:
				w.processDuePolls()
			case <-w.quit:
				w.ticker.Stop()
				log.Println("INFO [PollCloser]: Poll closing worker stopped.")
				return
			}
		}
	}()
}

func (w *PollCloserWorker) Stop() {
	log.Println("INFO [PollCloser]: Stopping poll closing worker...")
	close(w.quit)
}

func (w *PollCloserWorker) processDuePolls() {

	log.Println("INFO [PollCloser]: Checking for due active polls...")

	polls, err := w.pollRepo.FindDueActivePolls(pollBatchSize)
	if err != nil {
		log.Printf("ERROR [PollCloser]: Failed to find due active polls: %v", err)
		return
	}

	if len(polls) == 0 {
		log.Println("INFO [PollCloser]: No due active polls found.")
		return
	}

	log.Printf("INFO [PollCloser]: Found %d due polls to close.", len(polls))
	closedCount := 0
	errorCount := 0

	for _, poll := range polls {
		log.Printf("INFO [PollCloser]: Closing poll %s (Expired at: %v)", poll.ID, poll.ExpiresAt)
		err := w.pollRepo.MarkPollAsClosed(poll.ID)
		if err != nil {
			log.Printf("ERROR [PollCloser]: Failed to mark poll %s as closed: %v", poll.ID, err)
			errorCount++
		} else {
			closedCount++

		}
	}
	log.Printf("INFO [PollCloser]: Finished processing batch. Closed: %d, Errors: %d", closedCount, errorCount)
}
