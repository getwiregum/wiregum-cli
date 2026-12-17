package main

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

var identifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func listQuery(args []string, filters ...string) (url.Values, bool, error) {
	dates := map[string]time.Time{}
	q := url.Values{}
	asJSON := false
	for i := 0; i < len(args); i++ {
		flag := args[i]
		if flag == "--json" {
			if asJSON {
				return nil, false, fmt.Errorf("Use --json only once.")
			}
			asJSON = true
			continue
		}
		name := strings.TrimPrefix(flag, "--")
		if name == flag || (name != "limit" && name != "after" && !slices.Contains(filters, name)) {
			return nil, false, fmt.Errorf("Unknown list option.")
		}
		key := strings.ReplaceAll(name, "-", "_")
		if q.Has(key) {
			return nil, false, fmt.Errorf("Use %s only once.", flag)
		}
		if i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
			return nil, false, fmt.Errorf("Provide a value for %s.", flag)
		}
		i++
		value := strings.TrimSpace(args[i])
		switch name {
		case "limit":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 100 || len(value) > 3 || value[0] == '+' {
				return nil, false, fmt.Errorf("Use a limit from 1 to 100.")
			}
		case "after":
			if !identifier.MatchString(value) {
				return nil, false, fmt.Errorf("Invalid cursor.")
			}
		case "sku":
			if value == "" || len(utf16.Encode([]rune(value))) > 255 || strings.ContainsRune(value, 0) {
				return nil, false, fmt.Errorf("Invalid SKU.")
			}
		case "product", "order":
			if !identifier.MatchString(value) {
				return nil, false, fmt.Errorf("Invalid %s ID.", name)
			}
		case "available-lte":
			if _, err := strconv.ParseUint(value, 10, 31); err != nil || len(value) > 10 {
				return nil, false, fmt.Errorf("Use --available-lte with an integer from 0 to 2147483647.")
			}
		case "created-after", "created-before", "updated-after", "updated-before":
			date, ok := parseDate(value)
			if !ok {
				return nil, false, fmt.Errorf("Use YYYY-MM-DD or an ISO timestamp with a time zone for --%s.", name)
			}
			dates[name] = date
		}
		q.Set(key, value)
	}
	for _, field := range []string{"created", "updated"} {
		after, hasAfter := dates[field+"-after"]
		before, hasBefore := dates[field+"-before"]
		if hasAfter && hasBefore && !after.Before(before) {
			return nil, false, fmt.Errorf("--%s-after must precede --%s-before.", field, field)
		}
	}
	return q, asJSON, nil
}

func parseDate(value string) (time.Time, bool) {
	for _, layout := range []string{time.DateOnly, time.RFC3339, "2006-01-02T15:04Z07:00"} {
		if date, err := time.Parse(layout, value); err == nil && date.UTC().Year() > 0 {
			return date.Truncate(time.Millisecond), true
		}
	}
	return time.Time{}, false
}
