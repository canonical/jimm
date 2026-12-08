// Copyright 2025 Canonical.

package db_test

import (
	"context"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
)

func TestAddCloudUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.AddCloud(context.Background(), &dbmodel.Cloud{})
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestAddCloud(c *qt.C) {
	ctx := context.Background()

	cl := dbmodel.Cloud{
		Name:             "test-cloud",
		Type:             "test-provider",
		Endpoint:         "https://example.com",
		IdentityEndpoint: "https://identity.example.com",
		StorageEndpoint:  "https://storage.example.com",
		Regions: []dbmodel.CloudRegion{{
			Name:    "test-cloud-region",
			Virtual: true,
		}},
		CACertificates: dbmodel.Strings{"CACERT 1", "CACERT 2"},
		SkipTLSVerify:  true,
	}

	err := s.Database.AddCloud(ctx, &cl)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUpgradeInProgress)

	err = s.Database.Migrate(context.Background())
	c.Assert(err, qt.IsNil)

	err = s.Database.AddCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)

	cl2 := dbmodel.Cloud{
		Name: cl.Name,
	}
	err = s.Database.AddCloud(ctx, &cl2)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeAlreadyExists)

	cl3 := dbmodel.Cloud{
		Name: cl.Name,
	}

	err = s.Database.GetCloud(ctx, &cl3)
	c.Assert(err, qt.IsNil)
	c.Check(cl3, qt.CmpEquals(cmpopts.EquateEmpty()), cl)
}

func TestGetCloudUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.GetCloud(context.Background(), &dbmodel.Cloud{})
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestGetCloud(c *qt.C) {
	ctx := context.Background()

	cl := dbmodel.Cloud{
		Name: "test-cloud",
	}
	err := s.Database.GetCloud(ctx, &cl)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUpgradeInProgress)

	err = s.Database.Migrate(context.Background())
	c.Assert(err, qt.IsNil)

	err = s.Database.GetCloud(ctx, &cl)
	c.Check(err, qt.ErrorMatches, `cloud "test-cloud" not found`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeNotFound)

	cl2 := dbmodel.Cloud{
		Name:             "test-cloud",
		Type:             "test-provider",
		Endpoint:         "https://example.com",
		IdentityEndpoint: "https://identity.example.com",
		StorageEndpoint:  "https://storage.example.com",
		Regions: []dbmodel.CloudRegion{{
			Name: "test-cloud-region",
		}},
		CACertificates: dbmodel.Strings{"CACERT 1", "CACERT 2"},
		SkipTLSVerify:  true,
	}

	err = s.Database.AddCloud(ctx, &cl2)
	c.Assert(err, qt.IsNil)

	err = s.Database.GetCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)
	c.Check(cl, qt.CmpEquals(cmpopts.EquateEmpty()), cl2)
}
func TestGetCloudsUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	_, err := d.GetClouds(context.Background())
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestGetClouds(c *qt.C) {
	ctx := context.Background()

	_, err := s.Database.GetClouds(ctx)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUpgradeInProgress)

	err = s.Database.Migrate(context.Background())
	c.Assert(err, qt.IsNil)

	clouds, err := s.Database.GetClouds(ctx)
	c.Assert(err, qt.IsNil)
	c.Check(clouds, qt.HasLen, 0)

	cl := dbmodel.Cloud{
		Name:             "test-cloud",
		Type:             "test-provider",
		Endpoint:         "https://example.com",
		IdentityEndpoint: "https://identity.example.com",
		StorageEndpoint:  "https://storage.example.com",
		Regions: []dbmodel.CloudRegion{{
			Name: "test-cloud-region",
		}},
		CACertificates: dbmodel.Strings{"CACERT 1", "CACERT 2"},
	}

	err = s.Database.AddCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)

	clouds, err = s.Database.GetClouds(ctx)
	c.Assert(err, qt.IsNil)
	c.Check(clouds, qt.CmpEquals(cmpopts.EquateEmpty()), []dbmodel.Cloud{cl})
}

func TestUpdateCloudUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.UpdateCloud(context.Background(), &dbmodel.Cloud{})
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestUpdateCloud(c *qt.C) {
	ctx := context.Background()

	cl := dbmodel.Cloud{
		Name:             "test-cloud",
		Type:             "test-provider",
		Endpoint:         "https://example.com",
		IdentityEndpoint: "https://identity.example.com",
		StorageEndpoint:  "https://storage.example.com",
		Regions: []dbmodel.CloudRegion{{
			Name: "test-cloud-region",
		}},
		CACertificates: dbmodel.Strings{"CACERT 1", "CACERT 2"},
	}

	err := s.Database.UpdateCloud(ctx, &cl)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUpgradeInProgress)

	err = s.Database.Migrate(context.Background())
	c.Assert(err, qt.IsNil)

	err = s.Database.UpdateCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)

	cl2 := dbmodel.Cloud{
		Name: "test-cloud",
	}

	err = s.Database.GetCloud(ctx, &cl2)
	c.Assert(err, qt.IsNil)
	c.Check(cl2, jimmtest.DBObjectEquals, cl)

	cl2.Endpoint = "https://new.example.com"
	cl2.IdentityEndpoint = "https://new.identity.example.com"
	cl2.StorageEndpoint = "https://new.storage.example.com"
	cl2.SkipTLSVerify = false
	cl2.Regions = append(cl2.Regions, dbmodel.CloudRegion{
		Name:             "test-cloud-region-2",
		Endpoint:         "https://new.region.example.com",
		IdentityEndpoint: "https://new.region.identity.example.com",
		StorageEndpoint:  "https://new.region.storage.example.com",
	})

	err = s.Database.UpdateCloud(ctx, &cl2)
	c.Assert(err, qt.IsNil)

	cl3 := dbmodel.Cloud{
		Name: "test-cloud",
	}

	err = s.Database.GetCloud(ctx, &cl3)
	c.Assert(err, qt.IsNil)
	c.Check(cl3, jimmtest.DBObjectEquals, cl2)

	// Removing and renaming regions must remove the stale regions and their
	// controller priorities, while preserving priorities for retained regions.
	env := jimmtest.ParseEnvironment(c, `
clouds:
- name: cloud-with-priorities
  type: test-provider
  regions:
  - name: retained
  - name: removed
  - name: renamed
controllers:
- name: test-controller
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: cloud-with-priorities
  region: retained
  cloud-regions:
  - cloud: cloud-with-priorities
    region: retained
    priority: 10
  - cloud: cloud-with-priorities
    region: removed
    priority: 1
  - cloud: cloud-with-priorities
    region: renamed
    priority: 1
`)
	env.PopulateDB(c, s.Database)

	updated := dbmodel.Cloud{Name: "cloud-with-priorities"}
	err = s.Database.GetCloud(ctx, &updated)
	c.Assert(err, qt.IsNil)
	stalePriorityIDs := []uint{
		updated.Region("removed").Controllers[0].ID,
		updated.Region("renamed").Controllers[0].ID,
	}
	updated.Regions = []dbmodel.CloudRegion{
		updated.Region("retained"),
		{
			Name: "replacement",
		},
	}
	err = s.Database.UpdateCloud(ctx, &updated)
	c.Assert(err, qt.IsNil)

	got := dbmodel.Cloud{Name: updated.Name}
	err = s.Database.GetCloud(ctx, &got)
	c.Assert(err, qt.IsNil)
	c.Check(got.Regions, qt.HasLen, 2)
	c.Check(got.Region("retained").Name, qt.Equals, "retained")
	c.Check(got.Region("retained").Controllers, qt.HasLen, 1)
	c.Check(got.Region("retained").Controllers[0].Priority, qt.Equals, uint(10))
	c.Check(got.Region("replacement").Name, qt.Equals, "replacement")
	c.Check(got.Region("removed").Name, qt.Equals, "")
	c.Check(got.Region("renamed").Name, qt.Equals, "")

	var stalePriorities []dbmodel.CloudRegionControllerPriority
	err = s.Database.DB.WithContext(ctx).
		Where("id IN ?", stalePriorityIDs).
		Find(&stalePriorities).Error
	c.Assert(err, qt.IsNil)
	c.Check(stalePriorities, qt.HasLen, 0)

	// The Juju manager normalizes an empty update to the default region before
	// calling Database.UpdateCloud. The database layer still reconciles an empty
	// set when called directly.
	updated.Regions = nil
	err = s.Database.UpdateCloud(ctx, &updated)
	c.Assert(err, qt.IsNil)

	got = dbmodel.Cloud{Name: updated.Name}
	err = s.Database.GetCloud(ctx, &got)
	c.Assert(err, qt.IsNil)
	c.Check(got.Regions, qt.HasLen, 0)
}

func TestFindRegionUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	cr, err := d.FindRegionByCloudType(context.Background(), "", "")
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
	c.Check(cr, qt.IsNil)
}

