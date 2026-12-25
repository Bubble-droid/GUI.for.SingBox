#!/bin/sh
# Post-remove script for gui-for-singbox (every Linux package format).
#
# On package upgrades the daemon keeps running; only real removals stop it.
# State and configuration under /var/lib/gui-for-singbox are always preserved.
#
# Removal vs upgrade is detected from the package-manager scriptlet arguments:
# - Debian postrm: remove/purge/disappear are removals; upgrade, failed-upgrade,
#   abort-* and triggered are left alone.
# - RPM %postun: $1 is the number of instances left (0 on removal, 1+ on upgrade).
# - Arch Linux (nfpm): post_remove receives the removed package version.

PKG_NAME="gui-for-singbox"
SOCKET_UNIT="${PKG_NAME}-daemon.socket"
SERVICE_UNIT="${PKG_NAME}-daemon.service"

case "${1:-}" in
'' | *[!0-9]*)
  case "${1:-}" in
  upgrade | failed-upgrade | abort-install | abort-upgrade | triggered)
    exit 0
    ;;
  esac
  ;;
*)
  # RPM reports remaining package instances; non-zero means an upgrade.
  if [ "$1" -gt 0 ]; then
    exit 0
  fi
  ;;
esac

systemctl disable --now "$SERVICE_UNIT"
systemctl disable --now "$SOCKET_UNIT"
systemctl daemon-reload

if getent group "$PKG_NAME" >/dev/null 2>&1; then
  echo "System group '$PKG_NAME' was not removed automatically."
fi
echo "Daemon state under /var/lib/$PKG_NAME was preserved."

exit 0
