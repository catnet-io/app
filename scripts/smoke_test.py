#!/usr/bin/env python3
"""Opens the built app, scans this computer through the interface, and checks the saved result.

Usage: python scripts/smoke_test.py path/to/executable screenshot-folder

It controls the keyboard and takes screenshots, so run it in CI or on a virtual machine. It scans only
127.0.0.1. On Linux it needs xdotool and ImageMagick.
"""

import http.server
import os
import pathlib
import sqlite3
import subprocess
import sys
import threading
import time

TARGET = "127.0.0.1"
TEST_PORT = 8080
OPEN_SECONDS = 15
SCAN_TIMEOUT_SECONDS = 60


def run(*command):
    subprocess.run(command, check=True, timeout=60)


def powershell(script):
    run("powershell", "-NoProfile", "-Command", script)


class Windows:
    config = pathlib.Path(os.environ.get("APPDATA", ""))

    @staticmethod
    def type_target(pid):
        powershell(
            "$shell = New-Object -ComObject WScript.Shell;"
            f"if (-not $shell.AppActivate({pid})) {{ throw 'The window did not open' }};"
            f"Start-Sleep 1; $shell.SendKeys('^a'); $shell.SendKeys('{TARGET}');"
            "Start-Sleep 2; $shell.SendKeys('{ENTER}')"
        )

    @staticmethod
    def screenshot(path):
        powershell(
            "Add-Type -AssemblyName System.Windows.Forms, System.Drawing;"
            "$area = [Windows.Forms.Screen]::PrimaryScreen.Bounds;"
            "$image = New-Object Drawing.Bitmap $area.Width, $area.Height;"
            "$graphics = [Drawing.Graphics]::FromImage($image);"
            "$graphics.CopyFromScreen($area.Location, [Drawing.Point]::Empty, $area.Size);"
            f"$image.Save('{path}')"
        )


class MacOS:
    config = pathlib.Path.home() / "Library" / "Application Support"

    @staticmethod
    def type_target(pid):
        run(
            "osascript",
            "-e", 'tell application "System Events"',
            "-e", f"set frontmost of (first process whose unix id is {pid}) to true",
            "-e", "delay 1",
            "-e", 'keystroke "a" using command down',
            "-e", f'keystroke "{TARGET}"',
            "-e", "delay 2",
            "-e", "key code 36",
            "-e", "end tell",
        )

    @staticmethod
    def screenshot(path):
        run("screencapture", "-x", str(path))


class Linux:
    config = pathlib.Path(os.environ.get("XDG_CONFIG_HOME") or pathlib.Path.home() / ".config")

    @staticmethod
    def type_target(_pid):
        run("xdotool", "search", "--sync", "--name", "^CatNet$", "windowfocus")
        run("xdotool", "key", "ctrl+a")
        run("xdotool", "type", TARGET)
        time.sleep(2)
        run("xdotool", "key", "Return")

    @staticmethod
    def screenshot(path):
        run("import", "-window", "root", str(path))


SYSTEMS = {"win32": Windows, "darwin": MacOS, "linux": Linux}


def saved_scan(database):
    """Returns the open ports of the saved scan as text, or None while there is no scan."""
    if not database.exists():
        return None
    connection = sqlite3.connect(database)
    try:
        row = connection.execute(
            "SELECT devices.open_ports FROM devices JOIN scans ON scans.id = devices.scan_id"
            " WHERE scans.target = ? AND devices.ip = ?",
            (TARGET, TARGET),
        ).fetchone()
    except sqlite3.OperationalError:
        return None  # The app is still creating the database.
    finally:
        connection.close()
    return row and row[0]


def main():
    executable, folder = (pathlib.Path(argument).resolve() for argument in sys.argv[1:3])
    folder.mkdir(parents=True, exist_ok=True)
    system = SYSTEMS[sys.platform]
    database = system.config / "catnet" / "store.db"
    if saved_scan(database):
        sys.exit(f"{database} already has a scan of {TARGET}. Use a clean machine.")

    server = http.server.ThreadingHTTPServer((TARGET, TEST_PORT), http.server.BaseHTTPRequestHandler)
    threading.Thread(target=server.serve_forever, daemon=True).start()

    app = subprocess.Popen([str(executable)])
    try:
        time.sleep(OPEN_SECONDS)
        if app.poll() is not None:
            sys.exit(f"The app closed with code {app.returncode}")
        system.screenshot(folder / "start.png")
        system.type_target(app.pid)

        ports = None
        deadline = time.monotonic() + SCAN_TIMEOUT_SECONDS
        while ports is None and time.monotonic() < deadline:
            time.sleep(1)
            ports = saved_scan(database)
        time.sleep(2)
        system.screenshot(folder / "scan.png")
        if ports is None:
            sys.exit("The scan was not saved")
        if str(TEST_PORT) not in ports:
            sys.exit(f"Port {TEST_PORT} is open, but the scan found {ports}")
        print(f"The app scanned {TARGET} and found {ports}")
    finally:
        app.kill()


if __name__ == "__main__":
    main()
