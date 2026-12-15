# tigr_msgpack documentation

MessagePack over byte lists. A message is a `list[int]` with values 0 to 255; a decoded document is a
`tigr_binformat.Value`.

- [Encoding](encoding.md): build a value tree and turn it into bytes.
- [Decoding and limits](decoding.md): one value, concatenated values, untrusted input.
- [Timestamps](timestamps.md): the standard extension type -1.
- [Errors and troubleshooting](troubleshooting.md): every error code and common surprises.
- [Architecture](developers/architecture.md): design choices and origin.
- [Testing and performance](developers/testing.md): known-answer, differential and throughput runs.

## Install and import

`daomai install` does not pull dependencies, so install both:

```sh
daomai install tigr_binformat-0.3.0
daomai install tigr_msgpack
```

`msgpack` is the main import from the release after v0.1.0. `tigr_msgpack` gives the same names and is the only
import in v0.1.0; the examples in these pages use it so that they run with either.

## Platforms

Verified on Windows x64 and Linux x64. Other targets have not been verified.

The [module map](../MODULE_MAP.md) lists each file and its public names.
