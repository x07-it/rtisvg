# Security Policy

## Supported versions

Security fixes are applied to the latest tagged release and the default branch.

## SQL trust boundary

`rtisvg` executes the query supplied in `Request.Query`. It does not parse the
query into an AST and does not claim to make arbitrary SQL safe.

Applications must follow these rules:

1. SQL is authored and reviewed by the application developer.
2. Values originating from users are supplied through SQL placeholders and
   `Request.Args`.
3. Raw SQL from Telegram, HTTP, a form, a file, or CLI input is never passed to
   `rtisvg`.
4. Database permissions remain the primary security boundary.

For SQLite, `rtisvg` enables `PRAGMA query_only = ON` on a dedicated
`database/sql.Conn` by default and restores the previous value after the query.
This is defense in depth, not a general SQL sandbox.

## SVG trust boundary

The SVG template is trusted application code. Values returned by SQL and values
inside `Request.Data` are untrusted.

Templates are rendered with Go's context-aware `html/template`. The completed
SVG is then parsed and rejects:

- `script`, `foreignObject`, `iframe`, `object`, `embed`, audio, and video;
- attributes beginning with `on`;
- XML directives and doctypes;
- non-fragment `href`/`src` references;
- external CSS `url(...)` references and `@import`.

Do not disable or bypass these checks when rendering data from untrusted sources.

## Reporting a vulnerability

Do not open a public issue for an unpatched vulnerability. Contact the
maintainer through the private security-reporting channel configured for the
repository. Include a minimal reproduction, affected version, and expected
impact.
