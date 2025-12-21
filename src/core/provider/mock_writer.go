package provider

import (
	"context"
	"errors"
	"sync"
)

var (
	mockStoreMu sync.Mutex
	mockStore   = make(map[string]map[string]string)
)

func (p *MockProvider) PutSecret(ctx context.Context, vault string, name string, value string) error {
	_ = ctx
	if vault == "" || name == "" {
		return errors.New("vault and name required")
	}
	mockStoreMu.Lock()
	defer mockStoreMu.Unlock()
	if _, ok := mockStore[vault]; !ok {
		mockStore[vault] = make(map[string]string)
	}
	mockStore[vault][name] = value
	return nil
}

func (p *MockProvider) DeleteSecret(ctx context.Context, vault string, name string) error {
	_ = ctx
	if vault == "" || name == "" {
		return errors.New("vault and name required")
	}
	mockStoreMu.Lock()
	defer mockStoreMu.Unlock()
	if _, ok := mockStore[vault]; !ok {
		return nil
	}
	delete(mockStore[vault], name)
	return nil
}
