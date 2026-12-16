// https://leetcode.com/problems/web-crawler/
// V is the number of urls, E is the number of links
// time complexity is O(V + E)
// space complexity is O(V)

package main

import "strings"

type HtmlParser struct{}

func (h HtmlParser) GetUrls(s string) []string {
	return []string{}
}

func crawl(startUrl string, htmlParser HtmlParser) []string {
	host := hostname(startUrl)
	visited := map[string]bool{startUrl: true}
	q := []string{startUrl}

	var ans []string
	for len(q) > 0 {
		url := q[0]
		ans = append(ans, url)
		q = q[1:]
		for _, next := range htmlParser.GetUrls(url) {
			if visited[next] || hostname(next) != host {
				continue
			}
			visited[next] = true
			q = append(q, next)
		}
	}
	return ans
}

func hostname(s string) string {
	prefix := "http://"
	trimmed := s[len(prefix):]
	return strings.Split(trimmed, "/")[0]
}
