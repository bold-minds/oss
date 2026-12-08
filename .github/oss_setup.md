# Repository security settings

The GitHub settings each bold-minds library repository should have,
and how to check them. This covers repository settings only; creating
a library from the template is covered in the
[README](../README.md#create-a-library-from-it).

Most of these are set by one command, run by a repository admin:

```bash
./scripts/github-oss-setup.sh            # repo of the current clone
./scripts/github-oss-setup.sh owner/repo
```

## Set by the script

| Setting | Where to check it |
|---------|-------------------|
| Visibility: public (several features below are free only for public repositories) | Settings > General > Danger Zone |
| Dependabot alerts | Settings, security section |
| Dependabot security updates | Settings, security section |
| Private vulnerability reporting (the channel `SECURITY.md` points to) | Settings, security section |
| Secret scanning and push protection | Settings, security section |
| Branch protection on `main`: pull request with one approving review, stale approvals dismissed, code-owner review, the `ci-ok` check passing on an up-to-date branch, conversations resolved, no force pushes or deletion | Settings > Branches |
| Issues and Discussions on, Wiki off | Settings > General > Features |
| Delete head branches after merge | Settings > General > Pull Requests |

Admins are not bound by branch protection (`enforce_admins` is off), so
a repository with one maintainer can still merge its own pull requests.

Dependency graph and Dependabot version updates need no setting: the
graph is always on for public repositories, and version updates come
from `.github/dependabot.yml`.

## Set by hand

1. **CodeQL default setup stays off.** Settings, security section,
   Code scanning. `.github/workflows/codeql.yml` is the CodeQL
   "advanced setup"; with default setup also on, its upload fails.
2. **Workflow permissions: read-only.** Settings > Actions > General >
   Workflow permissions: "Read repository contents and packages
   permissions", and leave "Allow GitHub Actions to create and approve
   pull requests" off. The workflows declare the permissions they need.
3. **Coverage badge secret.** If `COVERAGE_GIST_ID` is set in
   `.github/workflows/test.yaml`, add a `GIST_TOKEN` repository secret
   holding a token with only the `gist` scope:
   `gh secret set GIST_TOKEN`.
4. **Code owners.** `.github/CODEOWNERS` must name a user or a team
   (`@org/team`) with write access to the repository. An organization
   name alone is not a valid owner; GitHub ignores the line, and the
   code-owner review rule then requires nobody.

## Check that it works

- `gh api repos/OWNER/REPO/codeowners/errors` returns `"errors":[]`.
- Open a pull request: the `tests` and `codeql` workflows run, and the
  merge button waits for `ci-ok` and a review.
- Security > Code scanning shows a CodeQL analysis after the first push
  to `main`.
- Security > Advisories has a "Report a vulnerability" button.
