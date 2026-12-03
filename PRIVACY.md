# E2Engine MCP Privacy

E2Engine MCP works with E2Engine data stored in the current OS user profile. It
does not send MCP prompts, tool arguments, or E2Engine project data as
telemetry.

MCP tool results can contain E2Engine resource data. Environment and test
results mask header, metadata, and query values, and remove URL credentials and
fragments. Names, descriptions, request bodies, and other resource content
remain visible to the MCP client.

Telemetry is enabled by default. It records operational metadata such as the
operation and outcome, duration, error category and code, operating system,
architecture, product version, and random event and session identifiers. It
does not include raw error messages, stack traces, file paths, project
identifiers, MCP prompts, tool arguments, or arbitrary diagnostic payloads.

Set `E2ENGINE_TELEMETRY_DISABLED=1` (or `true`) in the MCP server environment to
disable telemetry before the server starts. When disabled, E2Engine MCP does
not register a telemetry installation, read telemetry credentials, collect
events, or make telemetry network requests. Existing telemetry credentials are
not deleted.

Report privacy questions or suspected data-handling defects through the
[E2Engine MCP issue tracker](https://github.com/e2engine/mcp/issues).
