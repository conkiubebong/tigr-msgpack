# Architecture

The implementation is one file, `tigr_msgpack/_codec.tg`. `tigr_msgpack/__init__.tg` re-exports it, and
`msgpack/__init__.tg` re-exports the same names.

- **Value tree, not reflection.** Tigr has no serde. A decoded document is a `tigr_binformat.Value`, which keeps
  the distinctions MessagePack makes: signed and unsigned 64-bit integers, float width, str and bin, extension
  type and payload, and ordered maps with any key type.
- **Sans-IO.** Pure functions from byte lists to values and back; framing and sockets are the caller's.
- **Errors are codes**, never exceptions.
- **Bounded decoding.** Depth, per-container count and input size are limited, and declared lengths are compared
  with the remaining bytes before anything is allocated. See [decoding](../decoding.md#untrusted-input).
- **Strict text by default.** This is a deliberate difference from Rust `rmpv` and Go `msgpack`.

`0xc1` is rejected, following the specification and Go; `rmpv` reads it as nil.

## Dependency

`tigr-binformat` v0.2.1: the `Value` tree, big-endian integer helpers and UTF-8 validation.

## Origin

Implemented from the [MessagePack specification](https://github.com/msgpack/msgpack/blob/master/spec.md).
Rust `rmpv`/`rmp` (MIT) and Go `vmihailenco/msgpack` (BSD-2-Clause) were studied for their behavior and are used
as oracles by the differential tests; no code was copied. Versions are in `tests/diff/UPSTREAM.txt`.
