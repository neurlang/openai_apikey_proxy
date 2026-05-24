package models

import (
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
	"github.com/sirupsen/logrus"
	easy "github.com/t-tomalak/logrus-easy-formatter"
	"io/ioutil"
	"os"
)

// AppConfig represents the configuration for the application.
type AppConfig struct {
	Port      string
	AdminPort string
	Backend   string

	TokenPrefix   string
	FavIconSite   string
	UsageLogFile  string
	Logging     *struct {
		Level             string
		PrefixedFormatter *struct {
			LogFormat       string
			TimestampFormat string
		}
	}
	UserAccounts []*struct {
		Name  string
		Token string
	}
}

// GetHttpPort returns the HTTP port.
func (c *AppConfig) GetHttpPort() string {
	return c.Port
}

func (c *AppConfig) GetAdminHttpPort() string {
	return c.AdminPort
}

// GetBackend returns the backend URL.
func (c *AppConfig) GetBackend() string {
	return c.Backend
}
// GetTokenPrefix returns the Token Prefix.
func (c *AppConfig) GetTokenPrefix() string {
	return c.TokenPrefix
}

// GetFavIconSite returns the favorite icon site.
func (c *AppConfig) GetFavIconSite() string {
	return c.FavIconSite
}

// GetUsageLogFile returns the usage log file path.
func (c *AppConfig) GetUsageLogFile() string {
	return c.UsageLogFile
}

// GetFavIconSite returns the favorite icon site.
func (c *AppConfig) GetUserAccounts() (ret map[string]string) {
	ret = make(map[string]string)
	for _, account := range c.UserAccounts {
		ret[account.Name] = account.Token
	}
	return ret
}

// ConfigureLogger configures the application's logger.
func (c *AppConfig) ConfigureLogger() {

	if c == nil {
		logrus.SetOutput(ioutil.Discard)
		return
	} else {
		logrus.SetOutput(os.Stderr)
	}

	if c.Logging == nil {
		return
	}

	// set the level
	var lvl logrus.Level
	log.Error0((&lvl).UnmarshalText([]byte(c.Logging.Level)))
	logrus.SetLevel(lvl)

	if c.Logging.PrefixedFormatter == nil {
		return
	}
	var formatter easy.Formatter

	formatter.TimestampFormat = c.Logging.PrefixedFormatter.TimestampFormat
	formatter.LogFormat = c.Logging.PrefixedFormatter.LogFormat

	log.Field("formatter", formatter).Infof("Initializing logging formatter")
	logrus.SetFormatter(&formatter)
	log.Field("formatter", formatter).Infof("Initialized logging formatter")

}
