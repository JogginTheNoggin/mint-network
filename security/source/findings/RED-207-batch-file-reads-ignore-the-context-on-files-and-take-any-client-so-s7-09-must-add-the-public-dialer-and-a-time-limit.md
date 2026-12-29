# RED-207: batch file reads ignore the context on files and take any client, so S7-09 must add the public dialer and a time limit

| Field | Value |
| --- | --- |
| Severity | Low, and dormant today: nothing in the node calls `FetchRegistry` or `FetchBatches` yet (S7-09 wires them). Once it does, a registry operator chooses an absolute batch URL every node using that registry fetches, and a file location can block the reading goroutine for ever |
| Label (triage) | **Backlog** (proposed), to be met when S7-09 is built. Grey decides; Black may override |
| Status | fixed |
| Fixed by | Grey, R60 A (S7-09, D354): `batchClient` per location with no redirects, `registry.openRegular`, 30 s per read, `issuer_sites` scheme check |
| Found | Credit-series Round 59 Part B, on `main` @ `9bf268c` (#744, S7-10, S7-02 / D353) |
| Area | `pkg/registry/registry.go` (`read`, `Resolve`, `FetchBatches`), `pkg/nodepolicy/nodepolicy.go` (`BatchSources.IssuerSites` checks), `pkg/p2p/discovery.go` (`registryClient`, `LoadRegistries`) |
| For Black | No consensus rule is touched |
| Tested | Yes. A throwaway `pkg/registry` test (not committed) |

## What is wrong

1. **Any client, any address.** `Resolve` keeps an absolute http(s) batch URL a web registry names, whatever its host, and `FetchBatches` takes whatever `*http.Client` it is given, which follows redirects. The node already has the guard for registries: `registryClient(loc)` dials only public addresses (unless local peers are allowed). If S7-09 fetches the batch file with the registry's client, or with `http.DefaultClient`, a registry can point every node at `http://127.0.0.1:7732/...` or a LAN address. Responses aren't returned to the registry, so it is a blind GET, but it reaches the node's own control port and the operator's network.
2. **Files ignore the context.** `read` opens a file location with `os.Open` and reads it with no deadline. A FIFO (or a device that blocks) holds the goroutine for ever, whatever the context says. `LoadRegistries` reads registries one after another, so one stuck location stops every later one. That was already true of file registries; S7-10 adds batch files named by a file registry, and S7-02 adds `issuer_sites` files.
3. **`issuer_sites` is checked only for empty entries.** A location with another scheme (`ftp://x`) passes `Validate`, and `read` would open it as a relative file path.

## Measured

- A web registry served on loopback names `"batches": "http://127.0.0.1:<other>/v1/status?x=1"`: `Resolve` keeps it, and `FetchBatches` with a plain client sends the GET (the inner server logged `/v1/status?x=1`). A batch URL that redirects to loopback is followed too (`/via-redirect` logged).
- A file registry naming `b.json`, a FIFO: `FetchBatches` with a 500 ms context was still blocked 2 s later.

## Suggested fix (Red does not implement)

- In S7-09, fetch every batch location (registry batch files and issuer sites) with `registryClient(batchLoc)`, built for that location, not the registry's. Its public dialer checks every connection, redirects included. Through a proxy, refuse a literal non-public host, as `registryClient` does, and do not follow redirects.
- Make `read` give up when the context ends for files too: refuse anything that isn't a regular file (`Stat().Mode().IsRegular()`, checked on the opened file, opened with `O_NONBLOCK`), or read in a goroutine and return on `ctx.Done()`.
- Read registries and batch locations with a per-location time limit, so one stuck location never holds the rest.
- In `Validate`, allow an issuer site only as an http, https or `file://` URL or a plain path.

## Test to keep

The two tests above, run through the S7-09 reader: a web registry naming a loopback batch URL (directly and by a redirect) gets no request through; a FIFO batch location returns when its context ends, and the next location is still read.
