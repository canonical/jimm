// Copyright 2025 Canonical.

package db_test

import (
	"context"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	"github.com/google/go-cmp/cmp/cmpopts"
	jujuparams "github.com/juju/juju/rpc/params"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
)

func TestAddControllerUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.AddController(context.Background(), &dbmodel.Controller{})
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestAddController(c *qt.C) {
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	cloud := dbmodel.Cloud{
		Name: "test-cloud",
	}
	err = s.Database.AddCloud(context.Background(), &cloud)
	c.Assert(err, qt.IsNil)

	controller := dbmodel.Controller{
		Name:      "test-controller",
		UUID:      "00000000-0000-0000-0000-0000-0000000000001",
		CloudName: "test-cloud",
	}
	c1 := controller
	err = s.Database.AddController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	var dbController dbmodel.Controller
	result := s.Database.DB.Where("uuid = ?", controller.UUID).First(&dbController)
	c.Assert(result.Error, qt.Equals, nil)
	c.Assert(dbController, qt.DeepEquals, controller)

	err = s.Database.AddController(context.Background(), &c1)
	c.Assert(err, qt.Not(qt.IsNil))
	eError, ok := err.(*errors.Error)
	c.Assert(ok, qt.IsTrue)
	c.Assert(eError.Code, qt.Equals, errors.CodeAlreadyExists)
}

func (s *dbSuite) TestGetController(c *qt.C) {
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	err = s.Database.GetController(context.Background(), &dbmodel.Controller{})
	c.Assert(err, qt.ErrorMatches, `controller UUID or name must be provided`)

	cloud := dbmodel.Cloud{
		Name: "test-cloud",
	}
	err = s.Database.AddCloud(context.Background(), &cloud)
	c.Assert(err, qt.IsNil)

	controller := dbmodel.Controller{
		Name:      "test-controller",
		UUID:      "00000000-0000-0000-0000-0000-0000000000001",
		CloudName: "test-cloud",
	}
	err = s.Database.AddController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	dbController := dbmodel.Controller{
		UUID: controller.UUID,
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.Equals, nil)
	c.Assert(dbController, qt.CmpEquals(cmpopts.EquateEmpty()), controller)

	dbController = dbmodel.Controller{
		Name: controller.Name,
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.Equals, nil)
	c.Assert(dbController, qt.CmpEquals(cmpopts.EquateEmpty()), controller)

	dbController = dbmodel.Controller{
		Name: "no such controller",
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.Not(qt.IsNil))
	c.Assert(errors.ErrorCode(err), qt.Equals, errors.CodeNotFound)
}

func TestForEachControllerUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.ForEachController(context.Background(), nil)
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

const testForEachControllerEnv = `clouds:
- name: test
  type: test
  regions:
  - name: test-region
cloud-credentials:
- name: test-cred
  cloud: test
  owner: alice@canonical.com
  type: empty
controllers:
- name: test1
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test
  region: test-region-1
  cloud-regions:
    - cloud: test
      region: test-region
      priority: 1
- name: test2
  uuid: 00000001-0000-0000-0000-000000000002
  cloud: test
  region: test-region-2
- name: test3
  uuid: 00000001-0000-0000-0000-000000000003
  cloud: test
  region: test-region-3
`

func (s *dbSuite) TestForEachController(c *qt.C) {
	ctx := context.Background()
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	env := jimmtest.ParseEnvironment(c, testForEachControllerEnv)
	env.PopulateDB(c, s.Database)

	testError := errors.New("test error")
	err = s.Database.ForEachController(ctx, func(controller *dbmodel.Controller) error {
		return testError
	})
	c.Check(err, qt.Equals, testError)

	var controllers []string
	var cloudRegions []string
	err = s.Database.ForEachController(ctx, func(controller *dbmodel.Controller) error {
		controllers = append(controllers, controller.UUID)
		for _, i := range controller.CloudRegions {
			cloudRegions = append(cloudRegions, i.CloudRegion.Name)
		}
		return nil
	})
	c.Assert(err, qt.IsNil)
	c.Check(controllers, qt.DeepEquals, []string{
		"00000001-0000-0000-0000-000000000001",
		"00000001-0000-0000-0000-000000000002",
		"00000001-0000-0000-0000-000000000003",
	})
	c.Check(cloudRegions, qt.DeepEquals, []string{
		"test-region",
	})
}

func TestUpdateControllerUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.UpdateController(context.Background(), &dbmodel.Controller{ID: 1})
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestUpdateController(c *qt.C) {
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	cloud := dbmodel.Cloud{
		Name: "test-cloud",
		Type: "test-provider",
		Regions: []dbmodel.CloudRegion{{
			Name: "test-region",
		}},
	}
	c.Assert(s.Database.DB.Create(&cloud).Error, qt.IsNil)

	controller := dbmodel.Controller{
		Name:        "test-controller",
		UUID:        "00000000-0000-0000-0000-0000-0000000000001",
		CloudName:   "test-cloud",
		CloudRegion: "test-region",
	}
	err = s.Database.AddController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	dbController := dbmodel.Controller{
		UUID: controller.UUID,
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.Equals, nil)
	c.Assert(dbController, qt.CmpEquals(cmpopts.EquateEmpty()), controller)

	controller.Deprecated = true
	controller.AgentVersion = "test-agent-version"
	controller.Addresses = dbmodel.HostPorts{{{Address: jujuparams.Address{Value: "test-address"}, Port: 10}}}

	err = s.Database.UpdateController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	dbController = dbmodel.Controller{
		Name: controller.Name,
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.Equals, nil)
	c.Assert(dbController, qt.CmpEquals(cmpopts.EquateEmpty()), controller)

	err = s.Database.UpdateController(context.Background(), &dbmodel.Controller{})
	c.Assert(err, qt.Not(qt.IsNil))
	eError, ok := err.(*errors.Error)
	c.Assert(ok, qt.IsTrue)
	c.Assert(eError.Code, qt.Equals, errors.CodeNotFound)
}

func (s *dbSuite) TestDeleteController(c *qt.C) {
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	cloud := dbmodel.Cloud{
		Name: "test-cloud",
	}
	err = s.Database.AddCloud(context.Background(), &cloud)
	c.Assert(err, qt.IsNil)

	controller := dbmodel.Controller{
		Name:      "test-controller",
		UUID:      "00000000-0000-0000-0000-0000-0000000000001",
		CloudName: "test-cloud",
	}
	err = s.Database.AddController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	dbController := dbmodel.Controller{
		UUID: controller.UUID,
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.Equals, nil)
	c.Assert(dbController, qt.CmpEquals(cmpopts.EquateEmpty()), controller)

	err = s.Database.DeleteController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	dbController = dbmodel.Controller{
		Name: controller.Name,
	}
	err = s.Database.GetController(context.Background(), &dbController)
	c.Assert(err, qt.ErrorMatches, "controller not found")

	err = s.Database.DeleteController(context.Background(), &dbmodel.Controller{})
	c.Assert(err, qt.ErrorMatches, "controller not found")
}

func TestForEachControllerModelUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.ForEachControllerModel(context.Background(), nil, nil)
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

const testForEachControllerModelEnv = `clouds:
- name: test
  type: test
  regions:
  - name: test-region
cloud-credentials:
- name: test-cred
  cloud: test
  owner: alice@canonical.com
  type: empty
controllers:
- name: test
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test
  region: test-region
- name: test-2
  uuid: 00000001-0000-0000-0000-000000000002
  cloud: test
  region: test-region
models:
- name: test-1
  owner: alice@canonical.com
  uuid: 00000002-0000-0000-0000-000000000001
  controller: test
  cloud: test
  region: test-region
  cloud-credential: test-cred
- name: test-2
  owner: alice@canonical.com
  uuid: 00000002-0000-0000-0000-000000000002
  controller: test
  cloud: test
  region: test-region
  cloud-credential: test-cred
- name: test-3
  owner: alice@canonical.com
  uuid: 00000002-0000-0000-0000-000000000003
  controller: test-2
  cloud: test
  region: test-region
  cloud-credential: test-cred
- name: test-4
  owner: alice@canonical.com
  uuid: 00000002-0000-0000-0000-000000000004
  controller: test
  cloud: test
  region: test-region
  cloud-credential: test-cred
`

