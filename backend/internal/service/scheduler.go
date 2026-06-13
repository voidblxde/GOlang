package service

import (
	"time"

	"github.com/sirupsen/logrus"
)

type Scheduler struct {
	credit *CreditService
	period time.Duration
	log    *logrus.Logger
	stop   chan struct{}
}

func NewScheduler(credit *CreditService, period time.Duration, log *logrus.Logger) *Scheduler {
	return &Scheduler{
		credit: credit,
		period: period,
		log:    log,
		stop:   make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	go func() {
		ticker := time.NewTicker(s.period)
		defer ticker.Stop()

		s.log.Infof("credit scheduler started, interval: %v", s.period)
		s.credit.ProcessDuePayments()
		s.credit.ProcessOverduePayments()

		for {
			select {
			case <-ticker.C:
				s.log.Info("running scheduled credit payment processing")
				s.credit.ProcessDuePayments()
				s.credit.ProcessOverduePayments()
			case <-s.stop:
				s.log.Info("credit scheduler stopped")
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	close(s.stop)
}
