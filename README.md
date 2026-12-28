# tar

Archives of files and folders (`.tar`, `.tar.gz`), read and written, for [BinX](https://binx-lang.org). In memory or as a stream: it looks at no disk and asks for no permission. In PHP this is `PharData`.

```binx
import tar

// Reading one, packed with gzip or not
let archive = tar.open(data)
for e in archive.entries {
  print("{e.name} {e.size}")
}
let text = archive.read_text("orders/laval.csv")

// Writing one
var w = tar.writer()
w.add_text("orders/laval.csv", "id,total\n1,14.37\n")
let bytes = w.finish()
```

- **Every format that programs write**: ustar, PAX, GNU, the old V7 and star, with long names, large files and files with holes. The same answers as Go's own reader for 79 archives of Go, Rust, GNU tar, bsdtar, busybox and Python.
- **Made for archives of strangers**: limits that are on by default, names and links that are checked for you, and damage that is always an error, never a crash.
- **Any size**: an archive larger than the memory is read or written one entry after the other.
- **Fast**: 20,000 files are listed in 10 ms, as with Rust and more than three times as fast as with Go.
- **No permission.** To put an archive on a disk, or to pack a folder, take [tarball](https://github.com/binx-packages/tarball): it uses this package.

## Installing

```sh
binx add github.com/binx-packages/tar
```

It needs a BinX with private fields.

## Contents

- [Reading](#reading)
- [Archives of strangers](#archives-of-strangers)
- [Limits on size](#limits-on-size)
- [Archives of any size](#archives-of-any-size)
- [Writing](#writing)
- [An entry](#an-entry)
- [Formats](#formats)
- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Speed](#speed)
- [How it works](#how-it-works)
- [Limits](#limits)
- [Tests](#tests)

## Reading

`tar.open(bytes)` takes a `.tar` or a `.tar.gz` that is in memory. It fails when the archive is damaged, cut short, or over a limit.

| | |
|---|---|
| `archive.entries` | All that is in it, in order: a list of [entries](#an-entry) |
| `archive.find(name)` | The entry with this name, or `none`. If there are several, the last one: that's the one that stays on a disk |
| `archive.by_name()` | All of them in a `Map`, for many questions: `find` looks at one after the other |
| `archive.read(name)` | The contents of a file, as `Bytes`. A hard link gives those of its file |
| `archive.read_text(name)` | The same as a `String`; fails if it isn't UTF-8 |
| `archive.contents(entry)` | The contents of one of `entries` |
| `archive.globals` | What PAX says of the whole archive, as the comment of `git archive` |

## Archives of strangers

A name in an archive is only a text, and whoever made the archive chose it. `../../.ssh/authorized_keys` is a name too. **Don't join `e.name` to a folder of yours.** Ask the entry where it belongs:

```binx
for e in archive.entries {
  match e.place() {
    some(path) -> print("{path}: {e.stays_inside() ? "fine" : "a link that leaves the folder"}")
    none -> print("{e.name}: not in this folder")
  }
}
```

| | |
|---|---|
| `e.place()` | The path inside a folder, made simple: `./a//b` is `a/b`, and `""` is the folder itself. `none` for a name that is empty, starts with `/`, has `..` in it or a 0 byte |
| `e.stays_inside()` | For a link: whether it leads to something in the same folder. For the others: `true` |
| `e.problem()` | Why it can't go into a folder, for its name or for where it leads: `""` when it can |

A link may go up only at its start, and only as far as it's deep in the archive: `../logo.png` is fine at `photos/a`, and `../../x` isn't. `b/../x` is refused, because where it leads depends on whether `b` is a link itself.

This is enough for showing an archive, or for keeping its files in a database or a bucket. **It isn't enough for writing to a disk**: there, something else can turn a folder into a link between your check and your write. That's what [tarball](https://github.com/binx-packages/tarball) is for.

What `open` and `stream` refuse by themselves, always with `Invalid` and the byte where it is:

| Refused | Why |
|---|---|
| A header whose sum is wrong, or with letters where a number goes | It's damaged |
| A size under 0, or over a petabyte | Nobody has such a file: the header is damaged, or somebody tries to break a sum |
| An archive that ends in the middle of something | It's cut short |
| One empty block, and then something | An archive ends with two. Some programs stop at the first and others go on, so what is after it can be hidden from one of them |
| A folder (a name with `/` at its end) of a file's kind, with contents | Programs don't agree on whether the contents are the next header |
| A 0 byte in the names that PAX says | Programs in C stop at it: they see another name |
| A list of parts that goes back, overlaps or passes the end of the file | A file with holes that makes no sense |
| More than 100 headers about one entry | Programs write three at most |

## Limits on size

A `.tar.gz` of 10 KB can hold 10 MB of zeros, and a header of 512 bytes can say that a file has a terabyte of holes. So there are limits from the start:

```binx
let archive = tar.open_with(data, tar.Reading(entries: 1_000, total_size: 50 * tar.MB))
```

| `tar.Reading(...)` | Default | |
|---|---|---|
| `entries` | `100_000` | Files, folders and links together |
| `entry_size` | 1 GB | Of one file |
| `total_size` | 4 GB | Of all files together |
| `name_size` | `4_096` | Bytes of a name, or of where a link leads |
| `header_size` | 1 MB | All that is said before one entry: names, attributes, the list of its parts |
| `memory` | 256 MB | What `open` unpacks from gzip, and what one file with holes becomes |
| `joined` | `false` | Reads archives that are one after the other in the same bytes, as `cat a.tar b.tar` makes them. If not, it stops where the first one ends |

`0` is no limit. The error of a limit names the setting to raise, and has it in `e.fields["limit"]`. `tar.KB`, `tar.MB` and `tar.GB` are there to write them.

## Archives of any size

`tar.stream(source)` reads one entry after the other, and keeps no more than a few blocks. `source` is any function that gives the next bytes, up to a number of them, and `none` at the end: `file.read_block` is one.

```binx
import fs
import tar

let file = fs.open("backup.tar.gz")       // fs.open unpacks gzip while it reads
var archive = tar.stream(file.read_block)
while true {
  archive = archive.next()
  let e = match archive.entry {
    some(e) -> e
    none -> break
  }
  if e.name.ends_with(".csv") {
    archive = archive.rest()
    print("{e.name}: {archive.part.len()} bytes")
  }
}
file.close()
```

A reader is a value, like everything in BinX: each call gives the next one, so write `archive = archive.next()`.

| | |
|---|---|
| `tar.stream(source)`, `tar.stream_with(source, settings)` | A reader, before the first entry |
| `r.next()` | Goes to the next entry, whether this one was read or not. It's in `r.entry`: `none` at the end |
| `r.read(count)` | The next bytes of the entry, `count` at most, in `r.part`: empty at its end |
| `r.rest()` | All that is left of the entry, in `r.part`. It obeys `memory` |
| `r.read_data(count)` | As `read`, without the zeros of a file with holes. `r.part_at` says where the bytes belong |
| `r.globals()` | What PAX said of all entries so far |
| `r.skipping(jump)` | For a file that isn't packed: what isn't read is skipped with `jump`, so a list of a large archive takes no time |

```binx
let file = fs.open_raw("backup.tar")
var archive = tar.stream(file.read_block).skipping(fn(count) => file.seek(file.position() + count))
```

## Writing

```binx
var w = tar.writer_with(tar.Writing(gzip: true))       // a .tar.gz
w.add_text("orders/laval.csv", "id,total\n1,14.37\n")
w.add("photos/pont.jpg", photo)
w.folder("empty")
w.link("latest.csv", "orders/laval.csv")
w.add_entry(tar.Entry("bin/sync.sh", mode: tar.mode("755"), changed: time.now()), script)
let bytes = w.finish()
```

What goes wrong, as a name that no archive should have, is kept until `finish`, which gives it. `w.problem` has it before that.

| | |
|---|---|
| `w.add(name, bytes)`, `w.add_text(name, text)` | A file |
| `w.folder(name)` | A folder. Those of the files need no entry |
| `w.link(name, target)` | A symbolic link, with the path that is written in it |
| `w.hard_link(name, first)` | A second name for a file that is already in the archive |
| `w.add_entry(entry, bytes)` | An [entry](#an-entry) with its permissions, dates and all |
| `w.start(entry)`, `w.write(bytes)` | A file in pieces. With its `size` in the entry, nothing is kept; without it, the pieces wait in memory, because the size goes first |
| `w.globals(records)` | Something about all entries that come |
| `w.finish()` | The archive, from `tar.writer()` |
| `w.close()` | Ends an archive that goes somewhere, from `tar.writer_to(sink)` |

`tar.writer_to(sink)` gives the bytes to a function while they are made, so an archive can be larger than the memory:

```binx
let file = fs.create("backup.tar")
var w = tar.writer_to(file.write_block)
w.start(tar.Entry("numbers.csv", size: 3_000_000_000))
// ... w.write(piece), as often as it takes
w.close()
file.close()
```

| `tar.Writing(...)` | Default | |
|---|---|---|
| `format` | `Auto` | The simplest that has room. Or `tar.Ustar`, `tar.Pax`, `tar.Gnu`, `tar.V7`, which fail when something doesn't fit |
| `gzip`, `level` | `false`, `6` | Packs it. 1 is the quickest, 9 the smallest |
| `changed` | 1970 | The date of entries without one. A fixed one gives the same bytes every time |
| `exact_times` | `false` | Keeps parts of a second, `read_at` and `status_changed` |
| `any_name` | `false` | Allows names as `/etc/hosts` and `../x` |
| `piece` | 1 MB | How many bytes go to `sink` at a time |

## An entry

| `tar.Entry(...)` | Default | |
|---|---|---|
| `name` | | Without a `/` at the end, for a folder too |
| `kind` | `tar.File` | `Folder`, `Link`, `HardLink`, `CharDevice`, `BlockDevice`, `Pipe`, or `Other`, with its letter in `flag` |
| `size` | `-1` | In bytes. A writer takes -1 as "not known yet" |
| `mode` | `-1` | Permissions: `tar.mode("755")`. -1 is 644, and 755 for a folder |
| `changed` | 1970 | A `time.Time` |
| `target` | `""` | Where a link leads |
| `owner`, `group`, `owner_name`, `group_name` | `0`, `""` | |
| `read_at`, `status_changed` | `none` | |
| `major`, `minor` | `0` | Of a device |
| `records` | `[]` | What PAX says more: `tar.Record(key, bytes)` |
| `parts` | `none` | The parts of a file with holes: `tar.Part(at, size)`. All else is zeros |

And what a read one has: `format`, `at` and `data_at` (where its header and its contents start in the archive), `stored` (how many bytes the archive has of it).

| | |
|---|---|
| `e.is_file()`, `e.is_folder()` | |
| `e.permissions()` | `"644"` |
| `e.place()`, `e.raw_place()` (as bytes), `e.stays_inside()`, `e.problem()` | See [archives of strangers](#archives-of-strangers) |
| `e.record(key)` | What PAX says under this key, or `none` |
| `e.attributes()` | The attributes that a disk keeps beside a file (`user.comment`) |
| `e.raw()`, `e.raw_target()` | The names as bytes. A name that isn't UTF-8 has `�` in `name` |
| `e.with_raw(bytes)`, `e.with_raw_target(bytes)` | The entry with such a name |

A file with holes, as the disk of a virtual machine, is written with only what is in it:

```binx
let e = tar.Entry("disk.img", parts: [tar.Part(0, 4_096), tar.Part(1_048_576, 512)])
w.add_entry(e, contents)      // all the contents, zeros too; only the parts are written
```

Parts start at multiples of 512, and only the last one may end elsewhere.

## Formats

`Auto` writes what the most programs can read: `ustar` while it's enough, and PAX when something doesn't fit. Files with holes are written as GNU does, which all but the oldest programs read.

| | ustar | PAX | GNU | V7 |
|---|---|---|---|---|
| Names | 100 bytes, or 255 when there is a `/` at the right place | any | any | 100 |
| Letters over ASCII | no | yes | as bytes | no |
| Largest file | 8 GB | any | any | 8 GB |
| Parts of a second, attributes | no | yes | no | no |
| Files with holes | no | yes | yes | no |

## Compared with Go and Rust

Go is the standard library's `archive/tar` (1.25), Rust the crate `tar` 0.4.47. What they do on a disk (`AddFS`, `unpack`, `append_dir_all`) is compared in [tarball](https://github.com/binx-packages/tarball).

| | tar | Go | Rust |
|---|---|---|---|
| Reads ustar, GNU, V7 | yes | yes | yes |
| Reads the dates and names of PAX and star | yes | yes | gives PAX's records; the entry's date is that of the header |
| Reads files with holes: GNU, and PAX 0.0, 0.1, 1.0 | all | all | GNU |
| Writes ustar, PAX, GNU | yes, chosen by itself | yes, chosen by itself | GNU by itself; PAX records by hand |
| Writes V7 | yes | no | yes |
| Writes files with holes | yes, GNU and PAX | no | GNU, from a file on a disk |
| Larger than the memory, reading and writing | yes | yes | yes |
| A file whose size isn't known yet | waits in memory | no | yes, when the output can go back |
| Jumps over what isn't read | yes | yes, with a `Seeker` | yes, `entries_with_seek` |
| Several archives in one file | `joined: true` | no | `set_ignore_zeros` |
| `.tar.gz` | by itself | with `compress/gzip` | with the crate flate2 |
| Limits on entries and sizes | yes, on by default | only 1 MB of names and records | no |
| Says where a name belongs, and where a link leads | yes | `ErrInsecurePath` for names, if you turn it on | in `unpack` |
| Headers as they are, the ones about others too | no | no | `raw(true)` |

| There | Here |
|---|---|
| `tar.NewReader(r)`, `Next()`, `io.ReadAll(tr)` | `tar.stream(source)`, `r = r.next()`, `r.rest()` |
| `tar.NewWriter(w)`, `WriteHeader(h)`, `Write(b)`, `Close()` | `tar.writer_to(sink)`, `w.start(entry)`, `w.write(b)`, `w.close()` |
| `h.PAXRecords["comment"]` | `e.record("comment")` |
| `Archive::new(r).entries()?` | `tar.open(bytes).entries`, or `tar.stream(source)` |
| `Builder::new(vec)`, `append_data(&mut header, path, data)`, `into_inner()` | `tar.writer()`, `w.add_entry(entry, data)`, `w.finish()` |
| `header.set_mode(0o755)` | `tar.Entry(name, mode: tar.mode("755"))` |
| `new PharData($f)`, `$phar["a.txt"]->getContent()` | `tar.open(bytes)`, `archive.read("a.txt")` |

## Speed

On an Apple M1 with macOS, in microseconds: less is better. "Tuned" is `binx build --unchecked`. Three runs of each, taking turns, the best one kept: `bench/run.sh`. Other programs were running, on 8 cores (a load of 24 at the start and 19 at the end), so expect a tenth more or less.

| µs | tar | tar (tuned) | Go | Rust |
|---|---|---|---|---|
| list 20,000 files | 9,515 | 8,011 | 35,128 | 9,764 |
| list 20,000 files, PAX | 24,643 | 19,662 | 78,302 | 27,061 |
| read 20,000 files of 1 KB | 11,016 | 9,081 | 39,486 | 10,991 |
| read a .tar.gz of them | 30,185 | 28,941 | 52,156 | 24,258 |
| read 20,000 files from the disk | 16,692 | 14,902 | 39,081 | 13,434 |
| read a file of 100 MB | 3,881 | 3,557 | 6,182 | 5,087 |
| write 20,000 files of 1 KB | 22,656 | 19,293 | 21,197 | 8,301 |
| write 20,000 files of 1 KB, PAX | 53,192 | 45,897 | 58,362 | 9,303 |
| write a file of 100 MB | 11,262 | 12,083 | 6,004 | 12,019 |

Go 1.25.4, and Rust 1.100.1 with flate2 for gzip. All found the same names, sizes and bytes.

- **Reading** takes as long as in Rust, and a third of Go's time. From gzip or a file, Rust is a quarter faster.
- **Writing small files** takes as long as in Go, and nearly three times as long as in Rust.
- **PAX**: Rust writes long names in GNU's way, which is less to write than PAX.
- **One large file in memory** is written half as fast as in Go: its bytes are copied once more at the end. `tar.writer_to` doesn't copy them.

## How it works

- An archive is a line of blocks of 512 bytes: a header, the contents, the next header. Before a header there can be others that only say something about it. One function reads them, from the bytes that are there, or says how many more it takes: `open` and `stream` are the same reader.
- Contents aren't copied when an archive is opened: each entry knows where its own are.
- The header says a size, and nothing is ever reserved for it before the bytes have come.

## Limits

- **No disk.** Permissions, dates and links are read and written here, and put on a disk by [tarball](https://github.com/binx-packages/tarball).
- **Only gzip.** For bzip2, xz and Zstandard the error says which it is. Unpack them first.
- **A `.tar.gz` that goes somewhere is in several gzip parts**, one for each `piece`, because BinX's gzip packs whole texts. Programs read them as one, `gunzip`, GNU tar and Go too; in Rust, take `MultiGzDecoder` and not `GzDecoder`. `finish` gives one part.
- **A name, a target or a size that is said of all entries is ignored** (in `archive.globals` you still see it): programs don't agree on it. Dates and owners are used.
- **Dates** go from 1677 to 2262, as `time.Time` has them. What is outside becomes the nearest.
- **Star's own way of files with holes** is refused, as it is in Go. Star is read, never written.
- **Archives over several disks** (`tar --multi-volume`) and GNU's lists of what was deleted come as entries of the kind `Other`.
- **No raw headers**: the ones that say something about others aren't given. `e.records` has what they say.
- **`find` looks at one entry after the other.** For many questions, keep `by_name()`.

## Tests

`./test.sh` runs the tests and requires every line of the package to run. Some of what they do:

- **79 archives** against what Go's reader finds in them, byte for byte: the test files of Go and of Rust's crate, 2,400 random entries written by both, and a random folder packed by GNU tar (ten ways), bsdtar (three), busybox and Python (three). Read whole, and 700 bytes at a time. `tools/archives` makes them again.
- **Random damage**: 6,000 archives in each run, with headers whose sums were made right again. `open` and `stream` always find the same, or both refuse.
- **Every limit and every refusal** above.
- **Read by the others**: `tools/check` writes random archives with this package, in every format. 12,000 entries were read alike by Go and Python, and put on a disk alike by GNU tar and bsdtar (and busybox, for ustar).

## License

[Apache License, Version 2.0](LICENSE). [NOTICE](NOTICE) names what the tests use from others.
