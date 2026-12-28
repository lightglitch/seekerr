#!/bin/sh
# Prints the part of CHANGELOG.md about one version, for the page of the release on GitHub:
#   scripts/release-notes.sh v2.1.0
# It fails when the changelog does not have the version, so that nothing is released without it.
set -eu
tag=$1
repository=https://github.com/lightglitch/seekerr
cd "$(dirname "$0")/.."

# GitHub shows every line break of a release, so the lines of a paragraph or list item are joined.
# Links to files of the project need the complete address there.
notes=$(awk -v version="[${tag#v}]" '
  /^## / || /^\[[^]]+\]: / { found = ($2 == version); next }
  !found { next }
  /^$/ || /^#/ || /^- / { if (line != "") print line; line = $0; if ($0 == "") print ""; next }
  { sub(/^ +/, ""); line = (line == "" ? $0 : line " " $0) }
  END { if (line != "") print line }
' CHANGELOG.md | sed -E "s#\]\((docs/|config/|README|guessit)#](${repository}/blob/${tag}/\1#g")
if [ -z "$(printf %s "$notes" | tr -d '[:space:]')" ]; then
  echo "CHANGELOG.md has nothing about ${tag}" >&2
  exit 1
fi
previous=$(sed -nE "s#^\[${tag#v}\]: .*/compare/(.+)\.\.\..*#\1#p" CHANGELOG.md)
printf '%s\n' "$notes" | sed '/./,$!d'
if [ -n "$previous" ]; then
  printf '\n**All changes**: %s/compare/%s...%s\n' "$repository" "$previous" "$tag"
fi
