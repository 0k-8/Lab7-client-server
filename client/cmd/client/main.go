package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	mediapb "media-service/proto"
)

func main() {
	addr := os.Getenv("MEDIA_SERVICE_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("[ERROR] Failed to create gRPC client for %s: %v", addr, err)
	}
	defer conn.Close()

	client := mediapb.NewMediaServiceClient(conn)

	fmt.Println("=== Media Processing Service CLI Client (basic level) ===")
	fmt.Printf("Connecting to %s\n\n", addr)

	fmt.Println("[Step 1] SubmitJob(client_id=cli-demo, filename=input_video.mov, target_format=MEDIA_FORMAT_MP4, quality_level=80)")
	created, err := client.SubmitJob(ctx, &mediapb.ProcessMediaRequest{
		ClientId:     "cli-demo",
		Filename:     "input_video.mov",
		TargetFormat: mediapb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 80,
	})
	if err != nil {
		log.Fatalf("[ERROR] SubmitJob failed: %v", err)
	}
	fmt.Println("[SUCCESS] Job created:")
	fmt.Printf("  - Job ID:       %s\n", created.GetJobId())
	fmt.Printf("  - Status:       %s\n", created.GetStatus())
	fmt.Printf("  - Created At:   %s\n", time.Unix(created.GetCreatedAt(), 0).Format(time.RFC3339))
	fmt.Println()

	fmt.Printf("[Step 2] GetJobStatus(job_id=%s)\n", created.GetJobId())
	current, err := client.GetJobStatus(ctx, &mediapb.GetJobStatusRequest{JobId: created.GetJobId()})
	if err != nil {
		log.Fatalf("[ERROR] GetJobStatus failed: %v", err)
	}
	fmt.Println("[SUCCESS] Current job status:")
	fmt.Printf("  - Job ID:       %s\n", current.GetJobId())
	fmt.Printf("  - Status:       %s\n", current.GetStatus())
	fmt.Printf("  - Progress:     %d%%\n", current.GetProgressPercent())
	if current.GetCompletedAt() == 0 {
		fmt.Println("  - Completed At: - (job still QUEUED)")
	} else {
		fmt.Printf("  - Completed At: %s\n", time.Unix(current.GetCompletedAt(), 0).Format(time.RFC3339))
	}
	fmt.Println()

	unknown := uuid.NewString()
	fmt.Printf("[Step 3] GetJobStatus(unknown job_id=%s) - negative check\n", unknown)
	_, err = client.GetJobStatus(ctx, &mediapb.GetJobStatusRequest{JobId: unknown})
	if status.Code(err) == codes.NotFound {
		fmt.Printf("[OK] Expected NotFound received: %v\n", err)
	} else {
		log.Fatalf("[ERROR] Expected codes.NotFound, got: %v", err)
	}

	fmt.Println()
	fmt.Println("=== Basic gRPC scenario finished successfully ===")
}
