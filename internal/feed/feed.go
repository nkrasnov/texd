// Package feed renders an RSS 2.0 feed for the site.
package feed

import (
	"encoding/xml"
	"time"
)

// Item is one entry in the feed.
type Item struct {
	Title       string
	Link        string
	PubDate     time.Time
	Description string // rendered HTML
}

type rssFeed struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel channel  `xml:"channel"`
}

type channel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

// Build renders an RSS 2.0 feed for the given items.
func Build(siteTitle, siteDescription, baseURL string, items []Item) ([]byte, error) {
	c := channel{
		Title:       siteTitle,
		Link:        baseURL,
		Description: siteDescription,
		Items:       make([]rssItem, 0, len(items)),
	}
	for _, it := range items {
		c.Items = append(c.Items, rssItem{
			Title:       it.Title,
			Link:        it.Link,
			GUID:        it.Link,
			PubDate:     it.PubDate.UTC().Format(time.RFC1123Z),
			Description: it.Description,
		})
	}
	out, err := xml.MarshalIndent(rssFeed{Version: "2.0", Channel: c}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
