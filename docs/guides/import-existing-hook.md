---
layout: "mngopay"
page_title: "Import existing hook"
description: Guide for importing existing resources in the Mangopay Provider
---

## Using import

The best way to start using Mangopay provider to manage your hooks is to fetch the existing hooks
on Mangopay side and to import them in your Terraform state.

Here is an example on how you could achieve it.

### Fetch all hooks by using the hook datasource

Create a `mangopay.tf` file.

```hcl
terraform {
  required_providers {
    mangopay = {
      source = "registry.terraform.io/manomano/mangopay"
    }
  }
}

provider "mangopay" {
  client_id     = var.mangopay_client_id
  client_secret = var.mangopay_client_secret
  sandbox       = true
}

data "mangopay_hooks" "hooks" {}
```

Then, run 

```sh
terraform apply
```

It will add all the existing hooks in your Terraform state.

You can then inspect your state by running the command

```sh
terraform state show data.mangopay_hooks.hooks
```

It will display somthing like 

```hcl
# data.mangopay_hooks.hooks:                                                                 
data "mangopay_hooks" "hooks" {    
    hooks = [   
        {
            creation_date = 1735166869
            event_type    = "CARD_VALIDATION_CREATED"
            id            = "hook_m_6666666FSA15E186A8AZRK2XKX"
            status        = "ENABLED"
            tag           = "custom and cool"
            url           = "https://docs.mangopay.com/home"
            validity      = "VALID"
        },
    ]
}
```

Then edit your `mangopay.tf` file to declare the hook you want to import.
You don't need to declare the computated field:
- id
- creation_date
- validity

```hcl
resource "mangopay_hook" "card_validation_created" {
      event_type = "CARD_VALIDATION_CREATED"
      status = "ENABLED"
      tag = "custom and cool"
      url = "https://docs.mangopay.com/home"
}
```

Then, you only need to import the resource in your Terraform state by running

```sh
terraform import mangopay_hook.card_validation_created hook_m_6666666FSA15E186A8AZRK2XKX
```
