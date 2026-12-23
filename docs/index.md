---
page_title: "ArabyHost Provider"
description: |-
  Manage where the domain names of your ArabyHost reseller account point: DNS records, forwards and nameservers.
---

# ArabyHost Provider

[ArabyHost](https://arabyhost.com/en/) sells hosting and domain names in Egypt and the Arab world. This provider is for its [domain resellers](https://arabyhost.com/en/domain-reseller/): keep the DNS records, forwards and nameservers of your customers' names in code, and read prices and availability.

The provider never spends money. Registering, renewing and transferring names stay in your panel, in your billing system or in the [API](https://arabyhost.com/en/domain-reseller/docs/).

## Example

```terraform
terraform {
  required_providers {
    arabyhost = {
      source  = "arabyhost/arabyhost"
      version = "~> 0.1"
    }
  }
}

# The key is read from the ARABYHOST_DOMAIN_KEY environment variable.
provider "arabyhost" {}

resource "arabyhost_dns" "shop" {
  domain = "example.com"

  records = [
    { type = "A", host = "@", value = "192.0.2.10" },
    { type = "CNAME", host = "www", value = "example.com" },
    { type = "MX", host = "@", value = "mail.example.com", priority = 10 },
    { type = "TXT", host = "@", value = "v=spf1 mx -all" },
  ]
}
```

## Getting a key

1. Ask for reseller access on [arabyhost.com/en/domain-reseller](https://arabyhost.com/en/domain-reseller/).
2. Create a key on the **Domain API** page of your panel. It starts with `ahdp_` and is shown once.
3. Hold the key there to the IP address that runs OpenTofu or Terraform.

Keep the key in `ARABYHOST_DOMAIN_KEY`, not in your configuration files.

## Schema

### Optional

- `api_key` (String, Sensitive) Your Domain API key. It starts with `ahdp_`. When not set, it is read from `ARABYHOST_DOMAIN_KEY`.
