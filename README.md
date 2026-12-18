# Terraform Provider for HeteroCloud

This provider manages HeteroCloud Flow services, Flash gVisor containers, and
Syouyu S3-compatible buckets. It uses the HeteroCloud service-account API and
waits for asynchronous control-plane operations to converge.

## Requirements

- Terraform 1.8 or later
- A HeteroCloud organization and project
- A service-account API key with the actions required by the managed resources

## Installation

Download the `terraform-provider-heterocloud` ZIP for your platform from
[GitHub Releases](https://github.com/IPA-CyberLab/IPA-RS-HeteroCloud-Terraform-Provider/releases).
This repository uses GitHub Releases because the [public registry](https://developer.hashicorp.com/terraform/registry/providers/publishing) requires a lowercase repository named `terraform-provider-heterocloud`.
Keep the provider address `ipa-cyberlab/heterocloud` in Terraform configuration.

Place the verified ZIP under
`mirror/registry.terraform.io/ipa-cyberlab/heterocloud/` in your Terraform
working directory. Configure a [filesystem mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#provider-installation)
in your Terraform CLI configuration to install HeteroCloud from that directory.

```hcl
provider_installation {
  filesystem_mirror {
    path    = "./mirror"
    include = ["ipa-cyberlab/heterocloud"]
  }
  direct {
    exclude = ["ipa-cyberlab/heterocloud"]
  }
}
```

Set the credentials in your environment to keep them out of Terraform configuration and state.

```sh
export HETEROCLOUD_API_KEY='hc_...'
export HETEROCLOUD_ORGANIZATION_ID='0198a118-073f-79e4-9ca4-0c1c2501c031'
terraform init
terraform apply
```

```hcl
terraform {
  required_providers {
    heterocloud = {
      source  = "ipa-cyberlab/heterocloud"
      version = "~> 0.1"
    }
  }
}

provider "heterocloud" {}
```

See [`examples/complete`](examples/complete) for Flow, Flash, and Syouyu in one
configuration. Flash ingress allow/deny CIDRs and outbound network policy are
first-class Terraform attributes. Project creation and IAM bootstrap remain
console operations in this initial provider release.

## Development

```sh
gofmt -w .
go test ./...
go vet ./...
go build -o terraform-provider-heterocloud .
```

The release workflow runs for `v*` tags and signs the checksums using
`GPG_PRIVATE_KEY` and `PASSPHRASE`. The release key is published in [`KEYS`](KEYS), with fingerprint
`E67F 4151 E8D8 688D 7D41 B854 D9E8 CF6D DCA9 906B`.

## License

MIT

## Deployment configuration

Keep production endpoints, host inventories, runtime values, and incident evidence in access-controlled deployment storage. Supply installation-specific settings through environment variables or a private Helm values file. Public examples use documentation addresses.
Set the provider `endpoint` or `HETEROCLOUD_ENDPOINT` before planning resources.
