#!/usr/bin/env bash
set -euo pipefail

version="${1:-}"

fail() {
	echo "release: $1" >&2
	exit 1
}

[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "version must look like 1.2.3, got '$version'"

tag="v$version"

[[ "$(git branch --show-current)" == "main" ]] || fail "releases are cut from main only"
[[ -z "$(git status --porcelain)" ]] || fail "working tree is not clean"

git fetch --quiet --tags origin main

[[ "$(git rev-parse HEAD)" == "$(git rev-parse origin/main)" ]] || fail "main differs from origin/main, push or pull first"

if git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null; then
	fail "tag $tag already exists"
fi

latest="$(git tag --list 'v*.*.*' --sort=-version:refname | head -n1)"

if [[ -n "$latest" ]]; then
	newest="$(printf '%s\n%s\n' "${latest#v}" "$version" | sort -V | tail -n1)"
	[[ "$newest" == "$version" ]] || fail "$tag is not newer than $latest"
fi

git tag --annotate "$tag" --message "$tag"
git push origin "$tag"

echo "released $tag"
