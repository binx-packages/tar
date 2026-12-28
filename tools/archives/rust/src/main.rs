//! Makes an archive of random entries with the crate tar, in the ways that it writes:
//! its own long names, records of PAX, headers of GNU, ustar and the old kind.
//!
//!     cargo run --release 1 1500 > random.tar

use std::io::Write;
use tar::{Builder, EntryType, Header};

struct Random(u64);

impl Random {
    fn below(&mut self, n: u64) -> u64 {
        self.0 ^= self.0 << 13;
        self.0 ^= self.0 >> 7;
        self.0 ^= self.0 << 17;
        self.0 % n
    }

    fn name(&mut self) -> String {
        const PARTS: [&str; 9] = ["orders", "2026", "café", "a", "b c", "photos", "laval.csv", ".hidden", "日本"];
        let mut out = String::new();
        let most = 1 + self.below(12);
        for _ in 0..1 + self.below(most) {
            if !out.is_empty() {
                out.push('/');
            }
            if self.below(12) == 0 {
                out.push_str(&"long".repeat(40));
            } else {
                out.push_str(PARTS[self.below(9) as usize]);
            }
        }
        out
    }
}

fn main() {
    let args: Vec<u64> = std::env::args().skip(1).map(|a| a.parse().unwrap()).collect();
    let mut r = Random(args[0] * 0x9E37_79B9_7F4A_7C15 | 1);
    let mut b = Builder::new(Vec::new());
    for _ in 0..args[1] {
        let mut h = match r.below(4) {
            0 => Header::new_old(),
            1 => Header::new_ustar(),
            _ => Header::new_gnu(),
        };
        h.set_mode(r.below(0o1000) as u32);
        let most = if r.below(5) == 0 { 1 << 40 } else { 2000 };
        h.set_uid(r.below(most));
        h.set_gid(r.below(2000));
        h.set_mtime(r.below(1 << 34));
        if h.as_old().linkflag != [b'9'] && r.below(2) == 0 {
            let _ = h.set_username("orders");
            let _ = h.set_groupname("staff");
        }
        if let Some(g) = h.as_gnu_mut()
            && r.below(4) == 0
        {
            g.set_atime(1_790_000_000);
            g.set_ctime(1_790_000_001);
        }
        let name = r.name();
        match r.below(8) {
            0 => {
                h.set_entry_type(EntryType::Directory);
                h.set_size(0);
                b.append_data(&mut h, format!("{name}/"), &[][..]).unwrap();
            }
            1 => {
                h.set_entry_type(if r.below(2) == 0 { EntryType::Symlink } else { EntryType::Link });
                h.set_size(0);
                let target = r.name();
                b.append_link(&mut h, name, target).unwrap();
            }
            _ => {
                let size = r.below(1000) as usize;
                let data = format!("{:08x}", r.below(1 << 32)).repeat(125);
                h.set_size(size as u64);
                if r.below(4) == 0 {
                    let note = r.name();
                    b.append_pax_extensions([("comment", note.as_bytes()), ("mtime", &b"1790000000.25"[..])]).unwrap();
                }
                b.append_data(&mut h, name, &data.as_bytes()[..size]).unwrap();
            }
        }
    }
    std::io::stdout().write_all(&b.into_inner().unwrap()).unwrap();
}
