package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Rentalot-ai/rentalot-cli/pkg/rentalotcli"
	"github.com/spf13/cobra"
)

var showingsCmd = &cobra.Command{
	Use:   "showings",
	Short: "Manage property showings",
}

func init() {
	rootCmd.AddCommand(showingsCmd)
	showingsCmd.AddCommand(
		showingsListCmd(),
		showingsGetCmd(),
		showingsCreateCmd(),
		showingsUpdateCmd(),
		showingsCancelCmd(),
		showingsCheckAvailabilityCmd(),
	)
}

const defaultShowingDuration = 30 * time.Minute

// showingTimes returns the API's start and end for a showing of the given length.
func showingTimes(scheduledAt string, duration time.Duration) (start, end string, err error) {
	at, err := time.Parse(time.RFC3339, scheduledAt)
	if err != nil {
		return "", "", fmt.Errorf("--scheduled-at must include a time zone offset, e.g. 2026-03-20T10:00:00-05:00")
	}
	if duration <= 0 {
		return "", "", fmt.Errorf("--duration must be positive")
	}
	return at.UTC().Format(time.RFC3339), at.Add(duration).UTC().Format(time.RFC3339), nil
}

// currentShowingDuration reads a showing's length, so moving it keeps it.
func currentShowingDuration(ctx context.Context, client *rentalotcli.Client, id string) (time.Duration, error) {
	resp, err := client.Get(ctx, "/api/v1/showings/"+id, nil)
	if err != nil {
		return 0, fmt.Errorf("getting showing: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return 0, fmt.Errorf("getting showing: %w", decodeAPIError(resp))
	}
	var current struct {
		Data struct {
			StartTime time.Time `json:"startTime"`
			EndTime   time.Time `json:"endTime"`
		} `json:"data"`
	}
	if err := decodeBody(resp.Body, &current); err != nil {
		return 0, err
	}
	if length := current.Data.EndTime.Sub(current.Data.StartTime); length > 0 {
		return length, nil
	}
	return defaultShowingDuration, nil
}

func showingsListCmd() *cobra.Command {
	var f listFlags
	var propertyID, contactID string
	var output listOutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List showings",
		RunE: func(cmd *cobra.Command, args []string) error {
			useJSON, err := output.useJSON()
			if err != nil {
				return err
			}
			params := f.toQueryParams()
			if propertyID != "" {
				params["propertyId"] = propertyID
			}
			if contactID != "" {
				params["contactId"] = contactID
			}
			client := clientFromContext(cmd)
			resp, err := client.Get(cmd.Context(), "/api/v1/showings", params)
			if err != nil {
				return fmt.Errorf("listing showings: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("listing showings: %w", decodeAPIError(resp))
			}
			if useJSON {
				return printRawJSON(resp.Body)
			}
			var raw any
			if err := decodeBody(resp.Body, &raw); err != nil {
				return err
			}
			rows := [][]string{}
			for _, m := range extractList(raw) {
				rows = append(rows, []string{
					str(m, "id"), str(m, "propertyId"), str(m, "contactId"),
					str(m, "startTime"), str(m, "status"),
				})
			}
			printTable([]string{"ID", "PROPERTY", "CONTACT", "SCHEDULED AT", "STATUS"}, rows)
			return nil
		},
	}
	addListFlags(cmd, &f)
	cmd.Flags().StringVar(&propertyID, "property-id", "", "filter by property ID")
	cmd.Flags().StringVar(&contactID, "contact-id", "", "filter by contact ID")
	addListOutputFlags(cmd, &output)
	return cmd
}

func showingsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a showing by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := clientFromContext(cmd)
			resp, err := client.Get(cmd.Context(), "/api/v1/showings/"+args[0], nil)
			if err != nil {
				return fmt.Errorf("getting showing: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("getting showing: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
}

func showingsCreateCmd() *cobra.Command {
	var propertyID, contactID, title, scheduledAt, notes, idempotencyKey string
	var duration time.Duration
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Schedule a showing",
		RunE: func(cmd *cobra.Command, args []string) error {
			if propertyID == "" {
				return fmt.Errorf("--property-id is required")
			}
			if contactID == "" {
				return fmt.Errorf("--contact-id is required")
			}
			if scheduledAt == "" {
				return fmt.Errorf("--scheduled-at is required")
			}
			start, end, err := showingTimes(scheduledAt, duration)
			if err != nil {
				return err
			}
			body := map[string]any{
				"propertyId": propertyID,
				"contactId":  contactID,
				"title":      title,
				"startTime":  start,
				"endTime":    end,
			}
			if notes != "" {
				body["notes"] = notes
			}
			client := clientFromContext(cmd)
			resp, err := client.PostIdempotent(cmd.Context(), "/api/v1/showings", idempotencyKey, body)
			if err != nil {
				return fmt.Errorf("creating showing: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("creating showing: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
	cmd.Flags().StringVar(&propertyID, "property-id", "", "property ID (required)")
	cmd.Flags().StringVar(&contactID, "contact-id", "", "contact ID (required)")
	cmd.Flags().StringVar(&title, "title", "Property showing", "showing title")
	cmd.Flags().StringVar(&scheduledAt, "scheduled-at", "", "start time with offset, e.g. 2026-03-20T10:00:00-05:00 (required)")
	cmd.Flags().DurationVar(&duration, "duration", defaultShowingDuration, "length of the showing")
	cmd.Flags().StringVar(&notes, "notes", "", "optional notes")
	cmd.Flags().StringVar(&idempotencyKey, "idempotency-key", "", "reuse the same key when repeating a request, so it books once")
	return cmd
}

func showingsUpdateCmd() *cobra.Command {
	var scheduledAt, status, notes string
	var duration time.Duration
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a showing",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			client := clientFromContext(cmd)
			if cmd.Flags().Changed("duration") && scheduledAt == "" {
				return fmt.Errorf("--duration needs --scheduled-at")
			}
			if scheduledAt != "" {
				length := duration
				if !cmd.Flags().Changed("duration") {
					var err error
					if length, err = currentShowingDuration(cmd.Context(), client, args[0]); err != nil {
						return err
					}
				}
				start, end, err := showingTimes(scheduledAt, length)
				if err != nil {
					return err
				}
				body["startTime"], body["endTime"] = start, end
			}
			if status != "" {
				body["status"] = status
			}
			if notes != "" {
				body["notes"] = notes
			}
			if len(body) == 0 {
				return fmt.Errorf("nothing to update: use --scheduled-at, --status or --notes")
			}
			resp, err := client.Patch(cmd.Context(), "/api/v1/showings/"+args[0], body)
			if err != nil {
				return fmt.Errorf("updating showing: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("updating showing: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
	cmd.Flags().StringVar(&scheduledAt, "scheduled-at", "", "new start time with offset, e.g. 2026-03-20T10:00:00-05:00")
	cmd.Flags().DurationVar(&duration, "duration", 0, "new length (default: keep the current one)")
	cmd.Flags().StringVar(&status, "status", "", "status (pending, confirmed, completed, cancelled)")
	cmd.Flags().StringVar(&notes, "notes", "", "notes")
	return cmd
}

func showingsCancelCmd() *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "cancel <id>",
		Short: "Cancel a showing",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{"status": "cancelled"}
			client := clientFromContext(cmd)
			resp, err := client.Patch(cmd.Context(), "/api/v1/showings/"+args[0], body)
			if err != nil {
				return fmt.Errorf("cancelling showing: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("cancelling showing: %w", decodeAPIError(resp))
			}
			success("Showing %s cancelled.", highlight(args[0]))
			return nil
		},
	}
	cmd.Flags().StringVar(&reason, "reason", "", "cancellation reason")
	_ = cmd.Flags().MarkDeprecated("reason", "the API does not store it; use 'showings update <id> --notes' instead")
	return cmd
}

func showingsCheckAvailabilityCmd() *cobra.Command {
	var propertyID, date, dateFrom, dateTo string
	cmd := &cobra.Command{
		Use:     "check-availability",
		Aliases: []string{"availability"},
		Short:   "Check available time slots for a property",
		RunE: func(cmd *cobra.Command, args []string) error {
			if propertyID == "" {
				return fmt.Errorf("--property-id is required")
			}
			if date == "" && dateFrom == "" {
				return fmt.Errorf("--date or --date-from is required (YYYY-MM-DD)")
			}
			params := map[string]string{
				"propertyId": propertyID, "preferredDate": date, "dateFrom": dateFrom, "dateTo": dateTo,
			}
			client := clientFromContext(cmd)
			resp, err := client.Get(cmd.Context(), "/api/v1/showings/availability", params)
			if err != nil {
				return fmt.Errorf("checking availability: %w", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("checking availability: %w", decodeAPIError(resp))
			}
			return printRawJSON(resp.Body)
		},
	}
	cmd.Flags().StringVar(&propertyID, "property-id", "", "property ID (required)")
	cmd.Flags().StringVar(&date, "date", "", "single date to check (YYYY-MM-DD)")
	cmd.Flags().StringVar(&dateFrom, "date-from", "", "first date to check (YYYY-MM-DD)")
	cmd.Flags().StringVar(&dateTo, "date-to", "", "last date to check (YYYY-MM-DD)")
	return cmd
}
