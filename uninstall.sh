#!/usr/bin/env bash

set -e

APP_NAME="marks"
INSTALL_DIR="$HOME/.local/bin"
TARGET="$INSTALL_DIR/$APP_NAME"

if [[ -e "$TARGET" || -L "$TARGET" ]]; then
  echo "Removing $TARGET..."
  rm -f "$TARGET"
  echo ""
  echo "Uninstalled successfully!"
else
  echo "$APP_NAME is not installed in $INSTALL_DIR, nothing to remove."
fi

# Another copy (for example from npm) may still be on the PATH.
if remaining="$(command -v "$APP_NAME" 2>/dev/null)"; then
  echo ""
  echo "NOTE: another $APP_NAME is still on your PATH: $remaining"
  echo "If you installed it with npm, remove it with:"
  echo "  npm uninstall -g @hitalloazevedo/marks"
fi
