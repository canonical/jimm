// Copyright 2025 Canonical.

package db

import (
	"context"
	"regexp"
	"strings"

	"gorm.io/gorm/clause"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/servermon"
)

// AddController stores the controller information.
func (d *Database) AddController(ctx context.Context, controller *dbmodel.Controller) (err error) {
	const op = "db.AddController"
	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx)

	if err := db.Create(controller).Error; err != nil {
		return dbError(err)
	}
	return nil
}

// GetController returns controller information based on the
// controller UUID or name.
func (d *Database) GetController(ctx context.Context, controller *dbmodel.Controller) (err error) {
	const op = "db.GetController"
	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx)

	switch {
	case controller.UUID != "":
		db = db.Where("uuid = ?", controller.UUID)
	case controller.Name != "":
		db = db.Where("name = ?", controller.Name)
	default:
		return errors.Codef(errors.CodeBadRequest, "controller UUID or name must be provided")
	}
	db = db.Preload("CloudRegions").Preload("CloudRegions.CloudRegion").Preload("CloudRegions.CloudRegion.Cloud")
	if err := db.First(&controller).Error; err != nil {
		err = dbError(err)
		if errors.ErrorCode(err) == errors.CodeNotFound {
			return errors.Codef(errors.CodeNotFound, "controller not found")
		}
		return err
	}
	return nil
}

// UpdateController updates the given controller record. UpdateController will not store any
// changes to a controller's CloudRegions or Models.
func (d *Database) UpdateController(ctx context.Context, controller *dbmodel.Controller) (err error) {
	const op = "db.UpdateController"

	if controller.ID == 0 {
		return errors.Codef(errors.CodeNotFound, `controller not found`)
	}

	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx)
	db = db.Omit("CloudRegions").Omit("Models")
	if err := db.Save(controller).Error; err != nil {
		return dbError(err)
	}
	return nil
}

// DeleteController removes the specified controller from the database.
func (d *Database) DeleteController(ctx context.Context, controller *dbmodel.Controller) (err error) {
	const op = "db.DeleteController"
	if controller.ID == 0 {
		return errors.Codef(errors.CodeNotFound, `controller not found`)
	}

	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx)
	if err := db.Delete(controller).Error; err != nil {
		err := dbError(err)
		if errors.ErrorCode(err) == errors.CodeNotFound {
			return errors.Codef(errors.CodeNotFound, "controller not found")
		}
		return err
	}
	if err := db.Select(clause.Associations).Delete(controller).Error; err != nil {
		return err
	}
	return nil
}

// ForEachController iterates through every controller calling the given function
// for each one. If the given function returns an error the iteration
// will stop immediately and the error will be returned unmodified.
func (d *Database) ForEachController(ctx context.Context, f func(*dbmodel.Controller) error) (err error) {
	const op = "db.ForEachController"

	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx)
	db = db.Preload("CloudRegions").Preload("CloudRegions.CloudRegion").Preload("CloudRegions.CloudRegion.Cloud")

	var controllers []dbmodel.Controller
	if err := db.Order("name asc").Find(&controllers).Error; err != nil {
		return dbError(err)
	}
	for _, c := range controllers {
		if err := f(&c); err != nil {
			return err
		}
	}
	return nil
}

// ControllerFilter selects and orders the controllers returned by
// FilterControllers. Every field is optional.
type ControllerFilter struct {
	// Cloud and Region select the controllers that serve the cloud
	// region, whether they are deployed in it or only support it. They
	// must be set together.
	Cloud  string
	Region string

	// Version is a major ("4") or major.minor ("4.1") agent version. A
	// major version matches any minor version, and a major.minor version
	// matches any patch version.
	Version string

	// Status is available, deprecated or unavailable. An unavailable
	// controller is unavailable even when it is deprecated.
	Status string

	// OrderBy is a comma-separated list of key:direction pairs, using the
	// keys version, priority, created_at and name, and the directions asc
	// and desc. Priority requires the cloud filter.
	//
	// The keys are compared in turn like SQL's ORDER BY. That is,
	// controllers are sorted by the first key, and each later key only
	// breaks ties between controllers that are equal on every key before
	// it. For example, with "version:desc,priority:desc", two 4.1
	// controllers tie on version, so the one with the higher priority
	// comes first. Version compares major.minor only, so 4.1.2 and 4.1.4
	// tie. Controllers with an unknown version sort last, whatever the
	// direction.
	//
	// When no order is given, the default is:
	//
	//  1. version:desc
	//  2. created_at:desc
	//  3. name:asc
	//
	// with priority:desc added after version when the cloud filter is
	// set. Priority is only defined for a specific cloud region, so it is
	// left out without the cloud filter. That is, the highest major.minor
	// first, then controllers deployed in the region before those that
	// only support it, then the most recently added controller.
	// Controllers still equal on every key are ordered by name, so the
	// same controllers always come back in the same order.
	OrderBy string
}

// The major and minor agent versions, as numbers. Anything after the
// minor version, such as the patch version or a "-beta2" tag, is ignored.
// They are NULL when the agent version is empty or cannot be parsed.
const (
	agentMajorVersionSQL = `substring(controllers.agent_version from '^(\d+)')::int`
	agentMinorVersionSQL = `substring(controllers.agent_version from '^\d+\.(\d+)')::int`
)

// controllerNameSQL compares controller names by byte value, so the order
// does not depend on the collation of the database.
const controllerNameSQL = `controllers.name COLLATE "C"`

