# ArabyHost provider for OpenTofu and Terraform

[![Tests](https://github.com/arabyhost/terraform-provider-arabyhost/actions/workflows/tests.yml/badge.svg)](https://github.com/arabyhost/terraform-provider-arabyhost/actions/workflows/tests.yml)

Keep the DNS records, forwards and nameservers of your domain names in code. This is the official provider for [ArabyHost domain resellers](https://arabyhost.com/en/domain-reseller/).

```terraform
terraform {
  required_providers {
    arabyhost = {
      source  = "arabyhost/arabyhost"
      version = "~> 0.1"
    }
  }
}

provider "arabyhost" {} # reads ARABYHOST_DOMAIN_KEY

resource "arabyhost_dns" "shop" {
  domain = "example.com"

  records = [
    { type = "A", host = "@", value = "192.0.2.10" },
    { type = "CNAME", host = "www", value = "example.com" },
    { type = "MX", host = "@", value = "mail.example.com", priority = 10 },
  ]
}
```

| | |
|---|---|
| [`arabyhost_dns`](docs/resources/dns.md) | The records and the forward of a name |
| [`arabyhost_nameservers`](docs/resources/nameservers.md) | The nameservers of a name |
| [`arabyhost_availability`](docs/data-sources/availability.md) | Can these names be registered, and at what price? |
| [`arabyhost_domain`](docs/data-sources/domain.md) | Status, dates and nameservers of a name |
| [`arabyhost_prices`](docs/data-sources/prices.md) | Your price list |

- **It never spends money.** No resource registers, renews or transfers a name, so no `apply` can buy one.
- **It does not drop records it did not create.** A name that already has other records stops the first `apply` until you import them or say `replace_existing = true`.

## Get a key

1. Ask for reseller access on [arabyhost.com/en/domain-reseller](https://arabyhost.com/en/domain-reseller/). Requests are reviewed within one working day.
2. Create a key on the **Domain API** page of your panel. It starts with `ahdp_` and is shown once.
3. Hold the key there to the IP address that runs OpenTofu or Terraform, and keep it in `ARABYHOST_DOMAIN_KEY`.

## Development

```bash
TF_ACC=1 go test ./...   # needs tofu or terraform in the path; no account and no connection
scripts/build.sh 0.1.0 dist
```

Releases are signed on our own machine. GitHub builds the files again from the tag and publishes them only when their checksums match the signed ones in [`release/`](release/).

## Also

[Go client](https://github.com/arabyhost/domain-reseller-go), [PHP and Laravel package](https://github.com/arabyhost/domain-reseller-php), [WHMCS registrar module](https://github.com/arabyhost/whmcs-domain-registrar), [FOSSBilling registrar module](https://github.com/arabyhost/fossbilling-domain-registrar), [API documentation](https://arabyhost.com/en/domain-reseller/docs/).

Questions: [support@arabyhost.com](mailto:support@arabyhost.com). MIT license.
