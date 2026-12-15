# tigr_msgpack

MessagePack encoder and decoder for Tigr over byte lists (`list[int]`), with bounded decoding. Values are the
`Value` tree of `tigr_binformat`, so 64-bit integers, float bit patterns, byte strings, ordered maps with any
key type, extension values and timestamps round trip. Verified on Windows x64 and Linux x64.

## Install

`daomai install` does not pull dependencies, so install both:

```sh
daomai install tigr_binformat-0.3.0
daomai install tigr_msgpack
```

## Quick start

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

## Imports

| Import | Gives | Page |
| --- | --- | --- |
| `msgpack` | the whole API; main import, available from the release after v0.1.0 | [documentation](msgpack/docs/README.md) |
| `tigr_msgpack` | the same API; the import in v0.1.0, and it stays | [documentation](msgpack/docs/README.md) |

## Documentation

- [Encoding](msgpack/docs/encoding.md)
- [Decoding and limits](msgpack/docs/decoding.md)
- [Timestamps](msgpack/docs/timestamps.md)
- [Errors and troubleshooting](msgpack/docs/troubleshooting.md)
- [Architecture](msgpack/docs/developers/architecture.md), [testing and performance](msgpack/docs/developers/testing.md)

Licensed under MIT or Apache-2.0 ([LICENSE-MIT](msgpack/LICENSE-MIT), [LICENSE-APACHE](msgpack/LICENSE-APACHE)).
See the [module map](msgpack/MODULE_MAP.md).
