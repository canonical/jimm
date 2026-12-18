// Copyright 2026 Canonical.

package db_test

import (
	"context"
	"strings"

	qt "github.com/frankban/quicktest"
	"github.com/google/uuid"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
)

const testMetadataEnv = `users:
- username: bob@canonical.com
clouds:
- name: test-cloud
  type: test-provider
  regions:
  - name: test-region
cloud-credentials:
- owner: bob@canonical.com
  cloud: test-cloud
  name: test-cred
  auth-type: empty
controllers:
- name: test-controller
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test-cloud
  region: test-region
models:
- name: test-model
  owner: bob@canonical.com
  uuid: 00000002-0000-0000-0000-000000000001
  controller: test-controller
  cloud: test-cloud
  region: test-region
  cloud-credential: test-cred
`

// initMetadataEnvironment migrates the database and populates it with
// testMetadataEnv, returning the model and application targets for it.
func (s *dbSuite) initMetadataEnvironment(c *qt.C) (db.ModelTarget, db.ApplicationTarget) {
	c.Helper()
	ctx := context.Background()
	c.Assert(s.Database.Migrate(ctx), qt.IsNil)

	env := jimmtest.ParseEnvironment(c, testMetadataEnv)
	env.PopulateDB(c, s.Database)

	model := env.Model("bob@canonical.com", "test-model").DBObject(c, s.Database)
	modelUUID, err := uuid.Parse(model.UUID.String)
	c.Assert(err, qt.IsNil)
	return db.ModelTarget{UUID: modelUUID},
		db.ApplicationTarget{Model: db.ModelTarget{UUID: modelUUID}, Application: names.NewApplicationTag("my-app")}
}

func (s *dbSuite) TestMetadataRoundTrip(c *qt.C) {
	ctx := context.Background()
	model, app := s.initMetadataEnvironment(c)

	// Model: Owner is an email string. Application: SLA is a number in [0, 100].
	c.Assert(s.Database.SetModelMetadata(ctx, model, "Owner", "owner@canonical.com"), qt.IsNil)
	c.Assert(s.Database.SetApplicationMetadata(ctx, app, "SLA", 99.5), qt.IsNil)

	owner, err := s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Assert(owner, qt.HasLen, 1)
	c.Check(owner[0].Field, qt.Equals, "Owner")
	c.Check(owner[0].Value, qt.DeepEquals, dbmodel.JSON(`"owner@canonical.com"`))
	c.Check(owner[0].EntityType, qt.Equals, dbmodel.EntityTypeModel)

	sla, err := s.Database.ListApplicationMetadata(ctx, app)
	c.Assert(err, qt.IsNil)
	c.Assert(sla, qt.HasLen, 1)
	c.Check(sla[0].Field, qt.Equals, "SLA")
	c.Check(sla[0].Value, qt.DeepEquals, dbmodel.JSON(`99.5`))
	c.Check(sla[0].EntityType, qt.Equals, dbmodel.EntityTypeApplication)

	// Set replaces; remove deletes; removing again is NotFound.
	c.Assert(s.Database.SetModelMetadata(ctx, model, "Owner", "team@canonical.com"), qt.IsNil)
	owner, err = s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Assert(owner, qt.HasLen, 1)
	c.Check(owner[0].Value, qt.DeepEquals, dbmodel.JSON(`"team@canonical.com"`))

	c.Assert(s.Database.RemoveModelMetadata(ctx, model, []string{"Owner"}, false), qt.IsNil)
	owner, err = s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Check(owner, qt.HasLen, 0)
	c.Check(errors.ErrorCode(s.Database.RemoveModelMetadata(ctx, model, []string{"Owner"}, false)), qt.Equals, errors.CodeNotFound)

	// Remove-all deletes every field in one call.
	c.Assert(s.Database.SetModelMetadata(ctx, model, "Owner", "team@canonical.com"), qt.IsNil)
	c.Assert(s.Database.SetModelMetadata(ctx, model, "Environment", []string{"dev"}), qt.IsNil)
	c.Assert(s.Database.RemoveModelMetadata(ctx, model, nil, true), qt.IsNil)
	owner, err = s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Check(owner, qt.HasLen, 0)
	c.Check(errors.ErrorCode(s.Database.RemoveModelMetadata(ctx, model, nil, true)), qt.Equals, errors.CodeNotFound)
}

