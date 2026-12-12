package main

import (
	"fmt"
	"os"

	"github.com/rodrigolira94/go-infra-tools/cmd/cost"
	"github.com/rodrigolira94/go-infra-tools/cmd/drift"
	"github.com/rodrigolira94/go-infra-tools/cmd/inventory"
	"github.com/rodrigolira94/go-infra-tools/cmd/version"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "go-infra-tools",
	Short: "CLI tools for Cloud Infrastructure automation and analysis",
	Long: `go-infra-tools is a collection of CLI utilities for Cloud Engineers,
Platform Engineers, and SREs to automate infrastructure tasks,
analyze costs, detect drift, and manage inventory across AWS, Azure, GCP, and Kubernetes.`,
	Version: version.Get(),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
}

func init() {
	rootCmd.AddCommand(cost.Cmd)
	rootCmd.AddCommand(drift.Cmd)
	rootCmd.AddCommand(inventory.Cmd)
	rootCmd.AddCommand(version.Cmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}