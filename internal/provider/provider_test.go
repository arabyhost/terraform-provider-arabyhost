package provider

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const (
	head = `
provider "arabyhost" {
  api_key = "ahdp_test"
}
`
	oneRecord = head + `
resource "arabyhost_dns" "site" {
  domain  = "example.com"
  records = [{ type = "A", host = "@", value = "192.0.2.10" }]
}
`
	fullSet = head + `
resource "arabyhost_dns" "site" {
  domain = "example.com"
  records = [
    { type = "A", host = "@", value = "192.0.2.10" },
    { type = "CNAME", host = "WWW", value = "Example.com." },
    { type = "MX", host = "@", value = "mail.example.com", priority = 10 },
    { type = "TXT", host = "@", value = "v=spf1 mx -all" },
  ]
}
`
	onlyForward = head + `
resource "arabyhost_dns" "site" {
  domain  = "example.com"
  forward = { url = "https://example.org/" }
}
`
	nameservers = head + `
resource "arabyhost_nameservers" "site" {
  domain      = "example.com"
  nameservers = ["ns1.example.net", "ns2.example.net"]
}
`
)

func TestDNS(t *testing.T) {
	fake := &fakeAPI{t: t, nameservers: []string{"ns1.example.net", "ns2.example.net"}}
	unchanged := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: fake.factories(),
		Steps: []resource.TestStep{
			{Config: oneRecord, Check: resource.TestCheckResourceAttr("arabyhost_dns.site", "records.#", "1")},
			{ResourceName: "arabyhost_dns.site", ImportState: true, ImportStateId: "example.com", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "domain"},
			{Config: fullSet, Check: resource.TestCheckResourceAttr("arabyhost_dns.site", "records.#", "4")},
			// The API answers "www" and "example.com": the same records, so nothing to change.
			{Config: fullSet, ConfigPlanChecks: unchanged},
			// Someone changed the records in the panel: they are put back.
			{PreConfig: func() { fake.records = fake.records[:1] }, Config: fullSet, Check: func(*terraformState) error { return fake.holds(4) }},
			{Config: onlyForward, Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckNoResourceAttr("arabyhost_dns.site", "records.#"),
				resource.TestCheckResourceAttr("arabyhost_dns.site", "forward.permanent", "true"),
			)},
			// The name was moved to nameservers outside: the records are set again.
			{PreConfig: func() { fake.forward, fake.nameservers = nil, []string{"ns1.example.net"} }, Config: oneRecord, Check: func(*terraformState) error { return fake.holds(1) }},
		},
	})
}

func TestDNSKeepsWhatItDidNotCreate(t *testing.T) {
	fake := &fakeAPI{t: t, records: []map[string]any{{"type": "MX", "host": "@", "value": "mail.example.org", "priority": 10}}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: fake.factories(),
		Steps: []resource.TestStep{
			{Config: oneRecord, ExpectError: regexp.MustCompile(`already\s+has\s+other\s+DNS\s+records`)},
			{Config: oneRecord[:len(oneRecord)-2] + "  replace_existing = true\n}\n", Check: func(*terraformState) error { return fake.holds(1) }},
		},
	})
}

func TestNameservers(t *testing.T) {
	fake := &fakeAPI{t: t, records: []map[string]any{{"type": "A", "host": "@", "value": "192.0.2.10"}}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: fake.factories(),
		Steps: []resource.TestStep{
			{Config: nameservers, Check: resource.TestCheckResourceAttr("arabyhost_nameservers.site", "nameservers.#", "2")},
			{Config: nameservers, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
			{ResourceName: "arabyhost_nameservers.site", ImportState: true, ImportStateId: "example.com", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "domain"},
		},
	})
}

func TestDataSources(t *testing.T) {
	fake := &fakeAPI{t: t, nameservers: []string{"ns1.example.net", "ns2.example.net"}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: fake.factories(),
		Steps: []resource.TestStep{{
			Config: head + `
data "arabyhost_availability" "names" {
  domains = ["new-name.com", "google.com"]
}

data "arabyhost_prices" "list" {
  tlds = ["com", "net"]
}

data "arabyhost_domain" "site" {
  domain = "example.com"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.arabyhost_availability.names", "results.0.available", "true"),
				resource.TestCheckResourceAttr("data.arabyhost_availability.names", "results.0.register", "13.37"),
				resource.TestCheckResourceAttr("data.arabyhost_availability.names", "results.1.reason", "taken"),
				resource.TestCheckNoResourceAttr("data.arabyhost_availability.names", "results.1.register"),
				resource.TestCheckResourceAttr("data.arabyhost_prices.list", "prices.net.renew", "14.90"),
				resource.TestCheckResourceAttr("data.arabyhost_domain.site", "expires_at", "2027-12-10"),
				resource.TestCheckResourceAttr("data.arabyhost_domain.site", "locked", "true"),
				resource.TestCheckNoResourceAttr("data.arabyhost_domain.site", "privacy"),
			),
		}},
	})
	if len(fake.writes) > 0 {
		t.Errorf("reading changed something: %v", fake.writes)
	}
}

func TestRefusedWhilePlanning(t *testing.T) {
	t.Setenv(keyVariable, "")
	record := func(text string) string {
		return head + "resource \"arabyhost_dns\" \"site\" {\n  domain  = \"example.com\"\n  records = [{ " + text + " }]\n}\n"
	}
	for config, message := range map[string]string{
		record(`type = "MX", host = "@", value = "mail.example.com"`):                              "needs a priority",
		record(`type = "A", host = "@", value = "192.0.2.10", priority = 10`):                      "Only MX records have a priority",
		record(`type = "CNAME", host = "@", value = "example.org"`):                                "cannot be on the name itself",
		record(`type = "SRV", host = "@", value = "example.org"`):                                  "value must be one of",
		head + "resource \"arabyhost_dns\" \"site\" {\n  domain = \"example.com\"\n}\n":            "At least one of these attributes must be configured",
		head + "data \"arabyhost_domain\" \"site\" {\n  domain = \"Example.com\"\n}\n":             "must be a domain name in lower case",
		"provider \"arabyhost\" {}\ndata \"arabyhost_prices\" \"all\" {}\n":                        "The API key is missing",
		"provider \"arabyhost\" {\n  api_key = \"abc\"\n}\ndata \"arabyhost_prices\" \"all\" {}\n": "The API key is not valid",
		head + "data \"arabyhost_domain\" \"site\" {\n  domain = \"example.org\"\n}\n":             "domain_not_found",
	} {
		// Long messages are wrapped where the line ends.
		message := regexp.MustCompile(strings.ReplaceAll(message, " ", `\s+`))
		fake := &fakeAPI{t: t}
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: fake.factories(),
			Steps:                    []resource.TestStep{{Config: config, ExpectError: message}},
		})
	}
}
