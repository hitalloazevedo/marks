# AGENTS.md

Instructions for AI coding agents working in this repository.

## Commit messages: Conventional Commits

Every commit message and every pull request title must follow [Conventional Commits](https://www.conventionalcommits.org). Releases are automatic: [release-please](https://github.com/googleapis/release-please) reads these messages to choose the next [semantic version](https://semver.org) and to write the changelog. A message that doesn't follow the format is left out of both.

```
<type>[optional scope][!]: <description>

[optional body]

[optional footer, e.g. BREAKING CHANGE: ...]
```

| Type | Use for | Version bump |
| --- | --- | --- |
| `feat` | a new feature or user-visible behavior | minor (1.2.1 → 1.3.0) |
| `fix` | a bug fix | patch (1.2.1 → 1.2.2) |
| `perf` | a performance improvement | patch |
| `docs` | README and other documentation only | none |
| `refactor` | code change with no change in behavior | none |
| `test` | adding or changing tests only | none |
| `build` | build scripts, npm packaging, dependencies | none |
| `ci` | GitHub Actions workflows | none |
| `chore` | anything else that doesn't touch the shipped tool | none |

A breaking change, such as a removed or renamed flag or a change in default behavior, is marked with `!` after the type (`feat!: ...`) or with a `BREAKING CHANGE:` footer. It bumps the major version (1.2.1 → 2.0.0).

Rules:

- Lowercase type, then a colon and a space. Write the description in the imperative ("add", not "added"), lowercase, with no period at the end, in at most 72 characters.
- The scope is optional and names the area changed: `feat(watch): ...`, `fix(render): ...`, `build(npm): ...`.
- Choose the type by what users of `marks` will notice. Only `feat`, `fix` and `perf` create a release, so don't label a user-visible change `chore` or `refactor`, and don't label internal work `feat` or `fix` to force a release.
- One logical change per commit. If a change needs two types, split it into two commits.
- Pull requests are squash-merged, so the PR title becomes the commit on `main`. Give the PR title the same format.

Examples:

```
feat: add KaTeX math rendering
fix(watch): keep scroll position when the file is replaced
docs: explain live reload in the README
ci: run tests on pull requests
feat!: rename --watch to --live

BREAKING CHANGE: the --watch flag is now --live.
```

## Releases

Don't choose versions or make releases by hand:

- Don't create or push `v*` tags.
- Don't edit `CHANGELOG.md`, `.release-please-manifest.json` or version numbers.
- Don't change the `version` in `npm/marks/package.json`. It stays `0.0.0`; `npm/build.mjs` sets the real version at release time.

release-please opens a release PR, and merging that PR tags the version, creates the GitHub release and publishes to npm.

## Checks

Run `go test ./...` before committing.
