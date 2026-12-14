# go-infra-tools

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://golang.org/)
[![Build Status](https://github.com/liraa021/go-infra-tools/actions/workflows/ci.yml/badge.svg)](https://github.com/liraa021/go-infra-tools/actions)
[![Release](https://img.shields.io/github/v/release/liraa021/go-infra-tools)](https://github.com/liraa021/go-infra-tools/releases)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/liraa021/go-infra-tools)](https://goreportcard.com/report/github.com/liraa021/go-infra-tools)

**Production-grade CLI tools for Cloud Infrastructure automation and analysis.**

Built for Cloud Engineers, Platform Engineers, and SREs who need to automate infrastructure tasks, analyze costs, detect drift, and manage inventory across AWS, Azure, GCP, and Kubernetes.

## ✨ Features

| Command | Description | Key Features |
|---|---|---|
| `cost analyze` | Cloud cost analysis with grouping | Multi-cloud, grouping by service/account/region, Savings Plans analysis |
| `cost rightsizing` | Rightsizing recommendations | Compute Optimizer (AWS), Advisor (Azure), Recommender (GCP) |
| `cost savings` | Savings Plans & RI coverage | Coverage reports, utilization, recommendations |
| `drift detect` | IaC vs live infrastructure drift | Terraform state vs live, CloudFormation, Kubernetes manifests |
| `drift remediate` | Generate remediation plans | Auto-fix suggestions, priority ranking |
| `inventory list` | Multi-cloud resource inventory | CSV/JSON/Table output, CMDB integration |
| `inventory export` | Export to CMDB formats | CSV, JSON, ServiceNow, custom formats |

## 🚀 Quick Start

### Installation

#### Pre-built Binaries (Recommended)
```bash
# Linux/macOS
curl -sL https://github.com/liraa021/go-infra-tools/releases/latest/download/go-infra-tools_$(uname -s)_$(uname -m).tar.gz | tar xz
sudo mv go-infra-tools /usr/local/bin/

# Windows (PowerShell)
irm https://github.com/liraa021/go-infra-tools/releases/latest/download/go-infra-tools-windows-amd64.zip | iex
```

#### Homebrew (Coming Soon)
```bash
brew tap liraa021/tap
brew install go-infra-tools
```

#### From Source
```bash
git clone https://github.com/liraa021/go-infra-tools.git
cd go-infra-tools
make build
# Binary at ./bin/go-infra-tools
```

#### Docker
```bash
docker pull ghcr.io/liraa021/go-infra-tools:latest
docker run --rm ghcr.io/liraa021/go-infra-tools:latest --help
```

## 📖 Usage Examples

### Cost Analysis
```bash
# Analyze last 30 days costs grouped by service
go-infra-tools cost analyze --start 2024-01-01 --end 2024-01-31 --group-by SERVICE

# Monthly granularity for last 3 months
go-infra-tools cost analyze --start 2023-11-01 --granularity MONTHLY

# Rightsizing recommendations across clouds
go-infra-tools cost rightsizing --provider aws --provider azure --provider gcp

# Savings Plans & RI coverage analysis
go-infra-tools cost savings --output json
```

### Drift Detection
```bash
# Detect Terraform drift
go-infra-tools drift detect --tf-dir ./infra --output json

# Detect CloudFormation drift
go-infra-tools drift detect --cfn-stack my-production-stack --output table

# Detect Kubernetes manifest drift
go-infra-tools drift detect --k8s-manifest ./k8s/ --output sarif

# Auto-generate remediation plan
go-infra-tools drift remediate --tf-dir ./infra --output remediation-plan.md
```

### Inventory Management
```bash
# List all AWS resources (table output)
go-infra-tools inventory list --provider aws --output table

# Export full inventory to CSV for CMDB
go-infra-tools inventory export --provider all --output-file inventory.csv --format csv

# JSON output for API integration
go-infra-tools inventory list --provider aws --output json | jq '.[] | select(.type=="ec2_instance")'
```

## ⚙️ Configuration

### Environment Variables
```bash
# AWS
export AWS_REGION=us-east-1
export AWS_PROFILE=production

# Azure
export AZURE_SUBSCRIPTION_ID=xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
export AZURE_TENANT_ID=xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx

# GCP
export GCP_PROJECT_ID=my-project
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/sa.json

# Kubernetes
export KUBECONFIG=~/.kube/config
```

### Config File (`~/.config/go-infra-tools/config.yaml`)
```yaml
aws:
  region: us-east-1
  profile: default
  regions: [us-east-1, us-west-2, eu-west-1]

azure:
  subscription_id: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  regions: [eastus, westus2, westeurope]

gcp:
  project_id: "my-project"
  regions: [us-central1, europe-west1]

kubernetes:
  kubeconfig: "~/.kube/config"
  namespaces: ["production", "staging"]

output:
  default_format: table
  csv_delimiter: ","
  json_indent: "  "

cost:
  lookback_days: 30
  granularity: DAILY
  group_by: SERVICE
  include_savings_plans: true
  include_ri: true

drift:
  severity_threshold: MEDIUM
  ignore_tags: ["Environment", "Owner"]
  auto_remediate: false

inventory:
  include_tags: true
  tag_filters:
    - "Environment=production"
    - "ManagedBy=terraform"
```

## 🧪 Testing

```bash
# Unit tests
make test

# Integration tests (requires cloud credentials)
make test-integration

# Coverage report
make cover
# Open coverage.html in browser
```

## 🏗️ Building

```bash
# Development build
make build

# Release build (cross-platform, optimized)
make release

# Docker image
make docker

# Check binary size
ls -lh bin/
```

## 📦 Release Process

```bash
# Tag and push
git tag -a v0.2.0 -m "Release v0.2.0"
git push origin v0.2.0

# GitHub Actions handles:
# - Cross-platform builds (Linux x86_64/ARM64, macOS x86_64/ARM64, Windows x86_64)
# - Checksums and signatures (cosign keyless)
# - GitHub Release creation with changelog
# - Homebrew tap update (if configured)
# - Docker image push to ghcr.io
```

## 📁 Project Structure

```
go-infra-tools/
├── .github/
│   └── workflows/
│       ├── ci.yml              # CI pipeline
│       ├── release.yml         # Release automation
│       └── dependabot.yml      # Dependency updates
├── cmd/
│   ├── go-infra-tools/         # Main entry point
│   ├── cost/                   # Cost analysis commands
│   ├── drift/                  # Drift detection commands
│   ├── inventory/              # Inventory commands
│   └── version/                # Version info
├── internal/
│   ├── cost/                   # Cost optimization logic
│   ├── drift/                  # Drift detection logic
│   ├── inventory/              # Inventory logic
│   └── cloud/                  # Cloud provider abstractions
├── pkg/
│   ├── aws/                    # AWS clients
│   ├── azure/                  # Azure clients
│   ├── gcp/                    # GCP clients
│   ├── k8s/                    # Kubernetes clients
│   └── terraform/              # Terraform parsing
├── test/                       # Integration tests
├── docs/                       # Documentation
├── go.mod / go.sum
├── Makefile
├── LICENSE
└── README.md
```

## 🤝 Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'feat: add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

### Commit Convention
We follow [Conventional Commits](https://www.conventionalcommits.org/):
- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `refactor:` Code refactoring
- `test:` Adding tests
- `chore:` Maintenance tasks

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

## 👤 Author

**Rodrigo Lira** — Cloud Engineer | Platform Engineer | SRE
- LinkedIn: [linkedin.com/in/liraa021](https://linkedin.com/in/liraa021)
- Email: rodrigolira94@gmail.com
- GitHub: [@liraa021](https://github.com/liraa021)

## 🙏 Acknowledgments

- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)
- [Azure SDK for Go](https://github.com/Azure/azure-sdk-for-go)
- [Terraform Config Inspect](https://github.com/hashicorp/terraform-config-inspect)
- [OpenTelemetry Go](https://github.com/open-telemetry/opentelemetry-go)
- [Karpenter](https://github.com/aws/karpenter) — Inspiration for spot orchestration