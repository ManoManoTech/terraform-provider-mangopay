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

resource "mangopay_hook" "card_validation_created" {
  event_type = "CARD_VALIDATION_CREATED"
  status     = "ENABLED "
  tag        = "custom and cool"
  url        = "https://docs.mangopay.com/home"
}


data "mangopay_hooks" "hooks" {}
