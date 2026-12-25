#!/bin/sh
# Post-install script for gui-for-singbox (every Linux package format).
#
# The system package installs a root daemon that manages the bundled cores.
# This script only creates the privileged group and wires up the socket unit;
# it never grants file capabilities and never writes sudoers rules.
#
# It runs for both fresh installs and upgrades. Detect which one from the
# package-manager scriptlet arguments instead of guessing from local state:
# - Debian postinst: "configure" plus the previous version on upgrades.
# - RPM %post: the number of package instances (1 on install, 2+ on upgrade).
# - Arch Linux (nfpm): post_install gets the new version; post_upgrade gets
#   the new version followed by the old version.

PKG_NAME="gui-for-singbox"
SOCKET_UNIT="${PKG_NAME}-daemon.socket"
SERVICE_UNIT="${PKG_NAME}-daemon.service"
SYSUSERS_CONFIG="/usr/lib/sysusers.d/${PKG_NAME}.conf"
TMPFILES_CONFIG="/usr/lib/tmpfiles.d/${PKG_NAME}.conf"

# Debian calls postinst with non-configure actions on aborted transitions.
case "${1:-}" in
abort-upgrade | abort-remove | abort-deconfigure | triggered)
  exit 0
  ;;
esac

_upgrade=0
case "${1:-}" in
'' | *[!0-9]*)
  if [ -n "${2:-}" ]; then
    _upgrade=1
  fi
  ;;
*)
  if [ "$1" -gt 1 ]; then
    _upgrade=1
  fi
  ;;
esac

if [ "$_upgrade" -eq 1 ]; then
  # Pick up any changed unit definitions before restarting the daemon.
  systemctl daemon-reload

  # Replacing the daemon binary leaves an already running instance on the old
  # executable. Restart it so the new binary takes effect; the daemon restores
  # a core that was running before. An inactive daemon stays inactive because
  # socket activation starts it on the next request.
  if systemctl is-active --quiet "$SERVICE_UNIT"; then
    if systemctl try-restart "$SERVICE_UNIT"; then
      echo "Restarted $SERVICE_UNIT to load the new daemon binary."
    else
      echo "Warning: failed to restart $SERVICE_UNIT." >&2
    fi
  fi
else
  # gui-for-singbox is a privileged group: its members may ask the root daemon
  # to start the sing-box core. Never add users automatically.
  #
  # Apply the sysusers/tmpfiles declarations before starting the socket so the
  # group and runtime directory exist.
  systemd-sysusers "$SYSUSERS_CONFIG"

  echo "Members of the privileged group '$PKG_NAME' can manage the sing-box core."
  echo "Add a trusted user with: sudo usermod -aG $PKG_NAME <user>"
  echo "The user must log in again for the group change to take effect."

  systemd-tmpfiles --create "$TMPFILES_CONFIG"

  systemctl daemon-reload
  systemctl enable "$SOCKET_UNIT"
  if systemctl start "$SOCKET_UNIT"; then
    echo "Enabled $SOCKET_UNIT; the daemon starts on the first GUI request."
  else
    echo "Warning: failed to start $SOCKET_UNIT." >&2
  fi
fi

exit 0
