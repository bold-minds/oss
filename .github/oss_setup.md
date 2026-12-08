# Repository security settings

The GitHub settings each bold-minds library repository should have,
and how to check them. This covers repository settings only; creating
a library from the template is covered in the
[README](../README.md#create-a-library-from-it).

Most of these are set by one command, run by a repository admin:

```bash
./scripts/github-oss-setup.sh            # repo of the current clone
./scripts/github-oss-setup.sh owner/repo
GIST_TOKEN_FILE=path/to/file ./scripts/github-oss-setup.sh   # plus the coverage badge
```

## Set by the script

| Setting | Where to check it |
|---------|-------------------|
| Visibility: public (several features below are free only for public repositories) | Settings > General > Danger Zone |
| Dependabot alerts | Settings, security section |
| Dependabot security updates | Settings, security section |
| Private vulnerability reporting (the channel `SECURITY.md` points to) | Settings, security section |
| Secret scanning and push protection | Settings, security section |
| Branch protection on `main`: pull request with one approving review, stale approvals dismissed, code-owner review, the `ci / ci-ok` check passing on an up-to-date branch, conversations resolved, no force pushes or deletion | Settings > Branches |
| Allowed actions: if set to "selected", GitHub-owned and verified actions on, and `golangci/*` and `schneegans/dynamic-badges-action@*` added to the patterns (existing patterns kept). If set to "all", unchanged. | Settings > Actions > General > Actions permissions |
| Issues and Discussions on, Wiki off | Settings > General > Features |
| Delete head branches after merge | Settings > General > Pull Requests |
| With `GIST_TOKEN_FILE` only: a public gist holding `coverage.json`, and the `GIST_TOKEN` repository secret | Settings > Secrets and variables > Actions |

Admins are not bound by branch protection (`enforce_admins` is off), so
a repository with one maintainer can still merge its own pull requests.

Dependency graph and Dependabot version updates need no setting: the
graph is always on for public repositories, and version updates come
from `.github/dependabot.yml`.

### The required check

`.github/workflows/test.yaml` calls the shared workflow from a job named
`ci`, so GitHub names each check `ci / <job>`. The one to require is
**`ci / ci-ok`**, which passes only when lint, every test leg and
govulncheck passed. A repository still on the old copied workflow
reports a plain `ci-ok`; switch its branch protection to `ci / ci-ok`
in the same change that replaces the workflow, or pull requests wait
for a check that never comes.

### Allowed actions

A repository whose Actions permissions are "Allow bold-minds, and select
non-bold-minds, actions and reusable workflows" runs only the actions on
that list. The shared CI uses GitHub-owned actions (`actions/*`,
`github/codeql-action/*`), `golangci/golangci-lint-action` and
`schneegans/dynamic-badges-action`; without the last two on the list,
the lint job or the badge update fails with "not allowed". The
reusable workflows themselves are in bold-minds/oss, which the setting
always allows. A setting other than "all" or "selected" is reported as a
failed step and left for you to change.

### Coverage badge

The badge is a shields.io endpoint badge reading `coverage.json` from a
public gist. CI writes that file on every push to `main` with the
`GIST_TOKEN` secret.

Create a token that can only write gists (a classic personal access
token with only the `gist` scope), put it in a file as
`GIST_TOKEN=<token>`, and run:

```bash
GIST_TOKEN_FILE=path/to/file ./scripts/github-oss-setup.sh
```

The script creates the gist under the token's account (or finds the one
it made before for this repository), sets the secret, and prints the
`coverage-gist-id` value for `.github/workflows/test.yaml` and the
README badge line. The token is never printed and never written to
another file. Keep the file outside the repository.

## Set by hand

1. **CodeQL default setup stays off.** Settings, security section,
   Code scanning. `.github/workflows/codeql.yml` calls the CodeQL
   "advanced setup"; with default setup also on, its upload fails.
2. **Workflow permissions: read-only.** Settings > Actions > General >
   Workflow permissions: "Read repository contents and packages
   permissions", and leave "Allow GitHub Actions to create and approve
   pull requests" off. The workflows declare the permissions they need.
3. **Code owners.** `.github/CODEOWNERS` must name a user or a team
   (`@org/team`) with write access to the repository. An organization
   name alone is not a valid owner; GitHub ignores the line, and the
   code-owner review rule then requires nobody.

## Check that it works

- `gh api repos/OWNER/REPO/codeowners/errors` returns `"errors":[]`.
- Open a pull request: the `tests` and `codeql` workflows run, and the
  merge button waits for `ci / ci-ok` and a review.
- `gh api repos/OWNER/REPO/actions/permissions` shows
  `"allowed_actions":"all"`, or `"selected"` with
  `gh api repos/OWNER/REPO/actions/permissions/selected-actions` listing
  both patterns.
- Security > Code scanning shows a CodeQL analysis after the first push
  to `main`.
- Security > Advisories has a "Report a vulnerability" button.
