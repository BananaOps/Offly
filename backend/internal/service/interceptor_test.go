package service

import (
	"context"
	"testing"

	"absence-management/internal/storage"
	pb "absence-management/proto/absence/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Une saisie faite pendant une panne doit être refusée, jamais confirmée.
func TestStorageErrors_WriteDuringOutage(t *testing.T) {
	store, err := storage.NewMongoStorage("mongodb://127.0.0.1:1", "offly_test")
	if err != nil {
		t.Fatal(err)
	}
	svc := NewAbsenceServiceServer(store)
	_, err = StorageErrors(context.Background(), &pb.CreateAbsenceRequest{UserId: "u"},
		&grpc.UnaryServerInfo{FullMethod: "CreateAbsence"},
		func(ctx context.Context, req any) (any, error) {
			return svc.CreateAbsence(ctx, req.(*pb.CreateAbsenceRequest))
		})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("expected Unavailable, got %v", err)
	}
}
