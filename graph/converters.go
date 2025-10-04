package graph

import (
	"strconv"
)

// Helper functions
func stringToUint(s string) (uint, error) {
	id, err := strconv.ParseUint(s, 10, 32)
	return uint(id), err
}
