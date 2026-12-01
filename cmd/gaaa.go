package cmd

import (
	"fmt"
	"rprov/soap/admin"

	"github.com/spf13/cobra"
)

var gaaaVerbose int

var gaaaCmd = &cobra.Command{
	Use:     "gaaa [-v|-vv] [attr1 [attr2...]]",
	Aliases: []string{"GetAllAdminAccounts"},
	Short:   "Get All Admin Accounts",
	Long: `List the global, delegated and domain admin accounts.
With -v, display the attributes set on each account.
With -vv, also display the values inherited from the COS and the global config.
If attributes are given, display only those.`,

	Args: func(cmd *cobra.Command, args []string) error {
		if gaaaVerbose > 2 {
			return fmt.Errorf("-v can be given at most twice")
		}

		return nil
	},

	RunE: func(cmd *cobra.Command, args []string) error {
		conf, err := loadConfig()
		if err != nil {
			return err
		}

		return admin.GetAllAdminAccounts(conf, gaaaVerbose >= 1, gaaaVerbose >= 2, args)
	},
}

func init() {
	rootCmd.AddCommand(gaaaCmd)

	gaaaCmd.Flags().CountVarP(&gaaaVerbose, "verbose", "v", "Display the attributes of each account (-vv: include COS and config defaults)")
}
