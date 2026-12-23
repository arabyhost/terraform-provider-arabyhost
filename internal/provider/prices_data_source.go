package provider

import (
	"context"

	api "github.com/arabyhost/domain-reseller-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = (*pricesDataSource)(nil)

type pricesDataSource struct{ client *api.Client }

type pricesModel struct {
	TLDs     []types.String        `tfsdk:"tlds"`
	Currency types.String          `tfsdk:"currency"`
	Prices   map[string]priceModel `tfsdk:"prices"`
}

type priceModel struct {
	Register types.String `tfsdk:"register"`
	Renew    types.String `tfsdk:"renew"`
	Transfer types.String `tfsdk:"transfer"`
}

func (d *pricesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_prices"
}

func (d *pricesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Your price for each extension, per year.",
		Attributes: map[string]schema.Attribute{
			"tlds": schema.ListAttribute{
				MarkdownDescription: "The extensions to return, such as `[\"com\", \"net\"]`. All of them when not set.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"currency": schema.StringAttribute{Computed: true, MarkdownDescription: "`EGP` or `USD`."},
			"prices": schema.MapNestedAttribute{
				MarkdownDescription: "The prices, by extension.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"register": schema.StringAttribute{Computed: true, MarkdownDescription: "The price of the first year."},
					"renew":    schema.StringAttribute{Computed: true, MarkdownDescription: "The price of a renewal year."},
					"transfer": schema.StringAttribute{Computed: true, MarkdownDescription: "The price of a transfer in, with one more year."},
				}},
			},
		},
	}
}

func (d *pricesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *pricesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data pricesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tlds := make([]string, 0, len(data.TLDs))
	for _, tld := range data.TLDs {
		tlds = append(tlds, tld.ValueString())
	}
	list, err := d.client.Prices(ctx, tlds...)
	if err != nil {
		explain(&resp.Diagnostics, "read the prices", err)

		return
	}
	data.Currency = types.StringValue(list.Currency)
	data.Prices = make(map[string]priceModel, len(list.TLDs))
	for _, row := range list.TLDs {
		data.Prices[row.TLD] = priceModel{
			Register: types.StringValue(row.Register),
			Renew:    types.StringValue(row.Renew),
			Transfer: types.StringValue(row.Transfer),
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
