package cli

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/hayatok/estat-cli/internal/config"
	"github.com/hayatok/estat-cli/internal/estatapi"
	"github.com/hayatok/estat-cli/internal/output"
	"github.com/spf13/cobra"
)

type BuildInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

type app struct {
	build      BuildInfo
	output     string
	timeout    time.Duration
	baseURL    string
	stdout     io.Writer
	stderr     io.Writer
	clientFunc func() (*estatapi.Client, error)
}

func NewRootCommand(build BuildInfo) *cobra.Command {
	return newRootCommand(build, os.Stdin, os.Stdout, os.Stderr)
}

func newRootCommand(build BuildInfo, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	instance := &app{
		build:   build,
		timeout: 30 * time.Second,
		stdout:  stdout,
		stderr:  stderr,
	}
	command := &cobra.Command{
		Use:           "estat",
		Short:         "A safe CLI client for the Japanese e-Stat API",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	command.SetIn(stdin)
	command.SetOut(stdout)
	command.SetErr(stderr)
	command.PersistentFlags().StringVarP(&instance.output, "output", "o", "table", "output format: table, json, ndjson, csv, raw")
	command.PersistentFlags().DurationVar(&instance.timeout, "timeout", 30*time.Second, "HTTP request timeout")
	command.PersistentFlags().StringVar(&instance.baseURL, "base-url", "", "override the e-Stat API base URL")
	_ = command.PersistentFlags().MarkHidden("base-url")

	instance.clientFunc = instance.newClient
	command.AddCommand(
		instance.newConfigCommand(),
		instance.newTablesCommand(),
		instance.newDataCommand(),
		instance.newCatalogCommand(),
		instance.newVersionCommand(),
	)
	return command
}

func (a *app) newClient() (*estatapi.Client, error) {
	loaded, err := config.Load()
	if err != nil {
		return nil, configError("could not load e-Stat configuration", err)
	}
	if loaded.Config.AppID == "" {
		return nil, configError(
			fmt.Sprintf("e-Stat application ID is not configured; set %s or create %s", config.AppIDEnvironment, loaded.Path),
			nil,
		)
	}
	baseURL := a.baseURL
	if baseURL == "" {
		baseURL = os.Getenv("ESTAT_BASE_URL")
	}
	return estatapi.NewClient(estatapi.ClientOptions{
		BaseURL: baseURL,
		AppID:   loaded.Config.AppID,
		HTTPClient: &http.Client{
			Timeout: a.timeout,
		},
		UserAgent:  "estat-cli/" + a.build.Version,
		MaxRetries: 3,
	})
}

func (a *app) write(value any, raw []byte) error {
	format, err := output.ParseFormat(a.output)
	if err != nil {
		return usageError(err.Error())
	}
	if err := output.Write(a.stdout, format, value, raw); err != nil {
		return classifyError(err)
	}
	return nil
}

func (a *app) newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version and build information",
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) != 0 {
				return usageError("version accepts no arguments")
			}
			if a.output == "table" {
				_, err := fmt.Fprintf(a.stdout, "estat %s (commit %s, built %s)\n", a.build.Version, a.build.Commit, a.build.Date)
				return err
			}
			return a.write(a.build, nil)
		},
	}
}
