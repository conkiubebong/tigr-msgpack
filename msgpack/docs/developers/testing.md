# Testing and performance

Run from the repository root, with a `tigr-binformat` checkout next to it. The tests are in the repository, not
in the installed package.

## Known-answer tests

```sh
daomai run --path . --path ../tigr-binformat tests/test_msgpack.tg    # 89 checks
```

On Linux x64 the same file has been cross-built from Windows and run in WSL Debian.

## Differential test

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1
```

It needs Rust (with a linker; MinGW gcc on Windows) and Go. The script has machine-specific default paths;
override them with the environment variables `DAOMAI`, `RUSTUP_HOME`, `CARGO_HOME`, `MINGW_BIN` and
`TIGR_BINFORMAT`.

It generates 3959 random and edge-value cases (integer boundaries, NaN payloads, header-boundary lengths, ext
lengths, timestamps, non-string and repeated keys) and 7704 mutated inputs (truncation, byte flips, huge declared
counts, the reserved byte, trailing bytes, deep nesting), and compares with Rust `rmpv` 1.3.1 and Go
`vmihailenco/msgpack` v5.4.1. The run passes with 0 mismatches: identical encodings, decoded values and
accept/reject decisions, apart from these documented differences:

- `rmpv` accepts `0xc1` as nil;
- invalid UTF-8 in `str` is rejected by default here (the comparison uses `strict_utf8=False`);
- Go's `EncodeInt8..64` are not compact, so the harness uses `EncodeInt`.

## Performance

Measured on Windows x64 with a DaoMai 0.2.4 native release build, one core, on a document of 1000 maps with 6 keys
each (92 727 bytes): encode about 54 MB/s, decode about 14 MB/s (each decoded node allocates one `Value`).

```sh
daomai build tests/bench_msgpack.tg --path . --path ../tigr-binformat --release -o bench
./bench 200 encode
./bench 200 decode
```

The program prints the encoded size and the bytes processed; time the run to get MB/s.
