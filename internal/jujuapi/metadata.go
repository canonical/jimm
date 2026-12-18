// Copyright 2026 Canonical.

package jujuapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/metadata"
	"github.com/canonical/jimm/v3/internal/jujuapi/rpc"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

func init() {
	const facade = "Metadata"
	facadeInit[facade] = func(r *controllerRoot) []int {
		r.AddMethod(facade, 1, "GetMetadata", rpc.Method(r.GetMetadata))
		r.AddMethod(facade, 1, "SetMetadata", rpc.Method(r.SetMetadata))
		r.AddMethod(facade, 1, "GetSchema", rpc.Method(r.GetSchema))
		r.AddMethod(facade, 1, "RemoveMetadata", rpc.Method(r.RemoveMetadata))
		r.AddMethod(facade, 1, "QueryMetadata", rpc.Method(r.QueryMetadata))
		return []int{1}
	}
}

// GetMetadata returns the metadata of a model or application. The caller needs
// reader access to the target's model.
func (r *controllerRoot) GetMetadata(ctx context.Context, req apiparams.GetMetadataRequest) (apiparams.MetadataResults, error) {
	target, err := parseMetadataTarget(req.Entity)
	if err != nil {
		return apiparams.MetadataResults{}, err
	}
	values, err := r.jimm.MetadataManager().GetMetadata(ctx, r.user, target)
	if err != nil {
		return apiparams.MetadataResults{}, err
	}
	return apiparams.MetadataResults{Metadata: values}, nil
}

// SetMetadata validates and stores the supplied fields, leaving other fields
// unchanged. The caller needs writer access to the target's model.
func (r *controllerRoot) SetMetadata(ctx context.Context, req apiparams.SetMetadataRequest) error {
	if len(req.Metadata) == 0 {
		return errors.Codef(errors.CodeBadRequest, "no metadata to set")
	}
	target, err := parseMetadataTarget(req.Entity)
	if err != nil {
		return err
	}
	return r.jimm.MetadataManager().SetMetadata(ctx, r.user, target, req.Metadata)
}

// GetSchema returns the metadata schema for every entity type.
func (r *controllerRoot) GetSchema(ctx context.Context) (apiparams.GetSchemaResponse, error) {
	return r.jimm.MetadataManager().GetSchema(ctx)
}

// RemoveMetadata deletes the specified fields, or every field if All is set.
// The caller needs writer access to the target's model.
func (r *controllerRoot) RemoveMetadata(ctx context.Context, req apiparams.RemoveMetadataRequest) error {
	if req.All == (len(req.Fields) > 0) {
		return errors.Codef(errors.CodeBadRequest, "specify either all metadata or a list of fields to remove")
	}
	target, err := parseMetadataTarget(req.Entity)
	if err != nil {
		return err
	}
	return r.jimm.MetadataManager().RemoveMetadata(ctx, r.user, target, req.Fields, req.All)
}

// QueryMetadata returns the entities whose metadata matches any filter,
// restricted to models the caller can read.
func (r *controllerRoot) QueryMetadata(ctx context.Context, req apiparams.QueryMetadataRequest) (apiparams.QueryMetadataResponse, error) {
	matches, err := r.jimm.MetadataManager().QueryMetadata(ctx, r.user, req.Filters)
	if err != nil {
		return apiparams.QueryMetadataResponse{}, err
	}
	return apiparams.QueryMetadataResponse{Results: matches}, nil
}

// parseMetadataTarget converts an API target into a typed entity target. For a
// model, ModelTag is optional and must agree with EntityTag if supplied; for an
// application, ModelTag is required.
func parseMetadataTarget(target apiparams.EntityMetadataTarget) (metadata.EntityTarget, error) {
	tag, err := names.ParseTag(target.EntityTag)
	if err != nil {
		return metadata.EntityTarget{}, errors.Codef(errors.CodeBadRequest, "%w", err)
	}
	switch tag := tag.(type) {
	case names.ModelTag:
		if target.ModelTag != "" && target.ModelTag != tag.String() {
			return metadata.EntityTarget{}, errors.Codef(errors.CodeBadRequest, "model tag must match the entity tag")
		}
		model, err := parseModelUUID(tag.Id())
		if err != nil {
			return metadata.EntityTarget{}, err
		}
		return metadata.EntityTarget{Type: dbmodel.EntityTypeModel, Model: model}, nil
	case names.ApplicationTag:
		model, err := names.ParseModelTag(target.ModelTag)
		if err != nil {
			return metadata.EntityTarget{}, errors.Codef(errors.CodeBadRequest, "application metadata requires a valid model tag: %w", err)
		}
		modelTarget, err := parseModelUUID(model.Id())
		if err != nil {
			return metadata.EntityTarget{}, err
		}
		return metadata.EntityTarget{Type: dbmodel.EntityTypeApplication, Model: modelTarget, Application: tag}, nil
	default:
		return metadata.EntityTarget{}, errors.Codef(errors.CodeBadRequest, "unsupported metadata entity type %q", tag.Kind())
	}
}

func parseModelUUID(modelUUID string) (db.ModelTarget, error) {
	id, err := uuid.Parse(modelUUID)
	if err != nil {
		return db.ModelTarget{}, errors.Codef(errors.CodeBadRequest, "invalid model UUID %q: %w", modelUUID, err)
	}
	return db.ModelTarget{UUID: id}, nil
}
