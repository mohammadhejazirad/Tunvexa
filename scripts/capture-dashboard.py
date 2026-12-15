"""Render a fresh, empty development workspace captured from an isolated tmux."""
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time

from PIL import Image, ImageDraw, ImageFont

cols, rows = 110, 30
cw, ch = 11, 23
default_bg = (11, 20, 37)
default_fg = (241, 245, 249)
fonts = [ImageFont.truetype(f"DejaVuSansMono{suffix}.ttf", 18) for suffix in ("", "-Bold")]


def capture(binary):
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        tmux = ["tmux", "-S", root / "tmux.sock", "-f", "/dev/null"]
        subprocess.run([*tmux, "new-session", "-d", "-x", str(cols), "-y", str(rows),
                        "-s", "dashboard", "env", "-u", "NO_COLOR", "TERM=xterm-256color",
                        "COLORTERM=truecolor", binary, "--portable", "--data-dir", root / "empty"],
                       check=True)
        try:
            for _ in range(50):
                time.sleep(0.1)
                data = subprocess.check_output([*tmux, "capture-pane", "-pt", "dashboard", "-e"], text=True)
                if "DISCONNECTED" in data and "Vault locked" in data and "38;2;" in data:
                    return data
            raise TimeoutError("Expected an empty, disconnected color dashboard")
        finally:
            subprocess.run([*tmux, "send-keys", "-t", "dashboard", "q"], check=True)
            for _ in range(30):
                if not subprocess.run([*tmux, "has-session"], capture_output=True).returncode:
                    time.sleep(0.05)
                    continue
                break


def render(data, output):
    image = Image.new("RGB", (cols*cw, rows*ch), default_bg)
    draw = ImageDraw.Draw(image)
    bold, fg, bg = False, default_fg, default_bg
    for y, line in enumerate(data.splitlines()):
        x = 0
        for part in re.split(r"(\x1b\[[0-9;]*m)", line):
            if part.startswith("\x1b"):
                code = [int(n) for n in part[2:-1].split(";")]
                if code == [0]:
                    bold, fg, bg = False, default_fg, default_bg
                elif code == [1]:
                    bold = True
                elif code[0] == 38:
                    fg = tuple(code[2:])
                elif code[0] == 48:
                    bg = tuple(code[2:])
                elif code == [39]:
                    fg = default_fg
                elif code == [49]:
                    bg = default_bg
                else:
                    raise ValueError("Unexpected color instruction")
                continue
            for char in part:
                count = 8-x % 8 if char == "\t" else 1
                draw.rectangle((x*cw, y*ch, (x+count)*cw-1, (y+1)*ch-1), fill=bg)
                if char != "\t":
                    draw.text((x*cw, y*ch+1), char, font=fonts[bold], fill=fg)
                x += count
        assert x <= cols
    image.save(output)


if __name__ == "__main__":
    render(capture(Path(sys.argv[1]).absolute()), sys.argv[2])
