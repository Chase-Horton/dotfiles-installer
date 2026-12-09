#!/usr/bin/env bash
set -euo pipefail
# arch only (ubuntu uses the wslu package): wslu is gone from github, so install
# a small wslview that hands the link to windows. explorer.exe by full path,
# since appendWindowsPath=false keeps windows off PATH.
mkdir -p "$HOME/.local/bin"
cat > "$HOME/.local/bin/wslview" <<'SH'
#!/usr/bin/env bash
# wslview <url|file>: open in the windows default app
[ $# -ge 1 ] || { echo "usage: wslview <url|file>" >&2; exit 2; }
target=$1
[ -e "$target" ] && target=$(wslpath -w "$target")   # linux paths -> windows paths
exp=$(ls /mnt/*/Windows/explorer.exe 2>/dev/null | head -1)
[ -n "$exp" ] || { echo "wslview: explorer.exe not found under /mnt/*/Windows" >&2; exit 1; }
"$exp" "$target" || true                              # explorer exits 1 even when it worked
SH
chmod 755 "$HOME/.local/bin/wslview"
