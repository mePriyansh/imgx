# imgx

Analyzes container images straight from the registry - no Docker daemon, no pull to disk.

**What it does today:** `imgx analyze IMAGE` checks its command line - the verb, the image, and
the `--max-size` flag - and rejects anything it does not understand, with a message on stderr and
exit code 1. `--max-size` is turned into an exact number of bytes. The registry client (A2) is
being built: imgx already works out the registry, repository and tag an image name means, and
gets an anonymous token from that registry. Everything after that - the digest, layers, sizes,
waste - is not built yet.

## Requirements

- Go 1.27.2
- No Docker, and no login - imgx reads public images anonymously

## Build

```
go build -o imgx ./cmd/imgx
```

## Usage

```
imgx analyze IMAGE [--max-size SIZE]
imgx --help
imgx analyze -h
```

`IMAGE` is any image name, the way Docker reads it - `alpine`, `python:3.12`,
`ghcr.io/aquasecurity/trivy:latest`, `localhost:5000/alpine:3.19`.

### `--max-size`

A size limit, given with a unit. The suffix decides the base, as in Kubernetes:

| You write | Bytes |
|---|---|
| `500MB` | 500,000,000 |
| `500MiB` | 524,288,000 |
| `1GB` | 1,000,000,000 |
| `1GiB` | 1,073,741,824 |
| `500` | 500 - no suffix means bytes |

- Decimals are allowed and rounded **up** to a whole byte, with exact whole-number maths, no
  floating point: `2.007MB` is exactly 2,007,000; `0.3MiB` is 314,573.
- Only `MB`, `MiB`, `GB` and `GiB`, in that exact case. `500mb`, `5TB` and `800KB` are rejected.
- Negatives are rejected, and so is any size past the biggest 64-bit number - checked before
  the arithmetic, so nothing wraps around.
- No `--max-size` means no limit.

### Errors

Every error goes to stderr and exits 1:

| Command | Why it fails |
|---|---|
| `imgx` | No verb |
| `imgx frobnicate` | Unknown verb - named, with the usage |
| `imgx analyze` | No image |
| `imgx analyze --max-size 500MB` | A flag where the image should be |
| `imgx analyze python:3.12 extra` | A word after the image that is not a flag - named |
| `imgx analyze alpine --max-size lots` | A size it cannot read |

`--help` and `-h` print to stdout and exit 0.

## Status

| # | Component | Status |
|---|---|---|
| A1 | CLI - verbs, the image, `--max-size` | Done |
| A2 | Registry client and anonymous auth | In progress |
| A3 | Manifest and config parsing | Not started |
| A4 | Blob fetching, digest checked | Not started |
| A5 | Layer extraction, whiteouts | Not started |

## License

MIT
