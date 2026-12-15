# Live Covers for Navidrome

A Navidrome metadata-agent plugin that finds album covers for live recordings.

- **Phish tapes**: an album named with a show date (for example `Phish · 2013-07-19 · Chicago, IL`)
  gets that show's cover from [phish.in](https://phish.in).
- **Other bands' shows**: if an official live release carries the show date in its title
  (`Cornell 5/8/77`, `Dave's Picks, Volume 1: … 5/25/77`), its cover comes from the
  [Cover Art Archive](https://coverartarchive.org).
- **Everything else**: the album title is matched on MusicBrainz and the Cover Art Archive
  front cover is used. Albums with a MusicBrainz ID use it directly.

Navidrome asks the plugin only at the `external` step of `CoverArtPriority`, so a
`cover.jpg` in the folder or art embedded in the files still wins.

## Install

1. Download `live-covers.ndp` from the [latest release](https://github.com/mottipython/navidrome-live-covers/releases/latest),
   or build it: `./build.sh` (needs podman; uses the `tinygo/tinygo` image), giving `plugin/live-covers.ndp`.
2. Copy `live-covers.ndp` into Navidrome's plugins folder (`<DataFolder>/plugins`).
3. Add it to the agents, first so it is asked before the others:
   `ND_AGENTS: "live-covers,deezer,listenbrainz"`
4. Restart Navidrome, then enable it: under Plugins in the web UI, or
   `docker exec navidrome /app/navidrome plugin enable live-covers`.

Needs Navidrome 0.60 or later with plugins enabled (tested on 0.65).

The plugin only talks to `phish.in`, `musicbrainz.org` and `coverartarchive.org`.

## Album names it understands

Any album name containing a date as `YYYY-MM-DD` is treated as a show, for example
`Phish · 2013-07-19 · FirstMerit Bank Pavilion, Chicago, IL` or `1977-05-08 Barton Hall`.
