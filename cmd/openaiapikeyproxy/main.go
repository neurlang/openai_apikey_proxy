// Main is the main production package for the application executable
package main

import (
	"github.com/martinarisk/di/dependency_injection"
)
import application "github.com/neurlang/openai_apikey_proxy/app"
import "github.com/neurlang/openai_apikey_proxy/repo/interfaces"

// main is the main function for the application executable
func main() {

	var di = dependency_injection.NewDependencyInjection()
	var app = application.NewApp()

	di.Add(app.LoadCmdArgs())

	var conf = app.LoadConfigs(di)

	conf.ConfigureLogger()

	di.Add((interfaces.UserAccounts)(conf))
	di.Add((interfaces.Backend)(conf))
	di.Add((interfaces.TokenPrefix)(conf))
	di.Add((interfaces.UsageLogFile)(conf))

	di.Add(conf)

	var server = app.NewServer(di)

	di.Add(server)

	di.Add(app.NewAppViews(di))

	di.Add(app.NewAppControllers(di))

	server.RunForever()
}
