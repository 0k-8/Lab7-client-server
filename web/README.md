# Web client note (Lab 7, basic level)

gRPC uses HTTP/2 with binary Protobuf payloads and trailers. Browsers cannot call a gRPC
service directly from JavaScript (there is no browser API that exposes raw HTTP/2 frames
or trailers). A web application needs a gateway/proxy such as grpc-web with Envoy, or a
thin REST/BFF layer that translates JSON requests into gRPC calls.

This lab implements the basic level only: server + Go CLI client. Therefore this folder
intentionally contains no HTML page. Use the CLI client in `client/cmd/client/main.go` or
`grpcurl` to exercise the service:

The basic server does not register gRPC reflection, so pass the contract file explicitly:

```powershell
grpcurl -plaintext -proto proto/media.proto -d '{"client_id":"cli-demo","filename":"input.mov","target_format":"MEDIA_FORMAT_MP4","quality_level":80}' localhost:50051 media.MediaService/SubmitJob
grpcurl -plaintext -proto proto/media.proto -d '{"job_id":"<job-id-from-previous-call>"}' localhost:50051 media.MediaService/GetJobStatus
```
