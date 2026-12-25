#!/bin/sh
# Pre-remove script for gui-for-singbox (every Linux package format).
#
# Stop and disable the socket-activated daemon before the package manager
# removes its units and binaries. On package upgrades the daemon keeps running;
# postinstall restarts it after the new binary has been installed.
#
# Removal vs upgrade is detected from the package-manager scriptlet arguments:
# - Debian prerm: remove (including removal in favour of a conflicting package)
#   is a removal; upgrade, failed-upgrade and deconfigure leave the daemon alone.
# - RPM %preun: $1 is the number of instances left (0 on removal, 1+ on upgrade).
# - Arch Linux (nfpm): pre_remove receives the removed package version.

PKG_NAME="gui-for-singbox"
SOCKET_UNIT="${PKG_NAME}-daemon.socket"
SERVICE_UNIT="${PKG_NAME}-daemon.service"

case "${1:-}" in
'' | *[!0-9]*)
  case "${1:-}" in
  upgrade | failed-upgrade | deconfigure)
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

# Stop the socket before the service so it cannot reactivate the daemon, and
# avoid systemd's warning about stopping a service while its triggering socket
# is still active.
systemctl disable --now "$SOCKET_UNIT"
systemctl stop "$SERVICE_UNIT"
systemctl daemon-reload

exit 0
