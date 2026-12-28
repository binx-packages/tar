#!/bin/sh
# The same work with this package, Go and Rust: three runs each, taking turns, the
# best of each kept. Needs Go, Rust and python3. BINX=another-binx ./run.sh builds
# with another compiler.
set -eu
cd "$(dirname "$0")"

binx=${BINX:-binx}
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

$binx build speed.bx -o "$dir/speed" >/dev/null
$binx build --unchecked speed.bx -o "$dir/tuned" >/dev/null
(cd go && go build -o "$dir/go" .)
(cd rust && nice cargo build --release --quiet --target-dir "${CARGO_TARGET_DIR:-$dir/target}")
rust=${CARGO_TARGET_DIR:-$dir/target}/release/tarbench
python3 archives.py "$dir/data"

uptime
for turn in 1 2 3; do
  nice "$dir/speed" "$dir/data" >> "$dir/all.txt"
  nice "$dir/tuned" "$dir/data" | sed 's/|tar|/|tar (tuned)|/' >> "$dir/all.txt"
  nice "$dir/go" "$dir/data" >> "$dir/all.txt"
  nice "$rust" "$dir/data" >> "$dir/all.txt"
done
uptime

python3 - "$dir/all.txt" <<'P'
import sys
best, counts = {}, {}
for line in open(sys.argv[1]):
    what, who, time, count = line.strip().split("|")
    best[what, who] = min(float(time), best.get((what, who), 1e12))
    if not what.startswith("write"):
        counts.setdefault(what, set()).add(count)
names = list(dict.fromkeys(w for _, w in best))
print("| µs | " + " | ".join(names) + " |")
print("|---" * (len(names) + 1) + "|")
for what in dict.fromkeys(w for w, _ in best):
    cells = [f"{best[what, n]:,.0f}" if (what, n) in best else "-" for n in names]
    print(f"| {what} | " + " | ".join(cells) + " |")
    if len(counts.get(what, [])) > 1:
        print(f"!! {what}: not the same answers: {counts[what]}")
P
