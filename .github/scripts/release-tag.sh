#!/usr/bin/env bash
set -euo pipefail

version_pattern='^0\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
base=${1:-}
version=$(cat VERSION)

if [[ ! $version =~ $version_pattern ]]; then
  echo '::error::VERSION debe contener una versión estable 0.N.M.' >&2
  exit 1
fi

if [[ $base == --validate ]]; then
  exit 0
fi

if [[ -n $base ]] && previous=$(git show "$base:VERSION" 2>/dev/null); then
  if [[ $version == "$previous" ]]; then
    exit 0
  fi
  if [[ ! $previous =~ $version_pattern || $(printf '%s\n' "$version" "$previous" | sort -t. -k2,2n -k3,3n | tail -1) != "$version" ]]; then
    echo "::error::VERSION debe aumentar respecto de $previous." >&2
    exit 1
  fi
fi

tag="v$version"
if existing=$(git rev-parse --verify --quiet "refs/tags/$tag^{commit}"); then
  if [[ $existing != "$(git rev-parse HEAD)" ]]; then
    echo "::error::$tag ya apunta a otro commit." >&2
    exit 1
  fi
fi

latest=''
while IFS= read -r ref; do
  if [[ ${ref#v} =~ $version_pattern && $ref == v* ]]; then
    latest=${ref#v}
    break
  fi
done < <(git tag --list 'v0.*' --sort=-version:refname)

if [[ -n $latest && $(printf '%s\n' "$version" "$latest" | sort -t. -k2,2n -k3,3n | tail -1) != "$version" ]]; then
  echo "::error::VERSION no puede retroceder respecto de v$latest." >&2
  exit 1
fi

printf '%s\n' "$tag"
