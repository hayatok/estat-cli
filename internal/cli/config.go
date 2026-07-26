package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hayatok/estat-cli/internal/config"
	"github.com/hayatok/estat-cli/internal/estatapi"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type configStatus struct {
	Configured bool   `json:"configured"`
	Source     string `json:"source"`
	Path       string `json:"path"`
	Online     bool   `json:"online"`
}

func (a *app) newConfigCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Inspect e-Stat CLI configuration",
	}
	command.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Print the configuration file path",
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) != 0 {
				return usageError("config path accepts no arguments")
			}
			path, err := config.Path()
			if err != nil {
				return classifyError(err)
			}
			_, err = fmt.Fprintln(a.stdout, path)
			return err
		},
	})
	command.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Check credentials and API connectivity",
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) != 0 {
				return usageError("config check accepts no arguments")
			}
			loaded, err := config.Load()
			if err != nil {
				return classifyError(err)
			}
			if loaded.Config.AppID == "" {
				return configError(
					fmt.Sprintf("e-Stat application ID is not configured; set %s or create %s", config.AppIDEnvironment, loaded.Path),
					nil,
				)
			}
			client, err := a.clientFunc()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(command.Context(), a.timeout)
			defer cancel()
			_, err = client.SearchTables(ctx, estatapi.TableSearchOptions{Limit: 1})
			if err != nil {
				return classifyError(err)
			}
			return a.write(configStatus{
				Configured: true,
				Source:     loaded.Source,
				Path:       loaded.Path,
				Online:     true,
			}, nil)
		},
	})
	command.AddCommand(&cobra.Command{
		Use:   "set",
		Short: "Securely save an e-Stat application ID",
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) != 0 {
				return usageError("config set accepts no arguments; the application ID is read securely")
			}
			input, ok := command.InOrStdin().(*os.File)
			if !ok || !term.IsTerminal(int(input.Fd())) {
				return usageError("config set requires an interactive terminal")
			}
			fmt.Fprint(a.stderr, "e-Stat application ID: ")
			secret, err := term.ReadPassword(int(input.Fd()))
			fmt.Fprintln(a.stderr)
			if err != nil {
				return classifyError(err)
			}
			path, err := config.Save(strings.TrimSpace(string(secret)))
			for index := range secret {
				secret[index] = 0
			}
			if err != nil {
				return classifyError(err)
			}
			_, err = fmt.Fprintf(a.stdout, "Saved e-Stat application ID to %s\n", path)
			return err
		},
	})
	return command
}
