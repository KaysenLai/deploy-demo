package memstore

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/ardanlabs/service/business/domain/productbus"
	"github.com/ardanlabs/service/business/sdk/order"
	"github.com/ardanlabs/service/business/sdk/page"
	"github.com/ardanlabs/service/business/sdk/sqldb"
	"github.com/ardanlabs/service/business/types/money"
	"github.com/ardanlabs/service/business/types/name"
	"github.com/ardanlabs/service/business/types/quantity"
	"github.com/google/uuid"
)

// SeedProductID is a fixed product id used for the in-memory seed product.
var SeedProductID = uuid.MustParse("6f1f2a3b-4c5d-4e6f-8a9b-0c1d2e3f4a5b")

// ProductStore is an in-memory productbus.Storer.
type ProductStore struct {
	mu       sync.RWMutex
	products []productbus.Product
}

var _ productbus.Storer = (*ProductStore)(nil)

// NewProductStore creates a seeded in-memory product store.
func NewProductStore() *ProductStore {
	now := time.Now()
	return &ProductStore{
		products: []productbus.Product{
			{
				ID:          SeedProductID,
				Name:        name.MustParse("Gopher Mug"),
				Cost:        money.MustParse(19.99),
				Quantity:    quantity.MustParse(3),
				UserID:      AdminUserID,
				DateCreated: now,
				DateUpdated: now,
			},
		},
	}
}

func (s *ProductStore) NewWithTx(tx sqldb.CommitRollbacker) (productbus.Storer, error) {
	return s, nil
}

func (s *ProductStore) Create(ctx context.Context, prd productbus.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.products = append(s.products, prd)
	return nil
}

func (s *ProductStore) Update(ctx context.Context, prd productbus.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.products {
		if s.products[i].ID == prd.ID {
			s.products[i] = prd
			return nil
		}
	}
	return productbus.ErrNotFound
}

func (s *ProductStore) Delete(ctx context.Context, prd productbus.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.products {
		if s.products[i].ID == prd.ID {
			s.products = append(s.products[:i], s.products[i+1:]...)
			return nil
		}
	}
	return productbus.ErrNotFound
}

func (s *ProductStore) Query(ctx context.Context, filter productbus.QueryFilter, orderBy order.By, pg page.Page) ([]productbus.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]productbus.Product, 0, len(s.products))
	for _, prd := range s.products {
		if !matchesProductFilter(prd, filter) {
			continue
		}
		filtered = append(filtered, prd)
	}

	start, end := pageBounds(len(filtered), pg)
	return slices.Clone(filtered[start:end]), nil
}

func (s *ProductStore) Count(ctx context.Context, filter productbus.QueryFilter) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, prd := range s.products {
		if matchesProductFilter(prd, filter) {
			count++
		}
	}
	return count, nil
}

func (s *ProductStore) QueryByID(ctx context.Context, productID uuid.UUID) (productbus.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, prd := range s.products {
		if prd.ID == productID {
			return prd, nil
		}
	}
	return productbus.Product{}, productbus.ErrNotFound
}

func (s *ProductStore) QueryByUserID(ctx context.Context, userID uuid.UUID) ([]productbus.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]productbus.Product, 0)
	for _, prd := range s.products {
		if prd.UserID == userID {
			result = append(result, prd)
		}
	}
	return result, nil
}

func matchesProductFilter(prd productbus.Product, filter productbus.QueryFilter) bool {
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
	return true
}
