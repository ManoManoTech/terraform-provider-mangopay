# terraform-provider-mangopay
A Terraform provider for Mangopay API

## General Terraform Plugin framework documentation

https://developer.hashicorp.com/terraform/plugin/framework

## How to test in local Terraform script

### Create a override in your ~/.terraformrc

```
provider_installation {

  dev_overrides {
      "hashicorp.com/amuerte/mangopay" = "/home/ben/.local/share/mise/installs/go/1.23.12/bin"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}

```

### Install locally

```
export GOPATH='/your_install_dir/go1.23.3/global'
export GOBIN=$GOPATH/bin

go install .
```

## Run the acceptance tests

```
TF_ACC=1 MANGOPAY_CLIENT_ID=<your_client> MANGOPAY_SECRET=<your_secret> go test -count=1 -v
```
