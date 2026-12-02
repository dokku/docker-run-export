package main

import (
	"context"
	"os"

	"docker-run-export/commands"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/mitchellh/cli"
)

// The name of the cli tool
var AppName = "docker-run-export"

// Holds the version
var Version string

func main() {
	os.Exit(Run(os.Args[1:]))
}

// Executes the specified subcommand
func Run(args []string) int {
	cliArgs := args
	// When invoked by `docker <plugin-name> ...`, Docker CLI prepends the
	// plugin name as argv[1] and sets DOCKER_CLI_PLUGIN_ORIGINAL_CLI_COMMAND.
	// Strip the prepended name only in that case so direct invocations keep
	// their args intact.
	if os.Getenv("DOCKER_CLI_PLUGIN_ORIGINAL_CLI_COMMAND") != "" &&
		len(args) > 0 && args[0] == "dre" {
		cliArgs = args[1:]
	}

	return command.Main(context.Background(), AppName, Version, cliArgs, Commands)
}

// Returns a list of implemented commands
func Commands(ctx context.Context, meta command.Meta) map[string]cli.CommandFactory {
	return map[string]cli.CommandFactory{
		"docker-cli-plugin-metadata": func() (cli.Command, error) {
			return &commands.DockerCliPluginMetadataCommand{Meta: meta}, nil
		},
		"run": func() (cli.Command, error) {
			return &commands.ExportCommand{Meta: meta}, nil
		},
		"version": func() (cli.Command, error) {
			return &command.VersionCommand{Meta: meta}, nil
		},
	}
}
