package commands

import (
	"os"

	"github.com/nezhahq/agent/pkg/logger"
	"github.com/nezhahq/service"
)

type Program struct {
	Exit    chan struct{}
	Service service.Service
	Run     func()
}

func (p *Program) Start(s service.Service) error {
	logger.Printf("DIAG: Program.Start interactive=%v", service.Interactive())
	go p.run()
	return nil
}

func (p *Program) Stop(s service.Service) error {
	logger.Printf("DIAG: Program.Stop interactive=%v", service.Interactive())
	close(p.Exit)
	if service.Interactive() {
		os.Exit(0)
	}
	return nil
}

func (p *Program) run() {
	defer func() {
		logger.Printf("DIAG: Program.run defer, interactive=%v", service.Interactive())
		if service.Interactive() {
			p.Stop(p.Service)
		} else {
			p.Service.Stop()
		}
	}()
	logger.Printf("DIAG: Program.run calling p.Run")
	p.Run()
	logger.Printf("DIAG: p.Run returned")
}