func (s *dbSuite) TestForEachControllerModel(c *qt.C) {
	ctx := context.Background()
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	env := jimmtest.ParseEnvironment(c, testForEachControllerModelEnv)
	env.PopulateDB(c, s.Database)

	ctl := env.Controller("test").DBObject(c, s.Database)
	testError := errors.New("test error")
	err = s.Database.ForEachControllerModel(ctx, &ctl, func(_ *dbmodel.Model) error {
		return testError
	})
	c.Check(err, qt.Equals, testError)

	var models []string
	err = s.Database.ForEachControllerModel(ctx, &ctl, func(model *dbmodel.Model) error {
		models = append(models, model.UUID.String)
		return nil
	})
	c.Assert(err, qt.IsNil)
	c.Check(models, qt.DeepEquals, []string{
		"00000002-0000-0000-0000-000000000001",
		"00000002-0000-0000-0000-000000000002",
		"00000002-0000-0000-0000-000000000004",
	})
}

func (s *dbSuite) TestCountControllers(c *qt.C) {
	err := s.Database.Migrate(context.Background())
	c.Assert(err, qt.Equals, nil)

	count, err := s.Database.CountControllers(context.Background())
	c.Assert(err, qt.IsNil)
	c.Assert(count, qt.Equals, 0)

	cloud := dbmodel.Cloud{
		Name: "test-cloud",
	}
	err = s.Database.AddCloud(context.Background(), &cloud)
	c.Assert(err, qt.IsNil)

	controller := dbmodel.Controller{
		Name:      "test-controller",
		UUID:      "00000000-0000-0000-0000-0000-0000000000001",
		CloudName: "test-cloud",
	}
	err = s.Database.AddController(context.Background(), &controller)
	c.Assert(err, qt.Equals, nil)

	count, err = s.Database.CountControllers(context.Background())
	c.Assert(err, qt.IsNil)
	c.Assert(count, qt.Equals, 1)
}

func TestFilterControllersUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	_, err := d.FilterControllers(context.Background(), db.ControllerFilter{})
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

// filterControllersEnv names each controller after its agent version.
// They are added in this order, one hour apart.
const filterControllersEnv = `clouds:
- name: test-cloud
  type: test
  regions:
  - name: r1
  - name: r2
controllers:
- name: v4-10
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test-cloud
  region: r2
  agent-version: 4.10.1
  cloud-regions:
  - cloud: test-cloud
    region: r1
    priority: 1
  - cloud: test-cloud
    region: r2
    priority: 10
- name: v4-9
  uuid: 00000001-0000-0000-0000-000000000002
  cloud: test-cloud
  region: r1
  agent-version: 4.9.0
  cloud-regions:
  - cloud: test-cloud
    region: r1
    priority: 10
- name: v4-1-2
  uuid: 00000001-0000-0000-0000-000000000003
  cloud: test-cloud
  region: r1
  agent-version: 4.1.2
  cloud-regions:
  - cloud: test-cloud
    region: r1
    priority: 10
- name: v4-1-4
  uuid: 00000001-0000-0000-0000-000000000004
  cloud: test-cloud
  region: r1
  agent-version: 4.1.4
  cloud-regions:
  - cloud: test-cloud
    region: r1
    priority: 1
- name: v4-1-beta2
  uuid: 00000001-0000-0000-0000-000000000005
  cloud: test-cloud
  region: r1
  agent-version: 4.1-beta2
- name: v3-6-deprecated
  uuid: 00000001-0000-0000-0000-000000000006
  cloud: test-cloud
  region: r1
  agent-version: 3.6.1
  deprecated: true
- name: v3-6-unavailable
  uuid: 00000001-0000-0000-0000-000000000007
  cloud: test-cloud
  region: r1
  agent-version: 3.6.2
  deprecated: true
- name: no-version
  uuid: 00000001-0000-0000-0000-000000000008
  cloud: test-cloud
  region: r1
- name: bad-version
  uuid: 00000001-0000-0000-0000-000000000009
  cloud: test-cloud
  region: r1
  agent-version: not-a-version
`

