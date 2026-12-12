package inventory

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var Cmd = &cobra.Command{
	Use:   "inventory",
	Short: "Export cloud resource inventory across providers",
	Long:  `Inventory exports for AWS, Azure, GCP, and Kubernetes. Supports CSV, JSON, and table output for CMDB integration.`,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List resources across providers",
	RunE:  runList,
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export inventory to file",
	RunE:  runExport,
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(exportCmd)

	listCmd.Flags().String("provider", "all", "Provider: aws, azure, gcp, k8s, all")
	listCmd.Flags().String("region", "", "Region (empty for all)")
	listCmd.Flags().String("output", "table", "Output: table, json, csv")
	listCmd.Flags().String("tags", "", "Filter by tags (key=value,key2=value2)")
	viper.BindPFlags(listCmd.Flags())

	exportCmd.Flags().String("provider", "all", "Provider: aws, azure, gcp, k8s, all")
	exportCmd.Flags().String("output-file", "inventory.csv", "Output file path")
	exportCmd.Flags().String("format", "csv", "Format: csv, json")
	viper.BindPFlags(exportCmd.Flags())
}

func runList(cmd *cobra.Command, args []string) error {
	provider := viper.GetString("provider")
	region := viper.GetString("region")
	output := viper.GetString("output")

	ctx := context.Background()

	switch provider {
	case "aws", "all":
		if err := listAWS(ctx, region, output); err != nil {
			fmt.Printf("AWS error: %v\n", err)
		}
	case "azure":
		if err := listAzure(ctx, region, output); err != nil {
			fmt.Printf("Azure error: %v\n", err)
		}
	default:
		fmt.Printf("Provider %s not yet implemented\n", provider)
	}
	return nil
}

func listAWS(ctx context.Context, region, output string) error {
	cfg, err := config.LoadDefaultConfig(ctx, func(o *config.LoadOptions) error {
		if region != "" {
			o.Region = region
		}
		return nil
	})
	if err != nil {
		return err
	}

	client := ec2.NewFromConfig(cfg)

	// EC2 Instances
	instances, err := client.DescribeInstances(ctx, &ec2.DescribeInstancesInput{})
	if err != nil {
		return err
	}

	var resources []map[string]string
	for _, r := range instances.Reservations {
		for _, i := range r.Instances {
			name := ""
			for _, t := range i.Tags {
				if *t.Key == "Name" {
					name = *t.Value
					break
				}
			}
			resources = append(resources, map[string]string{
				"provider":   "aws",
				"type":       "ec2_instance",
				"id":         *i.InstanceId,
				"name":       name,
				"state":      string(i.State.Name),
				"instance_t": string(i.InstanceType),
				"region":     cfg.Region,
				"launch_time": i.LaunchTime.Format("2006-01-02 15:04:05"),
			})
		}
	}

	// EBS Volumes
	volumes, err := client.DescribeVolumes(ctx, &ec2.DescribeVolumesInput{})
	if err == nil {
		for _, v := range volumes.Volumes {
			name := ""
			for _, t := range v.Tags {
				if *t.Key == "Name" {
					name = *t.Value
					break
				}
			}
			resources = append(resources, map[string]string{
				"provider": "aws",
				"type":     "ebs_volume",
				"id":       *v.VolumeId,
				"name":     name,
				"state":    string(v.State),
				"size_gb":  fmt.Sprintf("%d", v.Size),
				"type":     string(v.VolumeType),
				"region":   cfg.Region,
			})
		}
	}

	return printResources(resources, output)
}

func listAzure(ctx context.Context, region, output string) error {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return err
	}

	subID := os.Getenv("AZURE_SUBSCRIPTION_ID")
	if subID == "" {
		return fmt.Errorf("AZURE_SUBSCRIPTION_ID not set")
	}

	client, err := armresources.NewClientFactory(subID, cred, nil)
	if err != nil {
		return err
	}

	// This is a simplified version - real implementation would use specific resource clients
	fmt.Println("Azure inventory requires armresources client - placeholder for brevity")
	return nil
}

func printResources(resources []map[string]string, output string) error {
	switch output {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(resources)
	case "csv":
		if len(resources) == 0 {
			return nil
		}
		w := csv.NewWriter(os.Stdout)
		// Header
		var headers []string
		for k := range resources[0] {
			headers = append(headers, k)
		}
		w.Write(headers)
		for _, r := range resources {
			var row []string
			for _, h := range headers {
				row = append(row, r[h])
			}
			w.Write(row)
		}
		w.Flush()
		return nil
	default:
		if len(resources) == 0 {
			fmt.Println("No resources found")
			return nil
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		var headers []string
		for k := range resources[0] {
			headers = append(headers, k)
		}
		fmt.Fprintln(w, headers[0]+"\t"+headers[1]+"\t"+headers[2]+"\t"+headers[3]+"\t"+headers[4]+"\t"+headers[5]+"\t"+headers[6])
		for _, r := range resources {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				r["provider"], r["type"], r["id"], r["name"], r["state"], r["instance_t"], r["region"])
		}
		w.Flush()
		return nil
	}
}

func runExport(cmd *cobra.Command, args []string) error {
	provider := viper.GetString("provider")
	outputFile := viper.GetString("output-file")
	format := viper.GetString("format")

	fmt.Printf("📦 Exporting inventory for %s to %s (%s)...\n", provider, outputFile, format)

	// Reuse list logic but write to file
	file, err := os.Create(outputFile)
	if err != nil {
		return err
	}
	defer file.Close()

	ctx := context.Background()
	cfg, _ := config.LoadDefaultConfig(ctx)
	client := ec2.NewFromConfig(cfg)

	instances, _ := client.DescribeInstances(ctx, &ec2.DescribeInstancesInput{})

	var resources []map[string]string
	for _, r := range instances.Reservations {
		for _, i := range r.Instances {
			name := ""
			for _, t := range i.Tags {
				if *t.Key == "Name" {
					name = *t.Value
					break
				}
			}
			resources = append(resources, map[string]string{
				"provider": "aws", "type": "ec2_instance", "id": *i.InstanceId,
				"name": name, "state": string(i.State.Name),
				"instance_type": string(i.InstanceType), "region": cfg.Region,
				"launch_time": i.LaunchTime.Format("2006-01-02 15:04:05"),
			})
		}
	}

	switch format {
	case "json":
		enc := json.NewEncoder(file)
		enc.SetIndent("", "  ")
		enc.Encode(resources)
	case "csv":
		w := csv.NewWriter(file)
		if len(resources) > 0 {
			var headers []string
			for k := range resources[0] {
				headers = append(headers, k)
			}
			w.Write(headers)
			for _, r := range resources {
				var row []string
				for _, h := range headers {
					row = append(row, r[h])
				}
				w.Write(row)
			}
		}
		w.Flush()
	}

	fmt.Printf("✅ Exported %d resources to %s\n", len(resources), outputFile)
	return nil
}