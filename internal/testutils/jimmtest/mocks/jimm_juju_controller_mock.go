// Copyright 2025 Canonical.

package mocks

import (
	"context"

	jujucontroller "github.com/juju/juju/controller"
	"github.com/juju/juju/core/semversion"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/juju"
	"github.com/canonical/jimm/v3/internal/openfga"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

// ControllerService is an implementation of the jujuapi.ControllerService interface.
type ControllerService struct {
	AddController_                     func(ctx context.Context, u *openfga.User, ctl *dbmodel.Controller, creds juju.ControllerCreds) error
	ControllerDetailsForModel_         func(ctx context.Context, modelUUID string) (juju.ControllerConnectionDetails, error)
	ControllerDetailsForIncomingModel_ func(ctx context.Context, modelUUID string) (juju.ControllerConnectionDetails, error)
	GetControllerBootstrap_            func(ctx context.Context, name string) (*dbmodel.ControllerBootstrap, error)
	ControllerInfo_                    func(ctx context.Context, user *openfga.User, name string) (*dbmodel.Controller, error)
	ControllerModelCount_              func(ctx context.Context, ctl dbmodel.Controller) (int, error)
	EarliestControllerVersion_         func(ctx context.Context) (semversion.Number, error)
	FilterControllers_                 func(ctx context.Context, user *openfga.User, args juju.ListControllersArgs) ([]apiparams.ControllerInfo, error)
	ListControllerBootstraps_          func(ctx context.Context) ([]dbmodel.ControllerBootstrap, error)
	ListControllers_                   func(ctx context.Context, user *openfga.User) ([]dbmodel.Controller, error)
	RemoveController_                  func(ctx context.Context, user *openfga.User, controllerName string, force bool) error
	SetControllerDeprecated_           func(ctx context.Context, user *openfga.User, controllerName string, deprecated bool) error
	ControllerConfig_                  func(ctx context.Context, user *openfga.User, controllerName string) (jujucontroller.Config, error)
}

func (j *ControllerService) AddController(ctx context.Context, u *openfga.User, ctl *dbmodel.Controller, creds juju.ControllerCreds) error {
	if j.AddController_ == nil {
		return errors.New("not implemented")
	}
	return j.AddController_(ctx, u, ctl, creds)
}

func (j *ControllerService) ControllerDetailsForModel(ctx context.Context, modelUUID string) (juju.ControllerConnectionDetails, error) {
	if j.ControllerDetailsForModel_ == nil {
		return juju.ControllerConnectionDetails{}, errors.New("not implemented")
	}
	return j.ControllerDetailsForModel_(ctx, modelUUID)
}

func (j *ControllerService) ControllerDetailsForIncomingModel(ctx context.Context, modelUUID string) (juju.ControllerConnectionDetails, error) {
	if j.ControllerDetailsForIncomingModel_ == nil {
		return juju.ControllerConnectionDetails{}, errors.New("not implemented")
	}
	return j.ControllerDetailsForIncomingModel_(ctx, modelUUID)
}

func (j *ControllerService) ControllerInfo(ctx context.Context, user *openfga.User, name string) (*dbmodel.Controller, error) {
	if j.ControllerInfo_ == nil {
		return nil, errors.New("not implemented")
	}
	return j.ControllerInfo_(ctx, user, name)
}

func (j *ControllerService) ControllerModelCount(ctx context.Context, ctl dbmodel.Controller) (int, error) {
	if j.ControllerModelCount_ == nil {
		return 0, errors.New("not implemented")
	}
	return j.ControllerModelCount_(ctx, ctl)
}

func (j *ControllerService) GetControllerBootstrap(ctx context.Context, name string) (*dbmodel.ControllerBootstrap, error) {
	if j.GetControllerBootstrap_ == nil {
		return nil, errors.New("not implemented")
	}
	return j.GetControllerBootstrap_(ctx, name)
}

func (j *ControllerService) EarliestControllerVersion(ctx context.Context) (semversion.Number, error) {
	if j.EarliestControllerVersion_ == nil {
		return semversion.Number{}, errors.New("not implemented")
	}
	return j.EarliestControllerVersion_(ctx)
}

func (j *ControllerService) FilterControllers(ctx context.Context, user *openfga.User, args juju.ListControllersArgs) ([]apiparams.ControllerInfo, error) {
	if j.FilterControllers_ == nil {
		return nil, errors.New("not implemented")
	}
	return j.FilterControllers_(ctx, user, args)
}

func (j *ControllerService) ListControllerBootstraps(ctx context.Context) ([]dbmodel.ControllerBootstrap, error) {
	if j.ListControllerBootstraps_ == nil {
		return nil, errors.New("not implemented")
	}
	return j.ListControllerBootstraps_(ctx)
}

func (j *ControllerService) ListControllers(ctx context.Context, user *openfga.User) ([]dbmodel.Controller, error) {
	if j.ListControllers_ == nil {
		return nil, errors.New("not implemented")
	}
	return j.ListControllers_(ctx, user)
}

func (j *ControllerService) RemoveController(ctx context.Context, user *openfga.User, controllerName string, force bool) error {
	if j.RemoveController_ == nil {
		return errors.New("not implemented")
	}
	return j.RemoveController_(ctx, user, controllerName, force)
}

func (j *ControllerService) SetControllerDeprecated(ctx context.Context, user *openfga.User, controllerName string, deprecated bool) error {
	if j.SetControllerDeprecated_ == nil {
		return errors.New("not implemented")
	}
	return j.SetControllerDeprecated_(ctx, user, controllerName, deprecated)
}

func (j *ControllerService) ControllerConfig(ctx context.Context, user *openfga.User, controllerName string) (jujucontroller.Config, error) {
	if j.ControllerConfig_ == nil {
		return jujucontroller.Config{}, errors.New("not implemented")
	}
	return j.ControllerConfig_(ctx, user, controllerName)
}
