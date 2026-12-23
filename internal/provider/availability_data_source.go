package provider

import (
	"context"

	api "github.com/arabyhost/domain-reseller-go"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = (*availabilityDataSource)(nil)

type availabilityDataSource struct{ client *api.Client }

type availabilityModel struct {
	Domains []types.String `tfsdk:"domains"`
	Results []resultModel  `tfsdk:"results"`
}

type resultModel struct {
	Domain    types.String `tfsdk:"domain"`
	Available types.Bool   `tfsdk:"available"`
	Premium   types.Bool   `tfsdk:"premium"`
	Reason    types.String `tfsdk:"reason"`
	Register  types.String `tfsdk:"register"`
	Renew     types.String `tfsdk:"renew"`
	Currency  types.String `tfsdk:"currency"`
}

func (d *availabilityDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_availability"
}

func (d *availabilityDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Checks whether names can be registered, and at what price. It buys nothing.",
		Attributes: map[string]schema.Attribute{
			"domains": schema.ListAttribute{
				MarkdownDescription: "From 1 to 50 names.",
				Required:            true,
				ElementType:         types.StringType,
				Validators:          []validator.List{listvalidator.SizeBetween(1, 50), listvalidator.ValueStringsAre(isDomain()...)},
			},
			"results": schema.ListNestedAttribute{
				MarkdownDescription: "One result for each name.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"domain":    schema.StringAttribute{Computed: true, MarkdownDescription: "The name."},
					"available": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether it can be registered now."},
					"premium":   schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the registry sells it at a special price."},
					"reason":    schema.StringAttribute{Computed: true, MarkdownDescription: "Why it cannot be registered: `not_available`, `premium`, `taken`, `tld_unsupported` or `try_again`."},
					"register":  schema.StringAttribute{Computed: true, MarkdownDescription: "The price of the first year."},
					"renew":     schema.StringAttribute{Computed: true, MarkdownDescription: "The price of a renewal year."},
					"currency":  schema.StringAttribute{Computed: true, MarkdownDescription: "`EGP` or `USD`."},
				}},
			},
		},
	}
}

func (d *availabilityDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *availabilityDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data availabilityModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	names := make([]string, 0, len(data.Domains))
	for _, name := range data.Domains {
		names = append(names, name.ValueString())
	}
	rows, err := d.client.Check(ctx, names...)
	if err != nil {
		explain(&resp.Diagnostics, "check the names", err)

		return
	}
	data.Results = make([]resultModel, 0, len(rows))
	for _, row := range rows {
		result := resultModel{
			Domain:    types.StringValue(row.Domain),
			Available: types.BoolValue(row.Available),
			Premium:   types.BoolValue(row.Premium),
			Reason:    optional(row.Reason),
		}
		if row.Price != nil {
			result.Register = types.StringValue(row.Price.Register)
			result.Renew = types.StringValue(row.Price.Renew)
			result.Currency = types.StringValue(row.Price.Currency)
		}
		data.Results = append(data.Results, result)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// optional is null for an empty text.
func optional(text string) types.String {
	if text == "" {
		return types.StringNull()
	}

	return types.StringValue(text)
}
