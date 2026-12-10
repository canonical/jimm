// Copyright 2026 Canonical.

package jujuapi

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/juju/juju/cloud"
	"github.com/juju/juju/core/network"
	jujuparams "github.com/juju/juju/rpc/params"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/jimm/bootstrap"
	"github.com/canonical/jimm/v3/internal/jimm/juju"
	"github.com/canonical/jimm/v3/internal/jujuapi/rpc"
	ofganames "github.com/canonical/jimm/v3/internal/openfga/names"
	"github.com/canonical/jimm/v3/internal/servermon"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
	"github.com/canonical/jimm/v3/version"
)

func init() {
	facadeInit["JIMM"] = func(r *controllerRoot) []int {
		addControllerMethod := rpc.Method(r.AddController)
		disableControllerUUIDMaskingMethod := rpc.Method(r.DisableControllerUUIDMasking)
		findAuditEventsMethod := rpc.Method(r.FindAuditEvents)
		grantAuditLogAccessMethod := rpc.Method(r.GrantAuditLogAccess)
		importModelMethod := rpc.Method(r.ImportModel)
		recoverModelCredentialMethod := rpc.Method(r.RecoverModelCredential)
		listControllersMethod := rpc.Method(r.ListControllers)
		filterControllersMethod := rpc.Method(r.FilterControllers)
		removeControllerMethod := rpc.Method(r.RemoveController)
		revokeAuditLogAccessMethod := rpc.Method(r.RevokeAuditLogAccess)
		setControllerDeprecatedMethod := rpc.Method(r.SetControllerDeprecated)
		fullModelStatusMethod := rpc.Method(r.FullModelStatus)
		updateMigratedModelMethod := rpc.Method(r.UpdateMigratedModel)
		addCloudToControllerMethod := rpc.Method(r.AddCloudToController)
		addModelToControllerMethod := rpc.Method(r.AddModelToController)
		removeCloudFromControllerMethod := rpc.Method(r.RemoveCloudFromController)
		addGroupMethod := rpc.Method(r.AddGroup)
		getGroupMethod := rpc.Method(r.GetGroup)
		renameGroupMethod := rpc.Method(r.RenameGroup)
		removeGroupMethod := rpc.Method(r.RemoveGroup)
		listGroupsMethod := rpc.Method(r.ListGroups)
		addRelationMethod := rpc.Method(r.AddRelation)
		removeRelationMethod := rpc.Method(r.RemoveRelation)
		checkRelationMethod := rpc.Method(r.CheckRelation)
		checkRelationsMethod := rpc.Method(r.CheckRelations)
		listRelationshipTuplesMethod := rpc.Method(r.ListRelationshipTuples)
		addRoleMethod := rpc.Method(r.AddRole)
		getRoleMethod := rpc.Method(r.GetRole)
		renameRoleMethod := rpc.Method(r.RenameRole)
		removeRoleMethod := rpc.Method(r.RemoveRole)
		listRolesMethod := rpc.Method(r.ListRoles)
		crossModelQueryMethod := rpc.Method(r.CrossModelQuery)
		purgeLogsMethod := rpc.Method(r.PurgeLogs)
		migrateModel := rpc.Method(r.MigrateModel)
		version := rpc.Method(r.Version)
		prepareModelMigration := rpc.Method(r.PrepareModelMigration)
		listMigrationTargetsMethod := rpc.Method(r.ListMigrationTargets)
		getBootstrapInfo := rpc.Method(r.GetBootstrapInfo)
		stopBootstrap := rpc.Method(r.StopBootstrap)
		startBootstrap := rpc.Method(r.StartBootstrap)
		startDestroyController := rpc.Method(r.StartDestroyController)
		saveControllerProfile := rpc.Method(r.SaveControllerProfile)
		getControllerProfile := rpc.Method(r.GetControllerProfile)
		listControllerProfiles := rpc.Method(r.ListControllerProfiles)
		removeControllerProfile := rpc.Method(r.RemoveControllerProfile)
		upgradeControllerMethod := rpc.Method(r.UpgradeController)
		upgradeToMethod := rpc.Method(r.UpgradeTo)
		listUserCloudsMethod := rpc.Method(r.ListUserClouds)
		listModelsMethod := rpc.Method(r.ListModelControllerInfo)
		modelControllerInfoMethod := rpc.Method(r.ModelControllerInfo)
		showControllerMethod := rpc.Method(r.ShowController)
		supportedVersionMethd := rpc.Method(r.SupportedJujuVersions)

		// Version 5 is identical to version 4 except for ListControllers,
		// which takes a request to filter and order the controllers.
		r.AddMethod("JIMM", 4, "ListControllers", listControllersMethod)
		r.AddMethod("JIMM", 5, "ListControllers", filterControllersMethod)

		for _, v := range []int{4, 5} {
			// JIMM Generic RPC
			r.AddMethod("JIMM", v, "AddCloudToController", addCloudToControllerMethod)
			r.AddMethod("JIMM", v, "AddController", addControllerMethod)
			r.AddMethod("JIMM", v, "AddModelToController", addModelToControllerMethod)
			r.AddMethod("JIMM", v, "DisableControllerUUIDMasking", disableControllerUUIDMaskingMethod)
			r.AddMethod("JIMM", v, "FindAuditEvents", findAuditEventsMethod)
			r.AddMethod("JIMM", v, "FullModelStatus", fullModelStatusMethod)
			r.AddMethod("JIMM", v, "GrantAuditLogAccess", grantAuditLogAccessMethod)
			r.AddMethod("JIMM", v, "ImportModel", importModelMethod)
			r.AddMethod("JIMM", v, "RecoverModelCredential", recoverModelCredentialMethod)
			r.AddMethod("JIMM", v, "ListModels", listModelsMethod)
			r.AddMethod("JIMM", v, "ListUserClouds", listUserCloudsMethod)
			r.AddMethod("JIMM", v, "MigrateModel", migrateModel)
			r.AddMethod("JIMM", v, "ModelControllerInfo", modelControllerInfoMethod)
			r.AddMethod("JIMM", v, "PurgeLogs", purgeLogsMethod)
			r.AddMethod("JIMM", v, "RemoveCloudFromController", removeCloudFromControllerMethod)
			r.AddMethod("JIMM", v, "RemoveController", removeControllerMethod)
			r.AddMethod("JIMM", v, "RevokeAuditLogAccess", revokeAuditLogAccessMethod)
			r.AddMethod("JIMM", v, "SetControllerDeprecated", setControllerDeprecatedMethod)
			r.AddMethod("JIMM", v, "ShowController", showControllerMethod)
			r.AddMethod("JIMM", v, "UpdateMigratedModel", updateMigratedModelMethod)

			// JIMM ReBAC RPC
			r.AddMethod("JIMM", v, "AddGroup", addGroupMethod)
			r.AddMethod("JIMM", v, "AddRelation", addRelationMethod)
			r.AddMethod("JIMM", v, "AddRole", addRoleMethod)
			r.AddMethod("JIMM", v, "CheckRelation", checkRelationMethod)
			r.AddMethod("JIMM", v, "CheckRelations", checkRelationsMethod)
			r.AddMethod("JIMM", v, "GetGroup", getGroupMethod)
			r.AddMethod("JIMM", v, "GetRole", getRoleMethod)
			r.AddMethod("JIMM", v, "ListGroups", listGroupsMethod)
			r.AddMethod("JIMM", v, "ListRelationshipTuples", listRelationshipTuplesMethod)
			r.AddMethod("JIMM", v, "ListRoles", listRolesMethod)
			r.AddMethod("JIMM", v, "RemoveGroup", removeGroupMethod)
			r.AddMethod("JIMM", v, "RemoveRelation", removeRelationMethod)
			r.AddMethod("JIMM", v, "RemoveRole", removeRoleMethod)
			r.AddMethod("JIMM", v, "RenameGroup", renameGroupMethod)
			r.AddMethod("JIMM", v, "RenameRole", renameRoleMethod)
			// JIMM Cross-model queries
			r.AddMethod("JIMM", v, "CrossModelQuery", crossModelQueryMethod)
			r.AddMethod("JIMM", v, "Version", version)
			// JIMM Model Migrations
			r.AddMethod("JIMM", v, "ListMigrationTargets", listMigrationTargetsMethod)
			r.AddMethod("JIMM", v, "PrepareModelMigration", prepareModelMigration)
			// JIMM Bootstrap
			r.AddMethod("JIMM", v, "BootstrapInfo", getBootstrapInfo)
			r.AddMethod("JIMM", v, "StartBootstrap", startBootstrap)
			r.AddMethod("JIMM", v, "StartDestroyController", startDestroyController)
			r.AddMethod("JIMM", v, "StopBootstrap", stopBootstrap)
			// JIMM Upgrades
			r.AddMethod("JIMM", v, "UpgradeController", upgradeControllerMethod)
			r.AddMethod("JIMM", v, "UpgradeTo", upgradeToMethod)
			// Versions
			r.AddMethod("JIMM", v, "SupportedJujuVersions", supportedVersionMethd)
			// JIMM Controller Profiles
			r.AddMethod("JIMM", v, "GetControllerProfile", getControllerProfile)
			r.AddMethod("JIMM", v, "ListControllerProfiles", listControllerProfiles)
			r.AddMethod("JIMM", v, "RemoveControllerProfile", removeControllerProfile)
			r.AddMethod("JIMM", v, "SaveControllerProfile", saveControllerProfile)
		}

		return []int{4, 5}
	}
}