func (s *dbSuite) TestFindRegionByCloudType(c *qt.C) {
	ctx := context.Background()

	err := s.Database.Migrate(ctx)
	c.Assert(err, qt.IsNil)

	env := jimmtest.ParseEnvironment(c, `clouds:
- name: test
  type: testp
  regions:
  - name: test-region
controllers:
- name: test
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test
  region: test-region
  cloud-regions:
  - cloud: test
    region: test-region
    priority: 1
`)
	env.PopulateDB(c, s.Database)

	cr, err := s.Database.FindRegionByCloudType(ctx, "testp", "test-region")
	c.Assert(err, qt.IsNil)
	c.Check(cr, jimmtest.DBObjectEquals, &dbmodel.CloudRegion{
		Cloud: dbmodel.Cloud{
			Name: "test",
			Type: "testp",
		},
		Name: "test-region",
		Controllers: []dbmodel.CloudRegionControllerPriority{{
			Controller: dbmodel.Controller{
				Name:        "test",
				UUID:        "00000001-0000-0000-0000-000000000001",
				CloudName:   "test",
				CloudRegion: "test-region",
			},
			Priority: 1,
		}},
	})

	_, err = s.Database.FindRegionByCloudType(ctx, "no-such", "region")
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeNotFound)
}
func (s *dbSuite) TestFindRegionByCloudName(c *qt.C) {
	ctx := context.Background()

	err := s.Database.Migrate(ctx)
	c.Assert(err, qt.IsNil)

	env := jimmtest.ParseEnvironment(c, `clouds:
- name: test
  type: testp
  regions:
  - name: test-region
controllers:
- name: test
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test
  region: test-region
  cloud-regions:
  - cloud: test
    region: test-region
    priority: 1
`)
	env.PopulateDB(c, s.Database)

	cr, err := s.Database.FindRegionByCloudName(ctx, "test", "test-region")
	c.Assert(err, qt.IsNil)
	c.Check(cr, jimmtest.DBObjectEquals, &dbmodel.CloudRegion{
		Cloud: dbmodel.Cloud{
			Name: "test",
			Type: "testp",
		},
		Name: "test-region",
		Controllers: []dbmodel.CloudRegionControllerPriority{{
			Controller: dbmodel.Controller{
				Name:        "test",
				UUID:        "00000001-0000-0000-0000-000000000001",
				CloudName:   "test",
				CloudRegion: "test-region",
			},
			Priority: 1,
		}},
	})

	_, err = s.Database.FindRegionByCloudName(ctx, "no-such", "region")
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeNotFound)
}

func TestDeleteCloudUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.DeleteCloud(context.Background(), nil)
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestDeleteCloud(c *qt.C) {
	ctx := context.Background()

	cl := dbmodel.Cloud{
		Name:             "test-cloud",
		Type:             "test-provider",
		Endpoint:         "https://example.com",
		IdentityEndpoint: "https://identity.example.com",
		StorageEndpoint:  "https://storage.example.com",
		Regions: []dbmodel.CloudRegion{{
			Name: "test-cloud-region",
		}},
		CACertificates: dbmodel.Strings{"CACERT 1", "CACERT 2"},
	}

	err := s.Database.DeleteCloud(ctx, &cl)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUpgradeInProgress)

	err = s.Database.Migrate(context.Background())
	c.Assert(err, qt.IsNil)

	err = s.Database.AddCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)

	err = s.Database.DeleteCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)

	cl2 := dbmodel.Cloud{
		Name: cl.Name,
	}
	err = s.Database.GetCloud(ctx, &cl2)
	c.Check(err, qt.ErrorMatches, `cloud "test-cloud" not found`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeNotFound)
}

func TestDeleteCloudRegionControllerPriorityUnconfiguredDatabase(t *testing.T) {
	c := qt.New(t)

	var d db.Database
	err := d.DeleteCloudRegionControllerPriority(context.Background(), nil)
	c.Check(err, qt.ErrorMatches, `database not configured`)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeServerConfiguration)
}

