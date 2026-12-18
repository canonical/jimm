// Copyright 2026 Canonical.

package mocks

import (
	"context"

	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/metadata"
	"github.com/canonical/jimm/v3/internal/openfga"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

// MetadataManager is an implementation of the jujuapi.MetadataManager interface.
type MetadataManager struct {
	GetMetadata_    func(ctx context.Context, user *openfga.User, target metadata.EntityTarget) (map[string]any, error)
	SetMetadata_    func(ctx context.Context, user *openfga.User, target metadata.EntityTarget, values map[string]any) error
	RemoveMetadata_ func(ctx context.Context, user *openfga.User, target metadata.EntityTarget, fields []string, all bool) error
	GetSchema_      func(ctx context.Context) (apiparams.GetSchemaResponse, error)
	QueryMetadata_  func(ctx context.Context, user *openfga.User, filters []apiparams.MetadataFilter) ([]apiparams.MetadataMatch, error)
}

func (m MetadataManager) GetMetadata(ctx context.Context, user *openfga.User, target metadata.EntityTarget) (map[string]any, error) {
	if m.GetMetadata_ == nil {
		return nil, errors.New("not implemented")
	}
	return m.GetMetadata_(ctx, user, target)
}

func (m MetadataManager) SetMetadata(ctx context.Context, user *openfga.User, target metadata.EntityTarget, values map[string]any) error {
	if m.SetMetadata_ == nil {
		return errors.New("not implemented")
	}
	return m.SetMetadata_(ctx, user, target, values)
}

func (m MetadataManager) RemoveMetadata(ctx context.Context, user *openfga.User, target metadata.EntityTarget, fields []string, all bool) error {
	if m.RemoveMetadata_ == nil {
		return errors.New("not implemented")
	}
	return m.RemoveMetadata_(ctx, user, target, fields, all)
}

func (m MetadataManager) GetSchema(ctx context.Context) (apiparams.GetSchemaResponse, error) {
	if m.GetSchema_ == nil {
		return apiparams.GetSchemaResponse{}, errors.New("not implemented")
	}
	return m.GetSchema_(ctx)
}

func (m MetadataManager) QueryMetadata(ctx context.Context, user *openfga.User, filters []apiparams.MetadataFilter) ([]apiparams.MetadataMatch, error) {
	if m.QueryMetadata_ == nil {
		return nil, errors.New("not implemented")
	}
	return m.QueryMetadata_(ctx, user, filters)
}
