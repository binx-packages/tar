"""What Python finds in an archive, in the lines of make.bx, or what is in a folder
where another program put it: python3 check.py ARCHIVE|FOLDER EXPECTED [without-link-dates]"""

import hashlib
import os
import stat
import sys
import tarfile

KINDS = {tarfile.DIRTYPE: "folder", tarfile.SYMTYPE: "link", tarfile.LNKTYPE: "hard-link"}


def digest(data):
    return hashlib.sha256(data).hexdigest()[:16]


expected = open(sys.argv[2], encoding="utf-8").read().splitlines()
wrong = 0


def compare(got, line):
    global wrong
    if got != line:
        wrong += 1
        if wrong < 5:
            print(f"  got      {got}\n  expected {line}")


if os.path.isdir(sys.argv[1]):
    os.chdir(sys.argv[1])
    for line in expected:
        kind, name, size, mode, owner, user, changed, target, sum_ = line.split("|")
        s = os.lstat(name)
        if kind == "hard-link":
            compare(str(os.path.samefile(name, target)), "True")
            continue
        got = "folder" if stat.S_ISDIR(s.st_mode) else "link" if stat.S_ISLNK(s.st_mode) else "file"
        data = open(name, "rb").read() if got == "file" else b""
        if got == "link" and len(sys.argv) > 3:
            changed = str(int(s.st_mtime))  # busybox leaves the dates of links
        compare(
            f"{got}|{len(data)}|{'-' if got == 'link' else format(stat.S_IMODE(s.st_mode), 'o').zfill(3)}|{int(s.st_mtime)}"
            f"|{os.readlink(name) if got == 'link' else ''}|{digest(data) if got == 'file' else '-'}",
            f"{kind}|{size}|{mode}|{changed}|{target}|{sum_}",
        )
else:
    members = tarfile.open(sys.argv[1]).getmembers()
    if len(members) != len(expected):
        print(f"  {len(members)} entries, not {len(expected)}")
        wrong += 1
    t = tarfile.open(sys.argv[1])
    for m, line in zip(t, expected):
        kind = KINDS.get(m.type, "file")
        data = t.extractfile(m).read() if kind == "file" else b""
        mode = "-" if kind == "link" else format(m.mode, "o").zfill(3)
        compare(
            f"{kind}|{m.name}|{len(data)}|{mode}|{m.uid}|{m.uname}|{int(m.mtime)}|{m.linkname}|{digest(data) if kind == 'file' else '-'}",
            line,
        )
print("ok" if wrong == 0 else f"{wrong} wrong")
sys.exit(wrong > 0)