// DisableControllerUUIDMasking ensures that the controller UUID returned
// with any model information is the UUID of the juju controller that is
// hosting the model, and not JAAS.
func (r *controllerRoot) DisableControllerUUIDMasking(ctx context.Context) error {

	if !r.user.JimmAdmin {
		return errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}
	r.controllerUUIDMasking = false
	return nil
}

// LegacyListControllerResponse holds a list of controllers as returned
// by the legacy JIMM.ListControllers API.
type LegacyListControllerResponse struct {
	Controllers []LegacyControllerResponse `json:"controllers"`
}

// LegacyControllerResponse holds information on a given Controller as
// returned by the legacy JIMM.ListControllers API.
type LegacyControllerResponse struct {
	// Path holds the path of the controller.
	Path string `json:"path"`

	// ProviderType holds the kind of provider used
	// by the Controller.
	ProviderType string `json:"provider-type,omitempty"`

	// Location holds location attributes associated with the controller.
	Location map[string]string `json:"location,omitempty"`

	// Public holds whether the controller is part of the public
	// pool of controllers.
	Public bool

	// UnavailableSince holds the time that the JEM server
	// noticed that the model's controller could not be
	// contacted. It is empty when the model is available.
	UnavailableSince *time.Time `json:"unavailable-since,omitempty"`

	// UUID holds the controller's UUID.
	UUID string `json:"uuid,omitempty"`

	// Version holds the version of the controller.
	Version string `json:"version,omitempty"`
}

