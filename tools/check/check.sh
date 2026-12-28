#!/bin/sh
# Random archives of this package, read by Go and Python, and put on a disk by GNU
# tar, bsdtar and busybox: all of them must find what was put in. Needs Go, python3
# and Docker. ./check.sh 500
set -eu
cd "$(dirname "$0")"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

${BINX:-binx} build make.bx -o "$dir/make" >/dev/null
(cd ../archives/go && go build -o "$dir/go" .)
cp check.py "$dir"
for format in auto pax gnu ustar; do
  "$dir/make" $format "${1:-500}" "$dir/$format.tar" "$dir/$format.txt"
  echo "$format, Python: $(python3 "$dir/check.py" "$dir/$format.tar" "$dir/$format.txt")"
  "$dir/go" read "$dir/$format.tar" > "$dir/$format.go"
  if grep -q '^error' "$dir/$format.go"; then echo "$format, Go: refused"; fi
  # Go's lines have the same sums, in the same order.
  awk '!/^==/ && ($1 == 48 || $1 == 83) {print $NF}' "$dir/$format.go" > "$dir/a"
  awk -F'|' '$1 == "file" {print $9}' "$dir/$format.txt" > "$dir/b"
  cmp "$dir/a" "$dir/b" && echo "$format, Go: ok"
done
"$dir/make" auto 200 "$dir/packed.tar.gz" "$dir/packed.txt"
echo "packed, Python: $(python3 "$dir/check.py" "$dir/packed.tar.gz" "$dir/packed.txt")"

docker run --rm -e LANG=C.UTF-8 -v "$dir:/work:ro" debian:bookworm sh -euc '
  apt-get update -qq >/dev/null && apt-get install -qqy python3 libarchive-tools busybox >/dev/null 2>&1
  for format in auto pax gnu ustar packed; do
    file=/work/$format.tar
    [ $format = packed ] && file=/work/packed.tar.gz
    for program in tar bsdtar "busybox tar"; do
      # busybox knows neither holes nor the records of PAX.
      [ "$program" = "busybox tar" ] && [ $format != ustar ] && continue
      rm -rf /out && mkdir /out
      $program -xpf $file -C /out
      echo "$format, $program: $(python3 /work/check.py /out /work/$format.txt $([ "$program" = "busybox tar" ] && echo without-link-dates))"
    done
  done
'
