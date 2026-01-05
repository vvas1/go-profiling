## Run Benchmarks (testing.B)
```bash
go test -bench=. -benchmem
```

Explanation:

- Runs all benchmarks

- -benchmem reports:

    - allocs/op → number of heap allocations

    - B/op → bytes allocated per operation

Expected trend:

/pool → fewer allocations

/nopool → more GC pressure

## CPU Profiling (Benchmarks)
### No pool
```bash 
go test -bench=BenchmarkNoPoolHandler \
  -cpuprofile cpu_nopool.prof
```
### With pool
```bash 
go test -bench=BenchmarkPoolHandler \
  -cpuprofile cpu_pool.prof
```
Analyze:

```bash
go tool pprof cpu_nopool.prof
go tool pprof cpu_pool.prof
```
Inside pprof:
```text
    (pprof) top
    (pprof) list noPoolHandler
    (pprof) list poolHandler
```

Explanation:

- Shows where CPU time is spent

- json.Unmarshal will usually dominate

- Pooling removes allocation cost, not parsing cost

## Memory Profiling (Most Important)
### Heap profile
```bash
go test -bench=BenchmarkNoPoolHandler \
  -memprofile mem_nopool.prof
```
```bash
go test -bench=BenchmarkPoolHandler \
  -memprofile mem_pool.prof
```
Analyze allocation pressure:
```bash
go tool pprof -alloc_space mem_nopool.prof
go tool pprof -alloc_space mem_pool.prof  
```

Explanation:

- -alloc_space shows total allocated bytes

- This is where sync.Pool benefits are most visible

- Look for reductions in:

    - runtime.mallocgc

    - encoding/json

    - struct allocation paths
## Live Profiling (Server Mode)
### CPU profile (30 seconds)
```bash 
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
```
### Heap profile
```bash 
go tool pprof http://localhost:8080/debug/pprof/heap
```

Explanation:

- Profiles a running server under real load

- Useful for production-like scenarios
---
## Common pprof Commands

Inside pprof:
```text
top            # hottest functions
top -alloc_space  # allocation hotspots
list <func>    # annotated source
```

Graph view (requires Graphviz):
```text
web
```

## Why `sync.Pool` Helps Here

- Removes repeated allocation of *Person

- Reduces GC frequency

- Makes true CPU bottlenecks visible

## What it does NOT do

- Speed up JSON parsing

- Avoid string allocations

- Remove reflection cost

This is expected and correct behavior.

