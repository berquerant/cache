# cache

Package `cache` provides a small, generic, concurrency-safe in-memory cache for Go.

## Install

```sh
go get github.com/berquerant/cache
```

Requires Go 1.27.3 or later (see `go.mod`).

## Cache Types

| Type | Constructor | Eviction Policy | `nil` Source Behavior |
| :--- | :--- | :--- | :--- |
| `LRU[K, V]` | `NewLRU(size, source)` | Least-Recently-Used (`size >= 2`) | Returns `ErrNoSource` |
| `FIFO[K, V]` | `NewFIFO(size, source)` | First-In, First-Out ring buffer (`size >= 2`) | Returns `ErrNoSource` |
| `Single[K, V]` | `NewSingle(source)` | Keeps at most 1 entry | Returns `ErrNoSource` |
| `Infinity[K, V]` | `NewInfinity(source)` | No eviction (unbounded) | Panics with `ErrNoSource` |

All implementations are safe for concurrent use (`Get`, `String`, and `Stat` methods `Hit`, `Miss`, `Size`).

## Example

```go
package main

import (
	"fmt"

	"github.com/berquerant/cache"
)

func main() {
	c, err := cache.NewLRU(3, func(x int) (int, error) {
		fmt.Printf("src: %d\n", x)
		return x * x, nil
	})
	if err != nil {
		panic(err)
	}
	get := func(x int) {
		y, _ := c.Get(x)
		fmt.Println(y)
	}

	for _, x := range []int{1, 1, 2, 3, 4, 3, 1} {
		get(x)
	}

	fmt.Println(c.Hit(), c.Miss(), c.Size())
	// Output:
	// src: 1
	// 1
	// 1
	// src: 2
	// 4
	// src: 3
	// 9
	// src: 4
	// 16
	// 9
	// src: 1
	// 1
	// 2 5 3
}
```

## Development

```sh
make vet   # go vet ./...
make test  # go test -cover -race ./...
make vuln  # go tool govulncheck ./...
```
