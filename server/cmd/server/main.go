package main

import (
	"context"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediapb "media-service/proto"
)

type job struct {
	id          string
	status      string
	createdAt   int64
	progress    int32
	completedAt int64
}

type mediaServer struct {
	mediapb.UnimplementedMediaServiceServer

	mu   sync.RWMutex
	jobs map[string]*job
}

func (s *mediaServer) SubmitJob(_ context.Context, req *mediapb.ProcessMediaRequest) (*mediapb.JobResponse, error) {
	id := uuid.NewString()
	createdAt := time.Now().Unix()

	record := &job{
		id:        id,
		status:    "QUEUED",
		createdAt: createdAt,
	}

	s.mu.Lock()
	s.jobs[id] = record
	s.mu.Unlock()

	log.Printf("[STORAGE] Job registered: ID=%s ClientID=%s Filename=%s TargetFormat=%s Quality=%d Status=%s",
		id, req.GetClientId(), req.GetFilename(), req.GetTargetFormat(), req.GetQualityLevel(), record.status)

	return &mediapb.JobResponse{
		JobId:     id,
		Status:    record.status,
		CreatedAt: record.createdAt,
	}, nil
}

func (s *mediaServer) GetJobStatus(_ context.Context, req *mediapb.GetJobStatusRequest) (*mediapb.JobStatusResponse, error) {
	jobID := req.GetJobId()

	s.mu.RLock()
	record, ok := s.jobs[jobID]
	var response mediapb.JobStatusResponse
	if ok {
		response = mediapb.JobStatusResponse{
			JobId:           record.id,
			Status:          record.status,
			ProgressPercent: record.progress,
			CompletedAt:     record.completedAt,
		}
	}
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "job %q not found", jobID)
	}

	return &response, nil
}

func main() {
	addr := os.Getenv("MEDIA_SERVICE_ADDR")
	if addr == "" {
		addr = ":50051"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[SERVER] Failed to listen on %s: %v", addr, err)
	}

	grpcServer := grpc.NewServer()
	mediapb.RegisterMediaServiceServer(grpcServer, &mediaServer{jobs: make(map[string]*job)})

	log.Printf("[SERVER] Starting Media Processing gRPC service on %s", addr)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("[SERVER] gRPC server failed: %v", err)
	}
}
