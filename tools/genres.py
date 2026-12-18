#!/usr/bin/env python3
"""Generate the Windows resources (icon, version info, manifest) as .syso files.

Go links any rsrc_windows_<arch>.syso that sits next to the package, so a plain
`go build` produces an exe with an icon in Explorer, a proper name and
description in Task Manager, and a manifest. Standard library only.

    python3 tools/genres.py --version 0.2.0
"""
import argparse
import re
import struct
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
RT_ICON, RT_GROUP_ICON, RT_VERSION, RT_MANIFEST = 3, 14, 16, 24
LANG_EN_US = 0x0409

COMPANY = "dubroit"
PRODUCT = "zuNoteIT"
DESCRIPTION = "zuNoteIT - shared note and file tray for your own devices"
COPYRIGHT = "Copyright (c) 2026 dubroit"


# ---------- icon resources ----------

def icon_resources(ico: bytes):
    count = struct.unpack_from("<H", ico, 4)[0]
    group = struct.pack("<HHH", 0, 1, count)
    res = []
    for i in range(count):
        w, h, cc, _res, planes, bpp, size, off = struct.unpack_from("<BBBBHHII", ico, 6 + 16 * i)
        res.append((RT_ICON, i + 1, LANG_EN_US, ico[off:off + size]))
        group += struct.pack("<BBBBHHIH", w, h, cc, 0, planes, bpp, size, i + 1)
    res.append((RT_GROUP_ICON, 1, LANG_EN_US, group))
    return res


# ---------- version info ----------

def pad4(b: bytes) -> bytes:
    return b + b"\0" * ((-len(b)) % 4)


def node(key: str, value: bytes = b"", vlen: int = 0, text: bool = True, children=()):
    """One VS_VERSIONINFO node. Padding is counted from the start of the node
    (including its length field), so every node starts on a 4-byte boundary."""
    buf = struct.pack("<HHH", 0, vlen, 1 if text else 0) + (key + "\0").encode("utf-16-le")
    buf = pad4(buf)
    buf += value
    for c in children:
        buf = pad4(buf)
        buf += c
    return struct.pack("<H", len(buf)) + buf[2:]


def string_entry(key: str, value: str) -> bytes:
    data = (value + "\0").encode("utf-16-le")
    return node(key, data, len(value) + 1, True)


def numeric_version(version: str):
    """'0.2.0' or '0.2.0-beta1' -> [0, 2, 0, 0]"""
    nums = [int(n) for n in re.findall(r"\d+", version.split("-")[0])]
    return (nums + [0, 0, 0, 0])[:4]


def version_info(version: str) -> bytes:
    parts = numeric_version(version)
    ms = (parts[0] << 16) | parts[1]
    ls = (parts[2] << 16) | parts[3]
    fixed = struct.pack("<13I", 0xFEEF04BD, 0x00010000, ms, ls, ms, ls, 0x3F, 0, 0x00040004, 1, 0, 0, 0)
    ver4 = ".".join(str(p) for p in parts)
    strings = [
        ("CompanyName", COMPANY),
        ("FileDescription", DESCRIPTION),
        ("FileVersion", ver4),
        ("InternalName", "zunoteit"),
        ("LegalCopyright", COPYRIGHT),
        ("OriginalFilename", "zunoteit.exe"),
        ("ProductName", PRODUCT),
        ("ProductVersion", version),
    ]
    table = node("040904B0", b"", 0, True, [string_entry(k, v) for k, v in strings])
    sfi = node("StringFileInfo", b"", 0, True, [table])
    var = node("Translation", struct.pack("<HH", 0x0409, 0x04B0), 4, False)
    vfi = node("VarFileInfo", b"", 0, True, [var])
    return node("VS_VERSION_INFO", fixed, len(fixed), False, [sfi, vfi])


MANIFEST = """<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="dubroit.zuNoteIT" version="{ver4}" processorArchitecture="*"/>
  <description>zuNoteIT</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}}"/>
      <supportedOS Id="{{1f676c76-80e1-4239-95bb-83d0f6d0da78}}"/>
      <supportedOS Id="{{4a2f28e3-53b9-4441-ba9c-d69d4a4a6e38}}"/>
      <supportedOS Id="{{35138b9a-5d96-4fbd-8e2d-a2440225f93a}}"/>
    </application>
  </compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness>
    </windowsSettings>
  </application>
</assembly>
"""


