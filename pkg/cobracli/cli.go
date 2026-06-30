package cobracli

import (
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "root",
		Short: "Root command for the CLI",
		Long: `This is the root command for the CLI. It provides the base structure for all other commands.`
	}
	return cmd
}