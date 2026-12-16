package util

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	flagTags  = "bruttice-tags"
	flagLoc   = "bruttice-loc"
	flagAge   = "bruttice-ages"
	flagURL   = "bruttice-url"
	flagFlyer = "bruttice-flyer"
)

// A value is letters, digits, "_" and "-" ("live-music", "all-ages"), and for an age also "+". Values
// are separated by ":".
var ageRegexp = regexp.MustCompile(`(bruttice-ages[:|\w+-]+)[:\s]?`)
var locRegexp = regexp.MustCompile(`(bruttice-loc[:|\w-]+)[:\s]?`)
var tagRegexp = regexp.MustCompile(`(bruttice-tags[:|\w-]+)[:\s]?`)

func parseValues(s string, prefix string, reg *regexp.Regexp) []string {
	return strings.Split(
		// remove prefix from the flag line
		strings.ReplaceAll(reg.FindString(s), prefix, ""),
		":",
	)
}

func ParseTagsFromStr(s string) []string {
	tags := parseValues(s, flagTags, tagRegexp)
	ret := make([]string, 0)
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		ret = append(ret, tag)
	}
	return ret
}

func parseSingularFlag(s string, prefix string, reg *regexp.Regexp) string {
	filtered := make([]string, 0)
	for _, v := range parseValues(s, prefix, reg) {
		if v = strings.TrimSpace(v); v != "" {
			filtered = append(filtered, v)
		}
	}
	if len(filtered) != 1 {
		return ""
	}
	return filtered[0]
}

func ParseLocationFromStr(s string) string {
	return parseSingularFlag(s, flagLoc, locRegexp)
}

func ParseAge(s string) string {
	return parseSingularFlag(s, flagAge, ageRegexp)
}

// A URL value has ":" in it, so it is not read like the other values: it is one whole http(s) URL,
// ending at a space, a quote or an HTML tag. It may have spaces or inline formatting before it, or
// be the target of a link, but it has to be on the flag's line.
const urlValue = `:(?:[ \t\x{a0}]|</?(?:span|b|i|u|em|strong|font)\b[^>]*>)*` +
	`(?:<a\s[^>]*?href=["'])?` +
	`((?i:https?)://[^\s\x{a0}<>"']+)`

var urlRegexp = regexp.MustCompile(flagURL + urlValue)
var flyerRegexp = regexp.MustCompile(flagFlyer + urlValue)

func parseURLFlag(s string, reg *regexp.Regexp) string {
	match := reg.FindStringSubmatch(strings.ReplaceAll(s, "&nbsp;", " "))
	if match == nil {
		return ""
	}
	// only "&amp;" is unescaped: html.UnescapeString would also change a query such as "&region=1"
	value := strings.ReplaceAll(match[1], "&amp;", "&")
	// punctuation that ends the sentence the URL is in
	value = strings.TrimRight(value, ".,;")
	if u, err := url.Parse(value); err != nil || u.Host == "" {
		return ""
	}
	return value
}

// ParseURL returns the URL of the first URL flag, or "" if there is none. Give it the description
// as it came from the source: CleanoutHTML turns "<br>" into text that would be read as part of
// the URL.
func ParseURL(s string) string {
	return parseURLFlag(s, urlRegexp)
}

// ParseFlyer is ParseURL for the flyer flag.
func ParseFlyer(s string) string {
	return parseURLFlag(s, flyerRegexp)
}
