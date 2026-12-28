// The same work as bench/speed.bx, with the crate tar.
use flate2::read::MultiGzDecoder;
use std::io::{BufReader, Read};
use std::time::Instant;

fn us(what: &str, mut work: impl FnMut() -> usize) {
    let mut best = f64::MAX;
    let mut count = 0;
    for _ in 0..5 {
        let start = Instant::now();
        count = work();
        best = best.min(start.elapsed().as_nanos() as f64 / 1000.0);
    }
    println!("{what}|Rust|{best}|{count}");
}

fn list(r: impl Read, contents: bool) -> usize {
    let mut sum = 0;
    for e in tar::Archive::new(r).entries().unwrap() {
        let mut e = e.unwrap();
        sum += e.path_bytes().len() + e.size() as usize;
        if contents {
            let mut b = Vec::with_capacity(e.size() as usize);
            e.read_to_end(&mut b).unwrap();
            sum += *b.last().unwrap_or(&0) as usize;
        }
    }
    sum
}

fn write(names: &[String], contents: &[u8]) -> usize {
    let mut t = tar::Builder::new(Vec::new());
    for name in names {
        let mut h = tar::Header::new_gnu();
        h.set_size(contents.len() as u64);
        h.set_mode(0o644);
        t.append_data(&mut h, name, contents).unwrap();
    }
    t.into_inner().unwrap().len()
}

fn main() {
    let dir = std::env::args().nth(1).unwrap();
    let read = |name: &str| std::fs::read(format!("{dir}/{name}")).unwrap();
    let (small, pax, large, packed) = (read("small.tar"), read("pax.tar"), read("large.tar"), read("small.tar.gz"));
    us("list 20,000 files", || list(&small[..], false));
    us("list 20,000 files, PAX", || list(&pax[..], false));
    us("read 20,000 files of 1 KB", || list(&small[..], true));
    us("read a .tar.gz of them", || list(MultiGzDecoder::new(&packed[..]), true));
    us("read 20,000 files from the disk", || {
        list(BufReader::with_capacity(65536, std::fs::File::open(format!("{dir}/small.tar")).unwrap()), true)
    });
    us("read a file of 100 MB", || list(&large[..], true));

    let names: Vec<String> = (0..20_000).map(|i| format!("orders/2026/{}/order-{i}.csv", i % 100)).collect();
    // Without the accent: the crate writes such names in GNU's way, which is less work than PAX.
    let long: Vec<String> = names.iter().map(|n| format!("commandes/montréal/{n}")).collect();
    let kb = vec![b'x'; 1_000];
    us("write 20,000 files of 1 KB", || write(&names, &kb));
    us("write 20,000 files of 1 KB, PAX", || write(&long, &kb));
    let big = vec![b'x'; 100_000_000];
    us("write a file of 100 MB", || write(&["large.bin".to_string()], &big));
}
