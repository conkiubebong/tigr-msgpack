# Module map

## Capabilities

Install `tigr-msgpack` with `daomai install tigr-msgpack` and import `tigr_msgpack` (or `msgpack`, from the release after v0.1.0). Depends on `tigr-binformat` v0.2.1. Verified on Windows x64 and Linux x64. See the [documentation](docs/README.md).

| Task | Public API | Source |
| --- | --- | --- |
| Encode a `Value` to MessagePack (shortest forms) | `mp_encode`, `mp_encode_into`, `MpEncoded` | `tigr_msgpack/_codec.tg` |
| Decode one value with depth, count, size and UTF-8 limits | `mp_decode`, `mp_decode_prefix`, `MpDecoder`, `MpDecoded` | `tigr_msgpack/_codec.tg` |
| Timestamp extension | `mp_timestamp`, `mp_timestamp_parse`, `MpTimestamp` | `tigr_msgpack/_codec.tg` |
| Error codes | `ERR_*`, `error_name`, `DEFAULT_MAX_*` | `tigr_msgpack/_codec.tg` |

## Source ownership

- `msgpack/__init__.tg`: main import, re-exports `tigr_msgpack`
- `tigr_msgpack/__init__.tg`: public re-exports
- `tigr_msgpack/_codec.tg`: encoder, decoder, timestamps
- `tests/test_msgpack.tg`: known-answer tests; `tests/bench_msgpack.tg`: throughput
- `tests/diff/`: differential harness against Rust rmpv and Go vmihailenco/msgpack (`run_diff.ps1`)

## Dependencies

- `tigr-binformat` v0.2.1: `tigr_msgpack/_codec.tg` imports `tigr_binformat` (`Value` tree, big-endian integer helpers, UTF-8 validation).
