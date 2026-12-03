// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure AriaProvider satisfies various provider interfaces.
var _ provider.Provider = &AriaProvider{}
var _ provider.ProviderWithFunctions = &AriaProvider{}

// AriaProvider defines the provider implementation.
type AriaProvider struct {
	// version is set to the provider version on release, "dev" when the provider is built and ran
	// locally, and "test" when running acceptance testing.
	version string
}

// AriaProviderModel describes the provider data model.
type AriaProviderModel struct {
	Host               types.String `tfsdk:"host"`
	VROHost            types.String `tfsdk:"vro_host"`
	VROIntegrationName types.String `tfsdk:"vro_integration_name"`
	Insecure           types.Bool   `tfsdk:"insecure"`
	Tenant             types.String `tfsdk:"tenant"`
	RefreshToken       types.String `tfsdk:"refresh_token"`
	AccessToken        types.String `tfsdk:"access_token"`
	OKAPICallsLogLevel types.String `tfsdk:"ok_api_calls_log_level"`
	KOAPICallsLogLevel types.String `tfsdk:"ko_api_calls_log_level"`
}

func (self *AriaProvider) Metadata(
	ctx context.Context,
	req provider.MetadataRequest,
	resp *provider.MetadataResponse,
) {
	resp.TypeName = "aria"
	resp.Version = self.version
}

func (self *AriaProvider) Schema(
	ctx context.Context,
	req provider.SchemaRequest,
	resp *provider.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				MarkdownDescription: "The URI to Aria. " +
					"May also be provided via ARIA_HOST environment variable.",
				Optional: true,
			},
			"vro_host": schema.StringAttribute{
				MarkdownDescription: "The URI to the standalone Orchestrator serving the " +
					"`aria_orchestrator_*` resources, e.g. `https://vro.your-company.net`. " +
					"Leave it unset when Orchestrator is embedded in Aria, the platform then " +
					"serves its API itself. Set `vro_integration_name` instead to let the " +
					"provider look the URI up. " +
					"May also be provided via ARIA_VRO_HOST environment variable.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("vro_integration_name")),
				},
			},
			"vro_integration_name": schema.StringAttribute{
				MarkdownDescription: "The name of the Orchestrator integration serving the " +
					"`aria_orchestrator_*` resources, e.g. `External Orchestrator`. The provider " +
					"looks its endpoint up among the integrations of the organization, which " +
					"spares the configuration a hardcoded URI. Alternative to `vro_host`, and " +
					"the name is the one the `aria_integration` data source reports. " +
					"May also be provided via ARIA_VRO_INTEGRATION_NAME environment variable.",
				Optional: true,
			},
			"tenant": schema.StringAttribute{
				MarkdownDescription: "The VCF 9 organization (tenant) name the refresh token " +
					"belongs to, e.g. `classic`. When set, the refresh token is exchanged for " +
					"an access token using the VCF 9 API token flow instead of the legacy Aria " +
					"Automation 8.x flow. Leave unset when targeting Aria Automation 8.x or when " +
					"only an access token is provided. May also be provided via ARIA_TENANT " +
					"environment variable.",
				Optional: true,
			},
			"refresh_token": schema.StringAttribute{
				MarkdownDescription: "The refresh token to use for making API requests. " +
					"For Aria Automation 8.x this is the API token from the Identity Service " +
					"API. For VCF 9 (when `tenant` is set) this is the tenant's API token " +
					"created from My Account > API Tokens. " +
					"May also be provided via ARIA_REFRESH_TOKEN environment variable.",
				Optional:  true,
				Sensitive: true,
			},
			"access_token": schema.StringAttribute{
				MarkdownDescription: "The access token to use for making API requests. " +
					"May also be provided via ARIA_ACCESS_TOKEN environment variable.",
				Optional:  true,
				Sensitive: true,
			},
			"insecure": schema.BoolAttribute{
				MarkdownDescription: "Whether server should be accessed without verifying the " +
					"TLS certificate. May also be provided via ARIA_INSECURE environment variable.",
				Optional: true,
			},
			"ok_api_calls_log_level": schema.StringAttribute{
				MarkdownDescription: "Successful API calls log level. " +
					"One of `INFO`, `DEBUG` or `TRACE` (default). " +
					"May also be provided via ARIA_OK_API_CALLS_LOG_LEVEL environment variable.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf([]string{"INFO", "DEBUG", "TRACE"}...),
				},
			},
			"ko_api_calls_log_level": schema.StringAttribute{
				MarkdownDescription: "Successful API calls log level. " +
					"One of `ERROR` (default), `WARN`, `DEBUG` or `TRACE`. " +
					"May also be provided via ARIA_KO_API_CALLS_LOG_LEVEL environment variable.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf([]string{"ERROR", "WARN", "DEBUG", "TRACE"}...),
				},
			},
		},
	}
}

