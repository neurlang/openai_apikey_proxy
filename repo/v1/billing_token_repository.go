package v1

import (
	"errors"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
)
import . "github.com/martinarisk/di/dependency_injection"

type IBillingTokenRepository interface {
	Begin(token string) (interfaces.Billing, error)
}

type BillingTokenRepository struct {
	validUsers *map[string]string
}

type billing struct {
	user   string
	tokens uint64
}

func (b *billing) GetUser() string {
	return b.user
}

func (b *billing) EndBilling() {
	log.Now().Infof("[ChaChing] %s %d", b.user, b.tokens)
}

func (b *billing) AvoidedBilling() bool {
	return b.tokens == 0
}

func (b *billing) SetTokens(tokens uint64) {
	b.tokens = tokens
}

var ErrorCantBegin = errors.New("cant_begin")

func (r *BillingTokenRepository) Begin(token string) (interfaces.Billing, error) {
	user, ok := (*r.validUsers)[token]
	if !ok {
		return nil, ErrorCantBegin
	}
	return &billing{user: user}, nil
}

func NewBillingTokenRepository(di *DependencyInjection) *BillingTokenRepository {
	accounts := MustAny[interfaces.UserAccounts](di).GetUserAccounts()
	tokens := make(map[string]string, len(accounts))
	for user, token := range accounts {
		tokens[token] = user
	}
	return &BillingTokenRepository{validUsers: Ptr(tokens)}
}

var _ = (IBillingTokenRepository)(Ptr(BillingTokenRepository{}))
