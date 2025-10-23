package provider

import (
	"fmt"
	"slices"
	"strings"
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
						SortedListExact([]knownvalue.Check{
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
								"creation_date": knownvalue.Int64Exact(1682342106),
								"event_type":    knownvalue.StringExact("TRANSFER_NORMAL_FAILED"),
								"id":            knownvalue.StringExact("hook_m_03HZFZR3JDJS2V7DAXJS1KY1N2"),
								"status":        knownvalue.StringExact("ENABLED"),
								"tag":           knownvalue.Null(),
								"url":           knownvalue.StringExact("https://mangopay.com/docs/please-ignore"),
								"validity":      knownvalue.StringExact("INVALID"),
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
						}),
					),
				},
			},
		},
	})
}

var _ knownvalue.Check = listOrderedExact{}

type listOrderedExact struct {
	value []knownvalue.Check
}

func SortedListExact(value []knownvalue.Check) listOrderedExact {
	return listOrderedExact{
		value: value,
	}
}

// String returns the string representation of the value.
func (v listOrderedExact) String() string {
	var listVals []string

	for _, val := range v.value {
		listVals = append(listVals, val.String())
	}

	return fmt.Sprintf("%s", listVals)
}

// CheckValue determines whether the passed value is of type []any, and
// contains matching slice entries in the same sequence.
func (v listOrderedExact) CheckValue(other any) error {
	otherVal, ok := other.([]any)
	if !ok {
		return fmt.Errorf("expected []any value for ListExact check, got: %T", other)
	}

	if len(otherVal) != len(v.value) {
		expectedElements := "elements"
		actualElements := "elements"

		if len(v.value) == 1 {
			expectedElements = "element"
		}

		if len(otherVal) == 1 {
			actualElements = "element"
		}

		return fmt.Errorf("expected %d %s for ListExact check, got %d %s", len(v.value), expectedElements, len(otherVal), actualElements)
	}

	// Convert to slice of maps for easier sorting
	sortedList := make([]map[string]interface{}, len(otherVal))
	for i, val := range otherVal {
		if mapVal, ok := val.(map[string]interface{}); ok {
			sortedList[i] = mapVal
		} else {
			return fmt.Errorf("expected map[string]interface{} at index %d, got: %T", i, val)
		}
	}

	// Sort by event_type
	slices.SortFunc(sortedList, func(x, y map[string]interface{}) int {
		eventTypeX, _ := x["event_type"].(string)
		eventTypeY, _ := y["event_type"].(string)
		return strings.Compare(eventTypeX, eventTypeY)
	})

	// Check each element in sorted order
	for i := 0; i < len(v.value); i++ {
		if err := v.value[i].CheckValue(sortedList[i]); err != nil {
			return fmt.Errorf("list element index %d: %s", i, err)
		}
	}

	return nil
}