// AddCloudToController adds the specified cloud to a specific controller.
func (r *controllerRoot) AddCloudToController(ctx context.Context, req apiparams.AddCloudToControllerRequest) error {
	force := req.Force != nil && *req.Force

	cloud := cloudFromParams(req.Name, req.Cloud)
	if err := r.jimm.JujuManager().AddCloudToController(ctx, r.user, req.ControllerName, names.NewCloudTag(req.Name), cloud, force); err != nil {
		return err
	}
	return nil
}

// AddModelToController adds a new model to a specific controller.
func (r *controllerRoot) AddModelToController(ctx context.Context, req apiparams.AddModelToControllerRequest) (jujuparams.ModelInfo, error) {
	mca, err := toAddModelArgs(req.ModelCreateArgs, r.user.ResourceTag())
	if err != nil {
		return jujuparams.ModelInfo{}, err
	}
	// Add JIMM specific field.
	mca.ControllerName = req.ControllerName
	// The named controller must still be compatible with the client's
	// reported version; an unversioned client is treated as Juju 3.6.
	mca.MaxControllerMajorVersion = highestControllerVersionForClient(ctx)

	info, err := r.jimm.JujuManager().AddModel(ctx, r.user, mca)
	if err != nil {
		servermon.ModelsCreatedFailCount.Inc()
		return jujuparams.ModelInfo{}, err
	}

	servermon.ModelsCreatedCount.Inc()
	if r.controllerUUIDMasking {
		info.ControllerUUID = r.params.ControllerUUID
	}
	return toModelInfo(info), nil
}

