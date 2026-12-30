package service

import (
	"context"
	"log"

	"absence-management/internal/storage"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// StorageErrors traduit une base injoignable en Unavailable (HTTP 503). Le détail
// reste dans les logs : il contient l'adresse interne de la base.
func StorageErrors(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	if storage.IsUnavailable(err) {
		log.Printf("%s: database unavailable: %v", info.FullMethod, err)
		return nil, status.Error(codes.Unavailable, "base de données indisponible, rien n'a été confirmé : réessayez plus tard")
	}
	return resp, err
}
