// Differential harness: tigr_msgpack against rmpv / rmp.
// Usage: diff_rs <workdir>   (reads cases.txt, edge.txt, edge_utf8.txt; writes rs_cases.txt, rs_edge.txt, rs_edge_utf8.txt)
use rmpv::{decode::read_value, encode::write_value, Integer, Value};
use std::fmt::Write as _;
use std::fs;
use std::io::Cursor;

fn hex(b: &[u8]) -> String {
    let mut s = String::with_capacity(b.len() * 2);
    for x in b {
        let _ = write!(s, "{:02x}", x);
    }
    s
}

fn unhex(s: &str) -> Option<Vec<u8>> {
    if s.len() % 2 != 0 {
        return None;
    }
    let mut v = Vec::with_capacity(s.len() / 2);
    let b = s.as_bytes();
    let mut i = 0;
    while i < b.len() {
        let h = (b[i] as char).to_digit(16)?;
        let l = (b[i + 1] as char).to_digit(16)?;
        v.push((h * 16 + l) as u8);
        i += 2;
    }
    Some(v)
}

enum ParseErr {
    Skip, // token with no rmpv form (X, m, P) or an invalid UTF-8 string
    Bad(String),
}

fn parse(toks: &mut std::slice::Iter<&str>) -> Result<Value, ParseErr> {
    let t = *toks.next().ok_or_else(|| ParseErr::Bad("eof".into()))?;
    let (c, rest) = t.split_at(1);
    let bad = |m: &str| ParseErr::Bad(format!("{}: {}", m, t));
    match c {
        "N" => Ok(Value::Nil),
        "T" => Ok(Value::Boolean(true)),
        "F" => Ok(Value::Boolean(false)),
        "i" => Ok(Value::Integer(Integer::from(rest.parse::<i64>().map_err(|_| bad("int"))?))),
        "u" => Ok(Value::Integer(Integer::from(rest.parse::<u64>().map_err(|_| bad("uint"))?))),
        "f" => {
            let b = unhex(rest).ok_or_else(|| bad("hex"))?;
            let a: [u8; 4] = b.try_into().map_err(|_| bad("f len"))?;
            Ok(Value::F32(f32::from_bits(u32::from_be_bytes(a))))
        }
        "d" => {
            let b = unhex(rest).ok_or_else(|| bad("hex"))?;
            let a: [u8; 8] = b.try_into().map_err(|_| bad("d len"))?;
            Ok(Value::F64(f64::from_bits(u64::from_be_bytes(a))))
        }
        "s" => {
            let b = unhex(rest).ok_or_else(|| bad("hex"))?;
            match String::from_utf8(b) {
                Ok(s) => Ok(Value::String(s.into())),
                Err(_) => Err(ParseErr::Skip),
            }
        }
        "b" => Ok(Value::Binary(unhex(rest).ok_or_else(|| bad("hex"))?)),
        "A" => {
            let n: usize = rest.parse().map_err(|_| bad("A"))?;
            let mut v = Vec::new();
            let mut skip = false;
            for _ in 0..n {
                match parse(toks) {
                    Ok(x) => v.push(x),
                    Err(ParseErr::Skip) => skip = true,
                    Err(e) => return Err(e),
                }
            }
            if skip { Err(ParseErr::Skip) } else { Ok(Value::Array(v)) }
        }
        "M" => {
            let n: usize = rest.parse().map_err(|_| bad("M"))?;
            let mut v = Vec::new();
            let mut skip = false;
            for _ in 0..n {
                let k = parse(toks);
                let x = parse(toks);
                match (k, x) {
                    (Ok(k), Ok(x)) => v.push((k, x)),
                    (Err(ParseErr::Bad(m)), _) | (_, Err(ParseErr::Bad(m))) => return Err(ParseErr::Bad(m)),
                    _ => skip = true,
                }
            }
            if skip { Err(ParseErr::Skip) } else { Ok(Value::Map(v)) }
        }
        "E" => {
            let (ty, h) = rest.split_once(':').ok_or_else(|| bad("E"))?;
            let ty: i8 = ty.parse().map_err(|_| bad("E type"))?;
            Ok(Value::Ext(ty, unhex(h).ok_or_else(|| bad("hex"))?))
        }
        "X" | "m" | "P" => {
            if c == "X" {
                let _ = parse(toks); // consume the tagged value to keep the stream in step
            }
            Err(ParseErr::Skip)
        }
        _ => Err(bad("token")),
    }
}

