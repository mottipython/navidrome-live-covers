# Security

## Reporting

Report vulnerabilities privately through GitHub's "Report a vulnerability" (Security tab). Do not open a public issue. Expect a reply within a week.

## Scope

The plugin runs sandboxed in Navidrome's WebAssembly runtime. Its manifest allows HTTP requests only to:

- `phish.in`
- `musicbrainz.org`
- `coverartarchive.org`

It sends album and artist names to those hosts and returns image URLs. It has no filesystem, library, or user-data access. Issues in those services or in Navidrome itself are out of scope.
