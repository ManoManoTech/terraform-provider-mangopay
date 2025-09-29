// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"regexp"
	"terraform-provider-mangopay/internal/mangopay"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccHookResource(t *testing.T) {
	server := mangopay.NewMockServer(t)
	defer server.Close()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: NewProtoV6ProviderFactories(nil, server.URL),
		Steps: []resource.TestStep{

			// Create and Read testing
			{
				Config: providerConfig + `resource "mangopay_hook" "card_validation_created" {
						event_type = "CARD_VALIDATION_CREATED"
						url = "https://mangopay.com/docs/please-ignore"
						tag = "Custom metadata"
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("event_type"),
						knownvalue.StringExact("CARD_VALIDATION_CREATED"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("url"),
						knownvalue.StringExact("https://mangopay.com/docs/please-ignore"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("tag"),
						knownvalue.StringExact("Custom metadata"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("status"),
						knownvalue.StringExact("ENABLED"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("validity"),
						knownvalue.StringExact("VALID"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
				},
			},
			// Update testing by changing url and tag
			{
				Config: providerConfig + `resource "mangopay_hook" "card_validation_created" {
						event_type = "CARD_VALIDATION_CREATED"
						url = "https://docs.mangopay.com/home"
						tag = "Custom metadata enhanced"
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("event_type"),
						knownvalue.StringExact("CARD_VALIDATION_CREATED"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("url"),
						knownvalue.StringExact("https://docs.mangopay.com/home"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("tag"),
						knownvalue.StringExact("Custom metadata enhanced"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("status"),
						knownvalue.StringExact("ENABLED"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("validity"),
						knownvalue.StringExact("VALID"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
				},
			},
			// Update testing by modifying status
			{
				Config: providerConfig + `resource "mangopay_hook" "card_validation_created" {
						event_type = "CARD_VALIDATION_CREATED"
						status = "DISABLED"
						url = "https://docs.mangopay.com/home"
						tag = "Custom metadata enhanced"
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("event_type"),
						knownvalue.StringExact("CARD_VALIDATION_CREATED"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("url"),
						knownvalue.StringExact("https://docs.mangopay.com/home"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("tag"),
						knownvalue.StringExact("Custom metadata enhanced"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("status"),
						knownvalue.StringExact("DISABLED"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("validity"),
						knownvalue.StringExact("VALID"),
					),
					statecheck.ExpectKnownValue(
						"mangopay_hook.card_validation_created",
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
				},
			},
			// Remove the created hook - state is empty but resource exists on Mangopay side.
			// Indeed the DELETE action is not provided by Mangopay.
			{
				Config: providerConfig,
			},
			// Redeclare deleted resource will FAIL as it exists (but disabled) on Mangopay's side.
			{
				Config: providerConfig + `resource "mangopay_hook" "card_validation_created" {
						event_type = "CARD_VALIDATION_CREATED"
						url = "https://docs.mangopay.com/support"
						tag = "New metadata"
					}`,
				ExpectError: regexp.MustCompile(`Could not create hook CARD_VALIDATION_CREATED as it has already been\n.*registered`),
			},
			// Test import
			{
				Config: providerConfig + `resource "mangopay_hook" "card_validation_succeeded" {
						event_type = "CARD_VALIDATION_SUCCEEDED"
						url = "https://docs.mangopay.com/home"
					}`,
			},
			{
				ImportState:             true,
				ResourceName:            "mangopay_hook.card_validation_succeeded",
				ImportStateVerify:       true,
				ImportStateConfigExact:  true,
				ImportStateVerifyIgnore: []string{"last_updated"},
			},
		},
	})
}
