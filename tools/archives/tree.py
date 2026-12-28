"""A folder of random things for the programs that make archives of folders:
python3 tree.py FOLDER SEED COUNT"""

import os
import random
import sys

top, seed, count = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
r = random.Random(seed)
parts = ["orders", "2026", "café", "Montréal", "a", "b c", "photos", "laval.csv", ".hidden", "日本", "long-" * 30]
files = []
os.makedirs(top)
os.chdir(top)
for i in range(count):
    folder = "/".join(r.choice(parts) for _ in range(r.randrange(5))) or "."
    os.makedirs(folder, exist_ok=True)
    path = f"{folder}/{i}-{r.choice(parts)}"
    kind = r.randrange(12)
    if kind == 0:
        os.symlink(r.choice(files) if files and r.random() < 0.7 else "../" * 40 + "x" * r.randrange(1, 120), path)
        os.utime(path, (1_790_000_000 + i, 1_790_000_000 + i), follow_symlinks=False)
        continue
    if kind == 1 and files:
        os.link(r.choice(files), path)
        continue
    if kind == 2:
        os.mkfifo(path)
    elif kind == 3:
        # A file with holes: what is written is in some of its blocks of 4 KB.
        with open(path, "wb") as f:
            for block in range(r.randrange(1, 40)):
                if r.randrange(3) == 0:
                    f.seek(block * 4096)
                    f.write(b"%08x" % r.randrange(2**32) * 512)
            f.truncate(max(f.tell(), r.randrange(160_000)))
    else:
        with open(path, "wb") as f:
            f.write((b"%08x" % r.randrange(2**32) * 300)[: r.randrange(2000)])
        files.append(path)
    os.chmod(path, r.choice([0o644, 0o600, 0o755, 0o777, 0o400]))
    os.utime(path, ns=(1_790_000_000_000_000_000 + r.randrange(10**15),) * 2)
