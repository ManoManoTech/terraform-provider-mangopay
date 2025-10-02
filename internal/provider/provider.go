// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"terraform-provider-mangopay/internal/mangopay"
)

// Ensure MangopayProvider satisfies various provider interfaces.
var _ provider.Provider = &MangopayProvider{}
var _ provider.ProviderWithFunctions = &MangopayProvider{}

// MangopayProvider defines the provider implementation.
type MangopayProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
	client  *mangopay.Client
}

// MangopayProviderModel describes the provider data model.
type MangopayProviderModel struct {
	ClientID types.String `tfsdk:"client_id"`
	ApiKey   types.String `tfsdk:"api_key"`
	Sandbox  types.Bool   `tfsdk:"sandbox"`
}

func (p *MangopayProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "mangopay"
	resp.Version = p.version
}

func (p *MangopayProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {

	resp.Schema = schema.Schema{
		MarkdownDescription: "This is a terraform provider for Mangopay payment service provider.",

		Attributes: map[string]schema.Attribute{
			"client_id": schema.StringAttribute{
				MarkdownDescription: "Client ID for the Mangopay API",
				Optional:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key for the Mangopay API",
				Optional:            true,
				Sensitive:           true,
			},
			"sandbox": schema.BoolAttribute{
				MarkdownDescription: "Should we use Mangopay sandbox environment (false by default)",
				Optional:            true,
			},
		},
	}
}

// Helper to read an environment variable into a bool or return default value
func getEnvAsBool(name string, defaultVal bool) bool {
	svalue, exists := os.LookupEnv(name)
	value, err := strconv.ParseBool(svalue)

	if err != nil || !exists {
		return defaultVal
	}

	return value
}

func (p *MangopayProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Trace(ctx, "Configuring Mangopay provider")
	var config MangopayProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "Checking unknown values")

	if config.ClientID.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Unknown Mangopay API Client ID",
			"The provider cannot create the Mangopay API client as there is an unknown configuration value for the Mangopay API Client ID. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the MANGOPAY_CLIENT_ID environment variable.",
		)
	}

	if config.ApiKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown Mangopay API key",
			"The provider cannot create the Mangopay API client as there is an unknown configuration value for the Mangopay API key. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the MANGOPAY_API_KEY environment variable.",
		)
	}

	if config.Sandbox.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("sanbox"),
			"Sandbox value must be Bool",
			"The provider cannot create the Mangopay API client as there is an unknown configuration value for the Mangopay API Sandbox attribute. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the MANGOPAY_SANDBOX environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.
	clientID := os.Getenv("MANGOPAY_CLIENT_ID")
	apiKey := os.Getenv("MANGOPAY_API_KEY")
	sandbox := getEnvAsBool("MANGOPAY_SANDBOX", false)

	if !config.ClientID.IsNull() {
		clientID = config.ClientID.ValueString()
	}
	if !config.ApiKey.IsNull() {
		apiKey = config.ApiKey.ValueString()
	}
	if !config.Sandbox.IsNull() {
		sandbox = config.Sandbox.ValueBool()
	}

	if clientID == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Missing Mangopay API Client ID",
			"The provider cannot create the Mangopay API client as there is a missing or empty value for the Mangopay API Client ID. "+
				"Set the client_id value in the configuration, or use the MANGOPAY_CLIENT_ID environment variable."+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing Mangopay API key",
			"The provider cannot create the Mangopay API client as there is a missing value for the Mangopay API key."+
				"Set the api_key value in the configuration, or use the MANGOPAY_API_KEY environment variable."+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if p.client == nil {
		var err error
		p.client, err = mangopay.New(&clientID, &apiKey, sandbox)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to Create Mangopay API Client",
				"An unexpected error occurred when creating the Mangopay API client. "+
					"If the error is not clear, please contact the provider developers.\n\n"+
					"Mangopay Client Error: "+err.Error(),
			)
			return
		}
	}

	tflog.Debug(ctx, "Provider configured with mangopay client")
	tflog.Error(ctx, p.client.Url)

	resp.DataSourceData = p.client
	resp.ResourceData = p.client
}

func (p *MangopayProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewHookResource,
	}
}

func (p *MangopayProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewHookDataSource,
	}
}

func (p *MangopayProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{}
}

func New(version string, client *mangopay.Client) func() provider.Provider {
	return func() provider.Provider {
		return &MangopayProvider{
			version: version,
			client:  client,
		}
	}
}
