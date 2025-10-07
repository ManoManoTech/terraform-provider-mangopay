package main

import (
	"context"
	"flag"
	"log"

	"terraform-provider-mangopay/internal/provider"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var (
	// these will be set by the goreleaser configuration
	// to appropriate values for the compiled binary.
	version string = "dev"

	// goreleaser can pass other information to the main package, such as the specific commit
	// https://goreleaser.com/cookbooks/using-main.version/
)

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/manomano/mangopay",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), provider.New(version, nil), opts)

	if err != nil {
		log.Fatal(err.Error())
	}
}
