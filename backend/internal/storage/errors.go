package storage

import (
	"errors"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/x/mongo/driver/topology"
)

// ErrNotFound : la fiche visée n'existe pas.
var ErrNotFound = errors.New("record not found")

// IsUnavailable dit si l'erreur vient d'une base injoignable, et non de la
// demande : l'opération n'est pas confirmée et peut être retentée.
func IsUnavailable(err error) bool {
	var selection topology.ServerSelectionError
	return mongo.IsTimeout(err) || mongo.IsNetworkError(err) || errors.As(err, &selection)
}
