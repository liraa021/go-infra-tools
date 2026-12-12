# go-infra-tools 🛠️

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://golang.org/)
[![Build Status](https://github.com/rodrigolira94/go-infra-tools/workflows/CI/badge.svg)](https://github.com/rodrigolira94/go-infra-tools/actions)
[![Release](https://img.shields.io/github/v/release/rodrigolira94/go-infra-tools)](https://github.com/rodrigolira94/go-infra-tools/releases)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/rodrigolira94/go-infra-tools)](https://goreportcard.com/report/github.com/rodrigolira94/go-infra-tools)

**Production-grade CLI tools for Cloud Infrastructure automation and analysis.**

Built for Cloud Engineers, Platform Engineers, and SREs who need to automate infrastructure tasks, analyze costs, detect drift, and manage inventory across AWS, Azure, GCP, and Kubernetes.

## ✨ Features

| Command | Description |
|---|---|
| `cost analyze` | Cloud cost analysis with grouping (service, account, region) |
| `cost rightsizing` | Rightsizing recommendations via Compute Optimizer / Advisor |
| `cost savings` | Savings Plans & Reserved Instances coverage analysis |
| `drift detect` | Detect drift between IaC (Terraform, CloudFormation) and live resources |
| `drift remediate` | Generate remediation plans for detected drift |
| `inventory list` | List resources across providers (AWS, Azure, GCP, K8s) |
| `inventory export` | Export inventory to CSV/JSON for CMDB integration |

## 🚀 Installation

### Pre-built Binaries
```bash
# Download latest release
curl -sL https://github.com/rodrigolira94/go-infra-tools/releases/latest/download/go-infra-tools_$(uname -s)_$(uname -m).tar.gz | tar xz
sudo mv go-infra-tools /usr/local/bin/
```

### From Source
```bash
git clone https://github.com/rodrigolira94/go-infra-tools.git
cd go-infra-tools
make build
# Binary at ./bin/go-infra-tools
```

### Homebrew (coming soon)
```bash
brew tap rodrigolira94/tap
brew install go-infra-tools
```

## 📖 Usage

### Cost Analysis
```bash
# Analyze last 30 days costs grouped by service
go-infra-tools cost analyze --start 2024-01-01 --end 2024-01-31 --group-by SERVICE

# Monthly granularity for last 3 months
go-infra-tools cost analyze --start 2023-11-01 --granularity MONTHLY

# Rightsizing recommendations
go-infra-tools cost rightsizing --provider aws

# Savings Plans coverage
go-infra-tools cost savings
```

### Drift Detection
```bash
# Detect Terraform drift
go-infra-tools drift detect --tf-dir ./infra

# Detect CloudFormation drift
go-infra-tools drift detect --cfn-stack my-production-stack

# Kubernetes drift (placeholder)
go-infra-tools drift detect --k8s-manifest ./k8s/

# Output as JSON for CI/CD integration
go-infra-tools drift detect --tf-dir ./infra --output json
```

### Inventory Management
```bash
# List all AWS resources (table output)
go-infra-tools inventory list --provider aws --output table

# Export to CSV for CMDB
go-infra-tools inventory export --provider all --output-file inventory.csv --format csv

# JSON output for APIs
go-infra-tools inventory list --provider aws --output json
```

## ⚙️ Configuration

### Environment Variables
```bash
export AWS_REGION=us-east-1
export AZURE_SUBSCRIPTION_ID=xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
export GCP_PROJECT_ID=my-project
```

### Config File (`~/.config/go-infra-tools/config.yaml`)
```yaml
aws:
  region: us-east-1
  profile: default
azure:
  subscription_id: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
gcp:
  project_id: "my-project"
kubernetes:
  kubeconfig: "~/.kube/config"
output:
  default_format: table
  csv_delimiter: ","
```

## 🧪 Testing
```bash
# Unit tests
make test

# Integration tests (requires cloud credentials)
make test-integration

# Coverage
make cover
```

## 🏗️ Building
```bash
# Development build
make build

# Release build (cross-platform)
make release

# Docker image
make docker
```

## 📦 Release Process
```bash
# Tag and push
git tag -a v0.2.0 -m "Release v0.2.0"
git push origin v0.2.0

# GitHub Actions handles:
# - Cross-platform builds (Linux, macOS, Windows)
# - Checksums and signatures (cosign)
# - GitHub Release creation
# - Homebrew tap update (if configured)
```

## 🤝 Contributing
1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'feat: add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## 📄 License
MIT License - see [LICENSE](LICENSE) for details.

## 👤 Author
**Rodrigo Lira** — Cloud Engineer | Platform Engineer | SRE
- LinkedIn: [linkedin.com/in/liraa021](https://linkedin.com/in/liraa021)
- Email: rodrigolira94@gmail.com
- GitHub: [@rodrigolira94](https://github.com/rodrigolira94)

## 🙏 Acknowledgments
- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)
- [Azure SDK for Go](https://github.com/Azure/azure-sdk-for-go)
- [Terraform Config Inspect](https://github.com/hashicorp/terraform-config-inspect)
- [OpenTelemetry Go](https://github.com/open-telemetry/opentelemetry-go)