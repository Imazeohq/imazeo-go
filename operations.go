package imazeo

import (
	"context"
	"encoding/json"
)

type OperationsResource struct {
	projectResource
}

func (r *OperationsResource) Get(ctx context.Context, id string) (*ProcessingStatus, error) {
	return projectJSON[ProcessingStatus](&r.projectResource, ctx, "GET", []string{"operations", id}, nil, nil, nil)
}

func (r *OperationsResource) Lookup(ctx context.Context, input ProcessingLookupInput) (*ProcessingStatus, error) {
	return projectJSON[ProcessingStatus](&r.projectResource, ctx, "POST", []string{"operations", "lookup"}, input, nil, nil)
}

// Result returns either binary content or unwrapped structured JSON.
func (r *OperationsResource) Result(ctx context.Context, id string) (*BinaryResult, json.RawMessage, error) {
	path, err := r.path(ctx, []string{"operations", id, "result"}, nil)
	if err != nil {
		return nil, nil, err
	}
	file, data, _, err := r.http.requestMedia(ctx, "GET", path, nil, nil, r.http.config.timeout)
	return file, data, err
}
