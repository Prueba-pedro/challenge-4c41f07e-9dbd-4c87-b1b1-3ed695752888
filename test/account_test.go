package account_test

import (
	"testing"
	"internal/account"
)

func TestCreateAccount(t *testing.T) {
	service := account.NewService()
	err := service.CreateAccount("1", "John Doe")
	if err!= nil {
		t.Errorf("Error creating account: %v", err)
	}
}

func TestReadAccount(t *testing.T) {
	service := account.NewService()
	err := service.CreateAccount("1", "John Doe")
	if err!= nil {
		t.Errorf("Error creating account: %v", err)
	}
	account, err := service.ReadAccount("1")
	if err!= nil {
		t.Errorf("Error reading account: %v", err)
	}
	if account.Name!= "John Doe" {
		t.Errorf("Expected account name to be John Doe, got %s", account.Name)
	}
}

func TestUpdateAccount(t *testing.T) {
	service := account.NewService()
	err := service.CreateAccount("1", "John Doe")
	if err!= nil {
		t.Errorf("Error creating account: %v", err)
	}
	err = service.UpdateAccount("1", "Jane Doe")
	if err!= nil {
		t.Errorf("Error updating account: %v", err)
	}
	account, err := service.ReadAccount("1")
	if err!= nil {
		t.Errorf("Error reading account: %v", err)
	}
	if account.Name!= "Jane Doe" {
		t.Errorf("Expected account name to be Jane Doe, got %s", account.Name)
	}
}

func TestDeleteAccount(t *testing.T) {
	service := account.NewService()
	err := service.CreateAccount("1", "John Doe")
	if err!= nil {
		t.Errorf("Error creating account: %v", err)
	}
	err = service.DeleteAccount("1")
	if err!= nil {
		t.Errorf("Error deleting account: %v", err)
	}
	_, err = service.ReadAccount("1")
	if err == nil {
		t.Errorf("Expected account to be deleted, but it was found")
	}
}