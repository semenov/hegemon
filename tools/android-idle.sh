# Shuts down a copy's emulator that nobody uses, as tools/sim-idle.py does for simulators: each takes 3 GB and more. Started by tools/android.sh, one
# for each emulator, and ends with it. $1 its serial, $2 its port, $3 adb, $4 the file touched at each call of the script, $5 seconds.
# In use: the script was called for it lately, or a running program names it (adb, a UI test).
while pgrep -f "qemu-system.* -port $2( |\$)" >/dev/null; do
  sleep $(( $5 < 60 ? 2 : 15 ))
  [ $(( $(date +%s) - $(stat -f %m "$4") )) -lt $5 ] && continue
  ps -axww -o pid=,command= | awk -v s="$1" -v me=$$ '$1 != me && index($0, s) && !/hegemon-android-idle|awk/ {found = 1} END {exit !found}' && { touch "$4"; continue; }
  "$3" -s "$1" emu kill
  sleep 20
done
