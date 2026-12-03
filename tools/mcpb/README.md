# MCP Bundle packaging

This package builds the platform-specific MCP Bundles (`.mcpb`) published with
E2Engine MCP releases. `Package` reads GoReleaser's binary inventory and release
version, then creates a bundle for each supported macOS, Linux, and Windows
architecture. Each bundle contains the server executable, a `manifest.json` with
its stdio launch configuration, and the repository's license and notice files.

The package also generates MCP Registry `server.json` metadata with a release URL
and SHA-256 hash for every bundle. `Validate` checks the expected bundle set,
hashes, manifests, and executable entries. The command in `cmd/` exposes `pack`
and `validate` for the release workflow and the `make mcpb` and
`make mcpb-validate` targets. Run `make install-mcpb` from the repository root
to build a platform-specific binary and create the `tools/bin/mcpb` symlink.
This package is not part of the running MCP server.
