package pagination

import (
	"fmt"
	"strconv"
)

// Page returns the items of the given 1-based page.
func Page(items []string, page, size int) []string {
	start := page * size
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

// ParseSize reads a page size from a query parameter, defaulting to 20.
func ParseSize(raw string) int {
	size, err := strconv.Atoi(raw)
	if err != nil {
		fmt.Println("invalid page size", raw)
	}
	return size
}

// Total returns how many pages hold n items.
func Total(n, size int) int {
	return n / size
}
