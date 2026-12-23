package provider

import (
	"context"
	"fmt"
	"strings"

	api "github.com/arabyhost/domain-reseller-go"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure        = (*dnsResource)(nil)
	_ resource.ResourceWithConfigValidators = (*dnsResource)(nil)
	_ resource.ResourceWithImportState      = (*dnsResource)(nil)
)

// dnsResource is the whole DNS of one name: the API replaces the set, it does not change single records.
type dnsResource struct{ client *api.Client }

type dnsModel struct {
	Domain          types.String  `tfsdk:"domain"`
	Records         []recordModel `tfsdk:"records"`
	Forward         *forwardModel `tfsdk:"forward"`
	ReplaceExisting types.Bool    `tfsdk:"replace_existing"`
}

type recordModel struct {
	Type     types.String `tfsdk:"type"`
	Host     types.String `tfsdk:"host"`
	Value    types.String `tfsdk:"value"`
	Priority types.Int64  `tfsdk:"priority"`
}

type forwardModel struct {
	URL       types.String `tfsdk:"url"`
	Permanent types.Bool   `tfsdk:"permanent"`
}

func (r *dnsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns"
}

func (r *dnsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The DNS records and the forward of one name. This resource holds the whole set: a record that is not listed here is removed.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "The name, such as `example.com`.",
				Required:            true,
				Validators:          isDomain(),
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"records": schema.SetNestedAttribute{
				MarkdownDescription: "The DNS records.",
				Optional:            true,
				Validators:          []validator.Set{setvalidator.SizeBetween(1, 120)},
				NestedObject: schema.NestedAttributeObject{
					Validators: []validator.Object{recordValidator{}},
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							MarkdownDescription: "`A`, `AAAA`, `CNAME`, `MX` or `TXT`.",
							Required:            true,
							Validators:          []validator.String{stringvalidator.OneOf("A", "AAAA", "CNAME", "MX", "TXT")},
						},
						"host": schema.StringAttribute{
							MarkdownDescription: "The part before the name, such as `www`. `@` is the name itself.",
							Required:            true,
						},
						"value": schema.StringAttribute{
							MarkdownDescription: "The address, host name or text of the record.",
							Required:            true,
							Validators:          []validator.String{stringvalidator.LengthBetween(1, 255)},
						},
						"priority": schema.Int64Attribute{
							MarkdownDescription: "The priority of an `MX` record.",
							Optional:            true,
							Validators:          []validator.Int64{int64validator.Between(0, 65535)},
						},
					},
				},
			},
			"forward": schema.SingleNestedAttribute{
				MarkdownDescription: "Sends the visitors of the name to another address.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"url": schema.StringAttribute{
						MarkdownDescription: "The address to send visitors to.",
						Required:            true,
					},
					"permanent": schema.BoolAttribute{
						MarkdownDescription: "`true` (the default) for a permanent redirect, `false` for a temporary one.",
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(true),
					},
				},
			},
			"replace_existing": schema.BoolAttribute{
				MarkdownDescription: "Creating this resource stops with an error when the name already has other DNS records, so that none is lost by accident. Set to `true` to replace them. The default is `false`.",
				Optional:            true,
			},
		},
	}
}

func (r *dnsResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.AtLeastOneOf(path.MatchRoot("records"), path.MatchRoot("forward")),
	}
}

