package main

import (
	"fmt"
	"os"

	"github.com/dvdagreat/vlt-go/internal/cli"
	"github.com/spf13/cobra"
)

var (
	service    string
	identifier string
)

var rootCmd = &cobra.Command{
	Use:   "vlt_go",
	Short: "A cross-platform terminal-based password manager",
	Long:  `vlt_go is a fully local password manager. Secure, simple, and deliberate.`,
}

var cfgCmd = &cobra.Command{
	Use:   "cfg",
	Short: "Configuration commands",
}

var cfgPurgeCmd = &cobra.Command{
	Use:   "purge",
	Short: "Remove vault and all credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.HandleConfigPurge()
	},
}

var cfgResetPassCmd = &cobra.Command{
	Use:   "reset-pass",
	Short: "Reset master password",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.HandleConfigResetPassword()
	},
}

var passCmd = &cobra.Command{
	Use:   "pass",
	Short: "Password management commands",
}

var passAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new credential",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.HandlePasswordAdd(service, identifier)
	},
}

var passGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Retrieve a credential to clipboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.HandlePasswordGet(service, identifier)
	},
}

var passEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit an existing credential",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.HandlePasswordEdit(service, identifier)
	},
}

var passRmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Remove a credential",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.HandlePasswordRemove(service, identifier)
	},
}

func init() {
	cfgCmd.AddCommand(cfgPurgeCmd)
	cfgCmd.AddCommand(cfgResetPassCmd)

	passAddCmd.Flags().StringVarP(&service, "service", "S", "", "Service name")
	passAddCmd.Flags().StringVarP(&identifier, "identifier", "I", "", "Identifier")

	passGetCmd.Flags().StringVarP(&service, "service", "S", "", "Service name")
	passGetCmd.Flags().StringVarP(&identifier, "identifier", "I", "", "Identifier")

	passEditCmd.Flags().StringVarP(&service, "service", "S", "", "Service name")
	passEditCmd.Flags().StringVarP(&identifier, "identifier", "I", "", "Identifier")

	passRmCmd.Flags().StringVarP(&service, "service", "S", "", "Service name")
	passRmCmd.Flags().StringVarP(&identifier, "identifier", "I", "", "Identifier")

	passCmd.AddCommand(passAddCmd)
	passCmd.AddCommand(passGetCmd)
	passCmd.AddCommand(passEditCmd)
	passCmd.AddCommand(passRmCmd)

	rootCmd.AddCommand(cfgCmd)
	rootCmd.AddCommand(passCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
