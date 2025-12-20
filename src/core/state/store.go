package state

type Store struct {
	Mappings map[string]string
	Metadata map[string]string
}

func NewStore() *Store {
	return &Store{
		Mappings: make(map[string]string),
		Metadata: make(map[string]string),
	}
}
