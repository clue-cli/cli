package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/clue-cli/cli/internal/auth"
	"github.com/spf13/cobra"
)

func newStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start a CLUE fleet copilot session (run this first in any AI window)",
		Long: `Outputs a context prompt that teaches an AI assistant (Claude, etc.) how to
use the CLUE API to answer fleet questions in plain English.

Run this as your first message in any Claude Code window. The AI will read
the output and immediately start working as your fleet management copilot.

If you are not yet logged in, you will be prompted for your credentials first.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			profile, _ := cmd.Flags().GetString("profile")
			baseURL, _ := cmd.Flags().GetString("base-url")

			// Resolve credentials — if missing, run interactive login first.
			creds, err := auth.Resolve(profile)
			if err != nil {
				fmt.Fprintln(out, "No credentials found. Please log in first.")
				fmt.Fprintln(out)
				user, pass, promptErr := auth.Prompt(out)
				if promptErr != nil {
					return promptErr
				}
				fmt.Fprintln(out, "Verifying credentials…")
				if verifyErr := auth.Verify(cmd.Context(), baseURL, user, pass); verifyErr != nil {
					return verifyErr
				}
				if saveErr := auth.Save(profile, auth.Credentials{Username: user, Password: pass, BaseURL: baseURL}); saveErr != nil {
					return fmt.Errorf("could not save to keychain: %w", saveErr)
				}
				creds, err = auth.Resolve(profile)
				if err != nil {
					return err
				}
				fmt.Fprintln(out)
			}

			apiBase := creds.BaseURL
			if apiBase == "" {
				apiBase = auth.DefaultBaseURL
			}

			// Fetch a quick fleet snapshot to include live context.
			snapshot := fetchSnapshot(apiBase, creds.Username, creds.Password)

			printCopilotContext(out, creds.Username, apiBase, snapshot)
			return nil
		},
	}
}

type fleetSnapshot struct {
	TotalAssets      int
	DownAssets       int
	WithFaults       int
	WithInspections  int
	SampleAssetNames []string
	Error            string
}

func fetchSnapshot(baseURL, user, pass string) fleetSnapshot {
	req, err := http.NewRequest("GET", baseURL+"/assets?page_size=100", nil)
	if err != nil {
		return fleetSnapshot{Error: err.Error()}
	}
	req.SetBasicAuth(user, pass)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fleetSnapshot{Error: err.Error()}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return fleetSnapshot{Error: "could not parse fleet data"}
	}

	s := fleetSnapshot{TotalAssets: len(env.Data)}
	for _, asset := range env.Data {
		if status, ok := asset["operationalStatus"].(string); ok && strings.EqualFold(status, "down") {
			s.DownAssets++
		}
		if faults, ok := asset["faultCodes"].(float64); ok && faults > 0 {
			s.WithFaults++
		}
		if issues, ok := asset["inspectionIssues"].(float64); ok && issues > 0 {
			s.WithInspections++
		}
		if name, ok := asset["name"].(string); ok && len(s.SampleAssetNames) < 3 {
			s.SampleAssetNames = append(s.SampleAssetNames, name)
		}
	}
	return s
}

func printCopilotContext(out io.Writer, username, apiBase string, s fleetSnapshot) {
	fmt.Fprintf(out, `
═══════════════════════════════════════════════════════
  CLUE Fleet Management Copilot — Session Ready
═══════════════════════════════════════════════════════

You are now acting as an AI-powered fleet management copilot connected to
a live CLUE account via the public API.

AUTHENTICATION
  User: %s
  API:  %s

`, username, apiBase)

	if s.Error != "" {
		fmt.Fprintf(out, "FLEET SNAPSHOT\n  (could not fetch: %s)\n\n", s.Error)
	} else {
		fmt.Fprintf(out, `LIVE FLEET SNAPSHOT (fetched now)
  Total assets:           %d
  Currently down:         %d
  Active fault codes:     %d
  Open inspection issues: %d
`, s.TotalAssets, s.DownAssets, s.WithFaults, s.WithInspections)
		if len(s.SampleAssetNames) > 0 {
			fmt.Fprintf(out, "  Sample assets:          %s\n", strings.Join(s.SampleAssetNames, ", "))
		}
		fmt.Fprintln(out)
	}

	fmt.Fprintf(out, `YOUR ROLE
  Answer fleet questions in plain English. Always fetch real data before
  answering — never guess or make up numbers. Use the clue CLI below.

AVAILABLE COMMANDS
  clue assets list [--page-size N] [--output table|csv|json]
  clue workorders list [--output table]
  clue faultcodes list
  clue inspections list
  clue projects list
  clue daily-calculations --from YYYY-MM-DD --to YYYY-MM-DD [--output csv]
  clue timecards list
  clue fleet list
  clue --help                    ← full command reference

EXAMPLE QUESTIONS YOU CAN NOW ANSWER
  "How many assets are down right now?"
  "Show me all equipment with active fault codes"
  "Which assets haven't been seen in the last 30 days?"
  "What work orders are open on asset 12345?"
  "Which projects does our equipment work on?"
  "Give me a CSV of daily engine hours for May"

Start by asking me anything about the fleet.
═══════════════════════════════════════════════════════
`)
}
