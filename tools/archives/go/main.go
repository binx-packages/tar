// Makes archives with Go's archive/tar, and says what Go reads in any archive.
//
//	go run . make 1 2000 > random.tar     an archive of 2000 random entries, from the seed 1
//	go run . read *.tar > go.txt          what is in these, one line for each entry
//
// tools/archives/make.sh runs it.
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// A name without spaces: what isn't a letter of ASCII is %, and two digits.
func escaped(s string) string {
	var out strings.Builder
	out.WriteByte('\'')
	for i := range len(s) {
		if s[i] <= ' ' || s[i] == '%' || s[i] > '~' {
			fmt.Fprintf(&out, "%%%02x", s[i])
		} else {
			out.WriteByte(s[i])
		}
	}
	return out.String()
}

// Nanoseconds since 1970, as near as 64 bits can say it.
func moment(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	s := min(max(t.Unix(), -9_223_372_035), 9_223_372_035)
	n := s * 1_000_000_000
	if s == t.Unix() {
		n += int64(t.Nanosecond())
	}
	return strconv.FormatInt(n, 10)
}

// Bytes of a file up to this size are read, and their sum written down.
const most = 5_000_000

func read(path string) {
	fmt.Printf("== %s\n", filepath.Base(path))
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	var from io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		from, err = gzip.NewReader(f)
		check(err)
	}
	t := tar.NewReader(from)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			fmt.Println("error")
			return
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		name := h.Name
		if h.Typeflag == tar.TypeDir && len(name) > 1 {
			name = strings.TrimRight(name, "/")
		}
		size := h.Size
		switch h.Typeflag {
		case tar.TypeLink, tar.TypeSymlink, tar.TypeChar, tar.TypeBlock, tar.TypeDir, tar.TypeFifo:
			size = 0
		}
		sum := "-"
		if size <= most {
			b, err := io.ReadAll(t)
			if err != nil {
				fmt.Println("error")
				return
			}
			s := sha256.Sum256(b)
			sum = hex.EncodeToString(s[:8])
		}
		fmt.Println(strings.Join([]string{
			strconv.Itoa(int(h.Typeflag)), escaped(name), strconv.FormatInt(size, 10), strconv.FormatInt(h.Mode, 10),
			strconv.Itoa(h.Uid), strconv.Itoa(h.Gid), escaped(h.Uname), escaped(h.Gname),
			moment(h.ModTime), moment(h.AccessTime), moment(h.ChangeTime), escaped(h.Linkname),
			strconv.FormatInt(h.Devmajor, 10), strconv.FormatInt(h.Devminor, 10), strings.ToLower(h.Format.String()), sum,
		}, " "))
	}
}

// ---------------------------------------------------------------- random ones

var parts = []string{"orders", "2026", "café", "Montréal", "a", "b c", "été", "photos", "laval.csv", ".hidden", "日本", "x\xff\xfe", "..", "long-" + strings.Repeat("n", 90)}

func name(r *rand.Rand, odd bool) string {
	var out []string
	for range 1 + r.Intn(1+r.Intn(12)) {
		p := parts[r.Intn(len(parts))]
		if !odd && (p == ".." || strings.Contains(p, "\xff")) {
			p = "plain"
		}
		out = append(out, p)
	}
	return strings.Join(out, "/")
}

func number(r *rand.Rand, small int64) int64 {
	switch r.Intn(6) {
	case 0:
		return 0
	case 1:
		return small + r.Int63n(1<<30)
	default:
		return r.Int63n(small)
	}
}

func random(seed int64, count int) {
	r := rand.New(rand.NewSource(seed))
	t := tar.NewWriter(os.Stdout)
	formats := []tar.Format{tar.FormatUnknown, tar.FormatPAX, tar.FormatGNU, tar.FormatUSTAR}
	flags := []byte{tar.TypeReg, tar.TypeReg, tar.TypeReg, tar.TypeReg, tar.TypeDir, tar.TypeLink, tar.TypeSymlink, tar.TypeChar, tar.TypeBlock, tar.TypeFifo}
	for made := 0; made < count; {
		format := formats[r.Intn(len(formats))]
		odd := r.Intn(4) == 0
		h := &tar.Header{
			Format:   format,
			Typeflag: flags[r.Intn(len(flags))],
			Name:     name(r, odd),
			Mode:     r.Int63n(0o10000),
			Uid:      int(number(r, 1000)),
			Gid:      int(number(r, 1000)),
			ModTime:  time.Unix(number(r, 1_800_000_000), 0),
		}
		if r.Intn(2) == 0 {
			h.Uname, h.Gname = []string{"lea", "léa", strings.Repeat("u", 40)}[r.Intn(3)], "staff"
		}
		var data []byte
		switch h.Typeflag {
		case tar.TypeReg:
			data = []byte(strings.Repeat(fmt.Sprintf("%08x", r.Uint32()), r.Intn(200)))
			data = data[:r.Intn(len(data)+1)]
			h.Size = int64(len(data))
		case tar.TypeDir:
			h.Name += "/"
		case tar.TypeLink, tar.TypeSymlink:
			h.Linkname = name(r, odd)
		case tar.TypeChar, tar.TypeBlock:
			h.Devmajor, h.Devminor = r.Int63n(300), r.Int63n(300)
		}
		if format == tar.FormatPAX {
			if r.Intn(2) == 0 {
				h.ModTime = h.ModTime.Add(time.Duration(r.Intn(1_000_000_000)))
			}
			if r.Intn(4) == 0 {
				h.AccessTime = time.Unix(-r.Int63n(1_000_000), r.Int63n(1_000_000_000))
				h.ChangeTime = time.Unix(r.Int63n(1_000_000), 0)
			}
			if r.Intn(4) == 0 {
				h.PAXRecords = map[string]string{"SCHILY.xattr.user.note": name(r, true), "comment": "a=b\nc"}
			}
		}
		if err := t.WriteHeader(h); err != nil {
			continue // this format has no room for it
		}
		_, err := t.Write(data)
		check(err)
		made++
	}
	check(t.Close())
}

func main() {
	if os.Args[1] == "make" {
		seed, err := strconv.ParseInt(os.Args[2], 10, 64)
		check(err)
		count, err := strconv.Atoi(os.Args[3])
		check(err)
		random(seed, count)
		return
	}
	for _, path := range os.Args[2:] {
		read(path)
	}
}
