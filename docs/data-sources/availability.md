---
page_title: "arabyhost_availability Data Source - arabyhost"
description: |-
  Checks whether names can be registered, and at what price.
---

# arabyhost_availability (Data Source)

Checks whether names can be registered, and at what price. It buys nothing.

## Example

```terraform
data "arabyhost_availability" "ideas" {
  domains = ["my-new-shop.com", "my-new-shop.net"]
}

output "free_names" {
  value = [for r in data.arabyhost_availability.ideas.results : r.domain if r.available]
}
```

## Schema

### Required

- `domains` (List of String) From 1 to 50 names.

### Read-Only

- `results` (Attributes List) One result for each name:
  - `domain` (String) The name.
  - `available` (Boolean) Whether it can be registered now.
  - `premium` (Boolean) Whether the registry sells it at a special price.
  - `reason` (String) Why it cannot be registered: `not_available`, `premium`, `taken`, `tld_unsupported` or `try_again`.
  - `register` (String) The price of the first year.
  - `renew` (String) The price of a renewal year.
  - `currency` (String) `EGP` or `USD`.
