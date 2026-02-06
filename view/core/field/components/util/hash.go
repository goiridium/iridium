package util

import (
	"fmt"
	"hash/fnv"
)

// HashString returns a deterministic hash of the input string as a string
// This util is often used to generate unique IDs for components
// based on their form paths. Our paths often contain '+'
func HashString(s string) string {
	h := fnv.New32a()
	h.Write([]byte(s))
	return fmt.Sprintf("h%x", h.Sum32())
}
