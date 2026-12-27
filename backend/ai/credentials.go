package ai

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

type CredentialStore interface {
	Set(service, account, secret string) error
	Get(service, account string) (string, error)
	Delete(service, account string) error
}
type SystemCredentialStore struct{}

func (SystemCredentialStore) Set(service, account, secret string) error {
	if secret == "" {
		return errors.New("credential is empty")
	}
	return keyring.Set(service, account, secret)
}
func (SystemCredentialStore) Get(service, account string) (string, error) {
	value, err := keyring.Get(service, account)
	if err != nil {
		return "", fmt.Errorf("read credential: %w", err)
	}
	return value, nil
}
func (SystemCredentialStore) Delete(service, account string) error {
	return keyring.Delete(service, account)
}
