// Copyright 2026 Canonical.

package metadata_test

import (
	"context"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	"github.com/frankban/quicktest/qtsuite"
	"github.com/google/uuid"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/metadata"
	"github.com/canonical/jimm/v3/internal/openfga"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
	"github.com/canonical/jimm/v3/internal/testutils/testdb"
)

const testMetadataEnv = `users:
- username: bob@canonical.com
- username: carol@canonical.com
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
  users:
  - user: bob@canonical.com
    access: admin
  - user: carol@canonical.com
    access: read
`

type metadataSuite struct {
	manager *metadata.Manager
	db      *db.Database
	ofga    *openfga.OFGAClient
	bob     *openfga.User
	carol   *openfga.User
	model   string
}

func (s *metadataSuite) Init(c *qt.C) {
	s.db = &db.Database{DB: testdb.PostgresDB(c, time.Now)}
	c.Assert(s.db.Migrate(context.Background()), qt.IsNil)

	ofgaClient, _, _, err := jimmtest.SetupTestOFGAClient(c.Name())
	c.Assert(err, qt.IsNil)
	s.ofga = ofgaClient

	s.manager = metadata.NewManager(s.db)

	env := jimmtest.ParseEnvironment(c, testMetadataEnv)
	jimmTag := names.NewControllerTag("jimm-test")
	env.PopulateDBAndPermissions(c, jimmTag, s.db, ofgaClient)

	bob := env.User("bob@canonical.com").DBObject(c, s.db)
	s.bob = openfga.NewUser(&bob, ofgaClient)
	carol := env.User("carol@canonical.com").DBObject(c, s.db)
	s.carol = openfga.NewUser(&carol, ofgaClient)
	s.model = "00000002-0000-0000-0000-000000000001"
}

func TestMetadataManager(t *testing.T) {
	qtsuite.Run(qt.New(t), &metadataSuite{})
}

// TestAuthorization covers the manager's own concern: which relation each
// operation requires. Storage and validation behaviour is covered by the db
// layer tests.
func (s *metadataSuite) TestAuthorization(c *qt.C) {
	ctx := context.Background()
	target := s.modelTarget()
	values := map[string]any{"Owner": "a@b.org"}

	// A reader can read but not write or remove.
	_, err := s.manager.GetMetadata(ctx, s.carol, target)
	c.Assert(err, qt.IsNil)
	c.Check(errors.ErrorCode(s.manager.SetMetadata(ctx, s.carol, target, values)), qt.Equals, errors.CodeUnauthorized)
	c.Check(errors.ErrorCode(s.manager.RemoveMetadata(ctx, s.carol, target, []string{"Owner"}, false)), qt.Equals, errors.CodeUnauthorized)

	// A writer can do all three.
	c.Assert(s.manager.SetMetadata(ctx, s.bob, target, values), qt.IsNil)
	_, err = s.manager.GetMetadata(ctx, s.bob, target)
	c.Assert(err, qt.IsNil)
	c.Assert(s.manager.RemoveMetadata(ctx, s.bob, target, []string{"Owner"}, false), qt.IsNil)

	// No user, or a user with no relation to the model, is unauthorized.
	_, err = s.manager.GetMetadata(ctx, nil, target)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUnauthorized)
	stranger, err := dbmodel.NewIdentity("stranger@canonical.com")
	c.Assert(err, qt.IsNil)
	c.Assert(s.db.DB.Create(stranger).Error, qt.IsNil)
	strangerUser := openfga.NewUser(stranger, s.ofga)
	c.Check(errors.ErrorCode(s.manager.SetMetadata(ctx, strangerUser, target, values)), qt.Equals, errors.CodeUnauthorized)
}

// TestEntityTypeDispatch covers the manager's switch on the entity type:
// model and application targets hit different db methods and stay distinct.
func (s *metadataSuite) TestEntityTypeDispatch(c *qt.C) {
	ctx := context.Background()

	c.Assert(s.manager.SetMetadata(ctx, s.bob, s.modelTarget(), map[string]any{"Owner": "a@b.org"}), qt.IsNil)
	c.Assert(s.manager.SetMetadata(ctx, s.bob, s.appTarget("my-app"), map[string]any{"SLA": 90.0}), qt.IsNil)

	modelValues, err := s.manager.GetMetadata(ctx, s.bob, s.modelTarget())
	c.Assert(err, qt.IsNil)
	c.Check(modelValues, qt.DeepEquals, map[string]any{"Owner": "a@b.org"})

	appValues, err := s.manager.GetMetadata(ctx, s.bob, s.appTarget("my-app"))
	c.Assert(err, qt.IsNil)
	c.Check(appValues, qt.DeepEquals, map[string]any{"SLA": 90.0})
}

