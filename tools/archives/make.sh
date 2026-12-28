#!/bin/sh
# Makes tests/data/archives and tests/data/expected.txt.gz again: archives by Go, Rust,
# GNU tar, bsdtar and Python, and what Go's reader finds in each. Needs Go, Rust,
# python3, git, and Docker for a Linux with GNU tar.
set -eu
cd "$(dirname "$0")"

out=$PWD/../../tests/data/archives
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
rm -rf "$out"
mkdir -p "$out"

# Go's own test files.
go=$(go env GOROOT)/src/archive/tar/testdata
cp "$go"/*.tar "$out"
for name in "$go"/*.bz2; do
  bzcat "$name" | gzip -9n > "$out/$(basename "$name" .bz2).gz"
done

# And those of Rust's crate.
git clone -q --depth 1 https://github.com/alexcrichton/tar-rs "$dir/tar-rs"
for name in "$dir"/tar-rs/tests/archives/*.tar; do
  gzip -9n < "$name" > "$out/rust-$(basename "$name").gz"
done

(cd go && go build -o "$dir/go" .)
(cd rust && cargo build --release --quiet --target-dir "${CARGO_TARGET_DIR:-$dir/target}")
"$dir/go" make 1 1200 | gzip -9n > "$out/random-go.tar.gz"
"${CARGO_TARGET_DIR:-$dir/target}/release/archives" 1 1200 | gzip -9n > "$out/random-rust.tar.gz"

# A folder, by programs that people have.
cp tree.py "$dir"
docker run --rm -v "$dir:/work" debian:bookworm sh -euc '
  apt-get update -qq >/dev/null && apt-get install -qqy python3 libarchive-tools busybox >/dev/null 2>&1
  python3 /work/tree.py /tree 7 250
  cd /tree
  for format in v7 oldgnu gnu ustar posix; do
    tar -c --format=$format -f /work/gnutar-$format.tar . 2>/dev/null || true
  done
  for version in 0.0 0.1 1.0; do
    tar -cS --format=posix --sparse-version=$version -f /work/gnutar-holes-$version.tar .
  done
  tar -cS --format=gnu -f /work/gnutar-holes-gnu.tar .
  tar -cS --format=oldgnu -f /work/gnutar-holes-oldgnu.tar .
  for format in ustar pax gnutar; do
    bsdtar -c --format $format -f /work/bsdtar-$format.tar . 2>/dev/null || true
  done
  busybox tar -cf /work/busybox.tar .
  python3 - <<P
import tarfile
for name in "USTAR", "PAX", "GNU":
    with tarfile.open(f"/work/python-{name.lower()}.tar", "w", format=getattr(tarfile, name + "_FORMAT")) as t:
        for part in ("orders", "photos") if name == "USTAR" else (".",):
            try:
                t.add(part)
            except ValueError:
                pass
P
  chmod a+r /work/*.tar
'
for name in "$dir"/*.tar; do
  gzip -9n < "$name" > "$out/$(basename "$name").gz"
done

"$dir/go" read "$out"/* | gzip -9n > "$out/../expected.txt.gz"
ls -l "$out" | awk '{sum += $5} END {print sum, "bytes"}'
