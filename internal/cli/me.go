package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func newMeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "me",
		Short: "Show the user, organization, and session this CLI is authenticated as",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := newClient(cmd)
			if err != nil {
				return err
			}
			me, err := c.GetMe(cmd.Context())
			if err != nil {
				return err
			}

			out, _ := cmd.Flags().GetString("output")
			switch out {
			case "json", "ndjson":
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(me)
			default:
				w := cmd.OutOrStdout()
				fmt.Fprintf(w, "User\n")
				fmt.Fprintf(w, "  Name:        %s %s\n", me.User.FirstName, me.User.LastName)
				fmt.Fprintf(w, "  Email:       %s\n", me.User.Email)
				fmt.Fprintf(w, "  Phone:       %s\n", me.User.PhoneNumber)
				fmt.Fprintf(w, "  Role:        %s\n", me.User.Role)
				if me.User.JobTitle != "" {
					fmt.Fprintf(w, "  Job title:   %s\n", me.User.JobTitle)
				}
				fmt.Fprintf(w, "  Status:      %s\n", me.User.Status)
				fmt.Fprintf(w, "\nOrganization\n")
				fmt.Fprintf(w, "  Name:        %s\n", me.Organization.Name)
				fmt.Fprintf(w, "  Id:          %d\n", me.Organization.ID)
				fmt.Fprintf(w, "\nSession\n")
				fmt.Fprintf(w, "  Source:      %s\n", me.Session.Source)
				return nil
			}
		},
	}
}
