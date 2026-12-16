package pagination

import (
	"fmt"
	"strconv"
)

// Page returns the items of the given 1-based page.
func Page(items []string, page, size int) []string {
	if page < 1 || size < 1 {
		return nil
	}
	start := (page - 1) * size
	if start >= len(items) {
		return nil
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

// ParseSize reads a page size from a query parameter, defaulting to 20.
func ParseSize(raw string) int {
	size, err := strconv.Atoi(raw)
	if err != nil || size < 1 {
		fmt.Println("invalid page size", raw)
		return 20
	}
	return size
}

// Total returns how many pages hold n items.
func Total(n, size int) int {
	if size < 1 {
		return 0
	}
	return (n + size - 1) / size
}
