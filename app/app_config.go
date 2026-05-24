package app

// GetHttpPort retrieves the HTTP port from the dataset downloads.
func (ac *Configs) GetHttpPort() string {
	for _, config := range ac.Configs {
		port := config.GetHttpPort()

		if port != "" {
			return port
		}
	}
	return ""
}

// GetAdminHttpPort retrieves the HTTP port from the admin configurations.
func (ac *Configs) GetAdminHttpPort() string {
	for _, config := range ac.Configs {
		port := config.GetAdminHttpPort()

		if port != "" {
			return port
		}
	}
	return ""
}

// GetBackend retrieves the backend URL from the configurations.
func (ac *Configs) GetBackend() string {
	for _, config := range ac.Configs {
		backend := config.GetBackend()

		if backend != "" {
			return backend
		}
	}
	return ""
}
// GetTokenPrefix retrieves the TokenPrefix URL from the configurations.
func (ac *Configs) GetTokenPrefix() string {
	for _, config := range ac.Configs {
		TokenPrefix := config.GetTokenPrefix()

		if TokenPrefix != "" {
			return TokenPrefix
		}
	}
	return ""
}

// GetFavIconSite retrieves the favorite icon site from the configurations.
func (ac *Configs) GetFavIconSite() string {
	for _, config := range ac.Configs {
		site := config.GetFavIconSite()

		if site != "" {
			return site
		}
	}
	return ""
}

// GetUsageLogFile retrieves the usage log file path from the configurations.
func (ac *Configs) GetUsageLogFile() string {
	for _, config := range ac.Configs {
		path := config.GetUsageLogFile()

		if path != "" {
			return path
		}
	}
	return ""
}

// GetUserAccounts returns the active user accounts.
func (ac *Configs) GetUserAccounts() (ret map[string]string) {
	ret = make(map[string]string)
	for _, config := range ac.Configs {
		for user, token := range config.GetUserAccounts() {
			ret[user] = token
		}
	}
	return
}
