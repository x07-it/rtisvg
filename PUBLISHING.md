# Publishing the first release

The module path is fixed as:

```text
github.com/x07-it/rtisvg
```

Create an empty public repository named `rtisvg` in the `x07-it` organization,
then run from the extracted archive directory:

```bash
git init
git add .
git commit -m "Initial release: rtisvg v0.7.22"
git branch -M main
git remote add origin https://github.com/x07-it/rtisvg.git
git push -u origin main
```

After GitHub Actions passes, create the first semantic-version tag:

```bash
git tag -a v0.7.22 -m "Report Table Image (SVG) v0.7.22"
git push origin v0.7.22
```

Then verify the public package:

```bash
go list -m github.com/x07-it/rtisvg@v0.7.22
go get github.com/x07-it/rtisvg@v0.7.22
```

A release can also be created from the `v0.7.22` tag in the GitHub interface.
The repository includes `CITATION.cff`, so GitHub can expose citation metadata.
