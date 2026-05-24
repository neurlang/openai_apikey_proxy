package v1

import (
	"errors"
	"fmt"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
	"os"
	"sync"
	"time"
)
import . "github.com/martinarisk/di/dependency_injection"

var csvMu sync.Mutex

type IBillingTokenRepository interface {
	Begin(token string) (interfaces.Billing, error)
}

type BillingTokenRepository struct {
	validUsers    *map[string]string
	usageLogFile string
}

type billing struct {
	user          string
	tokens        uint64
	usageLogFile string
}

func (b *billing) GetUser() string {
	return b.user
}

func (b *billing) EndBilling() {
	ts := time.Now().Format("2006-01-02T15:04:05.000")
	log.Now().Infof("[ChaChing] %s %s %d", ts, b.user, b.tokens)
	if b.usageLogFile != "" {
		csvMu.Lock()
		defer csvMu.Unlock()
		f, err := os.OpenFile(b.usageLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return
		}
		defer f.Close()
		fmt.Fprintf(f, "%s,%s,%d\n", ts, b.user, b.tokens)
	}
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
	return &billing{user: user, usageLogFile: r.usageLogFile}, nil
}

func NewBillingTokenRepository(di *DependencyInjection) *BillingTokenRepository {
	accounts := MustAny[interfaces.UserAccounts](di).GetUserAccounts()
	tokens := make(map[string]string, len(accounts))
	for user, token := range accounts {
		tokens[token] = user
	}
	r := &BillingTokenRepository{validUsers: Ptr(tokens)}
	if u, ok := MustAny[interfaces.UsageLogFile](di).(interfaces.UsageLogFile); ok {
		r.usageLogFile = u.GetUsageLogFile()
	}
	return r
}

var _ = (IBillingTokenRepository)(Ptr(BillingTokenRepository{}))