func (self *AriaProvider) Configure(
	ctx context.Context,
	req provider.ConfigureRequest,
	resp *provider.ConfigureResponse,
) {

	// Retrieve provider data from configuration
	var config AriaProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Prevent an unexpectedly misconfigured client, if Terraform configuration values are only
	// known after another resource is applied.

	if config.Host.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("host"),
			"Unknown Aria API Host",
			"Either set the host in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_HOST.",
		)
	}

	if config.VROHost.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("vro_host"),
			"Unknown Orchestrator API Host",
			"Either set the Orchestrator host in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_VRO_HOST.",
		)
	}

	if config.VROIntegrationName.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("vro_integration_name"),
			"Unknown Orchestrator Integration Name",
			"Either set the integration name in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_VRO_INTEGRATION_NAME.",
		)
	}

	if config.Tenant.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("tenant"),
			"Unknown Aria VCF 9 Tenant",
			"Either set the tenant in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_TENANT.",
		)
	}

	if config.RefreshToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("refresh_token"),
			"Unknown Aria API Refresh Token",
			"Either set the refresh token in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_REFRESH_TOKEN.",
		)
	}

	if config.AccessToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("access_token"),
			"Unknown Aria API Access Token",
			"Either set the access token in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_ACCESS_TOKEN.",
		)
	}

	if config.Insecure.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("insecure"),
			"Unknown Aria API Insecure Flag",
			"Either set the insecure flag in the provider configuration to a static value, "+
				"apply the source of the value first, or use ARIA_INSECURE.",
		)
	}

	if config.OKAPICallsLogLevel.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("ok_api_calls_log_level"),
			"Unknown OK API Calls Log Level",
			"Either set the level in the provider configuration to a static value or "+
				"apply the source of the value first.",
		)
	}

	if config.KOAPICallsLogLevel.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("ko_api_calls_log_level"),
			"Unknown KO API Calls Log Level",
			"Either set the level in the provider configuration to a static value "+
				"or apply the source of the value first.",
		)
	}

	// Retrieve default values from environment variables if set

	host := os.Getenv("ARIA_HOST")
	if !config.Host.IsNull() {
		host = config.Host.ValueString()
	}
	if len(host) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("host"),
			"Missing Aria API Host",
			"Set the host in the provider configuration "+
				"or use ARIA_HOST and ensure its not empty.",
		)
	}

	vroHost := os.Getenv("ARIA_VRO_HOST")
	if !config.VROHost.IsNull() {
		vroHost = config.VROHost.ValueString()
	}

	vroIntegrationName := os.Getenv("ARIA_VRO_INTEGRATION_NAME")
	if !config.VROIntegrationName.IsNull() {
		vroIntegrationName = config.VROIntegrationName.ValueString()
	}

	var insecure bool
	if !config.Insecure.IsNull() {
		insecure = config.Insecure.ValueBool()
	} else {
		insecure_raw := os.Getenv("ARIA_INSECURE")
		if len(insecure_raw) == 0 {
			insecure_raw = "false"
		}
		var err error
		insecure, err = strconv.ParseBool(insecure_raw)
		if err != nil {
			resp.Diagnostics.AddAttributeError(
				path.Root("insecure"),
				"Invalid Aria Insecure Flag",
				"Environment variable ARIA_INSECURE is not a valid boolean.",
			)
		}
	}

	tenant := os.Getenv("ARIA_TENANT")
	if !config.Tenant.IsNull() {
		tenant = config.Tenant.ValueString()
	}

	refresh_token := os.Getenv("ARIA_REFRESH_TOKEN")
	if !config.RefreshToken.IsNull() {
		refresh_token = config.RefreshToken.ValueString()
	}

	access_token := os.Getenv("ARIA_ACCESS_TOKEN")
	if !config.AccessToken.IsNull() {
		access_token = config.AccessToken.ValueString()
	}

	if len(refresh_token) == 0 && len(access_token) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("refresh_token"),
			"Missing Aria API Token",
			"Set either the refresh or access token in the provider configuration "+
				"or use one of ARIA_{ACCESS,REFRESH}_TOKEN and ensure its not empty.",
		)
	}

	okLogLevel := os.Getenv("ARIA_OK_API_CALLS_LOG_LEVEL")
	if !config.OKAPICallsLogLevel.IsNull() {
		okLogLevel = config.OKAPICallsLogLevel.ValueString()
	} else if len(okLogLevel) == 0 {
		okLogLevel = "TRACE"
	}

	koLogLevel := os.Getenv("ARIA_KO_API_CALLS_LOG_LEVEL")
	if !config.KOAPICallsLogLevel.IsNull() {
		koLogLevel = config.KOAPICallsLogLevel.ValueString()
	} else if len(koLogLevel) == 0 {
		koLogLevel = "ERROR"
	}

	ctx = tflog.SetField(ctx, "aria_host", host)
	ctx = tflog.SetField(ctx, "aria_vro_host", vroHost)
	ctx = tflog.SetField(ctx, "aria_vro_integration_name", vroIntegrationName)
	ctx = tflog.SetField(ctx, "aria_tenant", tenant)
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "aria_refresh_token", refresh_token)
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "aria_access_token", access_token)
	ctx = tflog.SetField(ctx, "aria_insecure", insecure)

	tflog.Debug(ctx, "Creating Aria client")

	// Create a new Aria client using the configuration values
	client := AriaClient{
		Host:               host,
		VROHost:            vroHost,
		VROIntegrationName: vroIntegrationName,
		Tenant:             tenant,
		RefreshToken:       refresh_token,
		AccessToken:        access_token,
		Insecure:           insecure,
		Context:            ctx,
		OKAPICallsLogLevel: okLogLevel,
		KOAPICallsLogLevel: koLogLevel,
	}

	clientDiags := client.Init()
	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Make the Aria client available for DataSource and Resource type Configure methods
	resp.DataSourceData = &client
	resp.ResourceData = &client

	tflog.Info(ctx, "Configured Aria client", map[string]any{"success": true})
}

