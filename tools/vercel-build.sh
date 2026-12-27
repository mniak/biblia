#!/bin/sh
# Builds the site on Vercel, installing Go when the build image does not provide it.
set -eu
cd "$(dirname "$0")/.."

GO_VERSION=1.27.4

if ! command -v go >/dev/null 2>&1; then
	os=$(uname -s | tr '[:upper:]' '[:lower:]')
	case $(uname -m) in
		x86_64) arch=amd64 ;;
		arm64 | aarch64) arch=arm64 ;;
		*) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
	esac
	install_dir=$(mktemp -d)
	curl -sSfL "https://go.dev/dl/go${GO_VERSION}.${os}-${arch}.tar.gz" | tar -xz -C "$install_dir"
	PATH="$install_dir/go/bin:$PATH"
fi

# Vercel makes a shallow clone without tags
if [ -n "${VERCEL_GIT_REPO_SLUG:-}" ]; then
	depth=
	if [ "$(git rev-parse --is-shallow-repository)" = true ]; then depth=--unshallow; fi
	git fetch --quiet --tags $depth "https://github.com/$VERCEL_GIT_REPO_OWNER/$VERCEL_GIT_REPO_SLUG.git" ||
		echo "warning: could not fetch the tags" >&2
fi

go run ./tools/biblia build
