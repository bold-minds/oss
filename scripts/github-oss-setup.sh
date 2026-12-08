#!/usr/bin/env bash
#
# Turn on the GitHub security and repository settings that the
# bold-minds Go libraries use. Safe to run more than once.
#
# Usage:
#   scripts/github-oss-setup.sh [owner/repo]
#   GIST_TOKEN_FILE=path/to/file scripts/github-oss-setup.sh [owner/repo]
#
# With no argument, the repository is the one the current directory's
# git remote points to (resolved by `gh repo view`).
#
# GIST_TOKEN_FILE (optional) names a file with a line
# GIST_TOKEN=<token>, a token with only the `gist` scope. The script
# then sets up the coverage badge: it creates a public gist holding
# coverage.json under the token's account (or reuses the one it created
# before), stores the token as the repository secret GIST_TOKEN, and
# prints the gist id, the caller input and the README badge line. The
# token is never printed and never written to another file.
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

# The status check branch protection requires: the ci-ok job of the
# shared workflow (bold-minds/oss .github/workflows/go-library.yml), run
# from the job named `ci` in .github/workflows/test.yaml.
REQUIRED_CHECK="ci / ci-ok"

# Actions the shared CI uses that are neither GitHub-owned nor from a
# verified creator. Repositories that allow only "selected" actions must
# list them, or CI stops at that step.
CI_ACTION_PATTERNS=("golangci/*" "schneegans/dynamic-badges-action@*")

# Branch protection below asks for one approving review. enforce_admins
# stays false so that a repository with a single maintainer, who cannot
# approve their own pull requests, can still merge as an admin.

STEPS=()
RESULTS=()
FAILED=0
# Printed after the summary: what to paste after the badge setup.
BADGE_NOTE=""

# record NAME ok|FAILED: add a step result to the summary.
record() {
    STEPS+=("$1")
    RESULTS+=("$2")
    if [[ "$2" == "ok" ]]; then
        echo "ok      $1"
    else
        FAILED=$((FAILED + 1))
        echo "FAILED  $1"
    fi
}

# run_step NAME COMMAND...: run COMMAND quietly and record whether it worked.
run_step() {
    local name="$1"
    shift
    if "$@" >/dev/null 2>&1; then
        record "$name" ok
    else
        record "$name" FAILED
    fi
}

# json_string S: S as a JSON string literal.
json_string() {
    local s="${1//\\/\\\\}"
    s="${s//\"/\\\"}"
    printf '"%s"' "$s"
}

