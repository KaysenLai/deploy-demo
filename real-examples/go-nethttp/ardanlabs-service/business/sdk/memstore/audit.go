package memstore

import (
	"context"
	"slices"
	"sync"

	"github.com/ardanlabs/service/business/domain/auditbus"
	"github.com/ardanlabs/service/business/sdk/order"
	"github.com/ardanlabs/service/business/sdk/page"
	"github.com/ardanlabs/service/business/sdk/sqldb"
)

// AuditStore is an in-memory auditbus.Storer.
type AuditStore struct {
	mu     sync.RWMutex
	audits []auditbus.Audit
}

var _ auditbus.Storer = (*AuditStore)(nil)

// NewAuditStore creates an empty in-memory audit store.
func NewAuditStore() *AuditStore {
	return &AuditStore{}
}

func (s *AuditStore) NewWithTx(tx sqldb.CommitRollbacker) (auditbus.Storer, error) {
	return s, nil
}

func (s *AuditStore) Create(ctx context.Context, audit auditbus.Audit) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.audits = append(s.audits, audit)
	return nil
}

func (s *AuditStore) Query(ctx context.Context, filter auditbus.QueryFilter, orderBy order.By, pg page.Page) ([]auditbus.Audit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]auditbus.Audit, 0, len(s.audits))
	for _, audit := range s.audits {
		if !matchesAuditFilter(audit, filter) {
			continue
		}
		filtered = append(filtered, audit)
	}

	start, end := pageBounds(len(filtered), pg)
	return slices.Clone(filtered[start:end]), nil
}

func (s *AuditStore) Count(ctx context.Context, filter auditbus.QueryFilter) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, audit := range s.audits {
		if matchesAuditFilter(audit, filter) {
			count++
		}
	}
	return count, nil
}

func matchesAuditFilter(audit auditbus.Audit, filter auditbus.QueryFilter) bool {
	if filter.ObjID != nil && audit.ObjID != *filter.ObjID {
		return false
	}
	if filter.ObjDomain != nil && !audit.ObjDomain.Equal(*filter.ObjDomain) {
		return false
	}
	if filter.ObjName != nil && !audit.ObjName.Equal(*filter.ObjName) {
		return false
	}
	if filter.ActorID != nil && audit.ActorID != *filter.ActorID {
		return false
	}
	if filter.Action != nil && audit.Action != *filter.Action {
		return false
	}
	if filter.Since != nil && audit.Timestamp.Before(*filter.Since) {
		return false
	}
	if filter.Until != nil && audit.Timestamp.After(*filter.Until) {
		return false
	}
	return true
}
