# nostr

A Go **client** library for the Nostr protocol.

This is a Wasm-compatible fork of [nostrlib](https://36j5hgdu9ox7cjssae4rk1mc9fqb1ibd6ibbmi9h1fzzr095skgitano.nsite.lol/nprofile1qy28wumn8ghj7cnpwdehq6tnw3hkctn0wfnszxthwden5te0wpuhyctdd9jzuenfv96x5ctx9e3k7mgpz3mhxue69uhhyetvv9ujumn8d96zuer9wcqzqwlsccluhy6xxsr6l9a9uhhxf75g85g8a709tprjcn4e42h053va5xxt78/nostrlib) trimmed to the
client side: relay/server components (the Khatru relay framework, eventstore
backends, relay schema and management APIs) have been removed. The module path
is `github.com/nosuta/nostr`.

## Installation

```sh
go get github.com/nosuta/nostr
```

## Components

- **keyer**: Key and bunker management utilities
- NIP-specific libraries with helpers and other things for many NIPs and related stuff, including blossom, negentropy and cashu mini-libraries.

## Development

See `FORK_MAINTENANCE.md` for the intentional divergences from upstream, the
build-tag map, and the procedure for merging upstream and publishing a release.
