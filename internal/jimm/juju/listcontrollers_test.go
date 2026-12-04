// Copyright 2026 Canonical.

package juju_test

import (
	"context"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	jimmerrors "github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/juju"
	"github.com/canonical/jimm/v3/internal/openfga"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
	"github.com/canonical/jimm/v3/pkg/api/params"
)

// testFilterControllersEnv names controllers after the regions they serve
// and their priority in each. Bob can add models to every controller
// except os-r1p10-noaccess.
const testFilterControllersEnv = `clouds:
- name: openstack
  type: openstack
  regions:
  - name: r1
  - name: r2
users:
- username: alice@canonical.com
  controller-access: superuser
controllers:
- name: os-r1p10
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: openstack
  region: r1
  agent-version: 4.1.2
  cloud-regions:
  - cloud: openstack
    region: r1
    priority: 10
  users:
  - user: bob@canonical.com
    access: add-model
- name: os-r1p1-r2p10
  uuid: 00000001-0000-0000-0000-000000000002
  cloud: openstack
  region: r2
  agent-version: 4.1.4
  cloud-regions:
  - cloud: openstack
    region: r1
    priority: 1
  - cloud: openstack
    region: r2
    priority: 10
  users:
  - user: bob@canonical.com
    access: add-model
- name: os-r1p10-noaccess
  uuid: 00000001-0000-0000-0000-000000000003
  cloud: openstack
  region: r1
  agent-version: 4.1.0
  cloud-regions:
  - cloud: openstack
    region: r1
    priority: 10
`

