package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// contractOperation lists what one API endpoint accepts. testdata/api-contract.json
// is derived from the published OpenAPI document (`make sync-schema`).
type contractOperation struct {
	Query    []string `json:"query"`
	Body     []string `json:"body"`
	Required []string `json:"required"`
}

type contract map[string]map[string]contractOperation

func loadContract(t *testing.T) contract {
	t.Helper()
	raw, err := os.ReadFile("testdata/api-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var c contract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// find matches a concrete path to its template, preferring literal segments.
func (c contract) find(method, path string) (contractOperation, bool) {
	got := strings.Split(path, "/")
	best, found := contractOperation{}, false
	bestLiteral := -1
	for template, methods := range c {
		op, ok := methods[strings.ToLower(method)]
		want := strings.Split(template, "/")
		if !ok || len(want) != len(got) {
			continue
		}
		literal := 0
		for i := range want {
			if want[i] == got[i] {
				literal++
			} else if !strings.HasPrefix(want[i], "{") {
				literal = -1
				break
			}
		}
		if literal > bestLiteral {
			best, bestLiteral, found = op, literal, true
		}
	}
	return best, found
}

// TestCommandsMatchAPIContract runs every command and rejects any request the API
// would refuse or, worse, silently ignore part of.
func TestCommandsMatchAPIContract(t *testing.T) {
	workflow := filepath.Join(t.TempDir(), "workflow.json")
	if err := os.WriteFile(workflow, []byte(`{"steps":[{"type":"send_message"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	api := loadContract(t)
	at := "2026-03-20T10:00:00-05:00"
	list := []string{"--limit", "5", "--page", "2"}
	for _, tc := range []struct {
		name string
		cmd  *cobra.Command
		args []string
		want string // JSON body, when the values matter too
	}{
		{"properties list", propertiesListCmd(), list, ""},
		{"properties create", propertiesCreateCmd(), []string{"--address", "1 Elm", "--monthly-rent", "900", "--bedrooms", "1", "--bathrooms", "1"}, ""},
		{"properties update", propertiesUpdateCmd(), []string{"p1", "--monthly-rent", "950"}, ""},
		{"contacts list", contactsListCmd(), list, ""},
		{"contacts create", contactsCreateCmd(), []string{"--name", "Jo", "--email", "jo@example.com"}, ""},
		{"contacts update", contactsUpdateCmd(), []string{"c1", "--notes", "hi"}, ""},
		{"showings list", showingsListCmd(), append([]string{"--property-id", "p1", "--contact-id", "c1"}, list...), ""},
		{"showings create", showingsCreateCmd(), []string{"--property-id", "p1", "--contact-id", "c1", "--scheduled-at", at},
			`{"contactId":"c1","endTime":"2026-03-20T15:30:00Z","propertyId":"p1","startTime":"2026-03-20T15:00:00Z","title":"Property showing"}`},
		{"showings move", showingsUpdateCmd(), []string{"s1", "--scheduled-at", at},
			`{"endTime":"2026-03-20T15:45:00Z","startTime":"2026-03-20T15:00:00Z"}`},
		{"showings update", showingsUpdateCmd(), []string{"s1", "--status", "completed", "--notes", "ok"}, ""},
		{"showings cancel", showingsCancelCmd(), []string{"s1", "--reason", "sick"}, `{"status":"cancelled"}`},
		{"showings availability", showingsCheckAvailabilityCmd(), []string{"--property-id", "p1", "--date-from", "2026-03-20", "--date-to", "2026-03-22"}, ""},
		{"showings availability on a date", showingsCheckAvailabilityCmd(), []string{"--property-id", "p1", "--date", "2026-03-20"}, ""},
		{"conversations list", conversationsListCmd(), append([]string{"--contact-id", "c1"}, list...), ""},
		{"conversations search", conversationsSearchCmd(), []string{"--query", "rent", "--limit", "5"}, ""},
		{"sessions list", sessionsListCmd(), append([]string{"--contact-id", "c1"}, list...), ""},
		{"sessions review", sessionsReviewCmd(), []string{"s1", "--status", "approved", "--notes", "ok"},
			`{"reviewNotes":"ok","reviewStatus":"approved"}`},
		{"settings update", settingsUpdateCmd(), []string{"--business-name", "Elm", "--followup-enabled", "false", "--followup-delay", "24", "--daily-leasing-brief-enabled=true"},
			`{"businessName":"Elm","emailPreferences":{"dailyLeasingBriefEnabled":true},"followupEnabled":false,"followupIdleHours":24}`},
		{"webhooks list", webhooksListCmd(), list, ""},
		{"webhooks create", webhooksCreateCmd(), []string{"--url", "https://h.test", "--events", "contact.created,showing.booked"},
			`{"events":["contact.created","showing.booked"],"url":"https://h.test"}`},
		{"webhooks update", webhooksUpdateCmd(), []string{"w1", "--status", "inactive"}, `{"active":false}`},
		{"webhooks test", webhooksTestCmd(), []string{"w1"}, ""},
		{"workflows list", workflowsListCmd(), list, ""},
		{"workflows create", workflowsCreateCmd(), []string{"--name", "Tour", "--trigger", "manual", "--status", "inactive", "--file", workflow},
			`{"isActive":false,"name":"Tour","steps":[{"type":"send_message"}],"triggerType":"manual"}`},
		{"workflows update", workflowsUpdateCmd(), []string{"w1", "--status", "active"}, `{"isActive":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			handler := func(w http.ResponseWriter, r *http.Request) {
				requests++
				op, ok := api.find(r.Method, r.URL.Path)
				if !ok {
					t.Errorf("the API has no %s %s", r.Method, r.URL.Path)
				}
				for name := range r.URL.Query() {
					if !slices.Contains(op.Query, name) {
						t.Errorf("%s %s does not accept query parameter %q", r.Method, r.URL.Path, name)
					}
				}
				raw, _ := io.ReadAll(r.Body)
				body := map[string]any{}
				if len(raw) > 0 && json.Unmarshal(raw, &body) != nil {
					t.Errorf("body is not a JSON object: %s", raw)
				}
				for name := range body {
					if !slices.Contains(op.Body, name) {
						t.Errorf("%s %s does not accept field %q", r.Method, r.URL.Path, name)
					}
				}
				for _, name := range op.Required {
					if body[name] == nil {
						t.Errorf("%s %s requires field %q", r.Method, r.URL.Path, name)
					}
				}
				if tc.want != "" && r.Method != http.MethodGet {
					if got := strings.TrimSpace(string(raw)); got != tc.want {
						t.Errorf("body = %s\nwant   %s", got, tc.want)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"data":{"id":"x","startTime":"2026-03-19T10:00:00Z","endTime":"2026-03-19T10:45:00Z"}}`)
			}
			if out, err := executeCommand(t, handler, tc.cmd, tc.args...); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if requests == 0 {
				t.Error("no request was sent")
			}
		})
	}
}

func TestShowingsCreateSendsIdempotencyKeyOnlyWhenGiven(t *testing.T) {
	for _, key := range []string{"", "tour-1"} {
		handler := func(w http.ResponseWriter, r *http.Request) {
			if got, sent := r.Header.Get("Idempotency-Key"), len(r.Header.Values("Idempotency-Key")); got != key || (key == "" && sent != 0) {
				t.Errorf("Idempotency-Key = %q (%d sent), want %q", got, sent, key)
			}
			_, _ = io.WriteString(w, `{"data":{}}`)
		}
		args := []string{"--property-id", "p1", "--contact-id", "c1", "--scheduled-at", "2026-03-20T10:00:00Z"}
		if key != "" {
			args = append(args, "--idempotency-key", key)
		}
		if _, err := executeCommand(t, handler, showingsCreateCmd(), args...); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInvalidFlagsSendNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		cmd  *cobra.Command
		args []string
	}{
		"time without an offset":  {showingsCreateCmd(), []string{"--property-id", "p1", "--contact-id", "c1", "--scheduled-at", "2026-03-20T10:00:00"}},
		"negative duration":       {showingsCreateCmd(), []string{"--property-id", "p1", "--contact-id", "c1", "--scheduled-at", "2026-03-20T10:00:00Z", "--duration", "-5m"}},
		"duration without a time": {showingsUpdateCmd(), []string{"s1", "--duration", "1h"}},
		"empty showing update":    {showingsUpdateCmd(), []string{"s1"}},
		"review without a status": {sessionsReviewCmd(), []string{"s1", "--notes", "ok"}},
		"webhook without events":  {webhooksCreateCmd(), []string{"--url", "https://h.test"}},
		"unknown webhook status":  {webhooksUpdateCmd(), []string{"w1", "--status", "off"}},
		"workflow without steps":  {workflowsCreateCmd(), []string{"--name", "Tour", "--trigger", "manual"}},
		"unclear followup switch": {settingsUpdateCmd(), []string{"--followup-enabled", "yess"}},
	} {
		t.Run(name, func(t *testing.T) {
			handler := func(_ http.ResponseWriter, r *http.Request) { t.Errorf("sent %s %s", r.Method, r.URL.Path) }
			if _, err := executeCommand(t, handler, tc.cmd, tc.args...); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
