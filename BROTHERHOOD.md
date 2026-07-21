# The Brotherhood of RTISVG

> Peace through Power.  
> Tables through SVG.

Welcome, Initiate.

You have entered the Brotherhood of **Report Table Image (SVG)** — a small,
pure-Go module created to transform SQLite query results into human-readable
SVG and PNG reports.

## Doctrine

The Brotherhood follows several immutable principles:

1. **One module, one purpose.**
   RTISVG renders tabular query results. It does not become an ORM, web
   framework, Telegram bot or database migration system.

2. **Pure Go.**
   No Chromium, ImageMagick, external binaries or CGO shall be required.

3. **The developer controls the query.**
   SQL statements are trusted application code. User-controlled values must be
   passed through query arguments.

4. **Templates remain sovereign.**
   RTISVG provides data and coordinates. The SVG template controls appearance.

5. **Public APIs change cautiously.**
   Internal implementations may evolve. Exported interfaces require discipline.

6. **No unnecessary complexity.**
   Every abstraction must prove its loyalty to the Brotherhood.

## Ranks

### Initiate

Uses RTISVG in an application.

```go
result, err := rtisvg.Render(ctx, db, request)
```

### Engineer

Creates templates, formatters and integrations.

### Commander

Contributes tests, fixes or documentation.

### Inner Circle

Maintains compatibility, reviews API changes and prevents the module from
becoming a 400-file enterprise platform.

## Contribution Protocol

Before submitting changes:

```bash
go fmt ./...
go vet ./...
go test ./...
```

A contribution should:

* solve a concrete problem;
* preserve the lightweight architecture;
* include tests for changed behaviour;
* avoid breaking the public API unnecessarily;
* avoid adding dependencies without strong justification.

For actual contribution instructions, see
[`CONTRIBUTING.md`](./CONTRIBUTING.md).

## Forbidden Technologies

The following require approval from the Inner Circle:

* embedded Chromium;
* Electron;
* JavaScript execution inside SVG;
* arbitrary remote resources;
* reflection-based dependency injection containers;
* Kubernetes manifests for a Go library;
* seventeen YAML files to render one table.

## Release Ritual

```bash
git tag v0.x.y
git push origin v0.x.y
```

Then the Commander declares:

> Finally!

## Attribution

**Report Table Image (SVG)**
Made with ❤️ by [Xenon007](https://github.com/Xenon007) for
[X07.IT](https://x07.it).

Project repository:

* [https://github.com/x07-it/rtisvg](https://github.com/x07-it/rtisvg)
* [https://x07.it/rtisvg](https://x07.it/rtisvg)

## Final Declaration

> He who controls the SVG controls the table.  
> He who controls the table controls the report.  
> Kane lives.
