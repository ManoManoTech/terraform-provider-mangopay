# Manage CARD_VALIDATION_CREATED hook.
resource "mangopay_hook" "card_validation_created" {
  event_type = "CARD_VALIDATION_CREATED"
  url        = "https://mangopay.com/docs/please-ignore"
  tag        = "Custom metadata"
}