func (r *dnsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *dnsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dnsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain := plan.Domain.ValueString()
	if !plan.ReplaceExisting.ValueBool() {
		now, err := r.client.DNS(ctx, domain)
		if err != nil {
			explain(&resp.Diagnostics, "read the DNS of "+domain, err)

			return
		}
		if now.Active && !sameDNS(domain, plan, now) {
			resp.Diagnostics.AddAttributeError(path.Root("domain"), "This name already has other DNS records",
				fmt.Sprintf("%s has %d records that this configuration would remove. Import them first (tofu import), or set replace_existing = true.", domain, len(now.Records)))

			return
		}
	}
	if _, err := r.client.SetDNS(ctx, domain, plan.set()); err != nil {
		explain(&resp.Diagnostics, "set the DNS of "+domain, err)

		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dnsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dnsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain := state.Domain.ValueString()
	now, err := r.client.DNS(ctx, domain)
	if api.Code(err) == "domain_not_found" || (err == nil && !now.Active) {
		// The name left the account, or uses nameservers now.
		resp.State.RemoveResource(ctx)

		return
	}
	if err != nil {
		explain(&resp.Diagnostics, "read the DNS of "+domain, err)

		return
	}
	// The API writes values in one form (lower case, no final dot). The same set in another form is not a change.
	if !sameDNS(domain, state, now) {
		state.Records, state.Forward = nil, nil
		for _, record := range now.Records {
			row := recordModel{
				Type:  types.StringValue(record.Type),
				Host:  types.StringValue(record.Host),
				Value: types.StringValue(record.Value),
			}
			if record.Priority != nil {
				row.Priority = types.Int64Value(int64(*record.Priority))
			}
			state.Records = append(state.Records, row)
		}
		if now.Forward != nil {
			state.Forward = &forwardModel{URL: types.StringValue(now.Forward.URL), Permanent: types.BoolValue(now.Forward.Permanent)}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dnsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan dnsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain := plan.Domain.ValueString()
	if _, err := r.client.SetDNS(ctx, domain, plan.set()); err != nil {
		explain(&resp.Diagnostics, "change the DNS of "+domain, err)

		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dnsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var domain types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("domain"), &domain)...)
	resp.Diagnostics.AddWarning("The DNS records stay in place",
		"A name always points somewhere, so "+domain.ValueString()+" keeps its last records. Point it somewhere else with another arabyhost_dns or arabyhost_nameservers.")
}

func (r *dnsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}

// set is what the API is sent.
func (m dnsModel) set() api.DNS {
	set := api.DNS{Records: make([]api.Record, 0, len(m.Records))}
	for _, row := range m.Records {
		record := api.Record{Type: row.Type.ValueString(), Host: row.Host.ValueString(), Value: row.Value.ValueString()}
		if !row.Priority.IsNull() {
			priority := int(row.Priority.ValueInt64())
			record.Priority = &priority
		}
		set.Records = append(set.Records, record)
	}
	if m.Forward != nil {
		set.Forward = &api.Forward{URL: m.Forward.URL.ValueString(), Permanent: m.Forward.Permanent.ValueBool()}
	}

	return set
}

// sameDNS says whether a model and the API's answer are the same set, whatever their order and spelling.
func sameDNS(domain string, model dnsModel, now *api.DNSState) bool {
	mine := model.set()
	if (mine.Forward == nil) != (now.Forward == nil) || (mine.Forward != nil && *mine.Forward != *now.Forward) {
		return false
	}
	left := map[string]int{}
	for _, record := range mine.Records {
		left[canonical(domain, record)]++
	}
	for _, record := range now.Records {
		left[canonical(domain, record)]--
	}
	for _, count := range left {
		if count != 0 {
			return false
		}
	}

	return true
}

// canonical writes a record the way the API keeps it.
func canonical(domain string, record api.Record) string {
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(record.Host)), ".")
	if host == domain {
		host = "@"
	}
	host = strings.TrimSuffix(host, "."+domain)
	value := strings.TrimSpace(record.Value)
	if record.Type == "CNAME" || record.Type == "MX" {
		value = strings.TrimSuffix(strings.ToLower(value), ".")
	}
	priority := ""
	if record.Priority != nil {
		priority = fmt.Sprint(*record.Priority)
	}

	return strings.Join([]string{record.Type, host, value, priority}, "\n")
}

// recordValidator refuses while planning what the API would refuse while applying.
type recordValidator struct{}

func (recordValidator) Description(context.Context) string {
	return "an MX record needs a priority, and a CNAME cannot be on the name itself"
}

func (v recordValidator) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (recordValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	attributes := req.ConfigValue.Attributes()
	kind, _ := attributes["type"].(types.String)
	host, _ := attributes["host"].(types.String)
	priority, _ := attributes["priority"].(types.Int64)
	if kind.IsNull() || kind.IsUnknown() {
		return
	}
	switch isMX := kind.ValueString() == "MX"; {
	case isMX && priority.IsNull():
		resp.Diagnostics.AddAttributeError(req.Path, "An MX record needs a priority", "Add priority, such as priority = 10.")
	case !isMX && !priority.IsNull() && !priority.IsUnknown():
		resp.Diagnostics.AddAttributeError(req.Path, "Only MX records have a priority", "Remove priority from this "+kind.ValueString()+" record.")
	}
	if kind.ValueString() == "CNAME" && host.ValueString() == "@" {
		resp.Diagnostics.AddAttributeError(req.Path, "A CNAME cannot be on the name itself", "Use an A record for the host \"@\", or a forward.")
	}
}
