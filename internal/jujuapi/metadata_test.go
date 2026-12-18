// Copyright 2026 Canonical.

package jujuapi_test

import (
	"context"
	"testing"

	qt "github.com/frankban/quicktest"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/metadata"
	"github.com/canonical/jimm/v3/internal/jujuapi"
	"github.com/canonical/jimm/v3/internal/openfga"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest/mocks"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

func newMetadataTestRoot(manager *mocks.MetadataManager) *jujuapi.ControllerRoot {
	jimm := &jimmtest.JIMM{
		MetadataManager_: func() jujuapi.MetadataManager {
			return manager
		},
	}
	return newTestControllerRoot(jimm, "alice@canonical.com", false)
}

func TestMetadataGetMetadata(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()

	manager := &mocks.MetadataManager{
		GetMetadata_: func(ctx context.Context, user *openfga.User, target metadata.EntityTarget) (map[string]any, error) {
			c.Check(target.Type, qt.Equals, dbmodel.EntityTypeModel)
			c.Check(target.Model.UUID.String(), qt.Equals, "00000002-0000-0000-0000-000000000001")
			return map[string]any{"Owner": "a@b.org"}, nil
		},
	}
	root := newMetadataTestRoot(manager)

	result, err := root.GetMetadata(ctx, apiparams.GetMetadataRequest{
		Entity: apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
	})
	c.Assert(err, qt.IsNil)
	c.Check(result.Metadata, qt.DeepEquals, map[string]any{"Owner": "a@b.org"})
}

func TestMetadataGetMetadataApplication(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()

	manager := &mocks.MetadataManager{
		GetMetadata_: func(ctx context.Context, user *openfga.User, target metadata.EntityTarget) (map[string]any, error) {
			c.Check(target.Type, qt.Equals, dbmodel.EntityTypeApplication)
			c.Check(target.Model.UUID.String(), qt.Equals, "00000002-0000-0000-0000-000000000001")
			return nil, nil
		},
	}
	root := newMetadataTestRoot(manager)

	_, err := root.GetMetadata(ctx, apiparams.GetMetadataRequest{
		Entity: apiparams.EntityMetadataTarget{
			EntityTag: "application-my-app",
			ModelTag:  "model-00000002-0000-0000-0000-000000000001",
		},
	})
	c.Assert(err, qt.IsNil)
}

func TestMetadataGetMetadataInvalidTarget(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()
	root := newMetadataTestRoot(&mocks.MetadataManager{})

	for _, test := range []struct {
		name   string
		target apiparams.EntityMetadataTarget
	}{
		{"invalid tag", apiparams.EntityMetadataTarget{EntityTag: "not-a-tag"}},
		{"unsupported entity", apiparams.EntityMetadataTarget{EntityTag: "unit-foo-0"}},
		{"application without model", apiparams.EntityMetadataTarget{EntityTag: "application-my-app"}},
		{"application with invalid model", apiparams.EntityMetadataTarget{EntityTag: "application-my-app", ModelTag: "bad"}},
		{"model tag mismatch", apiparams.EntityMetadataTarget{
			EntityTag: "model-00000002-0000-0000-0000-000000000001",
			ModelTag:  "model-00000002-0000-0000-0000-000000000002",
		}},
	} {
		_, err := root.GetMetadata(ctx, apiparams.GetMetadataRequest{Entity: test.target})
		c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest, qt.Commentf(test.name))
	}
}

