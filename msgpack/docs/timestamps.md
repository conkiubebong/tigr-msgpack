# Timestamps

MessagePack defines extension type -1 as a timestamp.

| Function | Result |
| --- | --- |
| `mp_timestamp(seconds, nanoseconds)` | A `Value` holding the shortest timestamp extension. |
| `mp_timestamp_parse(v)` | `MpTimestamp` with `ok`, `seconds`, `nanoseconds`. |

`mp_timestamp` picks the payload:

- 4 bytes when `nanoseconds` is 0 and `seconds` fits 32 bits unsigned;
- 8 bytes when `seconds` is from 0 to 2**34 - 1;
- 12 bytes otherwise, including negative `seconds`.

It does not validate `nanoseconds`; keep it in 0..999999999. `mp_timestamp_parse` sets `ok` to `False` for a value
that is not extension -1, for a payload that is not 4, 8 or 12 bytes, and for nanoseconds above 999999999.

```tigr
import tigr_msgpack as mp
import tigr_binformat as bf

def main() -> None:
    enc = mp.mp_encode(mp.mp_timestamp(1700000000, 0))
    print(bf.bytes_to_hex(enc.data))        # d6ff6553f100

    dec = mp.mp_decode(enc.data)
    t = mp.mp_timestamp_parse(dec.value)
    assert t.ok
    print(t.seconds, t.nanoseconds)         # 1700000000 0

    before = mp.mp_timestamp_parse(mp.mp_timestamp(-1, 500))
    print(before.ok, before.seconds, before.nanoseconds)    # True -1 500

main()
```
