# Decisions and explanations

## 1. Race experiment

Server started with `go run -race .`, `go run ./cmd/load` run three times against three builds.

| Version | Requests sent | /stats reports | What -race or the program printed |
|---|---|---|---|
| 1 · final code | 1000 | 1001 | nothing; exit code 0 |
| 2 · counter unprotected | 1000 | 983 | `WARNING: DATA RACE` in `(*Server).count.func1` and `(*Server).Requests` at server, exit status 66 |
| 3 · store unprotected | 1000 | failed, not reached | `WARNING: DATA RACE` on `(*Store).Set` at store, then `fatal error: concurrent map writes exit status 2`, exit status 2 |

- The count for version 1 is 1001 because the load generator's final `GET /stats` is also counted. The middleware increments before the handler runs. 
- In my run it was wrong: 983 instead of 1001, so 18 increments were lost. Theoretically it could come out right. -race checks whether a happens-before relationship exists between conflicting accesses, not the final value. Two goroutines could both read the counter, compute the same value, and one Store overwrites the other with the same number. So a correct total is never proof of safety.

## 2. RLock vs Lock, and why Snapshot copies

- Currently my Store uses `Lock` for every method. RLock would be a better fit for reader methods like Get, Snapshot, Len because they only read the map, while writers like Set, Delete, Remove need the exclusive Lock. 
- If Snapshot returned the internal map instead of a copy, handleList would JSON-encode the live map without holding a lock while other goroutines call Set or Delete — Go's runtime detects a concurrent map read+write and crashes the process with `fatal error: concurrent map read and map write`. The copy under the lock gives the handler a map it owns and can iterate freely.

## 3. Worker stop and main waiting

- main creates workerCtx with context.WithCancel and passes it to w.Start(workerCtx). The worker goroutine runs a select on <-ctx.Done() and <-ticker.C; when ctx is cancelled, it returns and its two defers run — ticker.Stop() first, then close(w.done). main calls cancelWorker() on a signal and then waits on <-w.Done(). Because ticker.Stop() runs before close(done), waiting on Done() guarantees the ticker has been released. 
- If main did not wait, it could exit while the worker is still inside log.Printf — the final log line would be missing and the ticker would not have been stopped.

## 4. Change request: count 4xx in /stats

Add a ClientErrors int64 field to StatsResponse in internal/model/model.go, and a clientErrors atomic.Int64 to Server in internal/server/server.go. To know the status code, wrap the http.ResponseWriter in a small statusRecorder struct whose WriteHeader records the status (default 200) and check it in the count middleware. If the recorded status is >= 400 and < 500, call s.clientErrors.Add(1). The new counter is protected by atomic.Int64 — the same mechanism as requests — because the count middleware runs from many goroutines at once. If I had used a mutex for requests, I would put clientErrors under the same mutex and increment both inside the same Lock/Unlock block so the numbers cannot drift apart.

## 5. Checkpoint