func TestMetadataSetMetadata(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()

	manager := &mocks.MetadataManager{
		SetMetadata_: func(ctx context.Context, user *openfga.User, target metadata.EntityTarget, values map[string]any) error {
			c.Check(target.Type, qt.Equals, dbmodel.EntityTypeModel)
			c.Check(target.Model.UUID.String(), qt.Equals, "00000002-0000-0000-0000-000000000001")
			c.Check(values, qt.DeepEquals, map[string]any{"Owner": "a@b.org"})
			return nil
		},
	}
	root := newMetadataTestRoot(manager)

	err := root.SetMetadata(ctx, apiparams.SetMetadataRequest{
		Entity:   apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
		Metadata: map[string]any{"Owner": "a@b.org"},
	})
	c.Assert(err, qt.IsNil)

	// A multi-value field takes a JSON array as its single value.
	manager.SetMetadata_ = func(ctx context.Context, user *openfga.User, target metadata.EntityTarget, values map[string]any) error {
		c.Check(values, qt.DeepEquals, map[string]any{"Environment": []string{"dev", "staging"}})
		return nil
	}
	err = root.SetMetadata(ctx, apiparams.SetMetadataRequest{
		Entity:   apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
		Metadata: map[string]any{"Environment": []string{"dev", "staging"}},
	})
	c.Assert(err, qt.IsNil)
}

func TestMetadataSetMetadataInvalid(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()
	root := newMetadataTestRoot(&mocks.MetadataManager{})

	err := root.SetMetadata(ctx, apiparams.SetMetadataRequest{
		Entity: apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
	})
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)

}

func TestMetadataRemoveMetadata(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()

	var gotFields []string
	var gotAll bool
	manager := &mocks.MetadataManager{
		RemoveMetadata_: func(ctx context.Context, user *openfga.User, target metadata.EntityTarget, fields []string, all bool) error {
			gotFields, gotAll = fields, all
			return nil
		},
	}
	root := newMetadataTestRoot(manager)

	err := root.RemoveMetadata(ctx, apiparams.RemoveMetadataRequest{
		Entity: apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
		Fields: []string{"Owner"},
	})
	c.Assert(err, qt.IsNil)
	c.Check(gotFields, qt.DeepEquals, []string{"Owner"})
	c.Check(gotAll, qt.IsFalse)

	err = root.RemoveMetadata(ctx, apiparams.RemoveMetadataRequest{
		Entity: apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
		All:    true,
	})
	c.Assert(err, qt.IsNil)
	c.Check(gotFields, qt.HasLen, 0)
	c.Check(gotAll, qt.IsTrue)
}

func TestMetadataRemoveMetadataInvalid(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()
	root := newMetadataTestRoot(&mocks.MetadataManager{})

	err := root.RemoveMetadata(ctx, apiparams.RemoveMetadataRequest{
		Entity: apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"},
		All:    true,
		Fields: []string{"Owner"},
	})
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
}

func TestMetadataGetSchema(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()

	manager := &mocks.MetadataManager{
		GetSchema_: func(ctx context.Context) (apiparams.GetSchemaResponse, error) {
			return apiparams.GetSchemaResponse{Schemas: []apiparams.MetadataSchema{{EntityType: "model"}}}, nil
		},
	}
	root := newMetadataTestRoot(manager)

	result, err := root.GetSchema(ctx)
	c.Assert(err, qt.IsNil)
	c.Check(result.Schemas, qt.HasLen, 1)
}

func TestMetadataQueryMetadata(t *testing.T) {
	c := qt.New(t)
	ctx := c.Context()

	filters := []apiparams.MetadataFilter{{Field: "Owner", Value: "a@b.org"}}
	manager := &mocks.MetadataManager{
		QueryMetadata_: func(ctx context.Context, user *openfga.User, got []apiparams.MetadataFilter) ([]apiparams.MetadataMatch, error) {
			c.Check(got, qt.DeepEquals, filters)
			return []apiparams.MetadataMatch{{Entity: apiparams.EntityMetadataTarget{EntityTag: "model-00000002-0000-0000-0000-000000000001"}}}, nil
		},
	}
	root := newMetadataTestRoot(manager)

	result, err := root.QueryMetadata(ctx, apiparams.QueryMetadataRequest{Filters: filters})
	c.Assert(err, qt.IsNil)
	c.Check(result.Results, qt.HasLen, 1)
}
