package state

import "evault/src/models"

type Store struct {
	Mappings map[string]models.SecretMapping
	Vaults   []models.VaultDescriptor
}

func NewStore() *Store {
	return &Store{
		Mappings: make(map[string]models.SecretMapping),
		Vaults:   []models.VaultDescriptor{},
	}
}

func (s *Store) SaveMapping(m models.SecretMapping) {
	s.Mappings[m.ConfigKey] = m
}

func (s *Store) ListMappings() []models.SecretMapping {
	out := make([]models.SecretMapping, 0, len(s.Mappings))
	for _, v := range s.Mappings {
		out = append(out, v)
	}
	return out
}