// controllerOrderColumns maps each OrderBy key to the columns it orders by.
// Only these columns are ever put into the ORDER BY clause, so user input
// never reaches the SQL.
var controllerOrderColumns = map[string][]string{
	"version":    {agentMajorVersionSQL, agentMinorVersionSQL},
	"priority":   {"crp.priority"},
	"created_at": {"controllers.created_at"},
	"name":       {controllerNameSQL},
}

// controllerVersionRE matches a major or major.minor version filter. Each
// part is at most 9 digits, so it always fits in an int.
var controllerVersionRE = regexp.MustCompile(`^(\d{1,9})(?:\.(\d{1,9}))?$`)

// FilterControllers returns the controllers that match the filter, in the
// filter's order, with their cloud regions loaded. It returns a bad request
// error when the filter is invalid.
func (d *Database) FilterControllers(ctx context.Context, filter ControllerFilter) (_ []dbmodel.Controller, err error) {
	const op = "db.FilterControllers"

	if err := d.ready(); err != nil {
		return nil, err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx).Model(&dbmodel.Controller{}).Select("controllers.*")

	switch {
	case filter.Cloud != "" && filter.Region == "":
		return nil, errors.Codef(errors.CodeBadRequest, "cloud region is required when cloud %q is set", filter.Cloud)
	case filter.Cloud == "" && filter.Region != "":
		return nil, errors.Codef(errors.CodeBadRequest, "cloud is required when cloud region %q is set", filter.Region)
	case filter.Cloud != "":
		db = db.
			Joins("JOIN cloud_region_controller_priorities AS crp ON crp.controller_id = controllers.id AND crp.deleted_at IS NULL").
			Joins("JOIN cloud_regions AS cr ON cr.id = crp.cloud_region_id").
			Where("cr.cloud_name = ? AND cr.name = ?", filter.Cloud, filter.Region)
	}

	if filter.Version != "" {
		m := controllerVersionRE.FindStringSubmatch(filter.Version)
		if m == nil {
			return nil, errors.Codef(errors.CodeBadRequest, `invalid version %q: must be a major ("4") or major.minor ("4.1") version`, filter.Version)
		}
		db = db.Where(agentMajorVersionSQL+" = CAST(? AS int)", m[1])
		if m[2] != "" {
			db = db.Where(agentMinorVersionSQL+" = CAST(? AS int)", m[2])
		}
	}

	switch filter.Status {
	case "":
	case "available":
		db = db.Where("controllers.unavailable_since IS NULL AND NOT controllers.deprecated")
	case "deprecated":
		db = db.Where("controllers.unavailable_since IS NULL AND controllers.deprecated")
	case "unavailable":
		db = db.Where("controllers.unavailable_since IS NOT NULL")
	default:
		return nil, errors.Codef(errors.CodeBadRequest, "invalid status %q: must be available, deprecated or unavailable", filter.Status)
	}

	orderBy := filter.OrderBy
	switch {
	case orderBy != "":
	case filter.Cloud != "":
		orderBy = "version:desc,priority:desc,created_at:desc,name:asc"
	default:
		orderBy = "version:desc,created_at:desc,name:asc"
	}
	seen := make(map[string]bool)
	for term := range strings.SplitSeq(orderBy, ",") {
		key, dir, _ := strings.Cut(strings.TrimSpace(term), ":")
		columns, ok := controllerOrderColumns[key]
		switch {
		case !ok:
			return nil, errors.Codef(errors.CodeBadRequest, "invalid order key %q: must be version, priority, created_at or name", key)
		case dir != "asc" && dir != "desc":
			return nil, errors.Codef(errors.CodeBadRequest, "invalid order direction %q for key %q: must be asc or desc", dir, key)
		case seen[key]:
			return nil, errors.Codef(errors.CodeBadRequest, "order key %q is repeated", key)
		case key == "priority" && filter.Cloud == "":
			return nil, errors.Codef(errors.CodeBadRequest, "order key %q requires the cloud filter", key)
		}
		seen[key] = true
		for _, column := range columns {
			db = db.Order(column + " " + strings.ToUpper(dir) + " NULLS LAST")
		}
	}
	db = db.Order(controllerNameSQL + " ASC")

	db = db.Preload("CloudRegions").Preload("CloudRegions.CloudRegion")

	var controllers []dbmodel.Controller
	if err := db.Find(&controllers).Error; err != nil {
		return nil, dbError(err)
	}
	return controllers, nil
}

// ForEachControllerModel iterates through every model running on the given
// controller calling the given function for each one. If the given
// function returns an error the iteration will stop immediately and the
// error will be returned unmodified.
func (d *Database) ForEachControllerModel(ctx context.Context, ctl *dbmodel.Controller, f func(m *dbmodel.Model) error) (err error) {
	const op = "db.ForEachControllerModel"

	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	var models []dbmodel.Model
	db := d.DB.WithContext(ctx)
	if err := db.Model(ctl).Association("Models").Find(&models); err != nil {
		return dbError(err)
	}
	for _, m := range models {
		if err := f(&m); err != nil {
			return err
		}
	}
	return nil
}

// CountControllers returns the number of controllers stored in the database.
func (d *Database) CountControllers(ctx context.Context) (count int, err error) {
	const op = "db.CountControllers"

	if err := d.ready(); err != nil {
		return -1, err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	db := d.DB.WithContext(ctx)
	var count64 int64
	if err := db.Model(&dbmodel.Controller{}).Count(&count64).Error; err != nil {
		return -1, dbError(err)
	}
	return int(count64), nil
}
