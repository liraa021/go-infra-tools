package cost

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var Cmd = &cobra.Command{
	Use:   "cost",
	Short: "Analyze cloud costs across providers",
	Long:  `Cost analysis commands for AWS, Azure, and GCP. Supports rightsizing recommendations, savings plans analysis, and anomaly detection.`,
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze costs for a time period",
	RunE:  runAnalyze,
}

var rightsizingCmd = &cobra.Command{
	Use:   "rightsizing",
	Short: "Get rightsizing recommendations",
	RunE:  runRightsizing,
}

var savingsCmd = &cobra.Command{
	Use:   "savings",
	Short: "Analyze Savings Plans and Reserved Instances coverage",
	RunE:  runSavings,
}

func init() {
	Cmd.AddCommand(analyzeCmd)
	Cmd.AddCommand(rightsizingCmd)
	Cmd.AddCommand(savingsCmd)

	analyzeCmd.Flags().String("start", "", "Start date (YYYY-MM-DD)")
	analyzeCmd.Flags().String("end", "", "End date (YYYY-MM-DD)")
	analyzeCmd.Flags().String("granularity", "DAILY", "Granularity: DAILY, MONTHLY")
	analyzeCmd.Flags().String("group-by", "SERVICE", "Group by: SERVICE, LINKED_ACCOUNT, REGION")
	viper.BindPFlags(analyzeCmd.Flags())

	rightsizingCmd.Flags().String("provider", "aws", "Provider: aws, azure, gcp")
	viper.BindPFlags(rightsizingCmd.Flags())
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	startStr := viper.GetString("start")
	endStr := viper.GetString("end")
	granularity := viper.GetString("granularity")
	groupBy := viper.GetString("group-by")

	if startStr == "" {
		startStr = time.Now().AddDate(0, -1, 0).Format("2006-01-02")
	}
	if endStr == "" {
		endStr = time.Now().Format("2006-01-02")
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := costexplorer.NewFromConfig(cfg)

	input := &costexplorer.GetCostAndUsageInput{
		TimePeriod: &types.DateInterval{
			Start: aws.String(startStr),
			End:   aws.String(endStr),
		},
		Granularity: types.Granularity(granularity),
		Metrics:     []string{"UnblendedCost", "UsageQuantity"},
	}

	if groupBy != "" {
		input.GroupBy = []types.GroupDefinition{
			{Type: types.GroupDefinitionTypeDimension, Key: aws.String(groupBy)},
		}
	}

	result, err := client.GetCostAndUsage(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to get cost and usage: %w", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "PERIOD\tSERVICE\tCOST (USD)\tUSAGE")
	for _, r := range result.ResultsByTime {
		for _, g := range r.Groups {
			service := "Total"
			if len(g.Keys) > 0 {
				service = g.Keys[0]
			}
			cost := "0"
			if v, ok := g.Metrics["UnblendedCost"]; ok {
				cost = *v.Amount
			}
			usage := "0"
			if v, ok := g.Metrics["UsageQuantity"]; ok {
				usage = *v.Amount
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", *r.TimePeriod.Start, service, cost, usage)
		}
	}
	w.Flush()
	return nil
}

func runRightsizing(cmd *cobra.Command, args []string) error {
	provider := viper.GetString("provider")
	fmt.Printf("🔍 Rightsizing recommendations for %s...\n", provider)
	fmt.Println("⚠️  Implementation requires Compute Optimizer (AWS) / Advisor (Azure) / Recommender (GCP)")
	fmt.Println("   This is a placeholder - integrate with provider APIs for real data")
	return nil
}

func runSavings(cmd *cobra.Command, args []string) error {
	fmt.Println("💰 Savings Plans / RI Coverage Analysis")
	fmt.Println("⚠️  Implementation requires Cost Explorer Savings Plans APIs")
	fmt.Println("   This is a placeholder - integrate with provider APIs for real data")
	return nil
}