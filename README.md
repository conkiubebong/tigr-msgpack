# tigr-msgpack

MessagePack encoder and decoder for Tigr over byte lists, with strict limits. It builds on the `Value`
tree of `tigr-binformat`, so integers over the full 64-bit range, float bit patterns (NaN payloads, -0.0),
byte strings, ill-formed UTF-8, ordered maps with any key type, extension values and timestamps all round trip.

## Capabilities

Install with `daomai install tigr-binformat-0.2.1` and then `daomai install tigr-msgpack` (installs do not pull dependencies) and import `tigr_msgpack`.
Verified on Windows x64 and Linux x64.

| Task | Public API |
| --- | --- |
| Encode a value, shortest form for every type | `mp_encode(v, max_depth=128) -> MpEncoded`, `mp_encode_into(out, v, max_depth)` |
| Decode exactly one value, or one value from the front of a buffer | `mp_decode(data, max_depth, max_items, max_bytes, strict_utf8) -> MpDecoded`, `mp_decode_prefix(data, start, ...)` |
| Streaming-style decoder object | `MpDecoder` |
| Timestamp extension (type -1) 32, 64 and 96 bit | `mp_timestamp(seconds, nanoseconds)`, `mp_timestamp_parse(v) -> MpTimestamp` |
| Error codes | `ERR_TRUNCATED`, `ERR_RESERVED`, `ERR_DEPTH`, `ERR_UTF8`, `ERR_LIMIT`, `ERR_TRAILING`, `ERR_UNSUPPORTED`, `ERR_RANGE`, `ERR_TIMESTAMP`, `error_name` |

## Example

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

doc = bf.v_map()
bf.map_put(doc, bf.v_str("compact"), bf.v_bool(True))
bf.map_put(doc, bf.v_str("schema"), bf.v_int(0))
enc = mp.mp_encode(doc)
assert enc.err == 0
print(bf.bytes_to_hex(enc.data))     # 82a7636f6d70616374c3a6736368656d6100

dec = mp.mp_decode(enc.data)
assert dec.err == 0 and bf.value_eq(doc, dec.value)
print(bf.value_to_text(dec.value))   # M2 s636f6d70616374 T s736368656d61 i0
```

## Design

* **Value tree, not reflection.** Tigr has no serde. A decoded document is a `tigr_binformat.Value`;
  `K_INT` / `K_UINT` keep `uint64` and `int64` apart exactly where msgpack does, `K_F32` / `K_F64` keep the float
  width, `K_STR` / `K_BYTES` keep str and bin distinct (str payloads are bytes: check `text_is_valid`),
  `K_EXT` carries the extension type and payload. Maps are ordered; repeated keys are preserved.
* **Shortest encoding**, as `rmp` and Go `msgpack` (`EncodeInt`) produce: positive fixint, uint 8/16/32/64,
  negative fixint, int 8/16/32/64, fixstr/str8/16/32, bin8/16/32, fixarray/array16/32, fixmap/map16/32,
  fixext 1/2/4/8/16 or ext 8/16/32. Floats keep the width of the value (`0xca` / `0xcb`). Decoding accepts any
  width of integer (a non-shortest `cd 00 01` is 1). The reserved byte `0xc1` is an error (`rmpv` reads it
  as nil; this module follows the specification and Go).
* **Bounded decoding.** Nesting depth (default 128), element count (16 777 216), input size (256 MiB). A
  declared array/map/str/bin/ext length is compared with the bytes left before anything is allocated, so
  `dd ff ff ff ff` fails with `ERR_LIMIT` at once. A stray byte after the value is `ERR_TRAILING` for
  `mp_decode`; `mp_decode_prefix` reports `consumed` instead.
* **Strict text by default.** `str` payloads must be UTF-8 (`ERR_UTF8`); pass `strict_utf8=False` to accept any
  bytes the way `rmpv` and Go `msgpack` do. This is the one deliberate difference from both libraries.
* **Sans-IO.** Pure functions from byte lists to values and back; framing and sockets are the caller's.
* **Errors are codes**, never exceptions; `error_name(code)` describes them. Kinds MessagePack cannot express
  (CBOR tags, simple values, integers below -2**63) fail the encoder with `ERR_UNSUPPORTED` / `ERR_RANGE`.

## API reference

| API | Behavior |
| --- | --- |
| `mp_encode(v, max_depth=128)` | `MpEncoded` with `err` and `data`. |
| `mp_encode_into(out, v, max_depth=128) -> int` | Append to `out`, return the error code. |
| `mp_decode(data, max_depth=128, max_items=16777216, max_bytes=268435456, strict_utf8=True)` | `MpDecoded` with `err`, `value`, `consumed`; whole input must be one value. |
| `mp_decode_prefix(data, start=0, max_depth, max_items, strict_utf8)` | Same for the value that starts at `start`; later bytes are ignored. |
| `mp_timestamp(seconds, nanoseconds) -> Value` | The shortest timestamp extension: 4 bytes when `nanoseconds` is 0 and `seconds` fits 32 bits unsigned, 8 bytes when `seconds` fits 34 bits, else 12. |
| `mp_timestamp_parse(v) -> MpTimestamp` | `ok`, `seconds` (signed in the 96-bit form), `nanoseconds`; rejects nanoseconds above 999 999 999 and wrong lengths. |

## Performance

Windows x64, DaoMai 0.2.4 native release build, one core, a document of 1000 maps with 6 keys each (92 727
bytes): encode about 54 MB/s, decode about 14 MB/s (each decoded node allocates one `Value`). Reproduce with
`tests/bench_msgpack.tg` (see its header).

## Test

```sh
daomai run --path . --path ../tigr-binformat tests/test_msgpack.tg                # 89 known-answer checks
powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1       # differential
```

The differential run (needs Rust and Go) generates 3959 random and edge-value cases (every integer
boundary, NaN payloads, header-boundary lengths, ext lengths 0..20, timestamps, non-string and repeated keys) and
7704 mutated inputs (truncation at every offset, byte flips, huge declared counts, reserved byte, trailing
bytes, depth 100) and compares with Rust `rmpv` 1.3.1 and Go `vmihailenco/msgpack` v5.4.1: byte-identical
encodings, identical decoded values, identical accept/reject decisions, 0 mismatches. Documented differences:
`rmpv` accepts `0xc1`; Go's `EncodeInt8..64` are not compact (the harness uses `EncodeInt`); invalid UTF-8
(strict by default here). Linux x64: the known-answer tests cross-built with `--target linux-x64` pass in WSL Debian.

## Origin

Implemented from the MessagePack specification (https://github.com/msgpack/msgpack/blob/master/spec.md).
Rust `rmpv`/`rmp` (MIT) and Go `vmihailenco/msgpack` (BSD-2-Clause) were studied for their behavior and are used
as oracles by the differential tests; no code was copied (see `tests/diff/UPSTREAM.txt` for versions).
Licensed under MIT or Apache-2.0 ([LICENSE-MIT](LICENSE-MIT), [LICENSE-APACHE](LICENSE-APACHE)). See [MODULE_MAP.md](MODULE_MAP.md).
