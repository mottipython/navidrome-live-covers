// Live Covers: a Navidrome metadata agent that finds album art for live shows.
//
// For an album named with a show date (e.g. "Phish · 2013-07-19 · ..."):
//   - Phish: the per-show cover from phish.in
//   - others: an official release with the date in its title (e.g. "Cornell 5/8/77")
//
// Otherwise it matches the album title on MusicBrainz and returns the Cover Art
// Archive front image. Navidrome reaches it at the "external" step of
// CoverArtPriority, so local cover.jpg and embedded art still win.
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/navidrome/navidrome/plugins/pdk/go/host"
	"github.com/navidrome/navidrome/plugins/pdk/go/metadata"
)

const userAgent = "navidrome-live-covers/0.1 (https://github.com/mottipython/navidrome-live-covers)"

var (
	showDate = regexp.MustCompile(`\b((?:19|20)\d\d)-(\d\d)-(\d\d)\b`)
	discTail = regexp.MustCompile(`(?i)\s*[\(\[]?\s*(disc|cd|disk)[\s\-]*\d+\s*[\)\]]?`)
)

type plugin struct{}

var _ metadata.AlbumImagesProvider = (*plugin)(nil)

func init() { metadata.Register(&plugin{}) }

func main() {}

func (*plugin) GetAlbumImages(in metadata.AlbumRequest) (*metadata.AlbumImagesResponse, error) {
	var img string
	var err error
	switch m := showDate.FindStringSubmatch(in.Name); {
	case in.MBID != "":
		img = "https://coverartarchive.org/release/" + url.PathEscape(in.MBID) + "/front-500"
	case m != nil && norm(in.Artist) == "phish":
		img, err = phishIn(m[0])
	case m != nil:
		img, err = datedRelease(in.Artist, m[1], m[2], m[3])
	default:
		img, err = releaseGroup(in.Artist, in.Name)
	}
	if err != nil || img == "" {
		return nil, err
	}
	return &metadata.AlbumImagesResponse{Images: []metadata.ImageInfo{{URL: img, Size: 500}}}, nil
}

func getJSON(u string, out any) (bool, error) {
	resp, err := host.HTTPSend(host.HTTPRequest{
		Method:    "GET",
		URL:       u,
		Headers:   map[string]string{"Accept": "application/json", "User-Agent": userAgent},
		TimeoutMs: 10000,
	})
	if err != nil {
		return false, err
	}
	switch {
	case resp.StatusCode == 404:
		return false, nil
	case resp.StatusCode == 429 || resp.StatusCode == 503:
		return false, fmt.Errorf("%s: busy (%d)", u, resp.StatusCode) // Navidrome retries later
	case resp.StatusCode != 200:
		return false, nil
	}
	return true, json.Unmarshal(resp.Body, out)
}

func phishIn(date string) (string, error) {
	var show struct {
		AlbumCoverURL string `json:"album_cover_url"`
	}
	ok, err := getJSON("https://phish.in/api/v2/shows/"+date, &show)
	if !ok {
		return "", err
	}
	return show.AlbumCoverURL, err
}

type rgSearch struct {
	ReleaseGroups []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Score int    `json:"score"`
	} `json:"release-groups"`
}

func searchRG(query string) (*rgSearch, error) {
	var res rgSearch
	_, err := getJSON("https://musicbrainz.org/ws/2/release-group/?fmt=json&limit=10&query="+url.QueryEscape(query), &res)
	return &res, err
}

// quoted escapes text for use inside a quoted search phrase, as in "Weird Al" Yankovic.
func quoted(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

func caaGroup(id string) string {
	return "https://coverartarchive.org/release-group/" + id + "/front-500"
}

// datedRelease finds an official live release whose title carries the show date.
func datedRelease(artist, y, m, d string) (string, error) {
	mi, _ := strconv.Atoi(m)
	di, _ := strconv.Atoi(d)
	forms := []string{
		fmt.Sprintf("%d/%d/%s", mi, di, y[2:]),
		fmt.Sprintf("%d/%d/%s", mi, di, y),
		y + "-" + m + "-" + d,
		fmt.Sprintf("%d-%d-%s", mi, di, y[2:]),
		m + "/" + d + "/" + y[2:],
		m + "/" + d + "/" + y,
	}
	if artist == "" {
		return "", nil // a date alone would match any band's show
	}
	q := fmt.Sprintf(`artist:"%s" AND ("%s")`, quoted(artist), strings.Join(forms, `" OR "`))
	res, err := searchRG(q)
	if err != nil {
		return "", err
	}
	for _, rg := range res.ReleaseGroups {
		for _, f := range forms {
			if hasDate(rg.Title, f) {
				return caaGroup(rg.ID), nil
			}
		}
	}
	return "", nil
}

// hasDate reports whether title holds date on its own: "1/5/77" is not in "11/5/77",
// nor "5/8/19" in "5/8/1977".
func hasDate(title, date string) bool {
	digit := func(i int) bool { return i >= 0 && i < len(title) && title[i] >= '0' && title[i] <= '9' }
	for from := 0; ; {
		at := strings.Index(title[from:], date)
		if at < 0 {
			return false
		}
		at += from
		if !digit(at-1) && !digit(at+len(date)) {
			return true
		}
		from = at + 1
	}
}

// releaseGroup matches a studio or official album by exact (normalised) title.
func releaseGroup(artist, album string) (string, error) {
	title := strings.Trim(discTail.ReplaceAllString(album, ""), " -_")
	if norm(title) == "" || strings.EqualFold(title, "unknown album") {
		return "", nil
	}
	q := fmt.Sprintf(`releasegroup:"%s"`, quoted(title))
	if artist != "" {
		q += fmt.Sprintf(` AND artist:"%s"`, quoted(artist))
	}
	res, err := searchRG(q)
	if err != nil {
		return "", err
	}
	for _, rg := range res.ReleaseGroups {
		if rg.Score >= 95 && norm(rg.Title) == norm(title) {
			return caaGroup(rg.ID), nil
		}
	}
	return "", nil
}

func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
