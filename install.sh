#!/bin/sh
set -e

REPO="clazstudio/ollama-tray"
BINARY="ollama-tray"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
INSTALL_PATH="$INSTALL_DIR/$BINARY"
AUTOSTART_DIR="$HOME/.config/autostart"

step()  { printf '\n\033[1m==> %s\033[0m\n' "$1"; }
info()  { printf '  \033[32m✓\033[0m %s\n' "$1"; }
warn()  { printf '  \033[33m!\033[0m %s\n' "$1"; }
die()   { printf '\n\033[31mError:\033[0m %s\n' "$1" >&2; exit 1; }

# ── Pre-flight checks ──────────────────────────────────────────────────────────

[ "$(uname -s)" = "Linux" ] || die "Only Linux is supported"

for cmd in curl sed; do
    command -v "$cmd" >/dev/null 2>&1 || die "Required command not found: $cmd"
done

# ── Fetch latest release ───────────────────────────────────────────────────────

step "Fetching latest release"
RESPONSE=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest") \
    || die "Could not reach GitHub API"
VERSION=$(printf '%s' "$RESPONSE" \
    | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')
[ -n "$VERSION" ] || die "Could not determine latest version"
info "Version: $VERSION"

# ── Download binary ────────────────────────────────────────────────────────────

step "Downloading $BINARY"
TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT INT TERM
mkdir -p "$INSTALL_DIR"
curl -fsSL --progress-bar \
    "https://github.com/${REPO}/releases/download/${VERSION}/${BINARY}" \
    -o "$TMP" || die "Download failed. Check that release $VERSION has a '$BINARY' asset."
chmod 755 "$TMP"
mv "$TMP" "$INSTALL_PATH"
info "Installed to $INSTALL_PATH"

# ── Autostart (.desktop) ───────────────────────────────────────────────────────

setup_autostart() {
    mkdir -p "$AUTOSTART_DIR"
    curl -fsSL \
        "https://raw.githubusercontent.com/${REPO}/main/static/${BINARY}.desktop" \
        -o "$TMP" || die "Could not download .desktop file"
    sed -i "s|^Exec=.*|Exec=$INSTALL_PATH|" "$TMP"
    mv "$TMP" "$AUTOSTART_DIR/${BINARY}.desktop"
    info "Autostart configured: $AUTOSTART_DIR/${BINARY}.desktop"
}

step "Autostart setup"
if [ "${AUTOSTART:-}" = "1" ]; then
    setup_autostart
elif [ "${AUTOSTART:-}" = "0" ]; then
    info "Skipped (AUTOSTART=0)"
else
    # When run as "curl ... | sh", stdin is the pipe — read would consume
    # script bytes instead of keyboard input, so restrict prompt to a real tty.
    if [ -t 0 ]; then
        printf '  Set up autostart on login? [y/N] '
        read -r ans </dev/tty
        case "$ans" in
            y|Y) setup_autostart ;;
            *)   info "Skipped" ;;
        esac
    else
        warn "Skipped — run with AUTOSTART=1 to enable, AUTOSTART=0 to suppress this message"
    fi
fi

# ── PATH reminder ──────────────────────────────────────────────────────────────

step "Done"
printf '\n  Run: \033[1m%s\033[0m\n' "$INSTALL_PATH"

case ":$PATH:" in
    *":$INSTALL_DIR:"*) ;;
    *)
        printf '\n'
        warn "$INSTALL_DIR is not in your PATH. Add it:"
        printf '    echo '\''export PATH="%s:$PATH"'\'' >> ~/.bashrc\n' "$INSTALL_DIR"
        printf '    source ~/.bashrc\n'
        ;;
esac
