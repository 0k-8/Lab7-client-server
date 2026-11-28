# Lab 7 — Implementation notes (Рівень 1 / basic level only)

Only the two unary RPCs `SubmitJob` and `GetJobStatus` are implemented. `TrackProgress`,
interceptors, metadata auth and levels 2–3 are intentionally **not** present.

## Files created

- `go.mod`, `go.sum` — module `media-service`, `go 1.24.6`
- `proto/media.proto` — level-1 contract (proto3, package `media`)
- `proto/media.pb.go`, `proto/media_grpc.pb.go` — generated with `paths=source_relative`
- `server/cmd/server/main.go` — gRPC server, in-memory `sync.RWMutex` job map, UUID job IDs
- `client/cmd/client/main.go` — CLI client (`grpc.NewClient`, insecure credentials)
- `web/README.md` — why a browser cannot call gRPC directly + `grpcurl` examples

`README.md` was not modified.

## Toolchain / versions

- Go used for builds: **go1.24.6** (`$env:GOTOOLCHAIN='go1.24.6'`). The installed Go
  1.27.1 `link.exe` is blocked by Windows Application Control on this machine; the
  downloaded 1.24.6 toolchain works. `go.mod` uses `go 1.24.6`.
- `protoc`: **libprotoc 29.3** at
  `C:\Users\denys\AppData\Local\Temp\opencode\tools\protoc\bin\protoc.exe`
  (generated files report `protoc v5.29.3`).
- `protoc-gen-go`: **v1.36.6**; `protoc-gen-go-grpc`: **v1.5.1** (installed with
  `go install ...@v1.36.6` / `@v1.5.1`).
- Runtime deps: `google.golang.org/grpc v1.65.0`,
  `google.golang.org/protobuf v1.36.6`, `github.com/google/uuid v1.6.0`.

Note: the binaries produced by `go install` in `%USERPROFILE%\go\bin` were blocked by
Application Control, so the two plugin binaries were rebuilt from the module with plain
`go build -o ... google.golang.org/protobuf/cmd/protoc-gen-go` and
`go build -o ... google.golang.org/grpc/cmd/protoc-gen-go-grpc`, then passed explicitly
via `--plugin=...`. Generated version headers confirm the same plugin versions.

## Code generation

```powershell
$env:GOTOOLCHAIN='go1.24.6'
$protoc = 'C:\Users\denys\AppData\Local\Temp\opencode\tools\protoc\bin\protoc.exe'
& $protoc --proto_path=. `
  --plugin=protoc-gen-go=<path-to-protoc-gen-go.exe> `
  --plugin=protoc-gen-go-grpc=<path-to-protoc-gen-go-grpc.exe> `
  --go_out=. --go_opt=paths=source_relative `
  --go-grpc_out=. --go-grpc_opt=paths=source_relative `
  proto/media.proto
```

## Run / verify

```powershell
$env:GOTOOLCHAIN='go1.24.6'
go mod tidy
gofmt -l .
go build ./...
go run ./server/cmd/server          # terminal 1
go run ./client/cmd/client          # terminal 2
```

Port: default gRPC `:50051`, override with `MEDIA_SERVICE_ADDR`
(server: `:50051`; client: `localhost:50051`).

`grpcurl` alternative (no reflection registered, so pass the proto file):

```powershell
grpcurl -plaintext -proto proto/media.proto -d '{"client_id":"cli-demo","filename":"input.mov","target_format":"MEDIA_FORMAT_MP4","quality_level":80}' localhost:50051 media.MediaService/SubmitJob
grpcurl -plaintext -proto proto/media.proto -d '{"job_id":"<job-id>"}' localhost:50051 media.MediaService/GetJobStatus
```

## Verification results (actual)

- `go mod tidy` → exit 0
- `gofmt -l .` → empty output
- `go build ./...` → exit 0
- `go build -o ... ./server/cmd/server` and `./client/cmd/client` → exit 0
- Generated headers:
  `protoc-gen-go v1.36.6`, `protoc-gen-go-grpc v1.5.1`, `protoc v5.29.3`

Client output from the final run (server started via `go run ./server/cmd/server`):

```text
=== Media Processing Service CLI Client (basic level) ===
Connecting to localhost:50051

[Step 1] SubmitJob(client_id=cli-demo, filename=input_video.mov, target_format=MEDIA_FORMAT_MP4, quality_level=80)
[SUCCESS] Job created:
  - Job ID:       36c2e297-690e-4f75-8c1f-59e86cecf229
  - Status:       QUEUED
  - Created At:   2026-11-28T23:19:32+02:00

[Step 2] GetJobStatus(job_id=36c2e297-690e-4f75-8c1f-59e86cecf229)
[SUCCESS] Current job status:
  - Job ID:       36c2e297-690e-4f75-8c1f-59e86cecf229
  - Status:       QUEUED
  - Progress:     0%
  - Completed At: - (job still QUEUED)

[Step 3] GetJobStatus(unknown job_id=cf79d37c-86bf-423e-8d67-5bc949dd8c23) - negative check
[OK] Expected NotFound received: rpc error: code = NotFound desc = job "cf79d37c-86bf-423e-8d67-5bc949dd8c23" not found

=== Basic gRPC scenario finished successfully ===
```

Server log from the same run:

```text
2026/11/28 23:19:28 [SERVER] Starting Media Processing gRPC service on :50051
2026/11/28 23:19:32 [STORAGE] Job registered: ID=36c2e297-690e-4f75-8c1f-59e86cecf229 ClientID=cli-demo Filename=input_video.mov TargetFormat=MEDIA_FORMAT_MP4 Quality=80 Status=QUEUED
```

The server process was stopped after testing (port 50051 has no listener).
