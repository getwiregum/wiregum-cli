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
	var after, before time.Time
	q := url.Values{}
	asJSON := false
	for i := 0; i < len(args); i++ {
		flag := args[i]
		if flag == "--json" && !asJSON {
			asJSON = true
			continue
		}
		name := strings.TrimPrefix(flag, "--")
		key := strings.ReplaceAll(name, "-", "_")
		if name == flag || q.Has(key) || i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
			return nil, false, fmt.Errorf("Invalid or repeated list option.")
		}
		i++
		value := strings.TrimSpace(args[i])
		if name != "limit" && name != "after" && !slices.Contains(filters, name) {
			return nil, false, fmt.Errorf("Unknown list option.")
		}
		switch name {
		case "status":
			if value != "active" && value != "draft" {
				return nil, false, fmt.Errorf("Use --status active or draft.")
			}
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
		case "product":
			if !identifier.MatchString(value) {
				return nil, false, fmt.Errorf("Invalid product ID.")
			}
		case "available-lte":
			if _, err := strconv.ParseUint(value, 10, 31); err != nil || len(value) > 10 {
				return nil, false, fmt.Errorf("Use --available-lte with an integer from 0 to 2147483647.")
			}
		case "updated-after", "updated-before":
			date, ok := parseDate(value)
			if !ok {
				return nil, false, fmt.Errorf("Use YYYY-MM-DD or an ISO timestamp with a time zone for --%s.", name)
			}
			if name == "updated-after" {
				after = date
			} else {
				before = date
			}
		}
		q.Set(key, value)
	}

	if q.Has("updated_after") && q.Has("updated_before") && !after.Before(before) {
		return nil, false, fmt.Errorf("--updated-after must precede --updated-before.")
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