func (s *dbSuite) TestMetadataValidation(c *qt.C) {
	ctx := context.Background()
	model, app := s.initMetadataEnvironment(c)

	for _, test := range []struct {
		name  string
		set   func() error
		valid bool
	}{
		{"valid email", func() error { return s.Database.SetModelMetadata(ctx, model, "Owner", "a@b.org") }, true},
		{"invalid email", func() error { return s.Database.SetModelMetadata(ctx, model, "Owner", "not-an-email") }, false},
		{"email with display name", func() error { return s.Database.SetModelMetadata(ctx, model, "Owner", "Bob <a@b.org>") }, false},
		{"valid SLA", func() error { return s.Database.SetApplicationMetadata(ctx, app, "SLA", 100) }, true},
		{"SLA out of range", func() error { return s.Database.SetApplicationMetadata(ctx, app, "SLA", 100.1) }, false},
		{"SLA wrong type", func() error { return s.Database.SetApplicationMetadata(ctx, app, "SLA", "99") }, false},
		{"unassigned field", func() error { return s.Database.SetModelMetadata(ctx, model, "SLA", 99) }, false},
		{"string too long", func() error {
			return s.Database.SetModelMetadata(ctx, model, "Owner", strings.Repeat("a", 1001)+"@b.org")
		}, false},
		{"field on wrong entity", func() error { return s.Database.SetApplicationMetadata(ctx, app, "Owner", "a@b.org") }, false},
	} {
		c.Check(test.set(), qt.Satisfies, func(err error) bool {
			return (err == nil) == test.valid
		}, qt.Commentf(test.name))
	}
	// Invalid writes must not have stored anything.
	owner, err := s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Check(owner, qt.HasLen, 1)
	sla, err := s.Database.ListApplicationMetadata(ctx, app)
	c.Assert(err, qt.IsNil)
	c.Check(sla, qt.HasLen, 1)
}

func (s *dbSuite) TestMetadataScopeIsolation(c *qt.C) {
	ctx := context.Background()
	model, app := s.initMetadataEnvironment(c)
	otherApp := db.ApplicationTarget{Model: app.Model, Application: names.NewApplicationTag("other-app")}

	c.Assert(s.Database.SetModelMetadata(ctx, model, "Owner", "owner@canonical.com"), qt.IsNil)
	c.Assert(s.Database.SetApplicationMetadata(ctx, app, "SLA", 90), qt.IsNil)
	c.Assert(s.Database.SetApplicationMetadata(ctx, otherApp, "SLA", 80), qt.IsNil)

	// Model and application metadata are distinct even on the same model.
	owner, err := s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Check(owner, qt.HasLen, 1)
	sla, err := s.Database.ListApplicationMetadata(ctx, app)
	c.Assert(err, qt.IsNil)
	c.Check(sla, qt.HasLen, 1)
	other, err := s.Database.ListApplicationMetadata(ctx, otherApp)
	c.Assert(err, qt.IsNil)
	c.Check(other, qt.HasLen, 1)

	// Removing from one application leaves the other untouched.
	c.Assert(s.Database.RemoveApplicationMetadata(ctx, app, []string{"SLA"}, false), qt.IsNil)
	sla, err = s.Database.ListApplicationMetadata(ctx, app)
	c.Assert(err, qt.IsNil)
	c.Check(sla, qt.HasLen, 0)
	other, err = s.Database.ListApplicationMetadata(ctx, otherApp)
	c.Assert(err, qt.IsNil)
	c.Check(other, qt.HasLen, 1)
	owner, err = s.Database.ListModelMetadata(ctx, model)
	c.Assert(err, qt.IsNil)
	c.Check(owner, qt.HasLen, 1)
}

func (s *dbSuite) TestMetadataTargetGuards(c *qt.C) {
	ctx := context.Background()
	model, app := s.initMetadataEnvironment(c)

	// Zero UUID and empty application are rejected before touching the database.
	c.Check(errors.ErrorCode(s.Database.SetModelMetadata(ctx, db.ModelTarget{}, "Owner", "a@b.org")), qt.Equals, errors.CodeBadRequest)
	c.Check(errors.ErrorCode(s.Database.SetApplicationMetadata(ctx, db.ApplicationTarget{Model: app.Model}, "SLA", 1)), qt.Equals, errors.CodeBadRequest)
	// A well-formed but unknown model is NotFound.
	c.Check(errors.ErrorCode(s.Database.SetModelMetadata(ctx, db.ModelTarget{UUID: uuid.New()}, "Owner", "a@b.org")), qt.Equals, errors.CodeNotFound)
	// Unmigrated database.
	c.Check(errors.ErrorCode((&db.Database{DB: s.Database.DB}).SetModelMetadata(ctx, model, "Owner", "a@b.org")), qt.Equals, errors.CodeUpgradeInProgress)
}

