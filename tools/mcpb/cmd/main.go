package main

import (
	"flag"
	"fmt"
	"os"

	"tools/mcpb"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "pack":
		err = pack(os.Args[2:])
	case "validate":
		err = validate(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func pack(args []string) error {
	flags := flag.NewFlagSet("pack", flag.ContinueOnError)
	artifacts := flags.String("artifacts", "dist/artifacts.json", "path to GoReleaser artifacts.json")
	output := flags.String("output", "release/mcpb", "MCPB output directory")
	serverJSON := flags.String("server-json", "release/server.json", "generated Registry server.json path")
	version := flags.String("version", "", "release semantic version")
	tag := flags.String("tag", "", "GitHub release tag (defaults to v<version>)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	return mcpb.Package(mcpb.Options{
		ArtifactsPath: *artifacts,
		OutputDir:     *output,
		ServerJSON:    *serverJSON,
		Version:       *version,
		Tag:           *tag,
	})
}

func validate(args []string) error {
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	bundles := flags.String("bundles", "release/mcpb", "MCPB directory")
	serverJSON := flags.String("server-json", "release/server.json", "Registry server.json path")
	if err := flags.Parse(args); err != nil {
		return err
	}
	return mcpb.Validate(*bundles, *serverJSON)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: mcpb <pack|validate> [flags]")
}
