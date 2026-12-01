// Copyright 2026 Canonical.

package metadata_test

import (
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	"github.com/juju/names/v5"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/metadata"
	"github.com/canonical/jimm/v3/internal/openfga"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
	"github.com/canonical/jimm/v3/internal/testutils/testdb"
)

type metadataFixture struct {
	db                   *db.Database
	manager              *metadata.Manager
	reader, writer       *openfga.User
	model, app, otherApp dbmodel.EntityMetadataTarget
}

// setupMetadataTest creates a manager with two models and two users.
// The reader can read only the first model; the writer can modify both.
func setupMetadataTest(c *qt.C) metadataFixture {
	c.Helper()
	ctx := c.Context()
	database := &db.Database{DB: testdb.PostgresDB(c, time.Now)}
	c.Assert(database.Migrate(ctx), qt.IsNil)
	client, _, _, err := jimmtest.SetupTestOFGAClient(c.Name())
	c.Assert(err, qt.IsNil)
	env := jimmtest.ParseEnvironment(c, metadataTestEnv)
	jimmTag := names.NewControllerTag("00000000-0000-0000-0000-000000000001")
	env.PopulateDBAndPermissions(c, jimmTag, database, client)

	model := env.Models[0].UUID
	otherModel := env.Models[1].UUID
	newUser := func(email string) *openfga.User {
		identity := env.User(email).DBObject(c, database)
		return openfga.NewUser(&identity, client)
	}

	const app = "test-app"
	return metadataFixture{
		db:       database,
		manager:  metadata.NewManager(database),
		reader:   newUser("reader@example.com"),
		writer:   newUser("writer@example.com"),
		model:    dbmodel.EntityMetadataTarget{EntityType: names.ModelTagKind, Entity: model, ModelUUID: model},
		app:      dbmodel.EntityMetadataTarget{EntityType: names.ApplicationTagKind, Entity: app, ModelUUID: model},
		otherApp: dbmodel.EntityMetadataTarget{EntityType: names.ApplicationTagKind, Entity: app, ModelUUID: otherModel},
	}
}

func TestMetadataGetPermissions(t *testing.T) {
	c := qt.New(t)
	ctx := t.Context()
	f := setupMetadataTest(c)
	values := map[string]string{"deletable": "true"}
	c.Assert(f.db.UpsertEntityMetadata(ctx, f.app, values), qt.IsNil)

	for _, user := range []*openfga.User{f.reader, f.writer} {
		result, err := f.manager.GetMetadata(ctx, user, f.app)
		c.Assert(err, qt.IsNil)
		c.Check(result, qt.DeepEquals, values)
	}

	_, err := f.manager.GetMetadata(ctx, f.reader, f.otherApp)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUnauthorized)
}

func TestMetadataSetPermissions(t *testing.T) {
	c := qt.New(t)
	ctx := t.Context()
	f := setupMetadataTest(c)

	values := map[string]string{"deletable": "true"}
	err := f.manager.SetMetadata(ctx, f.reader, f.app, values)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUnauthorized)

	for _, target := range []dbmodel.EntityMetadataTarget{f.app, f.otherApp} {
		c.Assert(f.manager.SetMetadata(ctx, f.writer, target, values), qt.IsNil)
		result, err := f.db.GetEntityMetadata(ctx, target)
		c.Assert(err, qt.IsNil)
		c.Check(result, qt.DeepEquals, values)
	}
}

func TestMetadataRemovePermissions(t *testing.T) {
	c := qt.New(t)
	ctx := t.Context()
	f := setupMetadataTest(c)
	c.Assert(f.db.UpsertEntityMetadata(ctx, f.otherApp, map[string]string{"deletable": "true"}), qt.IsNil)

	err := f.manager.RemoveMetadata(ctx, f.reader, f.app, true, nil)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUnauthorized)

	c.Assert(f.manager.RemoveMetadata(ctx, f.writer, f.otherApp, true, nil), qt.IsNil)
	result, err := f.manager.GetMetadata(ctx, f.writer, f.otherApp)
	c.Assert(err, qt.IsNil)
	c.Check(result, qt.HasLen, 0)
}

func TestMetadataQueryScope(t *testing.T) {
	c := qt.New(t)
	ctx := t.Context()
	f := setupMetadataTest(c)
	values := map[string]string{"deletable": "true"}
	for _, target := range []dbmodel.EntityMetadataTarget{f.model, f.app, f.otherApp} {
		c.Assert(f.db.UpsertEntityMetadata(ctx, target, values), qt.IsNil)
	}

	query := &db.EntityMetadataMatcher{Key: "deletable", Value: "true"}
	matches, err := f.manager.QueryMetadata(ctx, f.reader, query)
	c.Assert(err, qt.IsNil)
	c.Assert(matches, qt.HasLen, 2)
	c.Check(matches[0].EntityMetadataTarget, qt.Equals, f.app)
	c.Check(matches[1].EntityMetadataTarget, qt.Equals, f.model)

	matches, err = f.manager.QueryMetadata(ctx, f.writer, query)
	c.Assert(err, qt.IsNil)
	c.Check(matches, qt.HasLen, 3)
}

const metadataTestEnv = `
users:
- username: owner@example.com
- username: reader@example.com
- username: writer@example.com
clouds:
- name: test
  type: test
  regions:
  - name: test-region
cloud-credentials:
- name: test-cred
  cloud: test
  owner: owner@example.com
  type: empty
controllers:
- name: test
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test
  region: test-region
models:
- name: test-model
  uuid: 00000002-0000-0000-0000-000000000001
  owner: owner@example.com
  cloud: test
  region: test-region
  cloud-credential: test-cred
  controller: test
  users:
  - user: reader@example.com
    access: read
  - user: writer@example.com
    access: write
- name: other-model
  uuid: 00000002-0000-0000-0000-000000000002
  owner: owner@example.com
  cloud: test
  region: test-region
  cloud-credential: test-cred
  controller: test
  users:
  - user: writer@example.com
    access: admin
`
