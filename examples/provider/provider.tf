terraform {
  required_providers {
    mangopay = {
      source = "registry.terraform.io/manomano/mangopay"
    }
  }
}

provider "mangopay" {
  client_id = var.mangopay_client_id
  api_key   = var.mangopay_api_key
  sandbox   = true
}

resource "mangopay_hook" "card_validation_created" {
  event_type = "CARD_VALIDATION_CREATED"
  status     = "ENABLED"
  tag        = "custom and cool"
  url        = "https://docs.mangopay.com/home"
}


data "mangopay_hooks" "hooks" {}
