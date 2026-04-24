#!/bin/sh
set -e

REPO="clazstudio/ollama-tray"
BINARY="ollama-tray"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
AUTOSTART_DIR="$HOME/.config/autostart"

step()  { printf '\n\033[1m==> %s\033[0m\n' "$1"; }
info()  { printf '  \033[32m✓\033[0m %s\n' "$1"; }
warn()  { printf '  \033[33m!\033[0m %s\n' "$1"; }
die()   { printf '\n\033[31mError:\033[0m %s\n' "$1" >&2; exit 1; }

# ── Pre-flight checks ──────────────────────────────────────────────────────────

[ "$(uname -s)" = "Linux" ] || die "Only Linux is supported"

for cmd in curl grep sed; do
    command -v "$cmd" >/dev/null 2>&1 || die "Required command not found: $cmd"
done

# ── Fetch latest release ───────────────────────────────────────────────────────

step "Fetching latest release"
API_URL="https://api.github.com/repos/${REPO}/releases/latest"
RESPONSE=$(curl -fsSL "$API_URL") || die "Could not reach GitHub API"
VERSION=$(printf '%s' "$RESPONSE" | grep -o '"tag_name":"[^"]*"' | grep -o '[^"]*"$' | tr -d '"')
[ -n "$VERSION" ] || die "Could not determine latest version"
info "Version: $VERSION"

# ── Download binary ────────────────────────────────────────────────────────────

step "Downloading $BINARY"
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${BINARY}"
mkdir -p "$INSTALL_DIR"
curl -fsSL --progress-bar "$DOWNLOAD_URL" -o "$INSTALL_DIR/$BINARY" \
    || die "Download failed. Check that release $VERSION has a '$BINARY' asset."
chmod +x "$INSTALL_DIR/$BINARY"
info "Installed to $INSTALL_DIR/$BINARY"

# ── Autostart (.desktop) ───────────────────────────────────────────────────────

setup_autostart() {
    mkdir -p "$AUTOSTART_DIR"
    DESKTOP_URL="https://raw.githubusercontent.com/${REPO}/main/static/ollama-tray.desktop"
    curl -fsSL "$DESKTOP_URL" -o "$AUTOSTART_DIR/ollama-tray.desktop" \
        || die "Could not download .desktop file"
    sed -i "s|^Exec=.*|Exec=$INSTALL_DIR/$BINARY|" "$AUTOSTART_DIR/ollama-tray.desktop"
    info "Autostart configured: $AUTOSTART_DIR/ollama-tray.desktop"
}

step "Autostart setup"
if [ "${AUTOSTART:-}" = "1" ]; then
    setup_autostart
elif [ "${AUTOSTART:-}" = "0" ]; then
    info "Skipped (AUTOSTART=0)"
else
    # Prompt only when stdin is a real terminal (not piped)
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
printf '\n  Run: \033[1m%s\033[0m\n' "$INSTALL_DIR/$BINARY"

case ":$PATH:" in
    *":$INSTALL_DIR:"*) ;;
    *)
        printf '\n'
        warn "$INSTALL_DIR is not in your PATH. Add it:"
        printf '    echo '\''export PATH="$HOME/.local/bin:$PATH"'\'' >> ~/.bashrc\n'
        printf '    source ~/.bashrc\n'
        ;;
esac
