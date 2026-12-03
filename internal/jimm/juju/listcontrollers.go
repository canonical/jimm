// Copyright 2026 Canonical.

package juju

import (
	"context"
	"fmt"

	"github.com/juju/zaputil/zapctx"
	"go.uber.org/zap"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/openfga"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

// statusBootstrapping is the status filter that lists pending bootstraps
// instead of controllers.
const statusBootstrapping = "bootstrapping"

// ListControllersArgs holds the optional filters and ordering used by
// FilterControllers. The fields are those of db.ControllerFilter, which
// documents them, except that Status may also be bootstrapping.
type ListControllersArgs struct {
	Cloud   string
	Region  string
	Version string
	Status  string
	OrderBy string
}

// FilterControllers returns the controllers the user has can_addmodel to
// that match the given filters, in the given order. JIMM admins can add
// models to every controller. An empty list is returned when no controller
// matches. An error checking the user's access to a controller fails the
// call, so a controller is never left out by mistake.
//
// Pending bootstraps are only listed with the bootstrapping status filter,
// and only to JIMM admins. They have no version, so a version filter
// excludes them, and they are always returned in name order.
//
// It backs version 5 of the JIMM facade's ListControllers. Version 4 uses
// ListControllers, which is unchanged.
func (j *JujuManager) FilterControllers(ctx context.Context, user *openfga.User, args ListControllersArgs) ([]apiparams.ControllerInfo, error) {
	var controllers []apiparams.ControllerInfo
	var err error
	if args.Status == statusBootstrapping {
		controllers, err = j.filterControllerBootstraps(ctx, user, args)
	} else {
		controllers, err = j.filterControllers(ctx, user, args)
	}
	if err != nil {
		return nil, err
	}

	var first string
	if len(controllers) > 0 {
		first = controllers[0].Name
	}

	// This is a low cost log, operators aren't going to be listing often and it is worth keeping
	// this log for debugging purposes (despite being info, it is preferable to keep it always
	// printed)
	zapctx.Info(ctx, "filtered controllers",
		zap.String("user", user.Name),
		zap.String("cloud", args.Cloud),
		zap.String("region", args.Region),
		zap.String("version", args.Version),
		zap.String("status", args.Status),
		zap.String("order", args.OrderBy),
		zap.Int("matches", len(controllers)),
		zap.String("first", first),
	)
	return controllers, nil
}

// filterControllers returns the controllers that match the filter and that
// the user can add models to, in the filter's order.
func (j *JujuManager) filterControllers(ctx context.Context, user *openfga.User, args ListControllersArgs) ([]apiparams.ControllerInfo, error) {
	dbControllers, err := j.Database.FilterControllers(ctx, db.ControllerFilter(args))
	if err != nil {
		return nil, err
	}

	controllers := make([]apiparams.ControllerInfo, 0, len(dbControllers))
	for i := range dbControllers {
		c := &dbControllers[i]
		canAddModel, err := user.IsAllowedAddModelToController(ctx, c.ResourceTag())
		if err != nil {
			return nil, fmt.Errorf("failed to verify permissions for adding model to controller %q: %w", c.Name, err)
		}
		if !canAddModel {
			continue
		}
		info := c.ToControllerInfo()
		info.CreatedAt = c.CreatedAt
		if args.Cloud != "" {
			info.Priority = regionPriority(c, args.Cloud, args.Region)
		}
		controllers = append(controllers, info)
	}
	return controllers, nil
}

// regionPriority returns the controller's priority for the cloud region.
func regionPriority(c *dbmodel.Controller, cloud, region string) int {
	for _, cr := range c.CloudRegions {
		if cr.CloudRegion.CloudName == cloud && cr.CloudRegion.Name == region {
			//nolint:gosec // Priorities are small constants (1 or 10).
			return int(cr.Priority)
		}
	}
	return 0
}

// filterControllerBootstraps returns the pending bootstraps that match the
// cloud filter, in name order. Only JIMM admins see pending bootstraps, and
// they have no version yet, so a version filter matches none of them.
func (j *JujuManager) filterControllerBootstraps(ctx context.Context, user *openfga.User, args ListControllersArgs) ([]apiparams.ControllerInfo, error) {
	if !user.JimmAdmin || args.Version != "" {
		return []apiparams.ControllerInfo{}, nil
	}

	bootstraps, err := j.Database.ListControllerBootstraps(ctx)
	if err != nil {
		return nil, err
	}

	controllers := make([]apiparams.ControllerInfo, 0, len(bootstraps))
	for _, b := range bootstraps {
		if args.Cloud != "" && (b.CloudName != args.Cloud || b.CloudRegion != args.Region) {
			continue
		}
		info := b.ToControllerInfo()
		info.CreatedAt = b.CreatedAt
		controllers = append(controllers, info)
	}
	return controllers, nil
}
