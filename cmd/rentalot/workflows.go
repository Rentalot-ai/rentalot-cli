package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var workflowsCmd = &cobra.Command{
	Use:   "workflows",
	Short: "Manage automation workflows",
}

func init() {
	rootCmd.AddCommand(workflowsCmd)
	workflowsCmd.AddCommand(
		workflowsListCmd(),
		workflowsGetCmd(),
		workflowsCreateCmd(),
		workflowsUpdateCmd(),
		workflowsDeleteCmd(),
	)
}

func workflowsListCmd() *cobra.Command {
	var f listFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List workflows",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := clientFromContext(cmd)
			resp, err := client.Get(cmd.Context(), "/api/v1/workflows", f.toQueryParams())
			if err != nil {
				return fmt.Errorf("listing workflows: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("listing workflows: %w", decodeAPIError(resp))
			}
			if jsonOutput {
				return printRawJSON(resp.Body)
			}
			var raw any
			if err := decodeBody(resp.Body, &raw); err != nil {
				return err
			}
			rows := [][]string{}
			for _, m := range extractList(raw) {
				rows = append(rows, []string{
					str(m, "id"), str(m, "name"), str(m, "slug"), str(m, "isActive"), str(m, "isPublic"),
				})
			}
			printTable([]string{"ID", "NAME", "SLUG", "ACTIVE", "PUBLIC"}, rows)
			return nil
		},
	}
	addListFlags(cmd, &f)
	return cmd
}

func workflowsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a workflow by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := clientFromContext(cmd)
			resp, err := client.Get(cmd.Context(), "/api/v1/workflows/"+args[0], nil)
			if err != nil {
				return fmt.Errorf("getting workflow: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("getting workflow: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
}

// workflowFlags are the fields create and update share.
type workflowFlags struct {
	name, trigger, status, file string
}

func addWorkflowFlags(cmd *cobra.Command, f *workflowFlags) {
	cmd.Flags().StringVar(&f.name, "name", "", "workflow name")
	cmd.Flags().StringVar(&f.trigger, "trigger", "", "trigger type (manual, deep_link, automatic, scheduled)")
	cmd.Flags().StringVar(&f.status, "status", "", "status (active, inactive)")
	cmd.Flags().StringVar(&f.file, "file", "", "JSON file with workflow fields such as steps; other flags override it")
}

// body merges --file with the flags into an API request.
func (f *workflowFlags) body() (map[string]any, error) {
	body := map[string]any{}
	if f.file != "" {
		raw, err := os.ReadFile(f.file)
		if err != nil {
			return nil, fmt.Errorf("loading workflow: %w", err)
		}
		if err := json.Unmarshal(raw, &body); err != nil || body == nil {
			return nil, fmt.Errorf("parsing workflow %s: want one JSON object", f.file)
		}
	}
	if f.name != "" {
		body["name"] = f.name
	}
	if f.trigger != "" {
		body["triggerType"] = f.trigger
	}
	switch f.status {
	case "":
	case "active", "inactive":
		body["isActive"] = f.status == "active"
	default:
		return nil, fmt.Errorf("--status must be active or inactive")
	}
	return body, nil
}

func workflowsCreateCmd() *cobra.Command {
	var f workflowFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a workflow",
		Long:  `Create a workflow. Steps come from --file, a JSON object such as {"name": "...", "triggerType": "manual", "steps": [...]}.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := f.body()
			if err != nil {
				return err
			}
			for _, field := range []struct{ key, flag string }{
				{"name", "--name"}, {"triggerType", "--trigger"}, {"steps", "--file with steps"},
			} {
				if body[field.key] == nil {
					return fmt.Errorf("%s is required", field.flag)
				}
			}
			client := clientFromContext(cmd)
			resp, err := client.Post(cmd.Context(), "/api/v1/workflows", body)
			if err != nil {
				return fmt.Errorf("creating workflow: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("creating workflow: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
	addWorkflowFlags(cmd, &f)
	return cmd
}

func workflowsUpdateCmd() *cobra.Command {
	var f workflowFlags
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := f.body()
			if err != nil {
				return err
			}
			if len(body) == 0 {
				return fmt.Errorf("nothing to update: use --name, --trigger, --status or --file")
			}
			client := clientFromContext(cmd)
			resp, err := client.Patch(cmd.Context(), "/api/v1/workflows/"+args[0], body)
			if err != nil {
				return fmt.Errorf("updating workflow: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("updating workflow: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
	addWorkflowFlags(cmd, &f)
	return cmd
}

func workflowsDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := clientFromContext(cmd)
			resp, err := client.Delete(cmd.Context(), "/api/v1/workflows/"+args[0])
			if err != nil {
				return fmt.Errorf("deleting workflow: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("deleting workflow: %w", decodeAPIError(resp))
			}
			success("Workflow %s deleted.", highlight(args[0]))
			return nil
		},
	}
}