// TestFilterControllers tests what FilterControllers adds to the database
// query: the permission check, the priority and creation time in the
// response, and pending bootstraps. The filters and ordering themselves
// are tested in internal/db.
func TestFilterControllers(t *testing.T) {
	c := qt.New(t)
	ctx := context.Background()

	j := newTestJujuManager(c, nil)

	env := jimmtest.ParseEnvironment(c, testFilterControllersEnv)
	env.PopulateDBAndPermissions(c, j.ResourceTag(), j.Database, j.OpenFGAClient)

	for _, b := range []dbmodel.ControllerBootstrap{
		{Name: "os-r1-bootstrapping", CloudName: "openstack", CloudRegion: "r1"},
		{Name: "os-r2-bootstrapping", CloudName: "openstack", CloudRegion: "r2"},
	} {
		err := j.Database.AddControllerBootstrap(ctx, &b)
		c.Assert(err, qt.IsNil)
	}

	// The test database stamps rows with the zero time, so give every
	// controller and bootstrap a creation time to check it is returned.
	created := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	for _, m := range []any{&dbmodel.Controller{}, &dbmodel.ControllerBootstrap{}} {
		err := j.Database.DB.Model(m).Where("TRUE").Update("created_at", created).Error
		c.Assert(err, qt.IsNil)
	}

	bobIdentity := env.User("bob@canonical.com").DBObject(c, j.Database)
	bob := openfga.NewUser(&bobIdentity, j.OpenFGAClient)

	aliceIdentity := env.User("alice@canonical.com").DBObject(c, j.Database)
	alice := openfga.NewUser(&aliceIdentity, j.OpenFGAClient)
	alice.JimmAdmin = true

	tests := []struct {
		about              string
		user               *openfga.User
		args               juju.ListControllersArgs
		expectedNames      []string
		expectedPriorities []int
		expectedError      string
	}{{
		about:              "users only get controllers they can add models to",
		user:               bob,
		args:               juju.ListControllersArgs{OrderBy: "name:asc"},
		expectedNames:      []string{"os-r1p1-r2p10", "os-r1p10"},
		expectedPriorities: []int{0, 0},
	}, {
		about:         "admins get every controller and no bootstraps",
		user:          alice,
		args:          juju.ListControllersArgs{OrderBy: "name:asc"},
		expectedNames: []string{"os-r1p1-r2p10", "os-r1p10", "os-r1p10-noaccess"},
	}, {
		about:              "priority is for the filtered region: r1",
		user:               bob,
		args:               juju.ListControllersArgs{Cloud: "openstack", Region: "r1", OrderBy: "name:asc"},
		expectedNames:      []string{"os-r1p1-r2p10", "os-r1p10"},
		expectedPriorities: []int{1, 10},
	}, {
		about:              "priority is for the filtered region: r2",
		user:               bob,
		args:               juju.ListControllersArgs{Cloud: "openstack", Region: "r2"},
		expectedNames:      []string{"os-r1p1-r2p10"},
		expectedPriorities: []int{10},
	}, {
		about:         "no match returns an empty list",
		user:          bob,
		args:          juju.ListControllersArgs{Version: "3"},
		expectedNames: []string{},
	}, {
		about:         "cloud without region",
		user:          bob,
		args:          juju.ListControllersArgs{Cloud: "openstack"},
		expectedError: `cloud region is required when cloud "openstack" is set`,
	}, {
		about:         "region without cloud",
		user:          bob,
		args:          juju.ListControllersArgs{Region: "r1"},
		expectedError: `cloud is required when cloud region "r1" is set`,
	}, {
		about:         "full version",
		user:          bob,
		args:          juju.ListControllersArgs{Version: "4.1.3"},
		expectedError: `invalid version "4.1.3": .*`,
	}, {
		about:         "prefixed version",
		user:          bob,
		args:          juju.ListControllersArgs{Version: "v4"},
		expectedError: `invalid version "v4": .*`,
	}, {
		about:         "unknown status",
		user:          bob,
		args:          juju.ListControllersArgs{Status: "pending"},
		expectedError: `invalid status "pending": must be available, deprecated, unavailable or bootstrapping`,
	}, {
		about:         "unknown order key",
		user:          bob,
		args:          juju.ListControllersArgs{OrderBy: "uuid:asc"},
		expectedError: `invalid order key "uuid": .*`,
	}, {
		about:         "missing order direction",
		user:          bob,
		args:          juju.ListControllersArgs{OrderBy: "name"},
		expectedError: `invalid order direction "" for key "name": .*`,
	}, {
		about:         "invalid order direction",
		user:          bob,
		args:          juju.ListControllersArgs{OrderBy: "name:up"},
		expectedError: `invalid order direction "up" for key "name": .*`,
	}, {
		about:         "empty order term",
		user:          bob,
		args:          juju.ListControllersArgs{OrderBy: "name:asc,"},
		expectedError: `invalid order key "": .*`,
	}, {
		about:         "repeated order key",
		user:          bob,
		args:          juju.ListControllersArgs{OrderBy: "name:asc,name:desc"},
		expectedError: `order key "name" is repeated`,
	}, {
		about:         "priority order without the cloud filter",
		user:          bob,
		args:          juju.ListControllersArgs{OrderBy: "priority:desc"},
		expectedError: `order key "priority" requires the cloud filter`,
	}, {
		about:         "pending bootstraps: region without cloud",
		user:          alice,
		args:          juju.ListControllersArgs{Region: "r1", Status: "bootstrapping"},
		expectedError: `cloud is required when cloud region "r1" is set`,
	}, {
		about:         "pending bootstraps: invalid version",
		user:          alice,
		args:          juju.ListControllersArgs{Version: "v4", Status: "bootstrapping"},
		expectedError: `invalid version "v4": .*`,
	}, {
		about:         "pending bootstraps: invalid order",
		user:          alice,
		args:          juju.ListControllersArgs{OrderBy: "uuid:asc", Status: "bootstrapping"},
		expectedError: `invalid order key "uuid": .*`,
	}, {
		about:         "admins get pending bootstraps",
		user:          alice,
		args:          juju.ListControllersArgs{Status: "bootstrapping"},
		expectedNames: []string{"os-r1-bootstrapping", "os-r2-bootstrapping"},
	}, {
		about:         "pending bootstraps with a cloud filter",
		user:          alice,
		args:          juju.ListControllersArgs{Cloud: "openstack", Region: "r2", Status: "bootstrapping"},
		expectedNames: []string{"os-r2-bootstrapping"},
	}, {
		about:         "pending bootstraps have no version",
		user:          alice,
		args:          juju.ListControllersArgs{Version: "4", Status: "bootstrapping"},
		expectedNames: []string{},
	}, {
		about:         "users get no pending bootstraps",
		user:          bob,
		args:          juju.ListControllersArgs{Status: "bootstrapping"},
		expectedNames: []string{},
	}}

	for _, test := range tests {
		c.Run(test.about, func(c *qt.C) {
			controllers, err := j.FilterControllers(ctx, test.user, test.args)
			if test.expectedError != "" {
				c.Assert(err, qt.ErrorMatches, test.expectedError)
				c.Check(jimmerrors.ErrorCode(err), qt.Equals, jimmerrors.CodeBadRequest)
				return
			}
			c.Assert(err, qt.IsNil)
			c.Check(controllerNames(controllers), qt.DeepEquals, test.expectedNames)
			if test.expectedPriorities != nil {
				priorities := make([]int, len(controllers))
				for i, ctl := range controllers {
					priorities[i] = ctl.Priority
				}
				c.Check(priorities, qt.DeepEquals, test.expectedPriorities)
			}
			for _, ctl := range controllers {
				c.Check(ctl.CreatedAt.Equal(created), qt.IsTrue, qt.Commentf("controller %q", ctl.Name))
			}
		})
	}
}

// controllerNames returns the names of the given controllers, in order.
func controllerNames(controllers []params.ControllerInfo) []string {
	names := make([]string, len(controllers))
	for i, ctl := range controllers {
		names[i] = ctl.Name
	}
	return names
}
