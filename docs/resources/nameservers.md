---
page_title: "arabyhost_nameservers Resource - arabyhost"
description: |-
  The nameservers of one name.
---

# arabyhost_nameservers (Resource)

The nameservers of one name. While a name uses nameservers, its [`arabyhost_dns`](dns.md) records do not answer, so use one of the two for each name.

Destroying this resource leaves the last nameservers in place, because a name always points somewhere.

## Example

```terraform
resource "arabyhost_nameservers" "shop" {
  domain      = "example.com"
  nameservers = ["ns1.example.net", "ns2.example.net"]
}
```

A zone at another DNS provider fits in directly:

```terraform
resource "arabyhost_nameservers" "shop" {
  domain      = "example.com"
  nameservers = cloudflare_zone.shop.name_servers
}
```

## Schema

### Required

- `domain` (String) The name, such as `example.com`. Changing it makes a new resource.
- `nameservers` (Set of String) From 2 to 13 nameservers.

## Import

```shell
tofu import arabyhost_nameservers.shop example.com
```
