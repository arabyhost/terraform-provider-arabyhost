---
page_title: "arabyhost_dns Resource - arabyhost"
description: |-
  The DNS records and the forward of one name.
---

# arabyhost_dns (Resource)

The DNS records and the forward of one name. This resource holds the whole set: a record that is not listed here is removed.

When the name already has other records, creating this resource stops with an error, so that no mail or verification record is lost by accident. Import the records first, or set `replace_existing = true`.

Destroying this resource leaves the last records in place, because a name always points somewhere.

## Example

```terraform
resource "arabyhost_dns" "shop" {
  domain = "example.com"

  records = [
    { type = "A", host = "@", value = "192.0.2.10" },
    { type = "A", host = "blog", value = "192.0.2.20" },
    { type = "CNAME", host = "www", value = "example.com" },
    { type = "MX", host = "@", value = "mail.example.com", priority = 10 },
  ]
}

# Send the visitors of a second name to the first one.
resource "arabyhost_dns" "old_name" {
  domain  = "example.net"
  forward = { url = "https://example.com/" }
}
```

## Schema

### Required

- `domain` (String) The name, such as `example.com`. Changing it makes a new resource.

### Optional

At least one of `records` and `forward` is needed.

- `records` (Attributes Set) The DNS records, up to 20 on the name itself and 100 below it. (see [below](#nested-schema-for-records))
- `forward` (Attributes) Sends the visitors of the name to another address. (see [below](#nested-schema-for-forward))
- `replace_existing` (Boolean) Set to `true` to replace other records the name already has. The default is `false`.

### Nested Schema for `records`

- `type` (String, Required) `A`, `AAAA`, `CNAME`, `MX` or `TXT`.
- `host` (String, Required) The part before the name, such as `www`. `@` is the name itself.
- `value` (String, Required) The address, host name or text of the record.
- `priority` (Number) The priority of an `MX` record. Needed for `MX`, refused for the others.

### Nested Schema for `forward`

- `url` (String, Required) The address to send visitors to.
- `permanent` (Boolean) `true` (the default) for a permanent redirect, `false` for a temporary one.

## Import

```shell
tofu import arabyhost_dns.shop example.com
```
