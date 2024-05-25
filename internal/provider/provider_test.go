// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"terraform-provider-mangopay/internal/mangopay"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	// providerConfig is a shared configuration to combine with the actual
	// test configuration so the HashiCups client is properly configured.
	// It is also possible to use the HASHICUPS_ environment variables instead,
	// such as updating the Makefile and running the testing through that tool.

	providerConfig = `
		provider "mangopay" {
			client_id     = "test"
			client_secret = "test"
		}
	`
)

func NewProtoV6ProviderFactories(client *mangopay.Client, URL string) map[string]func() (tfprotov6.ProviderServer, error) {
	if client == nil {
		cb := mangopay.NewClientBuilder()
		cb.WithURL(URL)
		cb.WithAuthConfig(&mangopay.OAuth2Config{
			ClientID:     "test",
			ClientSecret: "test",
		})
		var err error
		client, err = mangopay.FromBuilder(cb)

		if err != nil {
			return map[string]func() (tfprotov6.ProviderServer, error){}
		}
	}

	return map[string]func() (tfprotov6.ProviderServer, error){
		"mangopay": providerserver.NewProtocol6WithError(New("test", client)()),
	}
}

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"mangopay": providerserver.NewProtocol6WithError(New("test", nil)()),
}

func testAccPreCheck(t *testing.T) {
	// You can add code here to run prior to any test case execution, for example assertions
	// about the appropriate environment variables being set are common to see in a pre-check
	// function.
}

func TestNew(t *testing.T) {
	client := &mangopay.Client{}
	version := "test-version"

	providerFunc := New(version, client)
	providerInstance := providerFunc()

	if providerInstance == nil {
		t.Fatalf("expected provider instance to be non-nil")
	}

	mangopayProvider, ok := providerInstance.(*MangopayProvider)
	if !ok {
		t.Fatalf("expected provider instance to be of type *MangopayProvider, got %T", providerInstance)
	}

	if mangopayProvider.version != version {
		t.Errorf("expected version to be %s, got %s", version, mangopayProvider.version)
	}

	if mangopayProvider.client != client {
		t.Errorf("expected client to be %v, got %v", client, mangopayProvider.client)
	}
}
