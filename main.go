// Command terraform-provider-arabyhost manages where your ArabyHost domain names point, from OpenTofu or Terraform.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/arabyhost/terraform-provider-arabyhost/internal/provider"
)

// version is set when a release is built.
var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "run with support for debuggers")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version, nil), providerserver.ServeOpts{
		Address: "registry.opentofu.org/arabyhost/arabyhost",
		Debug:   *debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
