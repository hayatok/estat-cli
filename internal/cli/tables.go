package cli

import (
	"context"

	"github.com/hayatok/estat-cli/internal/estatapi"
	"github.com/spf13/cobra"
)

func (a *app) newTablesCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "tables",
		Short: "Search and inspect statistical tables",
	}
	command.AddCommand(a.newTablesSearchCommand(), a.newTablesDescribeCommand())
	return command
}

func (a *app) newTablesSearchCommand() *cobra.Command {
	var options estatapi.TableSearchOptions
	command := &cobra.Command{
		Use:   "search",
		Short: "Search statistical tables",
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) != 0 {
				return usageError("tables search accepts flags only")
			}
			if options.Limit < 1 || options.Limit > 100000 {
				return usageError("--limit must be between 1 and 100000")
			}
			if options.StartPosition < 1 {
				return usageError("--start must be at least 1")
			}
			if options.SearchKind < 1 || options.SearchKind > 2 {
				return usageError("--kind must be 1 or 2")
			}
			if options.CollectArea < 0 || options.CollectArea > 3 {
				return usageError("--collect-area must be between 0 and 3")
			}
			client, err := a.clientFunc()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(command.Context(), a.timeout)
			defer cancel()
			response, err := client.SearchTables(ctx, options)
			if err != nil {
				return classifyError(err)
			}
			return a.write(response.Data, response.Raw)
		},
	}
	flags := command.Flags()
	flags.StringVarP(&options.Word, "word", "w", "", "search expression (AND, OR and NOT are supported)")
	flags.StringVar(&options.SurveyYears, "survey-years", "", "survey year/month or range")
	flags.StringVar(&options.OpenYears, "open-years", "", "publication year/month or range")
	flags.StringVar(&options.StatsField, "field", "", "2- or 4-digit statistics field code")
	flags.StringVar(&options.StatsCode, "stats-code", "", "5- or 8-digit organization/statistics code")
	flags.IntVar(&options.SearchKind, "kind", 1, "search kind: 1=statistics, 2=small-area/mesh")
	flags.IntVar(&options.CollectArea, "collect-area", 0, "collection area: 1=national, 2=prefecture, 3=municipality")
	flags.StringVar(&options.UpdatedDate, "updated", "", "updated date or range")
	flags.IntVar(&options.StartPosition, "start", 1, "1-based result start position")
	flags.IntVarP(&options.Limit, "limit", "n", 20, "maximum tables to return")
	flags.BoolVar(&options.Explanations, "explanations", false, "include explanations")
	return command
}

func (a *app) newTablesDescribeCommand() *cobra.Command {
	var explanations bool
	command := &cobra.Command{
		Use:   "describe TABLE_ID",
		Short: "Show a table's dimensions and codes",
		Args: func(command *cobra.Command, args []string) error {
			if len(args) != 1 {
				return usageError("tables describe requires exactly one TABLE_ID")
			}
			return nil
		},
		RunE: func(command *cobra.Command, args []string) error {
			client, err := a.clientFunc()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(command.Context(), a.timeout)
			defer cancel()
			response, err := client.GetMetadata(ctx, args[0], explanations)
			if err != nil {
				return classifyError(err)
			}
			return a.write(response.Data, response.Raw)
		},
	}
	command.Flags().BoolVar(&explanations, "explanations", false, "include explanations")
	return command
}
