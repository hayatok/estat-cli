package cli

import (
	"context"
	"fmt"

	"github.com/hayatok/estat-cli/internal/estatapi"
	"github.com/spf13/cobra"
)

type dataFlags struct {
	filters dimensionFlags
	from    dimensionFlags
	to      dimensionFlags
	levels  dimensionFlags
}

func (a *app) newDataCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "data",
		Short: "Count and retrieve statistical data",
	}
	command.AddCommand(a.newDataCountCommand(), a.newDataGetCommand())
	return command
}

func addDimensionFlags(command *cobra.Command, flags *dataFlags) {
	command.Flags().Var(&flags.filters, "filter", "dimension filter, e.g. area=13000 or cat01=001,002 (repeatable)")
	command.Flags().Var(&flags.from, "from", "dimension range start, e.g. time=2020000000 (repeatable)")
	command.Flags().Var(&flags.to, "to", "dimension range end, e.g. time=2025000000 (repeatable)")
	command.Flags().Var(&flags.levels, "level", "dimension hierarchy level/range, e.g. area=2 or area=2-3 (repeatable)")
}

func buildDataOptions(tableID string, flags dataFlags) (estatapi.DataOptions, error) {
	filters, err := parseDimensions(flags.filters)
	if err != nil {
		return estatapi.DataOptions{}, err
	}
	from, err := parseDimensions(flags.from)
	if err != nil {
		return estatapi.DataOptions{}, err
	}
	to, err := parseDimensions(flags.to)
	if err != nil {
		return estatapi.DataOptions{}, err
	}
	levels, err := parseDimensions(flags.levels)
	if err != nil {
		return estatapi.DataOptions{}, err
	}
	return estatapi.DataOptions{
		TableID: tableID,
		Filters: filters,
		From:    from,
		To:      to,
		Levels:  levels,
	}, nil
}

func (a *app) newDataCountCommand() *cobra.Command {
	var flags dataFlags
	command := &cobra.Command{
		Use:   "count TABLE_ID",
		Short: "Count matching cells without retrieving them",
		Args: func(command *cobra.Command, args []string) error {
			if len(args) != 1 {
				return usageError("data count requires exactly one TABLE_ID")
			}
			return nil
		},
		RunE: func(command *cobra.Command, args []string) error {
			options, err := buildDataOptions(args[0], flags)
			if err != nil {
				return usageError(err.Error())
			}
			options.CountOnly = true
			options.IncludeMeta = false
			options.Limit = 1
			client, err := a.clientFunc()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(command.Context(), a.timeout)
			defer cancel()
			response, err := client.GetData(ctx, options)
			if err != nil {
				return classifyError(err)
			}
			count := struct {
				SchemaVersion string `json:"schema_version"`
				Kind          string `json:"kind"`
				TableID       string `json:"table_id"`
				Count         int    `json:"count"`
			}{
				SchemaVersion: estatapi.SchemaVersion,
				Kind:          "count",
				TableID:       args[0],
				Count:         response.Data.Page.Total,
			}
			return a.write(count, response.Raw)
		},
	}
	addDimensionFlags(command, &flags)
	return command
}

func (a *app) newDataGetCommand() *cobra.Command {
	var flags dataFlags
	var start, pageSize, maxRecords int
	var allPages bool
	command := &cobra.Command{
		Use:   "get TABLE_ID",
		Short: "Retrieve normalized statistical data",
		Args: func(command *cobra.Command, args []string) error {
			if len(args) != 1 {
				return usageError("data get requires exactly one TABLE_ID")
			}
			return nil
		},
		RunE: func(command *cobra.Command, args []string) error {
			if pageSize < 1 || pageSize > 100000 {
				return usageError("--page-size must be between 1 and 100000")
			}
			if maxRecords < 1 {
				return usageError("--max-records must be at least 1")
			}
			if start < 1 {
				return usageError("--start must be at least 1")
			}
			if a.output == "raw" && allPages {
				return usageError("--output raw cannot be combined with --all-pages")
			}
			options, err := buildDataOptions(args[0], flags)
			if err != nil {
				return usageError(err.Error())
			}
			options.StartPosition = start
			options.Limit = min(pageSize, maxRecords)
			options.IncludeMeta = true
			client, err := a.clientFunc()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(command.Context(), a.timeout)
			defer cancel()

			response, err := client.GetData(ctx, options)
			if err != nil {
				return classifyError(err)
			}
			data := response.Data
			raw := response.Raw
			if len(data.Records) > maxRecords {
				data.Records = data.Records[:maxRecords]
				data.Page.Truncated = true
			}
			if !allPages {
				if data.Page.Next > 0 {
					data.Page.Truncated = true
				}
				return a.write(data, raw)
			}

			for data.Page.Next > 0 && len(data.Records) < maxRecords {
				remaining := maxRecords - len(data.Records)
				options.StartPosition = data.Page.Next
				options.Limit = min(pageSize, remaining)
				options.IncludeMeta = false
				next, err := client.GetData(ctx, options)
				if err != nil {
					return classifyError(err)
				}
				if len(next.Data.Records) > remaining {
					next.Data.Records = next.Data.Records[:remaining]
					data.Page.Truncated = true
				}
				data.Records = append(data.Records, next.Data.Records...)
				data.Page.To = next.Data.Page.To
				data.Page.Next = next.Data.Page.Next
			}
			if data.Page.Next > 0 {
				data.Page.Truncated = true
			}
			return a.write(data, raw)
		},
	}
	addDimensionFlags(command, &flags)
	command.Flags().IntVar(&start, "start", 1, "1-based API start position")
	command.Flags().IntVar(&pageSize, "page-size", 1000, "records per API request")
	command.Flags().BoolVar(&allPages, "all-pages", false, "follow NEXT_KEY and retrieve additional pages")
	command.Flags().IntVar(&maxRecords, "max-records", 10000, "hard limit across all pages")
	command.Example = fmt.Sprintf(`  estat data get 0000000000 --filter area=13000 --output json
  estat data get 0000000000 --from time=2020000000 --to time=2025000000 --all-pages --max-records 5000`)
	return command
}
