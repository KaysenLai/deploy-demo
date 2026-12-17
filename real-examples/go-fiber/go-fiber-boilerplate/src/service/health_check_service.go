package service

import (
	"app/src/database"
	"app/src/utils"
	"errors"
	"runtime"

	"github.com/sirupsen/logrus"
)

type HealthCheckService interface {
	GormCheck() error
	MemoryHeapCheck() error
}

type healthCheckService struct {
	Log   *logrus.Logger
	Store *database.Store
}

func NewHealthCheckService(store *database.Store) HealthCheckService {
	return &healthCheckService{
		Log:   utils.Log,
		Store: store,
	}
}

// GormCheck reports the in-memory store as healthy without touching any database.
func (s *healthCheckService) GormCheck() error {
	return nil
}

// MemoryHeapCheck checks if heap memory usage exceeds a threshold
func (s *healthCheckService) MemoryHeapCheck() error {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	heapAlloc := memStats.HeapAlloc
	heapThreshold := uint64(300 * 1024 * 1024)

	s.Log.Infof("Heap Memory Allocation: %v bytes", heapAlloc)

	if heapAlloc > heapThreshold {
		s.Log.Errorf("Heap memory usage exceeds threshold: %v bytes", heapAlloc)
		return errors.New("heap memory usage too high")
	}

	return nil
}
