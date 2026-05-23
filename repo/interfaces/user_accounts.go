// Package interfaces defines repository contracts
package interfaces

type UserAccounts interface {
	GetUserAccounts() (map[string]string)
}
