#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

DRY_RUN=0
DO_LINUX=0
DO_WINDOWS=0

usage() {
	cat <<EOF
Usage: $(basename "$0") [options]

Options:
	--linux         Run: wails3 build (native Linux, GTK4/WebKitGTK-6.0)
	--windows       Run: wails3 build GOOS=windows (Cross-Compile)
	--all           Run both builds (linux then windows)
	--dry-run       Print commands instead of executing
	-h, --help      Show this help

Examples:
	$(basename "$0") --linux
	$(basename "$0") --all --dry-run
EOF
}

run_cmd() {
	if [ "$DRY_RUN" -ne 0 ]; then
		echo "+ $*"
	else
		echo "-> $*"
		eval "$*"
	fi
}

check_wails() {
	if [ "$DRY_RUN" -ne 0 ]; then
		return 0
	fi
	if ! command -v wails3 >/dev/null 2>&1; then
		# Fallback: GOPATH/bin (go install landet dort, ist aber oft nicht in PATH)
		local gopath_bin
		gopath_bin="$(go env GOPATH 2>/dev/null)/bin"
		if [ -x "$gopath_bin/wails3" ]; then
			export PATH="$gopath_bin:$PATH"
		else
			echo "Error: 'wails3' nicht gefunden (PATH und $gopath_bin). Install: go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0" >&2
			exit 2
		fi
	fi
}

while [ "$#" -gt 0 ]; do
	case "$1" in
		--linux) DO_LINUX=1; shift ;;
		--windows) DO_WINDOWS=1; shift ;;
		--all) DO_LINUX=1; DO_WINDOWS=1; shift ;;
		--dry-run) DRY_RUN=1; shift ;;
		-h|--help) usage; exit 0 ;;
		*) echo "Unknown arg: $1" >&2; usage; exit 1 ;;
	esac
done

if [ "$DO_LINUX" -eq 0 ] && [ "$DO_WINDOWS" -eq 0 ]; then
	echo "No build target specified. Use --linux, --windows or --all." >&2
	usage
	exit 1
fi

cd "$SCRIPT_DIR"

check_wails

if [ "$DO_LINUX" -ne 0 ]; then
	run_cmd "wails3 build"
fi

if [ "$DO_WINDOWS" -ne 0 ]; then
	run_cmd "wails3 build GOOS=windows"
fi

echo "Done."
