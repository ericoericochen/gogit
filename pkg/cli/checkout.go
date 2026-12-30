package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newCheckoutCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "checkout",
		Short: "",
		Args:  cobra.ExactArgs(1),
		RunE:  runCheckout,
	}
	return cmd
}

func runCheckout(cmd *cobra.Command, args []string) error {
	fmt.Println("running checkout")
	return nil
}