func (s *dbSuite) TestFilterControllers(c *qt.C) {
	ctx := context.Background()
	err := s.Database.Migrate(ctx)
	c.Assert(err, qt.IsNil)

	env := jimmtest.ParseEnvironment(c, filterControllersEnv)
	env.PopulateDB(c, s.Database)

	base := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	for i, ctl := range env.Controllers {
		err := s.Database.DB.Model(&dbmodel.Controller{}).
			Where("name = ?", ctl.Name).
			Update("created_at", base.Add(time.Duration(i)*time.Hour)).Error
		c.Assert(err, qt.IsNil)
	}

	// v3-6-unavailable is deprecated and unavailable, so it counts as
	// unavailable only.
	err = s.Database.DB.Model(&dbmodel.Controller{}).
		Where("name = ?", "v3-6-unavailable").
		Update("unavailable_since", time.Now()).Error
	c.Assert(err, qt.IsNil)

	tests := []struct {
		about    string
		filter   db.ControllerFilter
		expected []string
	}{{
		about: "default order: version, then newest first",
		// 4.10 is above 4.9. The 4.1 controllers tie on version, so the
		// newest comes first. Unknown versions are last.
		expected: []string{
			"v4-10", "v4-9", "v4-1-beta2", "v4-1-4", "v4-1-2",
			"v3-6-unavailable", "v3-6-deprecated", "bad-version", "no-version",
		},
	}, {
		about:  "name order",
		filter: db.ControllerFilter{OrderBy: "name:asc"},
		expected: []string{
			"bad-version", "no-version", "v3-6-deprecated", "v3-6-unavailable",
			"v4-1-2", "v4-1-4", "v4-1-beta2", "v4-10", "v4-9",
		},
	}, {
		about:  "version descending ignores the patch",
		filter: db.ControllerFilter{OrderBy: "version:desc,name:asc"},
		expected: []string{
			"v4-10", "v4-9", "v4-1-2", "v4-1-4", "v4-1-beta2",
			"v3-6-deprecated", "v3-6-unavailable", "bad-version", "no-version",
		},
	}, {
		about:  "version ascending still puts unknown versions last",
		filter: db.ControllerFilter{OrderBy: "version:asc,name:asc"},
		expected: []string{
			"v3-6-deprecated", "v3-6-unavailable", "v4-1-2", "v4-1-4",
			"v4-1-beta2", "v4-9", "v4-10", "bad-version", "no-version",
		},
	}, {
		about:    "major.minor matches any patch and tagged versions",
		filter:   db.ControllerFilter{Version: "4.1", OrderBy: "name:asc"},
		expected: []string{"v4-1-2", "v4-1-4", "v4-1-beta2"},
	}, {
		about:    "major matches any minor",
		filter:   db.ControllerFilter{Version: "3", OrderBy: "name:asc"},
		expected: []string{"v3-6-deprecated", "v3-6-unavailable"},
	}, {
		about:    "available",
		filter:   db.ControllerFilter{Status: "available", Version: "4", OrderBy: "name:asc"},
		expected: []string{"v4-1-2", "v4-1-4", "v4-1-beta2", "v4-10", "v4-9"},
	}, {
		about:    "deprecated excludes unavailable controllers",
		filter:   db.ControllerFilter{Status: "deprecated"},
		expected: []string{"v3-6-deprecated"},
	}, {
		about:    "unavailable",
		filter:   db.ControllerFilter{Status: "unavailable"},
		expected: []string{"v3-6-unavailable"},
	}, {
		about:  "default order with the cloud filter puts priority before age",
		filter: db.ControllerFilter{Cloud: "test-cloud", Region: "r1"},
		// v4-1-4 is newer than v4-1-2, but only supports r1.
		expected: []string{"v4-10", "v4-9", "v4-1-2", "v4-1-4"},
	}, {
		about:    "region filter only returns controllers serving the region",
		filter:   db.ControllerFilter{Cloud: "test-cloud", Region: "r2"},
		expected: []string{"v4-10"},
	}, {
		about:    "priority order",
		filter:   db.ControllerFilter{Cloud: "test-cloud", Region: "r1", OrderBy: "priority:desc,name:asc"},
		expected: []string{"v4-1-2", "v4-9", "v4-1-4", "v4-10"},
	}}

	for _, test := range tests {
		c.Run(test.about, func(c *qt.C) {
			controllers, err := s.Database.FilterControllers(ctx, test.filter)
			c.Assert(err, qt.IsNil)
			c.Check(dbControllerNames(controllers), qt.DeepEquals, test.expected)
		})
	}

	errorTests := []struct {
		about         string
		filter        db.ControllerFilter
		expectedError string
	}{{
		about:         "cloud without region",
		filter:        db.ControllerFilter{Cloud: "test-cloud"},
		expectedError: `cloud region is required when cloud "test-cloud" is set`,
	}, {
		about:         "region without cloud",
		filter:        db.ControllerFilter{Region: "r1"},
		expectedError: `cloud is required when cloud region "r1" is set`,
	}, {
		about:         "full version",
		filter:        db.ControllerFilter{Version: "4.1.3"},
		expectedError: `invalid version "4.1.3": .*`,
	}, {
		about:         "prefixed version",
		filter:        db.ControllerFilter{Version: "v4"},
		expectedError: `invalid version "v4": .*`,
	}, {
		about:         "unknown status",
		filter:        db.ControllerFilter{Status: "pending"},
		expectedError: `invalid status "pending": .*`,
	}, {
		about:         "unknown order key",
		filter:        db.ControllerFilter{OrderBy: "uuid:asc"},
		expectedError: `invalid order key "uuid": .*`,
	}, {
		about:         "missing direction",
		filter:        db.ControllerFilter{OrderBy: "name"},
		expectedError: `invalid order direction "" for key "name": .*`,
	}, {
		about:         "invalid direction",
		filter:        db.ControllerFilter{OrderBy: "name:up"},
		expectedError: `invalid order direction "up" for key "name": .*`,
	}, {
		about:         "empty term",
		filter:        db.ControllerFilter{OrderBy: "name:asc,"},
		expectedError: `invalid order key "": .*`,
	}, {
		about:         "repeated key",
		filter:        db.ControllerFilter{OrderBy: "name:asc,name:desc"},
		expectedError: `order key "name" is repeated`,
	}, {
		about:         "priority without the cloud filter",
		filter:        db.ControllerFilter{OrderBy: "priority:desc"},
		expectedError: `order key "priority" requires the cloud filter`,
	}}

	for _, test := range errorTests {
		c.Run(test.about, func(c *qt.C) {
			_, err := s.Database.FilterControllers(ctx, test.filter)
			c.Assert(err, qt.ErrorMatches, test.expectedError)
			c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeBadRequest)
		})
	}

	c.Run("deleted region priorities are ignored", func(c *qt.C) {
		cl := dbmodel.Cloud{Name: "test-cloud"}
		err := s.Database.GetCloud(ctx, &cl)
		c.Assert(err, qt.IsNil)
		ctlID := env.Controller("v4-1-2").DBObject(c, s.Database).ID
		for _, region := range cl.Regions {
			for _, crp := range region.Controllers {
				if crp.ControllerID == ctlID {
					err := s.Database.DeleteCloudRegionControllerPriority(ctx, &crp)
					c.Assert(err, qt.IsNil)
				}
			}
		}

		controllers, err := s.Database.FilterControllers(ctx, db.ControllerFilter{
			Cloud:  "test-cloud",
			Region: "r1",
		})
		c.Assert(err, qt.IsNil)
		c.Check(dbControllerNames(controllers), qt.DeepEquals, []string{"v4-10", "v4-9", "v4-1-4"})
	})
}

// dbControllerNames returns the names of the given controllers, in order.
func dbControllerNames(controllers []dbmodel.Controller) []string {
	names := make([]string, len(controllers))
	for i, ctl := range controllers {
		names[i] = ctl.Name
	}
	return names
}
