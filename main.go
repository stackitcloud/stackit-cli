package main

import (
	"fmt"
	"os"

	"github.com/stackitcloud/stackit-cli/internal/cmd"
	"github.com/stackitcloud/stackit-cli/internal/pkg/auth"
	"github.com/stackitcloud/stackit-cli/internal/pkg/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/config"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

// These values are overwritten by GoReleaser at build time
var (
	version = "DEV"
	date    = "UNKNOWN"
)

func main() {
	// Set up configuration files
	config.InitConfig()

	printer := print.NewPrinter(
		os.Stdin,
		os.Stdout,
		os.Stderr,
	)

	authCfgOption, err := auth.AuthenticationConfig(printer, auth.AuthorizeUser)
	if err != nil {
		printer.Debug(print.ErrorLevel, "configure authentication: %v", err)
		os.Exit(1)
	}

	clients, err := types.InitClientCollection(&client.DefaultClientFactory{
		AuthConfig: authCfgOption,
		Printer:    printer,
		UserAgent:  fmt.Sprintf("stackit-cli/%s", version),
	})
	if err != nil {
		printer.Debug(print.ErrorLevel, "initialize clients: %v", err)
		os.Exit(1)
	}

	params := types.CmdParams{
		Printer:    printer,
		CliVersion: version,
		Date:       date,
		Fs:         utils.OsFS{},
		Args:       os.Args[1:],
		Clients:    clients,
	}

	if !cmd.Execute(&params) {
		os.Exit(1)
	}
}
