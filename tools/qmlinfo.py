import glob
import os
import re
import sys


def components(path):
    with open(path) as f:
        text = f.read()
    # split on top-level "    Component {" lines
    parts = re.split(r"(?m)^    Component \{\n", text)
    for part in parts[1:]:
        m = re.search(r'name: "([^"]+)"', part)
        if not m:
            continue
        yield m.group(1), part


def summarize(part):
    out = []
    for m in re.finditer(
        r"(?m)^        (Property|Method|Signal|EnumName) \{([^{}]*(?:\{[^{}]*\}[^{}]*)*)\}",
        part,
    ):
        kind, body = m.group(1), m.group(2)
        name = re.search(r'name: "([^"]+)"', body)
        name = name.group(1) if name else "?"
        if kind == "Property":
            t = re.search(r'type: "([^"]+)"', body)
            ro = "readonly " if "isReadonly: true" in body else ""
            out.append(f"{ro}{name}:{t.group(1) if t else '?'}")
        elif kind == "Method":
            ps = re.findall(r'Parameter \{ name: "([^"]+)"; type: "([^"]+)"', body)
            out.append(f"{name}(" + ", ".join(f"{a}:{b}" for a, b in ps) + ")")
        elif kind == "Signal":
            ps = re.findall(r'Parameter \{ name: "([^"]+)"; type: "([^"]+)"', body)
            out.append(f"SIG {name}(" + ", ".join(f"{a}:{b}" for a, b in ps) + ")")
        else:
            vals = re.findall(r'name: "([^"]+)"; value: (\d+)', body)
            out.append(f"ENUM {name}{{{','.join(f'{a}={b}' for a, b in vals)}}}")
    return out


def quickshell_qml():
    """The Quickshell QML directory: QUICKSHELL_QML, or the newest in the store."""
    override = os.environ.get("QUICKSHELL_QML")
    if override:
        return override
    found = glob.glob("/nix/store/*-quickshell-*/lib/qt-6/qml/Quickshell/")
    if not found:
        sys.exit(
            "no quickshell in /nix/store; set QUICKSHELL_QML to its qml/Quickshell directory"
        )
    return max(found, key=os.path.getmtime)


Q = quickshell_qml()
files = {
    "io": Q + "Io/quickshell-io.qmltypes",
    "core": Q + "quickshell-core.qmltypes",
    "win": Q + "_Window/quickshell-window.qmltypes",
    "wl": Q + "Wayland/quickshell-wayland.qmltypes",
    "ls": Q + "Wayland/_WlrLayerShell/quickshell-wayland-layershell.qmltypes",
}
if len(sys.argv) < 3 or sys.argv[1] not in files:
    sys.exit(f"usage: {sys.argv[0]} <{'|'.join(files)}> <Component[,Component...]>")
which = sys.argv[1]
want = sys.argv[2].split(",")
for name, part in components(files[which]):
    if name.split("::")[-1] in want:
        print(f"--- {name}")
        for line in summarize(part):
            print("   ", line)
