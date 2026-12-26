#!/usr/bin/env bash
# Opens the built app, scans this computer through the interface, and checks the saved result.
#
#   scripts/smoke-test.sh path/to/executable screenshot-folder
#
# It controls the keyboard and takes screenshots, so run it in CI or on a virtual machine. It scans only
# 127.0.0.1. It needs Python 3 and, on Linux, xdotool and ImageMagick. On Windows, run it in Git Bash.
set -euo pipefail

readonly TARGET=127.0.0.1
readonly TEST_PORT=8080
readonly SERVER_TIMEOUT_SECONDS=90
readonly OPEN_SECONDS=15
readonly SCAN_TIMEOUT_SECONDS=60

readonly executable=$1
readonly screenshots=$2

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

case "$(uname -s)" in
  Linux)
    config=${XDG_CONFIG_HOME:-$HOME/.config}
    type_target() {
      xdotool search --sync --name '^CatNet$' windowfocus
      xdotool key ctrl+a
      xdotool type "$TARGET"
      sleep 2
      xdotool key Return
    }
    screenshot() { import -window root "$1"; }
    ;;
  Darwin)
    config="$HOME/Library/Application Support"
    type_target() {
      osascript - "$TARGET" <<'SCRIPT'
on run {target}
  tell application "System Events"
    set frontmost of (first process whose name is "catnet-app") to true
    delay 1
    keystroke "a" using command down
    keystroke target
    delay 2
    key code 36
  end tell
end run
SCRIPT
    }
    screenshot() { screencapture -x "$1"; }
    ;;
  MINGW* | MSYS*)
    config=$(cygpath -u "$APPDATA")
    type_target() {
      # shellcheck disable=SC2016 # PowerShell expands these variables, not Bash.
      SMOKE_TARGET=$TARGET powershell -NoProfile -Command '
        $ErrorActionPreference = "Stop"
        $shell = New-Object -ComObject WScript.Shell
        if (-not $shell.AppActivate((Get-Process catnet-app)[0].Id)) { throw "The window did not open" }
        Start-Sleep 1
        $shell.SendKeys("^a")
        $shell.SendKeys($env:SMOKE_TARGET)
        Start-Sleep 2
        $shell.SendKeys("{ENTER}")'
    }
    screenshot() {
      # shellcheck disable=SC2016 # PowerShell expands these variables, not Bash.
      SMOKE_FILE=$(cygpath -w "$1") powershell -NoProfile -Command '
        $ErrorActionPreference = "Stop"
        Add-Type -AssemblyName System.Windows.Forms, System.Drawing
        $area = [Windows.Forms.Screen]::PrimaryScreen.Bounds
        $image = New-Object Drawing.Bitmap $area.Width, $area.Height
        $graphics = [Drawing.Graphics]::FromImage($image)
        $graphics.CopyFromScreen($area.Location, [Drawing.Point]::Empty, $area.Size)
        $image.Save($env:SMOKE_FILE)'
    }
    ;;
  *) fail "unsupported system: $(uname -s)" ;;
esac

readonly database=$config/catnet/store.db

# Prints the open ports of the saved scan, or nothing while there is no scan.
saved_ports() {
  [ -f "$database" ] || return 0
  python3 - "$database" "$TARGET" <<'PYTHON'
import sqlite3
import sys

database, target = sys.argv[1:]
try:
    row = sqlite3.connect(database).execute(
        "SELECT devices.open_ports FROM devices JOIN scans ON scans.id = devices.scan_id"
        " WHERE scans.target = ? AND devices.ip = ?",
        (target, target),
    ).fetchone()
except sqlite3.OperationalError:
    row = None  # The app is still creating the database.
print(row[0] if row else "")
PYTHON
}

[ -z "$(saved_ports)" ] || fail "$database already has a scan of $TARGET. Use a clean machine."
mkdir -p "$screenshots"

python3 -m http.server --bind "$TARGET" "$TEST_PORT" >/dev/null 2>&1 &
server=$!
app=""
trap 'kill $app "$server" 2>/dev/null || true' EXIT

# On macOS, Python looks up the host name before it starts to listen, which can take many seconds.
SECONDS=0
until (: <"/dev/tcp/$TARGET/$TEST_PORT") 2>/dev/null; do
  kill -0 "$server" 2>/dev/null || fail "the test server closed"
  ((SECONDS < SERVER_TIMEOUT_SECONDS)) || fail "the test server did not open port $TEST_PORT"
  sleep 1
done
echo "The test server opened port $TEST_PORT after $SECONDS s"

"$executable" &
app=$!

sleep "$OPEN_SECONDS"
kill -0 "$app" 2>/dev/null || fail "the app closed"
screenshot "$screenshots/start.png"
type_target

ports=""
for ((second = 0; second < SCAN_TIMEOUT_SECONDS; second++)); do
  ports=$(saved_ports | tr -d '\r')
  [ -z "$ports" ] || break
  sleep 1
done
sleep 2
screenshot "$screenshots/scan.png"

[ -n "$ports" ] || fail "the scan was not saved"
[[ $ports =~ [^0-9]${TEST_PORT}[^0-9] ]] || fail "port $TEST_PORT is open, but the scan found $ports"
echo "The app scanned $TARGET and found $ports"
