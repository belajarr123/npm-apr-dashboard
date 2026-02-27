package repository

import (
	"context"

	"backend/internal/records/model"
)

type RecordsRepository interface {
	// GetRecords mengambil list records dari OpenSearch dengan filter, pagination, sorting
	GetRecords(ctx context.Context, req model.RecordsRequest) (*model.RecordsResponse, error)
}