# ---------- .rsrc section and COFF wrapper ----------

def build_rsrc(resources):
    """Return (section bytes, offsets of the OffsetToData fields to relocate)."""
    names = {}
    for t, n, _lang, _data in resources:
        names.setdefault(t, set()).add(n)
    types = sorted(names)
    by_key = {(t, n): (lang, data) for t, n, lang, data in resources}

    off = 16 + 8 * len(types)
    type_dir = {}
    for t in types:
        type_dir[t] = off
        off += 16 + 8 * len(names[t])
    name_dir, entry_off = {}, {}
    for t in types:
        for n in sorted(names[t]):
            name_dir[(t, n)] = off
            off += 16 + 8
    for t in types:
        for n in sorted(names[t]):
            entry_off[(t, n)] = off
            off += 16
    blob_off = {}
    for t in types:
        for n in sorted(names[t]):
            off = (off + 3) & ~3
            blob_off[(t, n)] = off
            off += len(by_key[(t, n)][1])
    total = (off + 3) & ~3

    buf = bytearray(total)

    def directory(at, entries):
        struct.pack_into("<IIHHHH", buf, at, 0, 0, 0, 0, 0, len(entries))
        for i, (ident, target) in enumerate(entries):
            struct.pack_into("<II", buf, at + 16 + 8 * i, ident, target)

    directory(0, [(t, 0x80000000 | type_dir[t]) for t in types])
    relocs = []
    for t in types:
        directory(type_dir[t], [(n, 0x80000000 | name_dir[(t, n)]) for n in sorted(names[t])])
        for n in sorted(names[t]):
            lang, data = by_key[(t, n)]
            directory(name_dir[(t, n)], [(lang, entry_off[(t, n)])])
            # OffsetToData holds the blob's offset; the relocation turns it into an RVA.
            struct.pack_into("<IIII", buf, entry_off[(t, n)], blob_off[(t, n)], len(data), 0, 0)
            relocs.append(entry_off[(t, n)])
            buf[blob_off[(t, n)]:blob_off[(t, n)] + len(data)] = data
    return bytes(buf), relocs


def coff(machine: int, reloc_type: int, section: bytes, relocs) -> bytes:
    raw_ptr = 20 + 40
    reloc_ptr = raw_ptr + len(section)
    sym_ptr = reloc_ptr + 10 * len(relocs)
    header = struct.pack("<HHIIIHH", machine, 1, 0, sym_ptr, 2, 0, 0)
    sect = struct.pack("<8sIIIIIIHHI", b".rsrc", 0, 0, len(section), raw_ptr, reloc_ptr, 0,
                       len(relocs), 0, 0x40300040)
    rel = b"".join(struct.pack("<IIH", r, 0, reloc_type) for r in relocs)
    symbol = struct.pack("<8sIhHBB", b".rsrc", 0, 1, 0, 3, 1)
    aux = struct.pack("<IHHIHBBBB", len(section), len(relocs), 0, 0, 0, 0, 0, 0, 0)
    strtab = struct.pack("<I", 4)
    return header + sect + section + rel + symbol + aux + strtab


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--version", default="0.2.0")
    ap.add_argument("--out-dir", default=str(ROOT))
    a = ap.parse_args()

    ico = (ROOT / "assets" / "zunoteit.ico").read_bytes()
    parts = numeric_version(a.version)
    ver4 = ".".join(str(p) for p in parts)
    resources = icon_resources(ico)
    resources.append((RT_VERSION, 1, LANG_EN_US, version_info(a.version)))
    resources.append((RT_MANIFEST, 1, LANG_EN_US, MANIFEST.format(ver4=ver4).encode("utf-8")))
    section, relocs = build_rsrc(resources)

    out = Path(a.out_dir)
    for arch, machine, rtype in (("amd64", 0x8664, 3), ("arm64", 0xAA64, 2)):
        path = out / f"rsrc_windows_{arch}.syso"
        path.write_bytes(coff(machine, rtype, section, relocs))
        print(f"wrote {path.name} ({path.stat().st_size} bytes)")


if __name__ == "__main__":
    main()
