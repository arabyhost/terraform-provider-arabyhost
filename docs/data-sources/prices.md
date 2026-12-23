---
page_title: "arabyhost_prices Data Source - arabyhost"
description: |-
  Your price for each extension, per year.
---

# arabyhost_prices (Data Source)

Your price for each extension, per year.

## Example

```terraform
data "arabyhost_prices" "mine" {
  tlds = ["com", "net", "org"]
}

output "com_renewal" {
  value = "${data.arabyhost_prices.mine.prices.com.renew} ${data.arabyhost_prices.mine.currency}"
}
```

## Schema

### Optional

- `tlds` (List of String) The extensions to return, such as `["com", "net"]`. All of them when not set.

### Read-Only

- `currency` (String) `EGP` or `USD`.
- `prices` (Attributes Map) The prices, by extension:
  - `register` (String) The price of the first year.
  - `renew` (String) The price of a renewal year.
  - `transfer` (String) The price of a transfer in, with one more year.