fn dump(v: &Value, out: &mut Vec<String>) {
    match v {
        Value::Nil => out.push("N".into()),
        Value::Boolean(true) => out.push("T".into()),
        Value::Boolean(false) => out.push("F".into()),
        Value::Integer(i) => {
            if let Some(x) = i.as_i64() {
                out.push(format!("i{}", x));
            } else {
                out.push(format!("u{}", i.as_u64().unwrap()));
            }
        }
        Value::F32(x) => out.push(format!("f{:08x}", x.to_bits())),
        Value::F64(x) => out.push(format!("d{:016x}", x.to_bits())),
        Value::String(s) => out.push(format!("s{}", hex(s.as_bytes()))),
        Value::Binary(b) => out.push(format!("b{}", hex(b))),
        Value::Array(a) => {
            out.push(format!("A{}", a.len()));
            for x in a {
                dump(x, out);
            }
        }
        Value::Map(m) => {
            out.push(format!("M{}", m.len()));
            for (k, x) in m {
                dump(k, out);
                dump(x, out);
            }
        }
        Value::Ext(t, b) => out.push(format!("E{}:{}", t, hex(b))),
    }
}

fn notation(v: &Value) -> String {
    let mut o = Vec::new();
    dump(v, &mut o);
    o.join(" ")
}

/// Decode exactly one value; the whole input must be consumed.
fn decode_exact(data: &[u8]) -> Option<Value> {
    let mut cur = Cursor::new(data);
    let v = read_value(&mut cur).ok()?;
    if cur.position() as usize != data.len() {
        return None;
    }
    Some(v)
}

fn main() {
    let dir = std::env::args().nth(1).expect("workdir");
    let p = |n: &str| format!("{}/{}", dir, n);

    // ---- cases
    let cases = fs::read_to_string(p("cases.txt")).expect("cases.txt");
    let mut out = Vec::new();
    let (mut checks, mut skipped, mut enc_bad, mut dec_bad) = (0, 0, 0, 0);
    for (n, line) in cases.lines().enumerate() {
        let mut cols = line.split('\t');
        let (note, mp) = match (cols.next(), cols.next()) {
            (Some(a), Some(b)) => (a, b),
            _ => continue,
        };
        let toks: Vec<&str> = note.split(' ').collect();
        let mut it = toks.iter();
        let v = match parse(&mut it) {
            Ok(v) => v,
            Err(ParseErr::Skip) => {
                skipped += 1;
                out.push("-".to_string());
                continue;
            }
            Err(ParseErr::Bad(m)) => {
                println!("rs-parse line {}: {}", n + 1, m);
                out.push("-".to_string());
                continue;
            }
        };
        checks += 1;
        let mut buf = Vec::new();
        write_value(&mut buf, &v).unwrap();
        let h = hex(&buf);
        out.push(h.clone());
        if mp != "-" && h != mp {
            enc_bad += 1;
            if enc_bad <= 20 {
                println!("MISMATCH rs-enc line {}: {} tigr={} rmpv={}", n + 1, trunc(note), trunc(mp), trunc(&h));
            }
        }
        if mp != "-" {
            match unhex(mp).and_then(|b| decode_exact(&b)) {
                Some(d) => {
                    let got = notation(&d);
                    if got != note {
                        dec_bad += 1;
                        if dec_bad <= 20 {
                            println!("MISMATCH rs-dec line {}: want={} got={}", n + 1, trunc(note), trunc(&got));
                        }
                    }
                }
                None => {
                    dec_bad += 1;
                    if dec_bad <= 20 {
                        println!("MISMATCH rs-dec line {}: rmpv rejected tigr bytes {}", n + 1, trunc(mp));
                    }
                }
            }
        }
    }
    fs::write(p("rs_cases.txt"), out.join("\n") + "\n").unwrap();
    println!("SUMMARY rs-enc checks={} mismatches={} (skipped={})", checks, enc_bad, skipped);
    println!("SUMMARY rs-dec checks={} mismatches={}", checks, dec_bad);

    // ---- edge decisions
    for (inp, outp) in [("edge.txt", "rs_edge.txt"), ("edge_utf8.txt", "rs_edge_utf8.txt")] {
        let text = match fs::read_to_string(p(inp)) {
            Ok(t) => t,
            Err(_) => continue,
        };
        let mut o = Vec::new();
        for line in text.lines() {
            let line = line.trim();
            match unhex(line).and_then(|b| decode_exact(&b)) {
                Some(v) => o.push(format!("OK\t{}", notation(&v))),
                None => o.push("ERR".to_string()),
            }
        }
        fs::write(p(outp), o.join("\n") + "\n").unwrap();
        println!("rs: {} lines from {}", o.len(), inp);
    }
}

fn trunc(s: &str) -> String {
    if s.len() > 160 { format!("{}...({} chars)", &s[..160], s.len()) } else { s.to_string() }
}
