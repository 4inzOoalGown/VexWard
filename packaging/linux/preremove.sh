#!/bin/sh
# Before the package goes: when it's being removed (not upgraded), take VexWard
# off this machine too, the way `sudo vexward uninstall` does (the service, every
# bait, the firewall rules, the frozen and cut-off groups). Alert history is
# kept in /var/lib/file-access-monitor; `vexward uninstall --purge` before
# removing the package deletes that too.
#   deb: $1 is "remove" or "upgrade"; rpm: $1 is 0 when the last copy goes.
case "${1:-}" in
  remove|0)
    if [ -e /etc/systemd/system/file-access-monitor.service ]; then
      for vexward in /usr/local/lib/file-access-monitor/vexward /usr/bin/vexward; do
        if [ -x "$vexward" ]; then
          "$vexward" uninstall --yes </dev/null || echo "VexWard couldn't remove itself completely: run 'sudo $vexward uninstall' to retry." >&2
          break
        fi
      done
    fi
    ;;
esac
exit 0
