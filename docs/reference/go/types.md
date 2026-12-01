# Supported types

The field types that the generator accepts, with the text form that a layer reads.

## Scalars

| Type | Text form |
|---|---|
| `string` | Any text |
| `bool` | `true` or `false` |
| `int`, `int8` to `int64` | `-42` |
| `uint`, `uint8` to `uint64` | `8080` |
| `float32`, `float64` | `0.75` |
| `complex64`, `complex128` | `1+2i` |

## Standard library types

| Type | Text form |
|---|---|
| `time.Duration` | `30s`, `1h30m` |
| `time.Month` | `March` or `3` |
| `*time.Location` | `America/New_York` |
| `net.IPNet` | `10.0.0.0/8` |
| `net.TCPAddr`, `net.UDPAddr` | `192.0.2.1:8080` |
| `net.HardwareAddr` | `aa:bb:cc:dd:ee:ff` |
| `url.URL` | `https://example.com/path` |
| `os.FileMode` | `0644` |

## Composite and optional types

| Type | Layers that can set it |
|---|---|
| Nested struct | Its fields, by each layer |
| Pointer to a scalar or a struct | Every layer, allocated on first write |
| Slice of scalars | File, environment, defaults and flags |
| Map or slice of structs | File only |

## Types with `UnmarshalText`

Any other struct, slice or map type that has an `UnmarshalText` method is a leaf, for example `netip.Addr` and `net.IP`. See [Types](../../concepts/types.md) and [Use your own types](../../guides/custom-types.md).
