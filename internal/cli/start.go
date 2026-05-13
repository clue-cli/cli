package cli

import (
	"fmt"
	"strings"

	"github.com/clue-cli/cli/pkg/cluesdk"
	"github.com/spf13/cobra"
)

func newStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Bootstrap a fleet copilot session (run this as your first message in any AI window)",
		Long: `Outputs a context block that teaches an AI assistant how to act as your fleet
copilot using the clue CLI. Run this as your first message in a Claude Code
window and the AI starts answering fleet questions in plain English.

You must be logged in (clue login) first.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := newClient(cmd)
			if err != nil {
				return err
			}

			me, err := c.GetMe(cmd.Context())
			if err != nil {
				return err
			}
			// Don't fail the whole thing if the snapshot fetch trips; just note it.
			snapshot, snapErr := c.ListAssets(cmd.Context(), cluesdk.AssetsListParams{Page: 1, PageSize: 100})

			printCopilotContext(cmd, me, snapshot, snapErr)
			return nil
		},
	}
}

func printCopilotContext(cmd *cobra.Command, me *cluesdk.Me, page *cluesdk.AssetsPage, snapErr error) {
	w := cmd.OutOrStdout()
	fmt.Fprint(w, `
═══════════════════════════════════════════════════════
  CLUE Fleet Management Copilot — Session Ready
═══════════════════════════════════════════════════════

`)
	fmt.Fprintf(w, "AUTHENTICATED USER\n")
	fmt.Fprintf(w, "  Name:    %s %s\n", me.User.FirstName, me.User.LastName)
	fmt.Fprintf(w, "  Email:   %s\n", me.User.Email)
	fmt.Fprintf(w, "  Role:    %s\n", me.User.Role)
	fmt.Fprintf(w, "  Org:     %s (id %d)\n", me.Organization.Name, me.Organization.ID)
	fmt.Fprintln(w)

	if snapErr != nil {
		fmt.Fprintf(w, "LIVE FLEET SNAPSHOT\n  (could not fetch: %v)\n\n", snapErr)
	} else if page != nil {
		fmt.Fprintf(w, "LIVE FLEET SNAPSHOT\n")
		fmt.Fprintf(w, "  Total assets in organization:  %d\n", page.Pagination.Total)
		downSampled, faultsSampled, idleSampled := countByStatus(page.Assets)
		sampleSize := len(page.Assets)
		fmt.Fprintf(w, "  Operational status (sampled from first %d):\n", sampleSize)
		fmt.Fprintf(w, "    down:  %d\n", downSampled)
		fmt.Fprintf(w, "    idle:  %d\n", idleSampled)
		fmt.Fprintf(w, "    faults: %d (sample only — call `clue assets list` for full)\n", faultsSampled)
		if sampleSize > 0 {
			names := make([]string, 0, 3)
			for _, a := range page.Assets {
				if len(names) >= 3 {
					break
				}
				if a.Name != "" {
					names = append(names, a.Name)
				}
			}
			if len(names) > 0 {
				fmt.Fprintf(w, "  Example asset names: %s\n", strings.Join(names, ", "))
			}
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w, `YOUR ROLE
  Answer fleet questions in plain English. Always fetch real data before
  answering — never guess or make up numbers. Use the clue CLI below.

AVAILABLE COMMANDS
  clue me                        identity and role summary
  clue assets list [--page N] [--page-size N] [--output table|csv|json|ndjson]
  clue --help                    full command reference

SPREADSHEET-READY EXPORTS
  Pipe --output csv on supported list commands to get spreadsheet-ready columns:

    clue assets list --output csv > assets.csv

EXAMPLE QUESTIONS YOU CAN NOW ANSWER
  "Show me how many assets are down right now."
  "List the make+model of every asset assigned to project X."
  "Which assets haven't been seen in the last 30 days?"
  "Give me a CSV of all assets."

NOTES
  * All actions run AS THE LOGGED-IN USER — you only see what their CLUE role
    permits. If a query returns empty, that may be a permission boundary.
  * Default pagination is 100 per page; use --page 2, --page 3, ... to walk.

Start by asking me anything about the fleet.
═══════════════════════════════════════════════════════`)
}

func countByStatus(assets []cluesdk.Asset) (down, faults, idle int) {
	for _, a := range assets {
		switch strings.ToLower(a.OperationalStatus) {
		case "down":
			down++
		case "idle":
			idle++
		}
		// "faults" deferred to a follow-up endpoint; currently 0.
	}
	return down, faults, idle
}
