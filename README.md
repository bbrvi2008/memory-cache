Go Memory cache
================================

Simple in-memory cache for Go: map-backed key-value store with Set, Get, and Delete. Designed for small, fast, process-local caching; add your own synchronization for concurrent use.

See it in action:

## Example

```go
package main

import (
  "fmt"
  "github.com/bbrvi2008/memory-cache"
)

func main() {
	cache := cache.New()

	cache.Set("userId", 42)
	userId := cache.Get("userId")

	fmt.Println(userId)

	cache.Delete("userId")
	userId2 := cache.Get("userId")

	fmt.Println(userId2)
}

```
