#!/bin/sh
# After the package put /usr/bin/vexward in place. Setting VexWard up is a step of
# its own (it plants baits in the home folder of the person who runs it), so
# this only says how. An install that is already set up keeps its own copy
# of the program and updates it itself (signed releases only).
if [ -e /etc/systemd/system/file-access-monitor.service ]; then
  echo "VexWard is set up already. It keeps its own copy up to date: sudo vexward update"
else
  echo "VexWard is installed. Set it up with:  sudo vexward install"
fi
exit 0
