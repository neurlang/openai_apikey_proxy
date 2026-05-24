// Package interfaces defines repository contracts
package interfaces

type Billing interface {
	GetUser() string
	EndBilling()
	SetTokens(tokens uint64)
	AvoidedBilling() bool
}