// AddController allows adds a controller to the pool of controllers
// available to JIMM.
func (r *controllerRoot) AddController(ctx context.Context, req apiparams.AddControllerRequest) (apiparams.ControllerInfo, error) {
	if !r.user.JimmAdmin {
		return apiparams.ControllerInfo{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	if req.Name == jimmControllerName {
		return apiparams.ControllerInfo{}, errors.Codef(errors.CodeBadRequest, "cannot add a controller with name %q", jimmControllerName)
	}
	if req.PublicAddress != "" {
		host, port, err := net.SplitHostPort(req.PublicAddress)
		if err != nil {
			return apiparams.ControllerInfo{}, errors.Codef(errors.CodeBadRequest, "%w", err)
		}
		if host == "" {
			return apiparams.ControllerInfo{}, errors.Codef(errors.CodeBadRequest, "address %s: host not specified in public address", req.PublicAddress)
		}
		if port == "" {
			return apiparams.ControllerInfo{}, errors.Codef(errors.CodeBadRequest, "address %s: port not specified in public address", req.PublicAddress)
		}
	}

	nphps, err := network.ParseProviderHostPorts(req.APIAddresses...)
	if err != nil {
		return apiparams.ControllerInfo{}, errors.Codef(errors.CodeBadRequest, "%w", err)
	}
	for i := range nphps {
		// Mark all the unknown scopes public.
		if nphps[i].Scope == network.ScopeUnknown {
			nphps[i].Scope = network.ScopePublic
		}
	}

	// TODO(ale8k): Don't build dbmodel here, do it as params to AddController.
	ctl := dbmodel.Controller{
		UUID:          req.UUID,
		Name:          req.Name,
		PublicAddress: req.PublicAddress,
		CACertificate: req.CACertificate,
		TLSHostname:   req.TLSHostname,
		Addresses:     dbmodel.HostPorts{jujuparams.FromProviderHostPorts(nphps)},
	}
	ctlCreds := juju.ControllerCreds{
		AdminIdentityName: req.Username,
		AdminPassword:     req.Password,
	}
	if err := r.jimm.JujuManager().AddController(ctx, r.user, &ctl, ctlCreds); err != nil {
		return apiparams.ControllerInfo{}, fmt.Errorf("failed to add controller: %w", err)
	}
	return ctl.ToControllerInfo(), nil
}

// ListControllers returns the list of juju controllers the user has can_addmodel access to on the controller.
func (r *controllerRoot) ListControllers(ctx context.Context) (apiparams.ListControllersResponse, error) {
	dbControllers, err := r.jimm.JujuManager().ListControllers(ctx, r.user)
	if err != nil {
		return apiparams.ListControllersResponse{}, err
	}

	controllersInfo := make([]apiparams.ControllerInfo, 0, len(dbControllers))
	for _, ctl := range dbControllers {
		controllersInfo = append(controllersInfo, ctl.ToControllerInfo())
	}
	if r.user.JimmAdmin {
		bootstraps, err := r.jimm.JujuManager().ListControllerBootstraps(ctx)
		if err != nil {
			return apiparams.ListControllersResponse{}, err
		}
		for _, bootstrap := range bootstraps {
			controllersInfo = append(controllersInfo, bootstrap.ToControllerInfo())
		}
		slices.SortFunc(controllersInfo, func(a, b apiparams.ControllerInfo) int {
			return strings.Compare(a.Name, b.Name)
		})
	}

	return apiparams.ListControllersResponse{
		Controllers: controllersInfo,
	}, nil
}

// FilterControllers returns the controllers the user has can_addmodel
// access to that match the request, in the requested order. It is
// ListControllers on version 5 of the JIMM facade.
func (r *controllerRoot) FilterControllers(ctx context.Context, req apiparams.ListControllersRequest) (apiparams.ListControllersResponse, error) {
	var cloud string
	if req.CloudTag != "" {
		tag, err := names.ParseCloudTag(req.CloudTag)
		if err != nil {
			return apiparams.ListControllersResponse{}, errors.Codef(errors.CodeBadRequest, "invalid cloud tag %q", req.CloudTag)
		}
		cloud = tag.Id()
	}

	controllers, err := r.jimm.JujuManager().FilterControllers(ctx, r.user, juju.ListControllersArgs{
		Cloud:   cloud,
		Region:  req.CloudRegion,
		Version: req.Version,
		Status:  req.Status,
		OrderBy: req.OrderBy,
	})
	if err != nil {
		return apiparams.ListControllersResponse{}, err
	}
	return apiparams.ListControllersResponse{Controllers: controllers}, nil
}

// RemoveController removes a controller.
func (r *controllerRoot) RemoveController(ctx context.Context, req apiparams.RemoveControllerRequest) (apiparams.ControllerInfo, error) {
	if !r.user.JimmAdmin {
		return apiparams.ControllerInfo{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	ctl, err := r.jimm.JujuManager().ControllerInfo(ctx, r.user, req.Name)
	if err != nil {
		return apiparams.ControllerInfo{}, err
	}

	if err := r.jimm.JujuManager().RemoveController(ctx, r.user, req.Name, req.Force); err != nil {
		return apiparams.ControllerInfo{}, err
	}
	return ctl.ToControllerInfo(), nil
}

// SetControllerDeprecated sets the deprecated status of a controller.
func (r *controllerRoot) SetControllerDeprecated(ctx context.Context, req apiparams.SetControllerDeprecatedRequest) (apiparams.ControllerInfo, error) {

	if err := r.jimm.JujuManager().SetControllerDeprecated(ctx, r.user, req.Name, req.Deprecated); err != nil {
		return apiparams.ControllerInfo{}, err
	}
	ctl, err := r.jimm.JujuManager().ControllerInfo(ctx, r.user, req.Name)
	if err != nil {
		return apiparams.ControllerInfo{}, err
	}
	return ctl.ToControllerInfo(), nil
}

// maxLimit is the maximum number of audit-log entries that will be
// returned from the audit log, no matter how many are requested.
const maxLimit = 1000
const limitDefault = 50

func auditParamsToFilter(req apiparams.FindAuditEventsRequest) (db.AuditLogFilter, error) {
	var filter db.AuditLogFilter
	var err error
	filter.Method = req.Method
	filter.Model = req.Model
	filter.SortTime = req.SortTime

	if req.After != "" {
		filter.Start, err = time.Parse(time.RFC3339, req.After)
		if err != nil {
			return filter, errors.Codef(errors.CodeBadRequest, `invalid "after" filter: %w`, err)
		}
	}
	if req.Before != "" {
		filter.End, err = time.Parse(time.RFC3339, req.Before)
		if err != nil {
			return filter, errors.Codef(errors.CodeBadRequest, `invalid "before" filter: %w`, err)
		}
	}
	if req.UserTag != "" {
		tag, err := names.ParseUserTag(req.UserTag)
		if err != nil {
			return filter, errors.Codef(errors.CodeBadRequest, `invalid "user-tag" filter: %w`, err)
		}
		filter.IdentityTag = tag.String()
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = limitDefault
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	filter.Limit = limit
	offset := max(req.Offset, 0)
	filter.Offset = offset
	return filter, nil
}

// FindAuditEvents finds the audit-log entries that match the given filter.
func (r *controllerRoot) FindAuditEvents(ctx context.Context, req apiparams.FindAuditEventsRequest) (apiparams.AuditEvents, error) {

	filter, err := auditParamsToFilter(req)
	if err != nil {
		return apiparams.AuditEvents{}, err
	}
	entries, err := r.jimm.AuditLogManager().FindAuditEvents(ctx, r.user, filter)
	if err != nil {
		return apiparams.AuditEvents{}, err
	}

	events := make([]apiparams.AuditEvent, len(entries))
	for i, ent := range entries {
		events[i] = ent.ToAPIAuditEvent()
	}
	return apiparams.AuditEvents{
		Events: events,
	}, nil
}

// GrantAuditLogAccess grants access to the audit log at the specified
// level to the specified user. The only currently supported level is
// "read". Only controller admin users can grant access to the audit log.
func (r *controllerRoot) GrantAuditLogAccess(ctx context.Context, req apiparams.AuditLogAccessRequest) error {

	ut, err := parseUserTag(req.UserTag)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "%w", err)
	}

	err = r.jimm.PermissionManager().GrantAuditLogAccess(ctx, r.user, ut)
	if err != nil {
		return err
	}
	return nil
}

// RevokeAuditLogAccess revokes access to the audit log at the specified
// level from the specified user. The only currently supported level is
// "read". Only controller admin users can revoke access to the audit log.
func (r *controllerRoot) RevokeAuditLogAccess(ctx context.Context, req apiparams.AuditLogAccessRequest) error {

	ut, err := parseUserTag(req.UserTag)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "%w", err)
	}

	err = r.jimm.PermissionManager().RevokeAuditLogAccess(ctx, r.user, ut)
	if err != nil {
		return err
	}
	return nil
}

// FullModelStatus returns the full status of the juju model.
func (r *controllerRoot) FullModelStatus(ctx context.Context, req apiparams.FullModelStatusRequest) (jujuparams.FullStatus, error) {

	mt, err := names.ParseModelTag(req.ModelTag)
	if err != nil {
		return jujuparams.FullStatus{}, errors.Codef(errors.CodeBadRequest, "%w", err)
	}

	status, err := r.jimm.JujuManager().FullModelStatus(ctx, r.user, mt, req.Patterns)
	if err != nil {
		return jujuparams.FullStatus{}, err
	}

	return *status, nil
}

// UpdateMigratedModel checks that the model has been migrated to the specified controller
// and updates internal representation of the model.
func (r *controllerRoot) UpdateMigratedModel(ctx context.Context, req apiparams.UpdateMigratedModelRequest) error {

	if !r.user.JimmAdmin {
		return errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	mt, err := names.ParseModelTag(req.ModelTag)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "%w", err)
	}
	err = r.jimm.JujuManager().UpdateMigratedModel(ctx, r.user, mt, req.TargetController)
	if err != nil {
		return err
	}
	return nil
}

