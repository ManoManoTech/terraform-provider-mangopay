// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"terraform-provider-mangopay/internal/mangopay"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccHookDataSource(t *testing.T) {
	server := mangopay.NewMockServer(t)
	defer server.Close()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: NewProtoV6ProviderFactories(nil, server.URL),
		Steps: []resource.TestStep{
			// Read testing
			{
				Config: providerConfig + `data "mangopay_hooks" "hooks" {}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.mangopay_hooks.hooks",
						tfjsonpath.New("hooks"),
						knownvalue.ListExact([]knownvalue.Check{
							knownvalue.ObjectExact(map[string]knownvalue.Check{
								"creation_date": knownvalue.Int64Exact(1682327884),
								"event_type":    knownvalue.StringExact("TRANSFER_NORMAL_CREATED"),
								"id":            knownvalue.StringExact("hook_m_01HZFZR3JDJS2V7DAXJS1KY1N2"),
								"status":        knownvalue.StringExact("ENABLED"),
								"tag":           knownvalue.StringExact("Custom metadata"),
								"url":           knownvalue.StringExact("https://mangopay.com/docs/please-ignore"),
								"validity":      knownvalue.StringExact("VALID"),
							}),
							knownvalue.ObjectExact(map[string]knownvalue.Check{
								"creation_date": knownvalue.Int64Exact(1682328762),
								"event_type":    knownvalue.StringExact("TRANSFER_NORMAL_SUCCEEDED"),
								"id":            knownvalue.StringExact("hook_m_02HZFZR3JDJS2V7DAXJS1KY1N2"),
								"status":        knownvalue.StringExact("DISABLED"),
								"tag":           knownvalue.StringExact("Custom metadata"),
								"url":           knownvalue.StringExact("https://mangopay.com/docs/please-ignore"),
								"validity":      knownvalue.StringExact("VALID"),
							}),
							knownvalue.ObjectExact(map[string]knownvalue.Check{
								"creation_date": knownvalue.Int64Exact(1682342106),
								"event_type":    knownvalue.StringExact("TRANSFER_NORMAL_FAILED"),
								"id":            knownvalue.StringExact("hook_m_03HZFZR3JDJS2V7DAXJS1KY1N2"),
								"status":        knownvalue.StringExact("ENABLED"),
								"tag":           knownvalue.Null(),
								"url":           knownvalue.StringExact("https://mangopay.com/docs/please-ignore"),
								"validity":      knownvalue.StringExact("INVALID"),
							}),
						}),
					),
				},
			},
		},
	})
}
