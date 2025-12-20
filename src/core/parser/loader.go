package parser

import "evault/src/models"

type Loader struct{}

func NewLoader() *Loader {
	return &Loader{}
}

func (l *Loader) Load(pair models.ConfigurationPair) (models.ConfigurationPair, error) {
	return pair, nil
}
