// Copyright 2026 Canonical.

package juju

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/juju/zaputil/zapctx"
	"go.uber.org/zap"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/openfga"
	ofganames "github.com/canonical/jimm/v3/internal/openfga/names"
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

// controllerVersionRE matches a major or major.minor version filter. Each
// part is at most 9 digits, so it always fits in an int.
var controllerVersionRE = regexp.MustCompile(`^\d{1,9}(\.\d{1,9})?$`)

// controllerOrderKeys are the keys OrderBy accepts.
var controllerOrderKeys = []string{"version", "priority", "created_at", "name"}

// validate checks every argument, so controllers and pending bootstraps
// reject the same invalid input.
func (args ListControllersArgs) validate() error {
	switch {
	case args.Cloud != "" && args.Region == "":
		return errors.Codef(errors.CodeBadRequest, "cloud region is required when cloud %q is set", args.Cloud)
	case args.Cloud == "" && args.Region != "":
		return errors.Codef(errors.CodeBadRequest, "cloud is required when cloud region %q is set", args.Region)
	case args.Version != "" && !controllerVersionRE.MatchString(args.Version):
		return errors.Codef(errors.CodeBadRequest, `invalid version %q: must be a major ("4") or major.minor ("4.1") version`, args.Version)
	}

	switch args.Status {
	case "", "available", "deprecated", "unavailable", statusBootstrapping:
	default:
		return errors.Codef(errors.CodeBadRequest, "invalid status %q: must be available, deprecated, unavailable or bootstrapping", args.Status)
	}

	if args.OrderBy == "" {
		return nil
	}
	seen := make(map[string]bool)
	for term := range strings.SplitSeq(args.OrderBy, ",") {
		key, dir, _ := strings.Cut(strings.TrimSpace(term), ":")
		switch {
		case !slices.Contains(controllerOrderKeys, key):
			return errors.Codef(errors.CodeBadRequest, "invalid order key %q: must be version, priority, created_at or name", key)
		case dir != "asc" && dir != "desc":
			return errors.Codef(errors.CodeBadRequest, "invalid order direction %q for key %q: must be asc or desc", dir, key)
		case seen[key]:
			return errors.Codef(errors.CodeBadRequest, "order key %q is repeated", key)
		case key == "priority" && args.Cloud == "":
			return errors.Codef(errors.CodeBadRequest, "order key %q requires the cloud filter", key)
		}
		seen[key] = true
	}
	return nil
}

// FilterControllers returns the controllers the user has can_addmodel to
// that match the given filters, in the given order. JIMM admins can add
// models to every controller. An empty list is returned when no controller
// matches.
//
// Pending bootstraps are only listed with the bootstrapping status filter,
// and only to JIMM admins. They have no version, so a version filter
// excludes them, and they are always returned in name order.
//
// It backs version 5 of the JIMM facade's ListControllers. Version 4 uses
// ListControllers, which is unchanged.
func (j *JujuManager) FilterControllers(ctx context.Context, user *openfga.User, args ListControllersArgs) ([]apiparams.ControllerInfo, error) {
	if err := args.validate(); err != nil {
		return nil, err
	}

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

	contextualTuples, err := user.ContextualTuples()
	if err != nil {
		return nil, err
	}
	checks := make([]openfga.TupleWithCorrelationId, len(dbControllers))
	for i, c := range dbControllers {
		checks[i] = openfga.TupleWithCorrelationId{
			Tuple: &openfga.Tuple{
				Object:   ofganames.ConvertTag(user.ResourceTag()),
				Relation: ofganames.CanAddModelRelation,
				Target:   ofganames.ConvertTag(c.ResourceTag()),
			},
			CorrelationId:    strconv.Itoa(i),
			ContextualTuples: contextualTuples,
		}
	}
	allowed, err := j.OpenFGAClient.BatchCheckRelations(ctx, checks)
	if err != nil {
		return nil, fmt.Errorf("failed to verify permissions for adding models to controllers: %w", err)
	}

	controllers := make([]apiparams.ControllerInfo, 0, len(dbControllers))
	for i := range dbControllers {
		if !allowed[strconv.Itoa(i)] {
			continue
		}
		c := &dbControllers[i]
		info := c.ToControllerInfo()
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
		controllers = append(controllers, b.ToControllerInfo())
	}
	return controllers, nil
}