// ImportModel imports a model already attached to a controller allowing
// management of that model in JIMM.
func (r *controllerRoot) ImportModel(ctx context.Context, req apiparams.ImportModelRequest) error {

	mt, err := names.ParseModelTag(req.ModelTag)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "%w", err)
	}

	err = r.jimm.JujuManager().ImportModel(ctx, r.user, req.Controller, mt, req.Owner)
	if err != nil {
		return err
	}
	return nil
}

// RecoverModelCredential recovers lost cloud credentials by fetching their
// secret contents from a controller hosting a model that uses the credential
// and storing them back into JIMM's credential store. This is a
// disaster-recovery operation intended to be used after a Vault outage and
// requires JIMM admin access.
//
// When req.All is set, every cloud credential known to JIMM is recovered and
// the response contains a result per credential. Otherwise a single credential
// identified by req.CredentialTag is recovered.
func (r *controllerRoot) RecoverModelCredential(ctx context.Context, req apiparams.RecoverModelCredentialRequest) (apiparams.RecoverModelCredentialResponse, error) {
	var resp apiparams.RecoverModelCredentialResponse

	if req.All {
		results, err := r.jimm.JujuManager().RecoverAllModelCredentials(ctx, r.user, req.DryRun)
		if err != nil {
			return resp, err
		}
		for _, res := range results {
			out := apiparams.RecoverModelCredentialResult{
				CredentialTag: res.Tag.String(),
				Recovered:     res.Recovered,
			}
			if res.Err != nil {
				out.Error = res.Err.Error()
			}
			resp.Results = append(resp.Results, out)
		}
		return resp, nil
	}

	tag, err := names.ParseCloudCredentialTag(req.CredentialTag)
	if err != nil {
		return resp, errors.Codef(errors.CodeBadRequest, "%w", err)
	}
	if err := r.jimm.JujuManager().RecoverModelCredential(ctx, r.user, tag, req.DryRun); err != nil {
		return resp, err
	}
	resp.Results = append(resp.Results, apiparams.RecoverModelCredentialResult{
		CredentialTag: tag.String(),
		Recovered:     true,
	})
	return resp, nil
}

// RemoveCloudFromController removes the specified cloud from a specific controller.
func (r *controllerRoot) RemoveCloudFromController(ctx context.Context, req apiparams.RemoveCloudFromControllerRequest) error {

	ct, err := names.ParseCloudTag(req.CloudTag)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "%w", err)
	}
	if err := r.jimm.JujuManager().RemoveCloudFromController(ctx, r.user, req.ControllerName, ct); err != nil {
		return err
	}
	return nil
}

// CrossModelQuery enables users to query all of their available models and each entity within the model.
//
// The query will run against output exactly like "juju status --format json", but for each of their models.
func (r *controllerRoot) CrossModelQuery(ctx context.Context, req apiparams.CrossModelQueryRequest) (apiparams.CrossModelQueryResponse, error) {

	modelUUIDs, err := r.user.ListModels(ctx, ofganames.ReaderRelation)
	if err != nil {
		return apiparams.CrossModelQueryResponse{}, fmt.Errorf("failed to list user's model access: %w", err)
	}

	switch strings.TrimSpace(strings.ToLower(req.Type)) {
	case "jq":
		return r.jimm.JujuManager().QueryModelsJq(ctx, modelUUIDs, req.Query)
	case "jimmsql":
		return apiparams.CrossModelQueryResponse{}, errors.Codef(errors.CodeNotImplemented, "not implemented")
	default:
		return apiparams.CrossModelQueryResponse{}, errors.New("unable to query models: invalid query type")
	}
}

// PurgeLogs removes all audit log entries older than the specified date.
func (r *controllerRoot) PurgeLogs(ctx context.Context, req apiparams.PurgeLogsRequest) (apiparams.PurgeLogsResponse, error) {

	deleted_count, err := r.jimm.AuditLogManager().PurgeLogs(ctx, r.user, req.Date)
	if err != nil {
		return apiparams.PurgeLogsResponse{}, err
	}
	return apiparams.PurgeLogsResponse{
		DeletedCount: deleted_count,
	}, nil
}

// MigrateModel is a JIMM specific method for migrating models between two controllers that
// are already attached to JIMM. See InitiateMigration in controller.go to migrate a model
// in a controller attached to JIMM to one not managed by JIMM.
func (r *controllerRoot) MigrateModel(ctx context.Context, args apiparams.MigrateModelRequest) (jujuparams.InitiateMigrationResults, error) {

	results := make([]jujuparams.InitiateMigrationResult, len(args.Specs))

	for i, arg := range args.Specs {
		result, err := r.jimm.JujuManager().InitiateInternalMigration(ctx, r.user, arg.TargetModelNameOrUUID, arg.TargetController)
		if err != nil {
			result.Error = r.mapError(ctx, err)
		}
		results[i] = result
	}

	return jujuparams.InitiateMigrationResults{
		Results: results,
	}, nil
}

