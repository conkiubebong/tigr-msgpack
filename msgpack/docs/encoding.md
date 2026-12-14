# Encoding

| Function | Result |
| --- | --- |
| `mp_encode(v, max_depth=128)` | `MpEncoded` with `err` and `data`. `data` is empty when `err` is not 0. |
| `mp_encode_into(out, v, max_depth=128)` | Appends to `out` and returns the error code. On error `out` may hold a partial value. |

The value tree comes from `tigr_binformat`:

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

def main() -> None:
    row = bf.v_array()
    bf.array_push(row, bf.v_nil())
    bf.array_push(row, bf.v_int(-33))
    bf.array_push(row, bf.v_f64(1.5))
    bf.array_push(row, bf.v_bytes([1, 2, 3]))
    bf.array_push(row, bf.v_ext(5, [255]))

    enc = mp.mp_encode(row)
    assert enc.err == mp.ERR_OK
    print(bf.bytes_to_hex(enc.data))    # 95c0d0dfcb3ff8000000000000c403010203d405ff

    out: list[int] = []
    assert mp.mp_encode_into(out, bf.v_int(1)) == mp.ERR_OK
    assert mp.mp_encode_into(out, bf.v_str("a")) == mp.ERR_OK
    print(bf.bytes_to_hex(out))         # 01a161

main()
```

## What each kind becomes

| `Value` kind | MessagePack form |
| --- | --- |
| `K_NIL`, `K_BOOL` | nil, false, true |
| `K_INT`, `K_UINT` | positive fixint, uint 8/16/32/64, negative fixint, int 8/16/32/64 |
| `K_F32`, `K_F64` | float 32 (`0xca`), float 64 (`0xcb`); the width of the value is kept |
| `K_STR` | fixstr, str 8/16/32 |
| `K_BYTES` | bin 8/16/32 |
| `K_ARRAY` | fixarray, array 16/32 |
| `K_MAP` | fixmap, map 16/32; entry order and repeated keys are kept |
| `K_EXT` | fixext 1/2/4/8/16, ext 8/16/32 |

Integers and lengths always use the shortest form, as Rust `rmp` and Go `msgpack` (`EncodeInt`) do.

The encoder does not check that a `K_STR` holds UTF-8. A value made with `v_str` does; one made with
`v_str_bytes` holds whatever bytes you gave it, and the default decoder rejects it if they are not UTF-8.

## What cannot be encoded

CBOR tags and simple values fail with `ERR_UNSUPPORTED`. Integers below -2**63 and extension types outside
-128..127 fail with `ERR_RANGE`. Arrays and maps nested more than `max_depth` levels fail with `ERR_DEPTH`.
See [troubleshooting](troubleshooting.md).
