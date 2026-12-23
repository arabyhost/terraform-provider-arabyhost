package provider

import (
	"context"

	api "github.com/arabyhost/domain-reseller-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = (*domainDataSource)(nil)

type domainDataSource struct{ client *api.Client }

type domainModel struct {
	Domain       types.String   `tfsdk:"domain"`
	Status       types.String   `tfsdk:"status"`
	RegisteredAt types.String   `tfsdk:"registered_at"`
	ExpiresAt    types.String   `tfsdk:"expires_at"`
	Nameservers  []types.String `tfsdk:"nameservers"`
	Locked       types.Bool     `tfsdk:"locked"`
	Privacy      types.Bool     `tfsdk:"privacy"`
}

func (d *domainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (d *domainDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "One name of your account: its status, dates and nameservers.",
		Attributes: map[string]schema.Attribute{
			"domain":        schema.StringAttribute{Required: true, Validators: isDomain(), MarkdownDescription: "The name, such as `example.com`."},
			"status":        schema.StringAttribute{Computed: true, MarkdownDescription: "`registering`, `active`, `transfer_pending`, `expired` or `gone`."},
			"registered_at": schema.StringAttribute{Computed: true, MarkdownDescription: "The day it was registered."},
			"expires_at":    schema.StringAttribute{Computed: true, MarkdownDescription: "The day it expires, such as `2027-12-10`."},
			"nameservers":   schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "Its nameservers."},
			"locked":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether it is locked against transfer."},
			"privacy":       schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether WHOIS privacy is on."},
		},
	}
}

func (d *domainDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *domainDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data domainModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := d.client.Domain(ctx, data.Domain.ValueString(), false)
	if err != nil {
		explain(&resp.Diagnostics, "read "+data.Domain.ValueString(), err)

		return
	}
	data.Status = types.StringValue(got.Status)
	data.RegisteredAt = optional(got.RegisteredAt)
	data.ExpiresAt = optional(got.ExpiresAt)
	data.Nameservers = make([]types.String, 0, len(got.Nameservers))
	for _, name := range got.Nameservers {
		data.Nameservers = append(data.Nameservers, types.StringValue(name))
	}
	data.Locked = types.BoolPointerValue(got.Locked)
	data.Privacy = types.BoolPointerValue(got.Privacy)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
