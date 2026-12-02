package commands

import (
	"context"
	"fmt"
	stdlog "log"

	"github.com/gin-gonic/gin"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/josegonzalez/service-skeleton/server"
	"github.com/posener/complete"
	"github.com/rs/zerolog/log"
	flag "github.com/spf13/pflag"
)

func init() {
	log.Logger = server.DefaultLogger()
	stdlog.SetFlags(0)
	stdlog.SetOutput(log.Logger)
}

type ServerCommand struct {
	command.Meta
}

func (c *ServerCommand) Name() string {
	return "server"
}

func (c *ServerCommand) Synopsis() string {
	return "Server command"
}

func (c *ServerCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ServerCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Starts a server",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *ServerCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *ServerCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ServerCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	return f
}

func (c *ServerCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{},
	)
}

func (c *ServerCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return runServer(c.Context)
	})
}

func runServer(ctx context.Context) error {
	server.InitializeLogging()
	r := server.GetServer()
	// add your custom logic here
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"hello": "world",
		})
	})

	return server.StartServerWithContext(ctx, r)
}
