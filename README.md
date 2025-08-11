# LRU & LFU Cache Server in Go

## 📌 Goal

Implement a modular in-memory caching server in Go using the standard `net/http` package.  
You must implement two interchangeable cache strategies:

- ✅ Least Recently Used (LRU)
- ✅ Least Frequently Used (LFU)

The system should allow replacing the underlying cache logic **without changing HTTP handlers**.

---

## 🧱 Project Structure

```
.
├── cmd
│   └── main.go                      # Starts HTTP server
├── internal
│   ├── controller
│   │   └── controller.go           # HTTP handlers (uses datasource)
│   └── datasource
│       ├── datasource.go           # Defines Datasource interface
│       └── cache
│           └── cache.go           # Concrete datasource implementation using cache
├── pkg
│   ├── cache.go                    # Defines Cache interface
│   ├── lruCache.go                # lru implementation
│   └── lfuCache.go                # lfu implementation
├── go.mod
└── README.md
```

---

## 📦 Interfaces to Implement

### 🔹 Cache Interface (`pkg/cache.go`)

```go
type Cache interface {
    Set(ctx context.Context, key string, value any) error
    Get(ctx context.Context, key string) (any, error)
}
```

You must implement:

- `LRUCache` in `pkg/lruCache.go`
- `LFUCache` in `pkg/lfuCache.go`

---

## 🔌 HTTP API (to be implemented in `controller.go`)

Your server should expose the following endpoints:

### `POST /cache/set`

```json
{
  "key": "user123",
  "value": "John Doe"
}
```

### `GET /cache/get?key=user123` or `GET /cache/key:user123`

Expected output:

```json
"John Doe"
```

---

## 🧠 Requirements

- Cache capacity should be set in `main.go` (e.g. 3 items)
- On `Set()`, if capacity is exceeded, evict using LRU or LFU policy
- `Get()` should return `nil` or an error if not found
- All cache logic must be concurrent-safe
- You may use `sync.Mutex` or `sync.RWMutex`
- No external dependencies (only Go standard library)

---

## 🚀 Run Instructions

```bash
go run cmd/main.go
```

---

## ✅ Deliverables

- Fully working LRU and LFU implementations
- `GET /cache/get` and `POST /cache/set` HTTP endpoints
- Easy-to-switch `Cache` implementations

---

## ❓ Is there any problem?

**Please raise an issue or contact with**