func (s *dbSuite) TestDeleteCloudRegionControllerPriority(c *qt.C) {
	ctx := context.Background()

	crp := dbmodel.CloudRegionControllerPriority{ID: 1}

	err := s.Database.DeleteCloudRegionControllerPriority(ctx, &crp)
	c.Check(errors.ErrorCode(err), qt.Equals, errors.CodeUpgradeInProgress)

	err = s.Database.Migrate(context.Background())
	c.Assert(err, qt.IsNil)

	env := jimmtest.ParseEnvironment(c, `clouds:
- name: test-controller-cloud
  type: testp
  regions:
  - name: default
- name: test-cloud-1
  type: testp
  regions:
  - name: test-region-1
- name: test-cloud-2
  type: testp
  regions:
  - name: test-region-2
controllers:
- name: test
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test-controller-cloud
  region: default
  cloud-regions:
  - cloud: test-cloud-1
    region: test-region-1
    priority: 1
  - cloud: test-cloud-2
    region: test-region-2
    priority: 1
`)
	env.PopulateDB(c, s.Database)

	cl := dbmodel.Cloud{
		Name: "test-cloud-1",
	}
	err = s.Database.GetCloud(ctx, &cl)
	c.Assert(err, qt.IsNil)

	crp = cl.Regions[0].Controllers[0]

	err = s.Database.DeleteCloudRegionControllerPriority(ctx, &crp)
	c.Assert(err, qt.IsNil)

	cl2 := dbmodel.Cloud{
		Name: cl.Name,
	}
	err = s.Database.GetCloud(ctx, &cl2)
	c.Assert(err, qt.Equals, nil)

	for _, cr := range cl2.Regions {
		for _, controllerPriority := range cr.Controllers {
			c.Assert(controllerPriority.ID, qt.Not(qt.Equals), crp.ID)
		}
	}
}

// TestCloudRegionControllerPriorityUnique checks that migration 1001 removes
// soft-deleted and duplicate priorities, and that the index then rejects new
// duplicates.
func (s *dbSuite) TestCloudRegionControllerPriorityUnique(c *qt.C) {
	ctx := context.Background()

	migrations, err := migrationsBelow(1001)
	c.Assert(err, qt.IsNil)
	err = s.Database.MigrateFromSource(ctx, migrations, "migrations")
	c.Assert(err, qt.IsNil)

	env := jimmtest.ParseEnvironment(c, `clouds:
- name: test-cloud
  type: testp
  regions:
  - name: r1
controllers:
- name: test
  uuid: 00000001-0000-0000-0000-000000000001
  cloud: test-cloud
  region: r1
  cloud-regions:
  - cloud: test-cloud
    region: r1
    priority: 1
`)
	env.PopulateDB(c, s.Database)

	region, err := s.Database.FindRegionByCloudName(ctx, "test-cloud", "r1")
	c.Assert(err, qt.IsNil)
	newPriority := func(priority uint) *dbmodel.CloudRegionControllerPriority {
		return &dbmodel.CloudRegionControllerPriority{
			CloudRegionID: region.ID,
			ControllerID:  region.Controllers[0].ControllerID,
			Priority:      priority,
		}
	}

	// Before the migration, duplicates can be added. PopulateDB added the
	// first, at priority 1.
	for _, priority := range []uint{10, 1} {
		err := s.Database.DB.Create(newPriority(priority)).Error
		c.Assert(err, qt.IsNil)
	}
	// A soft-deleted priority is removed before the duplicates, so its higher
	// priority is not kept.
	err = s.Database.DB.Exec(
		"INSERT INTO cloud_region_controller_priorities (cloud_region_id, controller_id, priority, deleted_at) VALUES (?, ?, 100, now())",
		region.ID, region.Controllers[0].ControllerID,
	).Error
	c.Assert(err, qt.IsNil)

	err = s.Database.Migrate(ctx)
	c.Assert(err, qt.IsNil)

	// The highest priority is kept.
	var priorities []dbmodel.CloudRegionControllerPriority
	err = s.Database.DB.Where("cloud_region_id = ?", region.ID).Find(&priorities).Error
	c.Assert(err, qt.IsNil)
	c.Assert(priorities, qt.HasLen, 1)
	c.Check(priorities[0].Priority, qt.Equals, uint(10))

	err = s.Database.DB.Create(newPriority(1)).Error
	c.Check(err, qt.ErrorMatches, `.*duplicate key value violates unique constraint "idx_cloud_region_controller_priorities_region_controller".*`)

	// A deleted priority does not stop the controller being re-added.
	err = s.Database.DeleteCloudRegionControllerPriority(ctx, &priorities[0])
	c.Assert(err, qt.IsNil)
	err = s.Database.DB.Create(newPriority(1)).Error
	c.Check(err, qt.IsNil)
}
