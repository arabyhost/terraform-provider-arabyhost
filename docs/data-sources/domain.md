---
page_title: "arabyhost_domain Data Source - arabyhost"
description: |-
  One name of your account: its status, dates and nameservers.
---

# arabyhost_domain (Data Source)

One name of your account: its status, dates and nameservers.

## Example

```terraform
data "arabyhost_domain" "shop" {
  domain = "example.com"
}

output "expires" {
  value = data.arabyhost_domain.shop.expires_at
}
```

## Schema

### Required

- `domain` (String) The name, such as `example.com`.

### Read-Only

- `status` (String) `registering`, `active`, `transfer_pending`, `expired` or `gone`.
- `registered_at` (String) The day it was registered.
- `expires_at` (String) The day it expires, such as `2027-12-10`.
- `nameservers` (List of String) Its nameservers.
- `locked` (Boolean) Whether it is locked against transfer.
- `privacy` (Boolean) Whether WHOIS privacy is on.