# allow_ci_actions: if the repository allows only selected actions, make
# sure the list includes CI_ACTION_PATTERNS, keeping every pattern it
# already has. A repository that allows all actions is left alone.
allow_ci_actions() {
    local name="Allowed actions include the CI actions"
    local state enabled allowed
    if ! state="$(gh api "repos/$REPO/actions/permissions" \
        --jq '"\(.enabled) \(.allowed_actions // "")"' 2>/dev/null)"; then
        record "$name (could not read the Actions permissions)" FAILED
        return
    fi
    read -r enabled allowed <<<"$state"

    if [[ "$enabled" != "true" ]]; then
        record "$name (GitHub Actions is turned off for this repository)" FAILED
        return
    fi
    case "$allowed" in
    all)
        record "$name (all actions allowed; nothing to change)" ok
        return
        ;;
    selected) ;;
    *)
        record "$name (allowed_actions is '$allowed'; choose \"selected\" or \"all\" by hand)" FAILED
        return
        ;;
    esac

    local existing
    if ! existing="$(gh api "repos/$REPO/actions/permissions/selected-actions" \
        --jq '.patterns_allowed[]?' 2>/dev/null)"; then
        record "$name (could not read the selected actions)" FAILED
        return
    fi
    local patterns=() added=() p want have
    while IFS= read -r p; do
        [[ -n "$p" ]] && patterns+=("$p")
    done <<<"$existing"
    for want in "${CI_ACTION_PATTERNS[@]}"; do
        have=0
        for p in "${patterns[@]}"; do
            [[ "$p" == "$want" ]] && have=1
        done
        if [[ $have -eq 0 ]]; then
            patterns+=("$want")
            added+=("$want")
        fi
    done

    local list="" sep=""
    for p in "${patterns[@]}"; do
        list+="$sep$(json_string "$p")"
        sep=","
    done
    local body="{\"github_owned_allowed\":true,\"verified_allowed\":true,\"patterns_allowed\":[$list]}"
    local what="selected; GitHub-owned and verified on, nothing added"
    if [[ ${#added[@]} -gt 0 ]]; then
        what="selected; added ${added[*]}"
    fi
    if gh api -X PUT "repos/$REPO/actions/permissions/selected-actions" \
        --input - <<<"$body" >/dev/null 2>&1; then
        record "$name ($what)" ok
    else
        record "$name (could not update the selected actions)" FAILED
    fi
}

# setup_coverage_badge FILE: create (or find) the coverage gist with the
# token in FILE and store the token as the GIST_TOKEN secret.
setup_coverage_badge() {
    local file="$1"
    local name="Coverage badge: gist and GIST_TOKEN secret"
    if [[ ! -r "$file" ]]; then
        record "$name (cannot read GIST_TOKEN_FILE)" FAILED
        return
    fi

    # Read the first GIST_TOKEN= line. The value stays in this variable:
    # it is passed to gh in the environment and on stdin, never as an
    # argument (arguments are visible to other users in the process list)
    # and never printed.
    local token="" line
    while IFS= read -r line || [[ -n "$line" ]]; do
        if [[ "$line" == GIST_TOKEN=* ]]; then
            token="${line#GIST_TOKEN=}"
            break
        fi
    done <"$file"
    token="${token%$'\r'}"
    token="${token#\"}"
    token="${token%\"}"
    token="${token#\'}"
    token="${token%\'}"
    if [[ -z "$token" ]]; then
        record "$name (no GIST_TOKEN=<token> line in GIST_TOKEN_FILE)" FAILED
        return
    fi

    local desc="Coverage badge for $REPO" found gist_id owner
    # A gist this script created for the repository before, if any.
    found="$(GH_TOKEN="$token" gh api --paginate gists \
        --jq ".[] | select(.description == \"$desc\") | \"\(.id) \(.owner.login)\"" 2>/dev/null | head -n 1)"
    if [[ -z "$found" ]]; then
        local content='{"schemaVersion":1,"label":"coverage","message":"pending","color":"lightgrey"}'
        local body
        body="{\"description\":$(json_string "$desc"),\"public\":true,\"files\":{\"coverage.json\":{\"content\":$(json_string "$content")}}}"
        found="$(GH_TOKEN="$token" gh api -X POST gists --input - \
            --jq '"\(.id) \(.owner.login)"' <<<"$body" 2>/dev/null)"
    fi
    read -r gist_id owner <<<"$found"
    if [[ -z "${gist_id:-}" || -z "${owner:-}" ]]; then
        unset token
        record "$name (could not create the gist; does the token have the gist scope?)" FAILED
        return
    fi

    # The secret is set with the admin's own gh login; the gist token
    # cannot write repository secrets.
    if printf '%s' "$token" | gh secret set GIST_TOKEN --repo "$REPO" >/dev/null 2>&1; then
        record "$name (gist $gist_id)" ok
    else
        record "$name (gist $gist_id created, but setting the GIST_TOKEN secret failed)" FAILED
    fi
    unset token

    BADGE_NOTE="
Coverage badge
  Gist: https://gist.github.com/$owner/$gist_id
  In .github/workflows/test.yaml, under the ci job's with:
      coverage-gist-id: '$gist_id'
  README badge line:
[![coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/$owner/$gist_id/raw/coverage.json)](https://github.com/$REPO/actions/workflows/test.yaml)
  The badge reads \"pending\" until the first CI run on main."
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
    "contexts": [$(json_string "$REQUIRED_CHECK")]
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

allow_ci_actions

run_step "Issues: on" gh repo edit "$REPO" --enable-issues
run_step "Discussions: on" gh repo edit "$REPO" --enable-discussions
run_step "Wiki: off" gh repo edit "$REPO" --enable-wiki=false
run_step "Delete head branches after merge" gh repo edit "$REPO" --delete-branch-on-merge

if [[ -n "${GIST_TOKEN_FILE:-}" ]]; then
    setup_coverage_badge "$GIST_TOKEN_FILE"
fi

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

if [[ -n "$BADGE_NOTE" ]]; then
    echo "$BADGE_NOTE"
fi

echo
echo "Not set by this script (see .github/oss_setup.md):"
echo "  - CodeQL \"default setup\" must stay off; .github/workflows/codeql.yml is the advanced setup"
if [[ -z "${GIST_TOKEN_FILE:-}" ]]; then
    echo "  - Coverage badge: run again with GIST_TOKEN_FILE=<file> to create the gist and the GIST_TOKEN secret"
fi
echo "  - Workflow permissions (read-only) under Settings > Actions > General"

[[ $FAILED -eq 0 ]]
