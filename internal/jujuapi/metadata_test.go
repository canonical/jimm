// Copyright 2026 Canonical.

package jujuapi_test

import (
	"testing"

	qt "github.com/frankban/quicktest"
	"go.uber.org/mock/gomock"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jujuapi"
	"github.com/canonical/jimm/v3/internal/openfga"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
	"github.com/canonical/jimm/v3/pkg/api/params"
)

const (
	metadataModelUUID = "00000002-0000-0000-0000-000000000001"
	metadataModelTag  = "model-" + metadataModelUUID
	metadataUser      = "reader@example.com"
)

func TestMetadataRequiresLogin(t *testing.T) {
	c := qt.New(t)
	root := jujuapi.NewControllerRoot(&jimmtest.JIMM{}, jujuapi.Params{})
	for _, method := range []string{"GetMetadata", "SetMetadata", "RemoveMetadata", "QueryMetadata"} {
		_, err := root.FindMethod("Metadata", 1, method)
		c.Check(err, qt.IsNotNil, qt.Commentf("%s must not be registered before login", method))
	}
}

func TestMetadataGetRejectsInvalidTargets(t *testing.T) {
	c := qt.New(t)
	root := newTestControllerRoot(&jimmtest.JIMM{}, metadataUser, false)

	_, err := root.GetMetadata(t.Context(), params.GetMetadataRequest{Entity: params.EntityMetadataTarget{
		EntityTag: metadataModelTag,
		ModelTag:  "model-00000002-0000-0000-0000-000000000002",
	}})
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
	_, err = root.GetMetadata(t.Context(), params.GetMetadataRequest{Entity: params.EntityMetadataTarget{
		EntityTag: "application-test-app",
	}})
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
}

func TestMetadataQueryRequiresFilter(t *testing.T) {
	c := qt.New(t)
	root := newTestControllerRoot(&jimmtest.JIMM{}, metadataUser, false)

	_, err := root.QueryMetadata(t.Context(), params.QueryMetadataRequest{})
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
}

func TestMetadataSetReturnsManagerError(t *testing.T) {
	c := qt.New(t)
	ctx := t.Context()
	manager := NewMockMetadataManager(gomock.NewController(t))
	root := newTestControllerRoot(&jimmtest.JIMM{MetadataManager_: func() jujuapi.MetadataManager { return manager }}, metadataUser, false)
	values := map[string]string{"contact": "ops@example.com"}
	target := dbmodel.EntityMetadataTarget{EntityType: "model", Entity: metadataModelUUID, ModelUUID: metadataModelUUID}
	managerErr := errors.New("metadata write failed")
	manager.EXPECT().SetMetadata(ctx, gomock.Any(), target, values).Return(managerErr)

	err := root.SetMetadata(ctx, params.SetMetadataRequest{
		Entity:   params.EntityMetadataTarget{EntityTag: metadataModelTag},
		Metadata: values,
	})
	c.Check(err, qt.Equals, managerErr)
}

func TestMetadataRemoveRequiresExactlyOneSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		all  bool
		keys []string
	}{
		{name: "both all and keys", all: true, keys: []string{"contact"}},
		{name: "neither all nor keys"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := qt.New(t)
			manager := NewMockMetadataManager(gomock.NewController(t))
			root := newTestControllerRoot(&jimmtest.JIMM{MetadataManager_: func() jujuapi.MetadataManager { return manager }}, metadataUser, false)

			err := root.RemoveMetadata(t.Context(), params.RemoveMetadataRequest{
				Entity: params.EntityMetadataTarget{EntityTag: metadataModelTag},
				All:    tc.all,
				Keys:   tc.keys,
			})
			c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
		})
	}
}

func TestMetadataGetModelTarget(t *testing.T) {
	for _, tc := range []struct {
		name     string
		modelTag string
	}{
		{name: "implicit model tag"},
		{name: "matching model tag", modelTag: metadataModelTag},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := qt.New(t)
			values := map[string]string{"deletable": "true"}
			manager := NewMockMetadataManager(gomock.NewController(t))
			manager.EXPECT().GetMetadata(
				t.Context(),
				gomock.Cond(func(user *openfga.User) bool { return user != nil && user.Name == metadataUser }),
				dbmodel.EntityMetadataTarget{EntityType: "model", Entity: metadataModelUUID, ModelUUID: metadataModelUUID},
			).Return(values, nil)
			root := newTestControllerRoot(&jimmtest.JIMM{MetadataManager_: func() jujuapi.MetadataManager { return manager }}, metadataUser, false)
			result, err := root.GetMetadata(t.Context(), params.GetMetadataRequest{Entity: params.EntityMetadataTarget{
				EntityTag: metadataModelTag,
				ModelTag:  tc.modelTag,
			}})
			c.Assert(err, qt.IsNil)
			c.Check(result.Metadata, qt.DeepEquals, values)
		})
	}
}

func TestMetadataQueryConvertsResults(t *testing.T) {
	c := qt.New(t)
	manager := NewMockMetadataManager(gomock.NewController(t))
	matcher := params.MetadataMatcher{Key: "deletable", Value: "true"}
	response := params.QueryMetadataResponse{Results: []params.MetadataMatch{
		{Entity: params.EntityMetadataTarget{EntityTag: "application-test-app", ModelTag: metadataModelTag}, Key: "deletable", Value: "true"},
		{Entity: params.EntityMetadataTarget{EntityTag: metadataModelTag}, Key: "deletable", Value: "true"},
	}}
	manager.EXPECT().QueryMetadata(
		t.Context(),
		gomock.Cond(func(user *openfga.User) bool { return user != nil && user.Name == metadataUser }),
		&db.EntityMetadataMatcher{Key: matcher.Key, Value: matcher.Value},
	).Return([]dbmodel.EntityMetadata{
		{EntityMetadataTarget: dbmodel.EntityMetadataTarget{EntityType: "application", Entity: "test-app", ModelUUID: metadataModelUUID}, Key: matcher.Key, Value: matcher.Value},
		{EntityMetadataTarget: dbmodel.EntityMetadataTarget{EntityType: "model", Entity: metadataModelUUID, ModelUUID: metadataModelUUID}, Key: matcher.Key, Value: matcher.Value},
	}, nil)
	root := newTestControllerRoot(&jimmtest.JIMM{MetadataManager_: func() jujuapi.MetadataManager { return manager }}, metadataUser, false)
	result, err := root.QueryMetadata(t.Context(), params.QueryMetadataRequest{Matcher: &matcher})
	c.Assert(err, qt.IsNil)
	c.Check(result, qt.DeepEquals, response)
}
