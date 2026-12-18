package main

import (
	"context"
	"flag"
	"log"

	"github.com/IPA-CyberLab/IPA-RS-HeteroCloud-Terraform-Provider/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "enable provider debugging")
	flag.Parse()

	err := providerserver.Serve(
		context.Background(),
		provider.New(version),
		providerserver.ServeOpts{
			Address: "registry.terraform.io/ipa-cyberlab/heterocloud",
			Debug:   debug,
		},
	)
	if err != nil {
		log.Fatal(err.Error())
	}
}