// Version is a method on the JIMM facade that returns information on the version of JIMM.
func (r *controllerRoot) Version(ctx context.Context) (apiparams.VersionResponse, error) {
	versionInfo := apiparams.VersionResponse{
		Version: version.VersionInfo.Version,
		Commit:  version.VersionInfo.GitCommit,
	}
	return versionInfo, nil
}

// PrepareModelMigration prepares JIMM for an incoming migration.
func (r *controllerRoot) PrepareModelMigration(ctx context.Context, args apiparams.PrepareModelMigrationRequest) (apiparams.PrepareModelMigrationResponse, error) {

	resp := apiparams.PrepareModelMigrationResponse{}

	if !r.user.JimmAdmin {
		return resp, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	mt, err := names.ParseModelTag(args.ModelTag)
	if err != nil {
		return resp, fmt.Errorf("invalid model tag: %w", err)
	}

	if !names.IsValidControllerName(args.BackingControllerName) {
		return resp, errors.New("invalid controller name")
	}

	// Check each key is a valid local user and each value is a valid user and has a domain
	for local, external := range args.UserMapping {
		if !names.IsValidUserName(local) {
			return resp, fmt.Errorf("%s is not a valid local user name", local)
		}

		if external == "" {
			// The external user can be empty meaning that we are
			// intentionally skipping the mapping for this local user.
			continue
		}

		if !names.IsValidUser(external) || !strings.Contains(external, "@") {
			return resp, fmt.Errorf("%s is not a valid external user name", external)
		}
	}

	resp.Token, err = r.jimm.JujuManager().PrepareModelMigration(ctx, r.user, mt.Id(), args.BackingControllerName, args.UserMapping)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// ListMigrationTargets returns the list of juju controllers that the given internal
// model could be migrated to. This includes controllers that support the model's
// cloud region and version, but excludes the controller the model is already on.
func (r *controllerRoot) ListMigrationTargets(ctx context.Context, req apiparams.ListMigrationTargetsRequest) (apiparams.ListControllersResponse, error) {
	if !r.user.JimmAdmin {
		return apiparams.ListControllersResponse{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	mt, err := names.ParseModelTag(req.ModelTag)
	if err != nil {
		return apiparams.ListControllersResponse{}, errors.Codef(errors.CodeBadRequest, "%w", err)
	}

	dbControllers, err := r.jimm.JujuManager().ListMigrationTargets(ctx, r.user, mt)
	if err != nil {
		return apiparams.ListControllersResponse{}, err
	}
	controllersInfo := make([]apiparams.ControllerInfo, 0, len(dbControllers))
	for _, ctl := range dbControllers {
		controllersInfo = append(controllersInfo, ctl.ToControllerInfo())
	}

	return apiparams.ListControllersResponse{
		Controllers: controllersInfo,
	}, nil
}

// GetBootstrapInfo retrieves the status of a bootstrap job, its logs and the watermark
// for the logs.
func (r *controllerRoot) GetBootstrapInfo(ctx context.Context, req apiparams.GetBootstrapInfoRequest) (apiparams.GetBootstrapInfoResponse, error) {

	if !r.user.JimmAdmin {
		return apiparams.GetBootstrapInfoResponse{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	jobID, err := strconv.ParseInt(req.JobID, 10, 64)
	if err != nil {
		return apiparams.GetBootstrapInfoResponse{}, errors.Codef(errors.CodeBadRequest, "invalid job ID: %s", req.JobID)
	}

	return r.jimm.BootstrapManager().GetJobInfo(ctx, r.user, jobID, req.Watermark)
}

// StopBootstrap stops a bootstrap job.
func (r *controllerRoot) StopBootstrap(ctx context.Context, req apiparams.StopBootstrapRequest) error {

	if !r.user.JimmAdmin {
		return errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	jobID, err := strconv.ParseInt(req.JobID, 10, 64)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "invalid job ID: %s", req.JobID)
	}

	err = r.jimm.BootstrapManager().StopJob(ctx, r.user, jobID)
	if err != nil {
		return fmt.Errorf("failed to stop job: %v", err)
	}
	return nil
}

var builtInClouds = []string{"microk8s", "localhost"}

// StartBootstrap starts a bootstrap job.
func (r *controllerRoot) StartBootstrap(ctx context.Context, req apiparams.BootstrapParams) (apiparams.StartBootstrapResponse, error) {

	if !r.user.JimmAdmin {
		return apiparams.StartBootstrapResponse{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	// Validate request is not for a built in cloud.
	// Using a fixed slice over `juju/cmd/juju/common.BuiltInClouds()` as that
	// function requires providers to be registered in the environs global.
	if slices.Contains(builtInClouds, req.Cloud.Name) {
		return apiparams.StartBootstrapResponse{},
			errors.Codef(errors.CodeIncompatibleClouds, "bootstrap via JIMM does not support built-in clouds like %q", req.Cloud.Name)
	}

	cloudNameAndRegion := req.Cloud.Name

	if req.Cloud.Region.Name != "" {
		cloudNameAndRegion = fmt.Sprintf("%s/%s", req.Cloud.Name, req.Cloud.Region.Name)
	}

	params := bootstrap.BootstrapParams{
		CLIVersion: req.ControllerVersion,

		CloudNameAndRegion: cloudNameAndRegion,
		ControllerName:     req.ControllerName,

		Cloud: bootstrapCloudFromParams(req.Cloud),
		CloudCred: cloud.NewNamedCredential(
			"bootstrap-credential",
			cloud.AuthType(req.Credential.AuthType),
			req.Credential.Attributes,
			false,
		),

		BootstrapOptions: bootstrap.BootstrapOptions{
			BootstrapBase:         req.BootstrapOptions.BootstrapBase,
			BootstrapConstraints:  req.BootstrapOptions.BootstrapConstraints,
			ModelConstraints:      req.BootstrapOptions.ModelConstraints,
			ModelDefault:          req.BootstrapOptions.ModelDefault,
			StoragePool:           bootstrapStoragePoolFromParams(req.BootstrapOptions.StoragePool),
			BootstrapConfig:       req.BootstrapOptions.BootstrapConfig,
			ControllerConfig:      req.BootstrapOptions.ControllerConfig,
			ControllerModelConfig: req.BootstrapOptions.ControllerModelConfig,
		},
	}

	jobID, err := r.jimm.BootstrapManager().StartBootstrapJob(ctx, r.user, params)
	if err != nil {
		return apiparams.StartBootstrapResponse{}, fmt.Errorf("failed to start bootstrap job: %v", err)
	}
	return apiparams.StartBootstrapResponse{
		JobID: strconv.FormatInt(jobID, 10),
	}, nil
}

func bootstrapStoragePoolFromParams(pool *apiparams.BootstrapStoragePool) *bootstrap.StoragePool {
	if pool == nil {
		return nil
	}
	return &bootstrap.StoragePool{
		Name:       pool.Name,
		Type:       pool.Type,
		Attributes: pool.Attributes,
	}
}

// StartDestroyController starts a destroy-controller job.
func (r *controllerRoot) StartDestroyController(ctx context.Context, req apiparams.DestroyControllerRequest) (apiparams.StartBootstrapResponse, error) {

	if !r.user.JimmAdmin {
		return apiparams.StartBootstrapResponse{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	ctrl, err := r.jimm.JujuManager().ControllerInfo(ctx, r.user, req.ControllerName)
	if err != nil {
		return apiparams.StartBootstrapResponse{}, fmt.Errorf("failed to fetch controller info: %w", err)
	}

	// ControllerInfo does not preload the controller's models, so query them
	// explicitly; relying on ctrl.Models would always see an empty slice and
	// silently allow destroying a controller that still hosts models.
	modelCount, err := r.jimm.JujuManager().ControllerModelCount(ctx, *ctrl)
	if err != nil {
		return apiparams.StartBootstrapResponse{}, fmt.Errorf("failed to check controller models: %w", err)
	}
	if modelCount != 0 {
		return apiparams.StartBootstrapResponse{}, errors.Codef(errors.CodeBadRequest, "cannot destroy controller with models")
	}

	jobID, err := r.jimm.BootstrapManager().StartDestroyControllerJob(ctx, r.user, bootstrap.DestroyControllerParams{
		ControllerName: req.ControllerName,
		ControllerUUID: ctrl.UUID,
		AgentVersion:   ctrl.AgentVersion,
		CloudName:      ctrl.CloudName,
		CloudRegion:    ctrl.CloudRegion,
		APIEndpoints:   ctrl.ToControllerInfo().APIAddresses,
		PublicAddress:  ctrl.PublicAddress,
		CACertificate:  ctrl.CACertificate,
	})
	if err != nil {
		return apiparams.StartBootstrapResponse{}, fmt.Errorf("failed to start destroy-controller job: %v", err)
	}

	return apiparams.StartBootstrapResponse{
		JobID: strconv.FormatInt(jobID, 10),
	}, nil
}

// UpgradeController upgrades the agent of the named backing Juju controller
// to the next available patch release (or the specified target version).
// The caller must be a JIMM admin.
func (r *controllerRoot) UpgradeController(ctx context.Context, req apiparams.UpgradeControllerRequest) (apiparams.UpgradeControllerResponse, error) {
	if !r.user.JimmAdmin {
		return apiparams.UpgradeControllerResponse{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}
	chosenVersion, err := r.jimm.JujuManager().UpgradeController(
		ctx,
		r.user,
		req.ControllerName,
		req.TargetVersion,
		req.AgentStream,
		req.IgnoreAgentVersions,
		req.DryRun,
	)
	if err != nil {
		return apiparams.UpgradeControllerResponse{}, err
	}
	return apiparams.UpgradeControllerResponse{ChosenVersion: chosenVersion}, nil
}

// UpgradeTo upgrades the controller hosting the given model by cloning a new controller
// at the requested version and migrating the model to it (phase 1 automated upgrade).
func (r *controllerRoot) UpgradeTo(ctx context.Context, req apiparams.UpgradeToRequest) (apiparams.UpgradeToResponse, error) {
	if !r.user.JimmAdmin {
		return apiparams.UpgradeToResponse{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	if len(req.ModelUUIDs) == 0 {
		return apiparams.UpgradeToResponse{}, errors.Codef(errors.CodeBadRequest, "at least one model UUID must be provided")
	}

	results := make([]apiparams.UpgradeToResult, len(req.ModelUUIDs))
	for i, modelUUID := range req.ModelUUIDs {
		if !names.IsValidModel(modelUUID) {
			results[i].Error = r.mapError(ctx, errors.Codef(errors.CodeBadRequest, "invalid model UUID %q", modelUUID))
			continue
		}

		_, err := r.jimm.UpgradeManager().UpgradeTo(ctx, r.user, modelUUID, req.TargetControllerName)
		if err != nil {
			results[i].Error = r.mapError(ctx, errors.Codef(errors.CodeBadRequest, "failed to run upgrade to for model %q: %w", modelUUID, err))
			continue
		}
	}

	return apiparams.UpgradeToResponse{
		Results: results,
	}, nil
}

// ListUserClouds lists the clouds accessible to the user.
func (r *controllerRoot) ListUserClouds(ctx context.Context, req apiparams.ListUserCloudsRequest) (jujuparams.CloudsResult, error) {
	if !r.user.JimmAdmin && r.user.ResourceTag().String() != req.UserTag {
		return jujuparams.CloudsResult{}, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}

	user := r.user
	if r.user.ResourceTag().String() != req.UserTag {
		ut, err := names.ParseUserTag(req.UserTag)
		if err != nil {
			return jujuparams.CloudsResult{}, errors.Codef(errors.CodeBadRequest, "invalid user tag: %w", err)
		}
		u, err := r.jimm.IdentityManager().FetchIdentity(ctx, ut.Id())
		if err != nil {
			return jujuparams.CloudsResult{}, err
		}

		user = u
	}
	res := jujuparams.CloudsResult{
		Clouds: make(map[string]jujuparams.Cloud),
	}
	err := r.jimm.JujuManager().ForEachUserCloud(ctx, user, func(cld *dbmodel.Cloud) error {
		res.Clouds[cld.Tag().String()] = cld.ToJujuCloud()
		return nil
	})
	if err != nil {
		return res, err
	}
	return res, nil
}

// ModelControllerInfo returns controller information about a model.
// The model can be specified either by model UUID,
// or by the combination of ownerName and modelName parameters.
func (r *controllerRoot) ModelControllerInfo(ctx context.Context, req apiparams.ModelControllerInfoRequest) (apiparams.ModelControllerInfo, error) {
	var qualifier juju.ModelControllerInfoQualifier

	tokens := strings.SplitN(req.ModelQualifier, "/", 2)
	if len(tokens) == 2 && tokens[0] != "" && tokens[1] != "" {
		qualifier = juju.WithOwnerAndModelName(tokens[0], tokens[1])
	} else {
		modelUUID, err := uuid.Parse(req.ModelQualifier)
		if err != nil {
			return apiparams.ModelControllerInfo{}, errors.Codef(errors.CodeBadRequest, "invalid model UUID: %w", err)
		}
		qualifier = juju.WithModelUUID(modelUUID.String())
	}

	response, err := r.jimm.JujuManager().ModelControllerInfo(ctx, r.user, qualifier)
	if err != nil {
		return apiparams.ModelControllerInfo{}, err
	}

	upgradeToStatus, err := r.jimm.JobManager().GetUpgradeToStatusForModel(ctx, response.ModelUUID)
	if err != nil {
		return apiparams.ModelControllerInfo{}, err
	}
	response.UpgradeToJobStatus = upgradeToStatus

	return *response, nil
}

// ListModelControllerInfo returns controller information for all models the
// authenticated user can access.
func (r *controllerRoot) ListModelControllerInfo(ctx context.Context) (apiparams.ListModelsResponse, error) {
	models, err := r.jimm.JujuManager().ListModelControllerInfo(ctx, r.user)
	if err != nil {
		return apiparams.ListModelsResponse{}, err
	}

	modelUUIDs := make([]string, 0, len(models))
	for _, model := range models {
		modelUUIDs = append(modelUUIDs, model.ModelUUID)
	}

	activeUpgradeJobs, err := r.jimm.JobManager().ListUpgradeToJobsForModels(ctx, modelUUIDs)
	if err != nil {
		return apiparams.ListModelsResponse{}, err
	}

	for i := range models {
		if status, ok := activeUpgradeJobs[models[i].ModelUUID]; ok {
			models[i].UpgradeToJobStatus = status
		}
	}

	return apiparams.ListModelsResponse{Models: models}, nil
}

// ShowController returns information about a controller or an in-progress bootstrap reservation.
func (r *controllerRoot) ShowController(ctx context.Context, req apiparams.ShowControllerRequest) (apiparams.ControllerDetails, error) {
	controller, err := r.jimm.JujuManager().ControllerInfo(ctx, r.user, req.ControllerName)
	if err != nil && errors.ErrorCode(err) != errors.CodeNotFound {
		return apiparams.ControllerDetails{}, err
	}
	if err == nil {
		return controller.ToControllerDetails(), nil
	}
	// If the user is not a JIMM admin, return the not found error.
	// Only JIMM admins can see controllers undergoing bootstrap.
	if !r.user.JimmAdmin {
		return apiparams.ControllerDetails{}, err
	}

	bootstrap, err := r.jimm.JujuManager().GetControllerBootstrap(ctx, req.ControllerName)
	if err != nil {
		return apiparams.ControllerDetails{}, err
	}

	response := bootstrap.ToControllerDetails()
	status, err := r.jimm.JobManager().GetActiveBootstrapStatusForController(ctx, req.ControllerName)
	if err != nil {
		return apiparams.ControllerDetails{}, err
	}
	response.BootstrapJobStatus = status

	return response, nil
}

// SupportedJujuVersions returns the list of Juju versions supported by JIMM for bootstrapping new controllers and upgrading existing ones.
func (r *controllerRoot) SupportedJujuVersions(ctx context.Context, req apiparams.SupportedJujuVersionsRequest) (apiparams.SupportedJujuVersionsResponse, error) {
	return r.jimm.JujuManager().SupportedVersions(ctx, req.MinVersion)
}
