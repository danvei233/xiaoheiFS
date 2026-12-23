#!/usr/bin/env bash
set -eu
umask 077
: "${CNB_TOKEN:?missing CNB_TOKEN}" "${GH_TOKEN:?missing GH_TOKEN}"
export GIT_TERMINAL_PROMPT=0
git config user.name 'Registry publisher'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git add "$1"
if test -f review-watermarks.json && test "$1" = v1; then git add review-watermarks.json;fi
git diff --cached --quiet || git commit -m "Refresh reviewed $1"
gh auth setup-git
git push origin HEAD:main
export GIT_ASKPASS=$(mktemp)
trap 'rm -f "$GIT_ASKPASS"' EXIT
cat >"$GIT_ASKPASS" <<'ASK'
#!/bin/sh
case "$1" in
 *Username*) echo cnb ;;
 *cnb.cool*) printf '%s\n' "$CNB_TOKEN" ;;
 *) exit 1 ;;
esac
ASK
chmod 700 "$GIT_ASKPASS"
git -c credential.helper= push https://cnb.cool/XiaoheiCloud/Registry.git HEAD:main
for url in 'https://cnb.cool/XiaoheiCloud/Registry/-/git/raw/main' "https://raw.githubusercontent.com/$GITHUB_REPOSITORY/main";do
 for f in v1/revoke.json v1/index.json;do
  curl --retry 5 -fsSL "$url/$f?revision=$(git rev-parse HEAD)" | cmp - "$f"
 done
done
