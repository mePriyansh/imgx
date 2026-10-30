# imgx

Analyzes container images straight from the registry - no Docker daemon, no pull to disk.

**What it does today:** `imgx analyze IMAGE` checks its command line - the verb, the image, and
the `--max-size` flag - and rejects anything it does not understand, with a message on stderr and
exit code 1. `--max-size` is turned into an exact number of bytes. It then works out which
registry, repository and tag the image name means, asks that registry for the image anonymously -
no login, no Docker - and prints the image's digest, the same one `docker pull` reports.
Everything after the digest - layers, sizes, waste - is not built yet.

## Requirements

- Go 1.27.2
- Network access to the registry. No Docker, and no login - imgx reads public images anonymously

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

### Example

```
$ imgx analyze alpine:3.20 --max-size 500MB
Max Size: 500MB
Name: alpine
Registry: docker.io
Repository: library/alpine
Tag: 3.20
Bytes Value: 500000000
Docker-Content-Digest: sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc
```

## How it reads an image name

| You write | Registry | Repository | Tag |
|---|---|---|---|
| `python:3.12` | `docker.io` | `library/python` | `3.12` |
| `alpine` | `docker.io` | `library/alpine` | `latest` |
| `nosuchuser-xyz/nosuchrepo` | `docker.io` | `nosuchuser-xyz/nosuchrepo` | `latest` |
| `ghcr.io/aquasecurity/trivy:latest` | `ghcr.io` | `aquasecurity/trivy` | `latest` |
| `localhost:5000/alpine:3.19` | `localhost:5000` | `alpine` | `3.19` |

The first part before a `/` is a registry only if it has a dot or a colon, or is `localhost` -
otherwise it is a Docker Hub user. A name with no `/` is an official image, under `library/`. No
tag means `latest`. Docker Hub itself is reached at `registry-1.docker.io`.

## How it gets the digest - three requests, no login

1. **Ask for the image.** `GET /v2/<repository>/manifests/<tag>` on the registry. With no token,
   the answer is `401`, and its `www-authenticate` header says where to get permission: the
   `realm` (the token server), the `service`, and the `scope` - this repository, `pull` only.
   imgx reads these from the header, so any registry that follows the standard works.
2. **Get a token.** `GET <realm>?service=...&scope=...` - for a public image, a token comes back
   with no credentials. On Docker Hub the token server is a different machine,
   `auth.docker.io`; on GHCR it is `ghcr.io` itself.
3. **Ask again, with the token.** The same request, with `Authorization: Bearer <token>` and an
   `Accept` header naming the OCI and Docker manifest formats. GHCR refuses a request that does
   not name the multi-platform index format. The digest is the `docker-content-digest` response
   header: the sha256 of the manifest body, so it is never inside the body itself.

The token is never printed.

## Errors


Every error goes to stderr and exits 1:

| Command | Why it fails |
|---|---|
| `imgx` | No verb |
| `imgx frobnicate` | Unknown verb - named, with the usage |
| `imgx analyze` | No image |
| `imgx analyze --max-size 500MB` | A flag where the image should be |
| `imgx analyze python:3.12 extra` | A word after the image that is not a flag - named |
| `imgx analyze alpine --max-size lots` | A size it cannot read |
| `imgx analyze alpine:no-such-tag-xyz` | The tag does not exist - `alpine:no-such-tag-xyz: not found` |
| `imgx analyze nosuchuser-xyz/nosuchrepo` | The repository does not exist, or is private - Docker Hub answers the same for both, so imgx says so |
| `imgx analyze localhost:5999/alpine` | Nothing answers - the registry is named, with the network error |
| Any other answer, such as a rate limit | The status number |

`--help` and `-h` print to stdout and exit 0.

## Status

| # | Component | Status |
|---|---|---|
| A1 | CLI - verbs, the image, `--max-size` | Done |
| A2 | Registry client and anonymous auth - Docker Hub and GHCR | Done |
| A3 | Manifest and config parsing | Not started |
| A4 | Blob fetching, digest checked | Not started |
| A5 | Layer extraction, whiteouts | Not started |

## License

MIT
