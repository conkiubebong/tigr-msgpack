# Decoding and limits

| Function | Reads |
| --- | --- |
| `mp_decode(data, max_depth=128, max_items=16777216, max_bytes=268435456, strict_utf8=True)` | The whole input as exactly one value. |
| `mp_decode_prefix(data, start=0, max_depth=128, max_items=16777216, strict_utf8=True)` | The value that begins at `start`; later bytes are ignored. |

Both return `MpDecoded` with `err`, `value` and `consumed` (the byte length of the value). When `err` is not 0,
`value` is nil. Pass a `start` between 0 and `len(data)`.

## Read concatenated values

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

def main() -> None:
    data = bf.hex_to_bytes("01a26869920203")
    pos: int = 0
    while pos < len(data):
        r = mp.mp_decode_prefix(data, pos)
        if r.err != mp.ERR_OK:
            print(mp.error_name(r.err))
            return
        print(bf.value_to_text(r.value))    # i1, then s6869, then A2 i2 i3
        pos += r.consumed

main()
```

The decoder works on bytes already in memory; reading from a file or socket is the caller's job. If you feed it a
partial message, see [incomplete input](troubleshooting.md#incomplete-input-reports-err_truncated-or-err_limit).

## Untrusted input

| Limit | Default | Applies to | Error |
| --- | --- | --- | --- |
| `max_depth` | 128 | nested arrays and maps | `ERR_DEPTH` |
| `max_items` | 16 777 216 | elements of one array, or entries of one map (not the total) | `ERR_LIMIT` |
| `max_bytes` | 256 MiB | size of the input, `mp_decode` only | `ERR_LIMIT` |

A declared length is also compared with the bytes that remain, before anything is allocated for it. For an array
or map that does not fit the result is `ERR_LIMIT`; for str, bin or ext it is `ERR_TRUNCATED`.

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

def main() -> None:
    huge = mp.mp_decode(bf.hex_to_bytes("ddffffffff"))
    print(mp.error_name(huge.err))      # length or count limit exceeded

    deep = mp.mp_decode(bf.hex_to_bytes("91919100"), max_depth=2)
    print(mp.error_name(deep.err))      # nesting too deep

    two = mp.mp_decode([1, 2])
    print(mp.error_name(two.err))       # bytes after the value

main()
```

## Text that is not UTF-8

By default a `str` payload must be UTF-8 (`ERR_UTF8`). With `strict_utf8=False` any bytes are accepted, as Rust
`rmpv` and Go `msgpack` do; check `bf.text_is_valid(value)` before treating them as text.

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

def main() -> None:
    data = bf.hex_to_bytes("a1ff")
    print(mp.error_name(mp.mp_decode(data).err))    # invalid UTF-8 in str
    r = mp.mp_decode(data, strict_utf8=False)
    assert r.err == mp.ERR_OK
    print(bf.text_is_valid(r.value))                # False

main()
```

## What you get back

Integers of any width are accepted, shortest or not (`cd 00 01` is 1). Unsigned values from 2**63 up are
`K_UINT` (the 64-bit pattern); everything else is `K_INT`. Floats keep their width (`K_F32`, `K_F64`), str and bin
stay distinct (`K_STR`, `K_BYTES`), `K_EXT` holds the type in `i` and the payload in `b`, and maps keep order and
repeated keys. The reserved byte `0xc1` is an error.

## `MpDecoder`

`MpDecoder(data, start, end)` is the object behind the two functions. `value(0)` reads one value at `pos` and
advances it; check `err` afterwards. `max_depth`, `max_items` and `strict_utf8` are fields. The first error
sticks, so do not reuse a decoder that failed.

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

def main() -> None:
    data: list[int] = [1, 2]
    d = mp.MpDecoder(data, 0, len(data))
    first = d.value(0)
    second = d.value(0)
    assert d.err == mp.ERR_OK
    print(bf.value_to_text(first), bf.value_to_text(second))    # i1 i2

main()
```
