// Copyright 2026 Canonical.

package dbmodel_test

import (
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	jujuparams "github.com/juju/juju/rpc/params"
	"github.com/juju/names/v5"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

func TestControllerBootstrapToAPIControllerInfo(t *testing.T) {
	c := qt.New(t)

	createdAt := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	ci := dbmodel.ControllerBootstrap{
		CreatedAt:   createdAt,
		Name:        "test-controller",
		CloudName:   "test-cloud",
		CloudRegion: "test-region",
	}.ToControllerInfo()

	c.Check(ci, qt.DeepEquals, apiparams.ControllerInfo{
		Name:        "test-controller",
		CloudTag:    names.NewCloudTag("test-cloud").String(),
		CloudRegion: "test-region",
		CreatedAt:   createdAt,
		Status: jujuparams.EntityStatus{
			Status: "bootstrapping",
		},
	})
}
