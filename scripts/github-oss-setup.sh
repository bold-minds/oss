#!/usr/bin/env bash
#
# Turn on the GitHub security and repository settings that the
# bold-minds Go libraries use. Safe to run more than once.
#
# Usage:
#   scripts/github-oss-setup.sh [owner/repo]
#
# With no argument, the repository is the one the current directory's
# git remote points to (resolved by `gh repo view`).
#
# Requires the GitHub CLI (gh), logged in as a user with admin access
# to the repository. Settings the API cannot change are listed at the
# end; .github/oss_setup.md covers them.

# No `set -e`: each step reports its own result and the script goes on.
set -uo pipefail

if ! command -v gh >/dev/null 2>&1; then
    echo "GitHub CLI (gh) is not installed: https://cli.github.com/" >&2
    exit 1
fi
if ! gh auth status >/dev/null 2>&1; then
    echo "GitHub CLI is not logged in. Run: gh auth login" >&2
    exit 1
fi

if [[ $# -ge 1 ]]; then
    REPO="$1"
else
    REPO="$(gh repo view --json nameWithOwner --jq .nameWithOwner 2>/dev/null || true)"
fi
if [[ ! "$REPO" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]; then
    echo "Could not tell which repository to configure." >&2
    echo "Usage: $0 owner/repo   (or run it inside a clone with a GitHub remote)" >&2
    exit 1
fi

# The status check branch protection requires: the ci-ok job in
# .github/workflows/test.yaml.
REQUIRED_CHECK="ci-ok"

# Branch protection below asks for one approving review. enforce_admins
# stays false so that a repository with a single maintainer, who cannot
# approve their own pull requests, can still merge as an admin.

STEPS=()
RESULTS=()
FAILED=0

# run_step NAME COMMAND...: run COMMAND quietly and record whether it worked.
run_step() {
    local name="$1"
    shift
    if "$@" >/dev/null 2>&1; then
        STEPS+=("$name")
        RESULTS+=("ok")
        echo "ok      $name"
    else
        STEPS+=("$name")
        RESULTS+=("FAILED")
        FAILED=$((FAILED + 1))
        echo "FAILED  $name"
    fi
}

echo "Configuring $REPO"
echo

# Public first: several of the features below are free only for public repositories.
run_step "Visibility: public" \
    gh repo edit "$REPO" --visibility public --accept-visibility-change-consequences

run_step "Dependabot alerts" \
    gh api -X PUT "repos/$REPO/vulnerability-alerts"

run_step "Dependabot security updates" \
    gh api -X PUT "repos/$REPO/automated-security-fixes"

run_step "Private vulnerability reporting" \
    gh api -X PUT "repos/$REPO/private-vulnerability-reporting"

run_step "Secret scanning and push protection" \
    gh api -X PATCH "repos/$REPO" --input - <<'EOF'
{
  "security_and_analysis": {
    "secret_scanning": { "status": "enabled" },
    "secret_scanning_push_protection": { "status": "enabled" }
  }
}
EOF

run_step "Branch protection on main (requires $REQUIRED_CHECK)" \
    gh api -X PUT "repos/$REPO/branches/main/protection" --input - <<EOF
{
  "required_status_checks": {
    "strict": true,
    "contexts": ["$REQUIRED_CHECK"]
  },
  "enforce_admins": false,
  "required_pull_request_reviews": {
    "required_approving_review_count": 1,
    "dismiss_stale_reviews": true,
    "require_code_owner_reviews": true
  },
  "required_conversation_resolution": true,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "restrictions": null
}
EOF

run_step "Issues: on" gh repo edit "$REPO" --enable-issues
run_step "Discussions: on" gh repo edit "$REPO" --enable-discussions
run_step "Wiki: off" gh repo edit "$REPO" --enable-wiki=false
run_step "Delete head branches after merge" gh repo edit "$REPO" --delete-branch-on-merge

echo
echo "${#STEPS[@]} steps, $FAILED failed."
if [[ $FAILED -gt 0 ]]; then
    echo "Failed steps:"
    for i in "${!STEPS[@]}"; do
        if [[ "${RESULTS[$i]}" == "FAILED" ]]; then
            echo "  - ${STEPS[$i]}"
        fi
    done
fi

cat <<'EOF'

Not set by this script (see .github/oss_setup.md):
  - CodeQL "default setup" must stay off; .github/workflows/codeql.yml is the advanced setup
  - GIST_TOKEN secret and COVERAGE_GIST_ID in test.yaml, for the coverage badge
  - Actions permissions under Settings > Actions > General
EOF

[[ $FAILED -eq 0 ]]
