# Go Common Libraries

A collection of reusable string utilities for Go, complementing the standard library's [`strings`](https://pkg.go.dev/strings) and [`strconv`](https://pkg.go.dev/strconv) packages.

## Installation

```sh
go get github.com/nguiland/go-libs-commons
```

## Usage

Import the `stringutils` package:

```go
import "github.com/nguiland/go-libs-commons/stringutils"
```

## Development

Run the checks:

```sh
make check
```

Format the Go source files:

```sh
make fmt
```

## Continuous Integration

GitHub Actions runs the checks on pull requests and pushes to the repository's default branch.

The workflow uses the Go version specified in `go.mod`.

## Releases

Releases are managed using [Release Please](https://github.com/googleapis/release-please).

Commit messages follow the [Conventional Commits](https://www.conventionalcommits.org/) specification. Release Please uses commit history to determine version updates and maintain the changelog.

It creates or updates a release pull request against the repository's default branch. Merging that pull request triggers the release process, including the creation of a Git tag and GitHub release.
