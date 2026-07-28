package cli

import (
	"context"

	"github.com/hayatok/estat-cli/internal/estatapi"
	"github.com/spf13/cobra"
)

func (a *app) newCatalogCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "catalog",
		Short: "Search downloadable resources and database tables",
	}
	command.AddCommand(a.newCatalogSearchCommand())
	return command
}

func (a *app) newCatalogSearchCommand() *cobra.Command {
	var options estatapi.CatalogSearchOptions
	command := &cobra.Command{
		Use:   "search",
		Short: "Search the e-Stat data catalog",
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) != 0 {
				return usageError("catalog search accepts flags only")
			}
			if options.Limit < 1 || options.Limit > 100000 {
				return usageError("--limit must be between 1 and 100000")
			}
			if options.StartPosition < 1 {
				return usageError("--start must be at least 1")
			}
			client, err := a.clientFunc()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(command.Context(), a.timeout)
			defer cancel()
			response, err := client.SearchCatalog(ctx, options)
			if err != nil {
				return classifyError(err)
			}
			return a.write(response.Data, response.Raw)
		},
	}
	flags := command.Flags()
	flags.StringVarP(&options.Word, "word", "w", "", "search expression")
	flags.StringVar(&options.SurveyYears, "survey-years", "", "survey year/month or range")
	flags.StringVar(&options.OpenYears, "open-years", "", "publication year/month or range")
	flags.StringVar(&options.StatsField, "field", "", "2- or 4-digit statistics field code")
	flags.StringVar(&options.StatsCode, "stats-code", "", "5- or 8-digit organization/statistics code")
	flags.StringVar(&options.DataType, "type", "", "resource type: XLS, CSV, PDF, XML, XLS_REP, or DB")
	flags.StringVar(&options.UpdatedDate, "updated", "", "updated date or range")
	flags.IntVar(&options.StartPosition, "start", 1, "1-based result start position")
	flags.IntVarP(&options.Limit, "limit", "n", 20, "maximum catalog items to return")
	return command
}
