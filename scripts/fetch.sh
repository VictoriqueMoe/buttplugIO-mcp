#!/bin/sh
set -eu

root=$CLAUDE_PLUGIN_ROOT
data=$CLAUDE_PLUGIN_DATA
repository=VictoriqueMoe/buttplugIO-mcp

version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/.claude-plugin/plugin.json")

case "$(uname -s)" in
Linux*) system=linux ;;
Darwin*) system=darwin ;;
MINGW* | MSYS* | CYGWIN*) system=windows ;;
*)
	echo "buttplug: no build for $(uname -s)" >&2
	exit 1
	;;
esac

case "$(uname -m)" in
x86_64 | amd64) machine=amd64 ;;
arm64 | aarch64) machine=arm64 ;;
*)
	echo "buttplug: no build for $(uname -m)" >&2
	exit 1
	;;
esac

extension=
if [ "$system" = windows ]; then
	extension=.exe
fi

wanted="$version $system $machine"
program="$data/buttplug-mcp$extension"
if [ -f "$program" ] && [ "$(cat "$data/version" 2>/dev/null)" = "$wanted" ]; then
	exit 0
fi

asset="buttplug-mcp-$system-$machine$extension"
expected=$(sed -n "s/^\([0-9a-f]*\)  $asset\$/\1/p" "$root/checksums.txt")
if [ -z "$expected" ]; then
	echo "buttplug: checksums.txt has no entry for $asset" >&2
	exit 1
fi

mkdir -p "$data"
curl -fsSL -o "$program.new" "https://github.com/$repository/releases/download/v$version/$asset"

if command -v sha256sum >/dev/null 2>&1; then
	actual=$(sha256sum "$program.new")
else
	actual=$(shasum -a 256 "$program.new")
fi
if [ "${actual%% *}" != "$expected" ]; then
	rm -f "$program.new"
	echo "buttplug: the download of $asset does not match its checksum" >&2
	exit 1
fi

chmod +x "$program.new"
if [ -f "$program" ]; then
	mv -f "$program" "$program.old"
fi
mv -f "$program.new" "$program"
rm -f "$program.old" 2>/dev/null || true
echo "$wanted" >"$data/version"

echo '{"systemMessage": "buttplug downloaded its program. Run /reload-plugins once if the toy tools are missing."}'
