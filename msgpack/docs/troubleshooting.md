# Errors and troubleshooting

Errors are integer codes, never exceptions. `error_name(code)` describes them.

| Code | `error_name` | Returned when |
| --- | --- | --- |
| `ERR_OK` (0) | ok | success |
| `ERR_TRUNCATED` (1) | truncated input | the input ends inside a value |
| `ERR_RESERVED` (2) | reserved type byte 0xc1 | decoding `0xc1` |
| `ERR_DEPTH` (3) | nesting too deep | arrays or maps nested past `max_depth` |
| `ERR_UTF8` (4) | invalid UTF-8 in str | strict decoding of a non-UTF-8 `str` |
| `ERR_LIMIT` (5) | length or count limit exceeded | `max_items`, `max_bytes`, a container count larger than the remaining bytes, or encoding 2**32 elements or bytes |
| `ERR_TRAILING` (6) | bytes after the value | `mp_decode` only |
| `ERR_UNSUPPORTED` (7) | value kind has no MessagePack form | encoding a CBOR tag or simple value |
| `ERR_RANGE` (8) | integer outside MessagePack range | encoding an integer below -2**63 or an extension type outside -128..127 |
| `ERR_TIMESTAMP` (9) | malformed timestamp extension | defined, but no function returns it: check `MpTimestamp.ok` |

## Module not found: `tigr_binformat`

`daomai install` does not pull dependencies. Run `daomai install tigr_binformat-0.3.0`.

## Module not found: `msgpack`

v0.1.0 provides only `tigr_msgpack`. Import that name.

## Trailing bytes

The input holds more than one value. Use `mp_decode_prefix` and advance by `consumed`
([example](decoding.md#read-concatenated-values)).

## Incomplete input reports `ERR_TRUNCATED` or `ERR_LIMIT`

A message cut inside an array or map can report `ERR_LIMIT`, because the declared count is larger than the bytes
that remain. A reader that collects a message in pieces cannot use the code alone to tell "wait for more" from
"reject": frame messages with their length, or retry on both codes under your own size limit.

## Another decoder accepts what this one rejects

Two differences from Rust `rmpv`: `0xc1` is an error here (the specification never uses it), and `str` must be
UTF-8 unless you pass `strict_utf8=False`. The default depth limit of 128 can also be raised with `max_depth`.
