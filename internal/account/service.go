package account

import (
	"fmt"
	"sync"
)

type Service struct {
	mu   sync.Mutex
	accounts map[string]Account
}

func NewService() *Service {
	return &Service{
		accounts: make(map[string]Account),
	}	
}

func (s *Service) CreateAccount(id, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.accounts[id]; exists {
		return fmt.Errorf("account with ID %s already exists", id)
	}
	s.accounts[id] = Account{
		ID:   id,
		Name: name,
	}
	return nil
}

func (s *Service) ReadAccount(id string) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if account, exists := s.accounts[id]; exists {
		return account, nil
	}
	return Account{}, fmt.Errorf("account with ID %s not found", id)
}

func (s *Service) UpdateAccount(id, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.accounts[id];!exists {
		return fmt.Errorf("account with ID %s not found", id)
	}
	s.accounts[id].Name = name
	return nil
}

func (s *Service) DeleteAccount(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.accounts[id];!exists {
		return fmt.Errorf("account with ID %s not found", id)
	}
	delete(s.accounts, id)
	return nil
}