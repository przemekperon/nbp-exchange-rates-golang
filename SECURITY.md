# Security Policy

## Reporting a vulnerability

If you discover a security issue in this SDK, please report it via GitHub Security Advisories (Private Vulnerability Reporting) on the repository, or email the maintainer directly. Do not open a public issue for security problems.

## Scope

This policy covers the SDK code in this repository — request construction, error handling, retry/timeout logic, and HTTP-client usage.

Out of scope:
- The NBP service itself (report to NBP if you find issues there).
- Third-party Go modules (this SDK has none).

## Supported versions

The latest release of the current major version (currently `1.x`) receives security fixes. Older major versions are not supported. Please upgrade to the latest release before reporting an issue.

## Operational notes

- The NBP Web API is public; this SDK never sends credentials and requires no API keys.
- `NewClient` accepts no secret arguments.
- The SDK does not log request/response bodies; if you wrap the HTTP client to log traffic, be aware that NBP returns no sensitive data.
- Custom transports passed via `WithHTTPClient` should be reviewed for proxy and TLS configuration.
