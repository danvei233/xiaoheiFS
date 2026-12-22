package main

import (
	"golang.org/x/sys/windows/svc"
	"log"
	"os"
	"path/filepath"
)

type winService struct{}

func (winService) Execute(_ []string, ch <-chan svc.ChangeRequest, out chan<- svc.Status) (bool, uint32) {
	out <- svc.Status{State: svc.StartPending}
	done := make(chan struct{})
	go func() { serve(); close(done) }()
	out <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for req := range ch {
		switch req.Cmd {
		case svc.Interrogate:
			out <- req.CurrentStatus
		case svc.Stop, svc.Shutdown:
			out <- svc.Status{State: svc.StopPending}
			stop()
			<-done
			return false, 0
		}
	}
	return false, 0
}
func runService() bool {
	name := os.Getenv("XH_WINDOWS_SERVICE")
	if name == "" || os.Getenv("XH_WINDOWS_WRAPPER") == "nssm" {
		return false
	}
	running, _ := svc.IsWindowsService()
	if !running {
		return false
	}
	// Windows starts native services in System32. Keep application data beside the service binary.
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	if err = os.Chdir(filepath.Dir(exe)); err != nil {
		log.Fatal(err)
	}
	if err := svc.Run(name, winService{}); err != nil {
		log.Fatal(err)
	}
	return true
}
