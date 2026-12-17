package memstore

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/ardanlabs/service/business/domain/vproductbus"
	"github.com/ardanlabs/service/business/sdk/order"
	"github.com/ardanlabs/service/business/sdk/page"
	"github.com/ardanlabs/service/business/types/money"
	"github.com/ardanlabs/service/business/types/name"
	"github.com/ardanlabs/service/business/types/quantity"
)

// VProductStore is an in-memory vproductbus.Storer.
type VProductStore struct {
	mu       sync.RWMutex
	products []vproductbus.Product
}

var _ vproductbus.Storer = (*VProductStore)(nil)

// NewVProductStore creates a seeded in-memory view-product store.
func NewVProductStore() *VProductStore {
	now := time.Now()
	return &VProductStore{
		products: []vproductbus.Product{
			{
				ID:          SeedProductID,
				UserID:      AdminUserID,
				Name:        name.MustParse("Gopher Mug"),
				Cost:        money.MustParse(19.99),
				Quantity:    quantity.MustParse(3),
				DateCreated: now,
				DateUpdated: now,
				UserName:    name.MustParse("Admin Gopher"),
			},
		},
	}
}

func (s *VProductStore) Query(ctx context.Context, filter vproductbus.QueryFilter, orderBy order.By, pg page.Page) ([]vproductbus.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]vproductbus.Product, 0, len(s.products))
	for _, prd := range s.products {
		if !matchesVProductFilter(prd, filter) {
			continue
		}
		filtered = append(filtered, prd)
	}

	start, end := pageBounds(len(filtered), pg)
	return slices.Clone(filtered[start:end]), nil
}

func (s *VProductStore) Count(ctx context.Context, filter vproductbus.QueryFilter) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, prd := range s.products {
		if matchesVProductFilter(prd, filter) {
			count++
		}
	}
	return count, nil
}

func matchesVProductFilter(prd vproductbus.Product, filter vproductbus.QueryFilter) bool {
	if filter.ID != nil && prd.ID != *filter.ID {
		return false
	}
	if filter.Name != nil && !prd.Name.Equal(*filter.Name) {
		return false
	}
	if filter.Cost != nil && prd.Cost.Value() != *filter.Cost {
		return false
	}
	if filter.Quantity != nil && prd.Quantity.Value() != *filter.Quantity {
		return false
	}
	if filter.UserName != nil && !prd.UserName.Equal(*filter.UserName) {
		return false
	}
	return true
}
