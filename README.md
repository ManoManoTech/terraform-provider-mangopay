# Manomano Mangopay Terraform Provider

The [Manomano Mangopay Terraform provider](https://registry.terraform.io/providers/manomano/mangopay/latest/docs) provides convenient access to the [Mangopay REST API](https://docs.mangopay.com/api-reference) from Terraform.

## Requirements

This provider requires Terraform CLI 1.0 or later. You can [install it for your system](https://developer.hashicorp.com/terraform/install)
on Hashicorp's website.

## Usage

Add the following to your `main.tf` file:

<!-- x-release-please-start-version -->

```hcl
# Declare the provider and version
terraform {
  required_providers {
    mangopay = {
      source = "registry.terraform.io/manomano/mangopay"
      version = "~> 5.10.1"
    }
  }
}

# Initialize the provider
provider "mangopay" {
  # The preferred authorization scheme for interacting with the Mangopay API. [Create a token](https://docs.mangopay.com/api-reference/overview/authentication#1-generate-a-bearer-token).
  client_id     = var.mangopay_client_id
  # TODO: It is called api_key in Mangopay documentation 
  client_secret = var.mangopay_client_secret
  # Wether you hit the Sandbox or not (false by default)
  sandbox       = true
}

# Configure a resource
resource "mangopay_hook" "card_validation_created" {
  event_type = "CARD_VALIDATION_CREATED"
  url        = "https://mangopay.com/docs/please-ignore"
  tag        = "Custom metadata"
}
```

<!-- x-release-please-end -->

Initialize your project by running `terraform init` in the directory.

Additional examples can be found in the [./examples](./examples) folder within this repository, and you can
refer to the full documentation on [the Terraform Registry]https://registry.terraform.io/providers/manomano/mangopay/latest/docs).

### Provider Options

When you initialize the provider, the following options are supported. It is recommended to use environment variables for sensitive values like access tokens.
If an environment variable is provided, then the option does not need to be set in the terraform source.

| Property         | Environment variable      | Required | Default value |
| ---------------- | ------------------------- | -------- | ------------- |
| client_id        | `MANGOPAY_CLIENT_ID`      | true     | —             |
| client_secret    | `MANGOPAY_CLIENT_SECRET`  | true     | —             |
| sandbox          | `MANGOPAY_SANDBOX`        | false    | false         |

## Semantic versioning

This package generally follows [SemVer](https://semver.org/spec/v2.0.0.html) conventions, though certain backwards-incompatible changes may be released as minor versions:

1. Changes to library internals which are technically public but not intended or documented for external use. _(Please open a GitHub issue to let us know if you are relying on such internals.)_
2. Changes that we do not expect to impact the vast majority of users in practice.

We take backwards-compatibility seriously and work hard to ensure you can rely on a smooth upgrade experience.

We are keen for your feedback; please open an [issue](https://github.com/ManoManoTech/terraform-provider-mangopay/issues) with questions, bugs, or suggestions.

## Contributing

See [the contributing documentation](./CONTRIBUTING.md).
