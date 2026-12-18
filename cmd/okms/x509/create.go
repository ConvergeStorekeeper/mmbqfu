// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package x509

import "github.com/spf13/cobra"

func newCreateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new", "gen", "generate"},
		Short:   "Generate certificates and CSR signed with a KMS key",
	}

	cmd.AddCommand(
		createGenerateCaCommand(),
		createGenerateCertCommand(),
		createGenerateCsrCommand(),
		CreateGenerateCrlCommand(),
	)
	return cmd
}
