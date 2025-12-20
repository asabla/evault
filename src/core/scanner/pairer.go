package scanner

import "evault/src/models"

type Pairer struct{}

func NewPairer() *Pairer {
	return &Pairer{}
}

func (p *Pairer) Pair() []models.ConfigurationPair {
	return nil
}
