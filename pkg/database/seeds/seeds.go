// Package seeds provides seeds for the database
package seeds

type Seeds struct{}

func NewSeeds() *Seeds {
	return &Seeds{}
}

func (s *Seeds) Seed() error {
	return nil
}
