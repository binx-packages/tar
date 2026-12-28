// The same work as bench/speed.bx, with Go's archive/tar.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func us(what string, work func() int) {
	best := time.Hour
	count := 0
	for range 5 {
		start := time.Now()
		count = work()
		best = min(best, time.Since(start))
	}
	fmt.Printf("%s|Go|%f|%d\n", what, float64(best.Nanoseconds())/1000, count)
}

func list(r io.Reader, contents bool) int {
	t := tar.NewReader(r)
	sum := 0
	for {
		h, err := t.Next()
		if err == io.EOF {
			return sum
		}
		check(err)
		sum += len(h.Name) + int(h.Size)
		if contents {
			b := make([]byte, h.Size)
			_, err := io.ReadFull(t, b)
			check(err)
			if len(b) > 0 {
				sum += int(b[len(b)-1])
			}
		}
	}
}

func write(names []string, contents []byte) int {
	var out bytes.Buffer
	t := tar.NewWriter(&out)
	for _, name := range names {
		check(t.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(contents))}))
		_, err := t.Write(contents)
		check(err)
	}
	check(t.Close())
	return out.Len()
}

func main() {
	dir := os.Args[1]
	read := func(name string) []byte {
		b, err := os.ReadFile(dir + "/" + name)
		check(err)
		return b
	}
	small, pax, large, packed := read("small.tar"), read("pax.tar"), read("large.tar"), read("small.tar.gz")
	us("list 20,000 files", func() int { return list(bytes.NewReader(small), false) })
	us("list 20,000 files, PAX", func() int { return list(bytes.NewReader(pax), false) })
	us("read 20,000 files of 1 KB", func() int { return list(bytes.NewReader(small), true) })
	us("read a .tar.gz of them", func() int {
		z, err := gzip.NewReader(bytes.NewReader(packed))
		check(err)
		return list(z, true)
	})
	us("read 20,000 files from the disk", func() int {
		f, err := os.Open(dir + "/small.tar")
		check(err)
		defer f.Close()
		return list(bufio.NewReaderSize(f, 65536), true)
	})
	us("read a file of 100 MB", func() int { return list(bytes.NewReader(large), true) })

	var names, long []string
	for i := range 20_000 {
		name := fmt.Sprintf("orders/2026/%d/order-%d.csv", i%100, i)
		names = append(names, name)
		long = append(long, "commandes/montréal/"+name)
	}
	kb := []byte(strings.Repeat("x", 1_000))
	us("write 20,000 files of 1 KB", func() int { return write(names, kb) })
	us("write 20,000 files of 1 KB, PAX", func() int { return write(long, kb) })
	big := []byte(strings.Repeat("x", 100_000_000))
	us("write a file of 100 MB", func() int { return write([]string{"large.bin"}, big) })
}