func (self *AriaProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewABXActionResource,
		NewABXConstantResource,
		NewABXSensitiveConstantResource,
		NewCatalogItemIconResource,
		NewCatalogSourceImportResource,
		NewCatalogSourceResource,
		NewCloudTemplateV1Resource,
		NewCustomFormResource,
		NewCustomNamingResource,
		NewCustomResourceResource,
		NewIconResource,
		NewOrchestratorActionResource,
		NewOrchestratorCategoryResource,
		NewOrchestratorConfigurationResource,
		NewOrchestratorEnvironmentResource,
		NewOrchestratorEnvironmentRepositoryResource,
		NewOrchestratorTaskResource,
		NewOrchestratorWorkflowResource,
		NewPolicyResource,
		NewProjectResource,
		NewPropertyGroupResource,
		NewResourceActionResource,
		NewSecretResource,
		NewSubscriptionResource,
		NewTagResource,
		NewTerraformVersionResource,
	}
}

func (self *AriaProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAPIListDataSource,
		NewCatalogItemDataSource,
		NewCatalogTypeDataSource,
		NewCatalogTypesDataSource,
		NewDeploymentResourceTypesDataSource,
		NewFabricNetworksDataSource,
		NewFlavorProfileDataSource,
		NewIconDataSource,
		NewIntegrationDataSource,
		NewOrchestratorConfigurationDataSource,
		NewSecretDataSource,
		NewStorageProfilesDataSource,
		NewTerraformVersionsDataSource,
	}
}

func (self *AriaProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AriaProvider{
			version: version,
		}
	}
}
