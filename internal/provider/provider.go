// Package provider is the ArabyHost provider for OpenTofu and Terraform.
package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"

	api "github.com/arabyhost/domain-reseller-go"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// keyVariable is where the key is read from when the configuration does not give one.
const keyVariable = "ARABYHOST_DOMAIN_KEY"

var domainName = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

type arabyHost struct {
	version string
	http    *http.Client
}

// New makes the provider. The HTTP client is for tests; nil uses the default one.
func New(version string, client *http.Client) func() provider.Provider {
	return func() provider.Provider { return &arabyHost{version: version, http: client} }
}

func (p *arabyHost) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "arabyhost"
	resp.Version = p.version
}

func (p *arabyHost) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage where the domain names of your ArabyHost reseller account point.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Your Domain API key. It starts with `ahdp_`. When not set, it is read from `" + keyVariable + "`.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *arabyHost) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config struct {
		APIKey types.String `tfsdk:"api_key"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "The API key is not known yet",
			"The key depends on a value that is only known after apply. Set it to a known value, or use "+keyVariable+".")

		return
	}
	key := os.Getenv(keyVariable)
	if !config.APIKey.IsNull() {
		key = config.APIKey.ValueString()
	}
	if key == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "The API key is missing",
			"Create a key on the Domain API page of your ArabyHost panel, then set api_key or the "+keyVariable+" environment variable.")

		return
	}
	var options []api.Option
	if p.http != nil {
		options = append(options, api.WithHTTPClient(p.http))
	}
	client, err := api.New(key, options...)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "The API key is not valid", err.Error())

		return
	}
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *arabyHost) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		func() resource.Resource { return &dnsResource{} },
		func() resource.Resource { return &nameserversResource{} },
	}
}

func (p *arabyHost) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		func() datasource.DataSource { return &availabilityDataSource{} },
		func() datasource.DataSource { return &domainDataSource{} },
		func() datasource.DataSource { return &pricesDataSource{} },
	}
}

// clientFrom returns what Configure prepared, or nil while the provider is not configured yet.
func clientFrom(data any, diags *diag.Diagnostics) *api.Client {
	if data == nil {
		return nil
	}
	client, ok := data.(*api.Client)
	if !ok {
		diags.AddError("Unexpected provider data", fmt.Sprintf("Expected *domainreseller.Client, got %T.", data))
	}

	return client
}

// explain turns an API error into a diagnostic that keeps its code.
func explain(diags *diag.Diagnostics, doing string, err error) {
	var refusal *api.Error
	if errors.As(err, &refusal) {
		diags.AddError("Could not "+doing, fmt.Sprintf("%s (%s)", refusal.Message, refusal.Code))

		return
	}
	diags.AddError("Could not "+doing, err.Error())
}

func isDomain() []validator.String {
	return []validator.String{
		stringvalidator.RegexMatches(domainName, "must be a domain name in lower case, such as example.com"),
	}
}
