package v1

import (
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
)
import . "github.com/martinarisk/di/dependency_injection"

type IValidateTokenRepository interface {
	IsValid(token string) bool
}

type ValidateTokenRepository struct {
	validTokens *map[string]struct{}
}

func (r *ValidateTokenRepository) IsValid(token string) bool {
	_, ok := (*r.validTokens)[token]
	return ok
}

func NewValidateTokenRepository(di *DependencyInjection) *ValidateTokenRepository {
	accounts := MustAny[interfaces.UserAccounts](di).GetUserAccounts()
	tokens := make(map[string]struct{}, len(accounts))
	for _, token := range accounts {
		tokens[token] = struct{}{}
	}
	return &ValidateTokenRepository{validTokens: Ptr(tokens)}
}

var _ = (IValidateTokenRepository)(Ptr(ValidateTokenRepository{}))
