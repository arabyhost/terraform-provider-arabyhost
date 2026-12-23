package provider

import (
	"context"
	"slices"
	"strings"

	api "github.com/arabyhost/domain-reseller-go"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure   = (*nameserversResource)(nil)
	_ resource.ResourceWithImportState = (*nameserversResource)(nil)
)

type nameserversResource struct{ client *api.Client }

type nameserversModel struct {
	Domain      types.String   `tfsdk:"domain"`
	Nameservers []types.String `tfsdk:"nameservers"`
}

func (r *nameserversResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_nameservers"
}

func (r *nameserversResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The nameservers of one name. While a name uses nameservers, its `arabyhost_dns` records do not answer.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "The name, such as `example.com`.",
				Required:            true,
				Validators:          isDomain(),
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"nameservers": schema.SetAttribute{
				MarkdownDescription: "From 2 to 13 nameservers.",
				Required:            true,
				ElementType:         types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeBetween(2, 13),
					setvalidator.ValueStringsAre(stringvalidator.RegexMatches(domainName, "must be a host name in lower case, such as ns1.example.net")),
				},
			},
		},
	}
}

func (r *nameserversResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *nameserversResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan nameserversModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.set(ctx, plan); err != nil {
		explain(&resp.Diagnostics, "set the nameservers of "+plan.Domain.ValueString(), err)

		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *nameserversResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state nameserversModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain := state.Domain.ValueString()
	now, err := r.client.DNS(ctx, domain)
	if api.Code(err) == "domain_not_found" || (err == nil && now.Active) {
		// The name left the account, or uses DNS records now.
		resp.State.RemoveResource(ctx)

		return
	}
	if err != nil {
		explain(&resp.Diagnostics, "read the nameservers of "+domain, err)

		return
	}
	state.Nameservers = nil
	for _, name := range now.Nameservers {
		state.Nameservers = append(state.Nameservers, types.StringValue(strings.ToLower(name)))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *nameserversResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan nameserversModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.set(ctx, plan); err != nil {
		explain(&resp.Diagnostics, "change the nameservers of "+plan.Domain.ValueString(), err)

		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *nameserversResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var domain types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("domain"), &domain)...)
	resp.Diagnostics.AddWarning("The nameservers stay in place",
		"A name always points somewhere, so "+domain.ValueString()+" keeps its last nameservers. Point it somewhere else with another arabyhost_nameservers or arabyhost_dns.")
}

func (r *nameserversResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}

func (r *nameserversResource) set(ctx context.Context, plan nameserversModel) error {
	names := make([]string, 0, len(plan.Nameservers))
	for _, name := range plan.Nameservers {
		names = append(names, name.ValueString())
	}
	slices.Sort(names)

	return r.client.SetNameservers(ctx, plan.Domain.ValueString(), names...)
}