// TestDecodeValue covers the manager's JSON decoding of incoming values,
// which happens before the db layer sees them.
func (s *metadataSuite) TestDecodeValue(c *qt.C) {
	ctx := context.Background()
	err := s.manager.SetMetadata(ctx, s.bob, s.modelTarget(), map[string]any{"Owner": "not json"})
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
}

func (s *metadataSuite) TestGetSchema(c *qt.C) {
	ctx := context.Background()

	response, err := s.manager.GetSchema(ctx)
	c.Assert(err, qt.IsNil)
	c.Assert(response.Schemas, qt.HasLen, 2)
	c.Check(response.Schemas[0].EntityType, qt.Equals, "model")
	c.Assert(response.Schemas[0].Fields, qt.HasLen, 2)
	// Fields are sorted by display name: Environment, Owner.
	c.Check(response.Schemas[0].Fields[0].DisplayName, qt.Equals, "Environment")
	c.Check(response.Schemas[0].Fields[0].Limit, qt.Equals, 3)
	c.Check(response.Schemas[0].Fields[0].Enum, qt.DeepEquals, []string{"dev", "staging", "prod"})
	c.Check(response.Schemas[0].Fields[1].DisplayName, qt.Equals, "Owner")
	c.Check(response.Schemas[0].Fields[1].Format, qt.Equals, "email")
	c.Check(response.Schemas[0].Fields[1].MaxLength, qt.Equals, 1000)
	c.Check(response.Schemas[1].EntityType, qt.Equals, "application")
	c.Assert(response.Schemas[1].Fields, qt.HasLen, 2)
	c.Check(response.Schemas[1].Fields[1].DisplayName, qt.Equals, "SLA")
	c.Check(response.Schemas[1].Fields[1].Minimum, qt.Not(qt.IsNil))
	c.Check(response.Schemas[1].Fields[1].Maximum, qt.Not(qt.IsNil))
}

// TestQuery covers the manager's query concerns: results are scoped to the
// caller's readable models and returned as entity tags. Matching semantics are
// covered by the db layer tests.
func (s *metadataSuite) TestQuery(c *qt.C) {
	ctx := context.Background()

	c.Assert(s.manager.SetMetadata(ctx, s.bob, s.modelTarget(), map[string]any{"Owner": "a@b.org"}), qt.IsNil)
	c.Assert(s.manager.SetMetadata(ctx, s.bob, s.appTarget("my-app"), map[string]any{"SLA": 90.0}), qt.IsNil)

	// An empty filter lists every entity with metadata in readable models,
	// as model and application tags.
	matches, err := s.manager.QueryMetadata(ctx, s.bob, nil)
	c.Assert(err, qt.IsNil)
	c.Assert(matches, qt.HasLen, 2)
	c.Check(matches[0].Entity.EntityTag, qt.Equals, names.NewModelTag(s.model).String())
	c.Check(matches[1].Entity.EntityTag, qt.Equals, "application-my-app")
	c.Check(matches[1].Entity.ModelTag, qt.Equals, names.NewModelTag(s.model).String())

	// A user with no relation to the model sees nothing.
	stranger, err := dbmodel.NewIdentity("stranger@canonical.com")
	c.Assert(err, qt.IsNil)
	c.Assert(s.db.DB.Create(stranger).Error, qt.IsNil)
	matches, err = s.manager.QueryMetadata(ctx, openfga.NewUser(stranger, s.ofga), nil)
	c.Assert(err, qt.IsNil)
	c.Check(matches, qt.HasLen, 0)

	// No user is unauthorized.
	_, err = s.manager.QueryMetadata(ctx, nil, nil)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUnauthorized)
}

// modelTarget returns the suite's model as a typed entity target.
func (s *metadataSuite) modelTarget() metadata.EntityTarget {
	id, err := uuid.Parse(s.model)
	if err != nil {
		panic(err)
	}
	return metadata.EntityTarget{Type: dbmodel.EntityTypeModel, Model: db.ModelTarget{UUID: id}}
}

// appTarget returns an application in the suite's model as a typed entity target.
func (s *metadataSuite) appTarget(name string) metadata.EntityTarget {
	return metadata.EntityTarget{
		Type:        dbmodel.EntityTypeApplication,
		Model:       s.modelTarget().Model,
		Application: names.NewApplicationTag(name),
	}
}
