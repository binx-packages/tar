"""The archives that the benchmarks read: python3 archives.py FOLDER"""

import gzip
import io
import os
import random
import sys
import tarfile

folder = sys.argv[1]
os.makedirs(folder, exist_ok=True)
random.seed(1)


def small(path, form, prefix):
    with tarfile.open(path, "w", format=form) as t:
        for i in range(20_000):
            m = tarfile.TarInfo(f"{prefix}orders/2026/{i % 100}/order-{i}.csv")
            line = f"{i},Laval,{random.randrange(10**6)}\n"
            data = (line * (1_000 // len(line) + 1))[:1_000].encode()
            m.size, m.mode, m.mtime = len(data), 0o644, 1_790_000_000 + i
            m.uname, m.gname = "orders", "staff"
            t.addfile(m, io.BytesIO(data))


small(f"{folder}/small.tar", tarfile.USTAR_FORMAT, "")
small(f"{folder}/pax.tar", tarfile.PAX_FORMAT, "commandes/montréal/")
with open(f"{folder}/small.tar", "rb") as f, gzip.open(f"{folder}/small.tar.gz", "wb", 6) as g:
    g.write(f.read())
with tarfile.open(f"{folder}/large.tar", "w", format=tarfile.USTAR_FORMAT) as t:
    m = tarfile.TarInfo("large.bin")
    m.size = 100_000_000
    t.addfile(m, io.BytesIO(random.randbytes(m.size)))
