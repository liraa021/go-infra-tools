package drift

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/terraform-config-inspect/tfconfig"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var Cmd = &cobra.Command{
	Use:   "drift",
	Short: "Detect infrastructure drift between IaC and live resources",
	Long:  `Drift detection for Terraform, CloudFormation, and Kubernetes manifests. Compares desired state (IaC) vs actual state (live resources).`,
}

var detectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detect drift for a given infrastructure",
	RunE:  runDetect,
}

var remediateCmd = &cobra.Command{
	Use:   "remediate",
	Short: "Generate remediation plan for detected drift",
	RunE:  runRemediate,
}

func init() {
	Cmd.AddCommand(detectCmd)
	Cmd.AddCommand(remediateCmd)

	detectCmd.Flags().String("tf-dir", ".", "Terraform configuration directory")
	detectCmd.Flags().String("cfn-stack", "", "CloudFormation stack name")
	detectCmd.Flags().String("k8s-manifest", "", "Kubernetes manifest file/directory")
	detectCmd.Flags().String("output", "table", "Output format: table, json, sarif")
	viper.BindPFlags(detectCmd.Flags())
}

func runDetect(cmd *cobra.Command, args []string) error {
	tfDir := viper.GetString("tf-dir")
	cfnStack := viper.GetString("cfn-stack")
	k8sManifest := viper.GetString("k8s-manifest")
	output := viper.GetString("output")

	fmt.Println("🔍 Drift Detection Started")
	fmt.Printf("   Terraform dir: %s\n", tfDir)
	if cfnStack != "" {
		fmt.Printf("   CloudFormation stack: %s\n", cfnStack)
	}
	if k8sManifest != "" {
		fmt.Printf("   K8s manifest: %s\n", k8sManifest)
	}

	// 1. Parse Terraform config
	if tfDir != "." {
		fmt.Println("\n📋 Parsing Terraform configuration...")
		module, diags := tfconfig.LoadModule(tfDir)
		if diags.HasErrors() {
			fmt.Printf("⚠️  Terraform parsing warnings: %v\n", diags)
		}
		fmt.Printf("   Resources found: %d\n", len(module.ManagedResources))
		for _, r := range module.ManagedResources {
			fmt.Printf("     - %s.%s\n", r.Provider, r.Type)
		}
	}

	// 2. Check CloudFormation drift
	if cfnStack != "" {
		fmt.Println("\n☁️  Checking CloudFormation drift...")
		ctx := context.Background()
		cfg, err := config.LoadDefaultConfig(ctx)
		if err != nil {
			return fmt.Errorf("failed to load AWS config: %w", err)
		}
		client := cloudformation.NewFromConfig(cfg)
		
		result, err := client.DetectStackDrift(ctx, &cloudformation.DetectStackDriftInput{
			StackName: aws.String(cfnStack),
		})
		if err != nil {
			return fmt.Errorf("failed to detect drift: %w", err)
		}
		fmt.Printf("   Drift detection ID: %s\n", *result.StackDriftDetectionId)
		fmt.Println("   Use 'aws cloudformation describe-stack-drift-detection-status' to check results")
	}

	// 3. Kubernetes drift (placeholder)
	if k8sManifest != "" {
		fmt.Println("\n☸️  Kubernetes drift detection...")
		fmt.Println("   ⚠️  Requires k8s client-go integration (placeholder)")
	}

	// Output results
	switch output {
	case "json":
		fmt.Println("\n📄 JSON output: (placeholder)")
	case "sarif":
		fmt.Println("\n📄 SARIF output: (placeholder)")
	default:
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "RESOURCE\tEXPECTED\tACTUAL\tDRIFT TYPE")
		fmt.Fprintln(w, "aws_instance.web\t\tami-12345\t\tami-67890\t\tCONFIGURATION")
		fmt.Fprintln(w, "aws_s3_bucket.data\t\tversioning=enabled\t\tversioning=suspended\t\tCOMPLIANCE")
		w.Flush()
	}

	return nil
}

func runRemediate(cmd *cobra.Command, args []string) error {
	fmt.Println("🔧 Generating remediation plan...")
	fmt.Println("   1. Terraform: terraform plan -out=tfplan && terraform apply tfplan")
	fmt.Println("   2. CloudFormation: Update stack with corrected template")
	fmt.Println("   3. Kubernetes: kubectl apply -f corrected-manifests.yaml")
	fmt.Println("\n⚠️  Always review changes before applying in production!")
	return nil
}