func (s *dbSuite) TestQueryModelsByMetadata(c *qt.C) {
	ctx := context.Background()
	model, app := s.initMetadataEnvironment(c)

	c.Assert(s.Database.SetModelMetadata(ctx, model, "Owner", "owner@canonical.com"), qt.IsNil)
	c.Assert(s.Database.SetApplicationMetadata(ctx, app, "SLA", 90), qt.IsNil)

	// Only models are returned, as UUIDs.
	uuids, err := s.Database.QueryModelsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{
		{Field: "Owner", Value: "owner@canonical.com"},
	})
	c.Assert(err, qt.IsNil)
	c.Check(uuids, qt.DeepEquals, []string{model.UUID.String()})

	// A value that matches nothing returns no models.
	uuids, err = s.Database.QueryModelsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{
		{Field: "Owner", Value: "nobody@canonical.com"},
	})
	c.Assert(err, qt.IsNil)
	c.Check(uuids, qt.HasLen, 0)

	// An unknown field matches nothing; no filters lists every model with metadata.
	uuids, err = s.Database.QueryModelsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{{Field: "Unknown", Value: 1}})
	c.Assert(err, qt.IsNil)
	c.Check(uuids, qt.HasLen, 0)
	uuids, err = s.Database.QueryModelsByMetadata(ctx, []string{model.UUID.String()}, nil)
	c.Assert(err, qt.IsNil)
	c.Check(uuids, qt.DeepEquals, []string{model.UUID.String()})

	// An empty model scope matches nothing.
	uuids, err = s.Database.QueryModelsByMetadata(ctx, nil, nil)
	c.Assert(err, qt.IsNil)
	c.Check(uuids, qt.HasLen, 0)

	// Restricting to model UUIDs excludes everything else.
	uuids, err = s.Database.QueryModelsByMetadata(ctx, []string{"00000000-0000-0000-0000-000000000000"}, nil)
	c.Assert(err, qt.IsNil)
	c.Check(uuids, qt.HasLen, 0)
}

func (s *dbSuite) TestQueryApplicationsByMetadata(c *qt.C) {
	ctx := context.Background()
	model, app := s.initMetadataEnvironment(c)
	otherApp := db.ApplicationTarget{Model: app.Model, Application: names.NewApplicationTag("other-app")}

	c.Assert(s.Database.SetApplicationMetadata(ctx, app, "SLA", 90), qt.IsNil)
	c.Assert(s.Database.SetApplicationMetadata(ctx, otherApp, "SLA", 80), qt.IsNil)

	// Applications are returned with their parent model and name.
	applications, err := s.Database.QueryApplicationsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{
		{Field: "SLA", Value: 80},
	})
	c.Assert(err, qt.IsNil)
	c.Check(applications, qt.DeepEquals, []db.Application{
		{ModelUUID: model.UUID.String(), Name: "other-app"},
	})

	// Multiple filters match any of them.
	applications, err = s.Database.QueryApplicationsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{
		{Field: "SLA", Value: 90},
		{Field: "SLA", Value: 80},
	})
	c.Assert(err, qt.IsNil)
	c.Check(applications, qt.HasLen, 2)

	// A model-only field never matches an application.
	applications, err = s.Database.QueryApplicationsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{
		{Field: "Owner", Value: "owner@canonical.com"},
	})
	c.Assert(err, qt.IsNil)
	c.Check(applications, qt.HasLen, 0)

	// A multi-value field is searched by containment: one element matches, a
	// substring does not, and a scalar field still matches only exactly.
	c.Assert(s.Database.SetApplicationMetadata(ctx, app, "Environment", []string{"dev", "staging"}), qt.IsNil)

	for _, test := range []struct {
		field string
		value any
		want  int
	}{
		{"Environment", "dev", 1},                      // one element of the array
		{"Environment", []string{"dev"}, 1},            // subset of the array
		{"Environment", []string{"dev", "staging"}, 1}, // whole array
		{"Environment", "de", 0},                       // substring of an element
		{"Environment", []string{"dev", "prod"}, 0},    // not a subset
		{"Environment", "prod", 0},                     // element not present
		{"SLA", 90, 1},                                 // scalar matches exactly
		{"SLA", 9, 0},                                  // scalar does not match partially
	} {
		applications, err = s.Database.QueryApplicationsByMetadata(ctx, []string{model.UUID.String()}, []db.MetadataFilter{
			{Field: test.field, Value: test.value},
		})
		c.Assert(err, qt.IsNil)
		c.Check(applications, qt.HasLen, test.want, qt.Commentf("%s = %v", test.field, test.value))
	}
}
