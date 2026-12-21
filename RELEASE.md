# Releasing Imazeo for Go

The public module path is `github.com/Imazeohq/imazeo-go`. Git tags determine Go versions. Choose a new SemVer for each release and preserve published tags.

## Verify the module

GitHub Actions verifies the module on pull requests and pushes to `main`. To repeat those checks locally, run these commands from the repository root with Go and Python 3. Use `python3` where that is the interpreter name.

```sh
gofmt -l .
python scripts/check-release.py
go vet ./...
go test ./...
go build ./...
python scripts/check-examples.py
```

Formatting should produce no filenames. Run `go test -race ./...` on a supported host with cgo and a C compiler. CI checks Go 1.22 and stable Go. Tests simulate requests and compile the sample programs without project credentials. Execute the examples separately only with an authorized project.

## Create an approved release

Confirm that **SDK verification** passed for the commit on `main` before tagging. Start on a clean, up-to-date `main` branch with an upstream configured. Authenticate for Git push and GitHub Releases. Local releases require Git, Node.js, npm and Python 3. Go runs in GitHub Actions.

```powershell
npm ci
$env:RELEASE_MODE = "true"
npm run release
```

The release script checks the branch and validates the release metadata. Select the new version and review the prompts. The bump hook synchronizes `package.json`, `version.go` and `openapi/contract-meta.json`, then validates the metadata again. Confirm the release commit, tag and push only after reviewing them.

## Verify publication

A pushed version tag makes the module available from Git. The **Publish Go module** workflow verifies the tag and requests the version from the public Go proxy. A manual run on a branch skips the indexing step. Check the [GitHub release](https://github.com/Imazeohq/imazeo-go/releases) and [Go version history](https://pkg.go.dev/github.com/Imazeohq/imazeo-go?tab=versions), then update the [changelog](CHANGELOG.md).
