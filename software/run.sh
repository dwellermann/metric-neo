#!/usr/bin/env bash
# Startet metric-neo.
#
# Wails v3 braucht zur Laufzeit GTK4 + WebKitGTK 6.0 (libwebkit2gtk-6.0).
# Ist webkitgtk-6.0 systemweit installiert (pacman -S webkitgtk-6.0 / apt install
# libwebkit2gtk-6.0-0), läuft die App direkt.
#
# Ohne root kann die Laufzeit-Abhängigkeit lokal bereitgestellt werden:
#   1. Paket von einem Arch-Mirror laden und entpacken, z. B. nach
#      ~/.local/share/metric-neo/webkit6  (usr/lib/... Struktur)
#   2. ./run.sh nutzt dann einen User-Namespace + Overlay-Mount, um
#      /usr/lib/webkitgtk-6.0 einzublenden — kein sudo nötig.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN="$SCRIPT_DIR/bin/metric-neo"
LOCAL_WEBKIT="$HOME/.local/share/metric-neo/webkit6/usr/lib/webkitgtk-6.0"

[ -x "$BIN" ] || { echo "Kein Binary gefunden: $BIN (erst ./build.sh --linux oder wails3 build)" >&2; exit 2; }

LOCAL_LIB="$HOME/.local/share/metric-neo/webkit6/usr/lib"

if [ -x /usr/lib/webkitgtk-6.0/WebKitNetworkProcess ]; then
  # Systemweit installiert → direkt starten
  exec "$BIN"
fi

if [ -d "$LOCAL_WEBKIT" ] && command -v unshare >/dev/null 2>&1; then
  # Lokale WebKitGTK-6.0-Dateien per Overlay in /usr/lib einblenden (User-Namespace)
  export LD_LIBRARY_PATH="$LOCAL_LIB${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
  UPPER="$(mktemp -d /tmp/metric-neo-overlay-upper.XXXXXX)"
  WORK="$(mktemp -d /tmp/metric-neo-overlay-work.XXXXXX)"
  cleanup() { rm -rf "$UPPER" "$WORK"; }
  trap cleanup EXIT
  exec unshare -rm sh -c '
    mount -t overlay overlay -o lowerdir=/usr/lib,upperdir='"$UPPER"',workdir='"$WORK"' /usr/lib &&
    cp -r '"$LOCAL_WEBKIT"' /usr/lib/webkitgtk-6.0 &&
    exec '"$BIN"'
  '
fi

echo "Fehler: WebKitGTK 6.0 fehlt." >&2
echo "  Fix (mit root):    sudo pacman -S webkitgtk-6.0        # Arch/CachyOS" >&2
echo "                     sudo apt install libwebkit2gtk-6.0-0 # Debian/Ubuntu" >&2
echo "  Fix (ohne root):   Paket nach ~/.local/share/metric-neo/webkit6 entpacken (siehe Kommentar in run.sh)" >&2
exit 3
