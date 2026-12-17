package health

// Repository reports readiness. In the database-free demo it always succeeds.
type Repository interface {
	Readiness() error
}

type repository struct{}

func NewRepo() *repository {
	return &repository{}
}

func (r *repository) Readiness() error {
	return nil
}
