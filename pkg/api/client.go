// Copyright 2026 Canonical.

package api

import (
	"context"

	"github.com/juju/errors"
	jujucloud "github.com/juju/juju/cloud"
	jujuparams "github.com/juju/juju/rpc/params"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/pkg/api/params"
)

// An APICaller implements the interface required to make API calls.
type APICallCloser interface {
	// APICall makes a call to the API server with the given object type,
	// id, request and parameters. The response is filled in with the
	// call's result if the call is successful.
	APICall(ctx context.Context, objType string, version int, id, request string, params, response any) error
	Close() error
}

// Client is a client for the JIMM API.
type Client struct {
	caller APICallCloser
}

// NewClient creates a new API client for the JIMM API.
func NewClient(c APICallCloser) *Client {
	return &Client{caller: c}
}

func (c *Client) Close() error {
	return c.caller.Close()
}

// AddCloudToController adds the specified cloud to a specific controller in JIMM.
func (c *Client) AddCloudToController(ctx context.Context, req *params.AddCloudToControllerRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "AddCloudToController", req, nil)
}

// AddModelToController adds a new model to a controller in JIMM.
func (c *Client) AddModelToController(ctx context.Context, req *params.AddModelToControllerRequest) (jujuparams.ModelInfo, error) {
	var info jujuparams.ModelInfo
	err := c.caller.APICall(ctx, "JIMM", 4, "", "AddModelToController", req, &info)
	return info, err
}

// AddController adds a new controller to JIMM.
func (c *Client) AddController(ctx context.Context, req *params.AddControllerRequest) (params.ControllerInfo, error) {
	var info params.ControllerInfo
	err := c.caller.APICall(ctx, "JIMM", 4, "", "AddController", req, &info)
	return info, err
}

// DisableControllerUUIDMasking disables UUID the masking of the real
// controller UUID with JIMM's UUID in those response.
func (c *Client) DisableControllerUUIDMasking(ctx context.Context) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "DisableControllerUUIDMasking", nil, nil)
}

// FindAuditEvents finds audit events that match the requested filters.
func (c *Client) FindAuditEvents(ctx context.Context, req *params.FindAuditEventsRequest) (params.AuditEvents, error) {
	var resp params.AuditEvents
	if err := c.caller.APICall(ctx, "JIMM", 4, "", "FindAuditEvents", req, &resp); err != nil {
		return params.AuditEvents{}, err
	}
	return resp, nil
}

// GrantAuditLogAccess grants the given access to the audit log to the
// given user.
func (c *Client) GrantAuditLogAccess(ctx context.Context, req *params.AuditLogAccessRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "GrantAuditLogAccess", req, nil)
}

// ListControllers returns controller info for all controllers known to
// JIMM.
func (c *Client) ListControllers(ctx context.Context) ([]params.ControllerInfo, error) {
	var resp params.ListControllersResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListControllers", nil, &resp)
	return resp.Controllers, err
}

// FilterControllers returns the controllers that match the request, in the
// requested order. It needs version 5 of the JIMM facade, and returns an
// error against a JIMM that does not support it.
func (c *Client) FilterControllers(ctx context.Context, req *params.ListControllersRequest) ([]params.ControllerInfo, error) {
	var resp params.ListControllersResponse
	err := c.caller.APICall(ctx, "JIMM", 5, "", "ListControllers", req, &resp)
	return resp.Controllers, err
}

// RemoveCloudFromController removes the specified cloud from a specific controller.
func (c *Client) RemoveCloudFromController(ctx context.Context, req *params.RemoveCloudFromControllerRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RemoveCloudFromController", req, nil)
}

// RemoveController removes a controller from the JAAS system. Only
// controllers that are unavailable can be removed, unless force is used.
// The return value contains the details of the controller that was
// removed.
func (c *Client) RemoveController(ctx context.Context, req *params.RemoveControllerRequest) (params.ControllerInfo, error) {
	var info params.ControllerInfo
	err := c.caller.APICall(ctx, "JIMM", 4, "", "RemoveController", req, &info)
	return info, err
}

// RevokeAuditLogAccess revokes the given access to the audit log from the
// given user.
func (c *Client) RevokeAuditLogAccess(ctx context.Context, req *params.AuditLogAccessRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RevokeAuditLogAccess", req, nil)
}

// SetControllerDeprecated sets the deprecated status of a controller.
func (c *Client) SetControllerDeprecated(ctx context.Context, req *params.SetControllerDeprecatedRequest) (params.ControllerInfo, error) {
	var info params.ControllerInfo
	err := c.caller.APICall(ctx, "JIMM", 4, "", "SetControllerDeprecated", req, &info)
	return info, err
}

// SaveControllerProfile creates or replaces a saved controller profile.
func (c *Client) SaveControllerProfile(ctx context.Context, req *params.SaveControllerProfileRequest) (params.SaveControllerProfileResponse, error) {
	var response params.SaveControllerProfileResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "SaveControllerProfile", req, &response)
	return response, err
}

// GetControllerProfile retrieves a saved controller profile by name.
func (c *Client) GetControllerProfile(ctx context.Context, req *params.GetControllerProfileRequest) (params.GetControllerProfileResponse, error) {
	var response params.GetControllerProfileResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "GetControllerProfile", req, &response)
	return response, err
}

// ListControllerProfiles lists saved controller profiles, optionally filtered
// by Juju version.
func (c *Client) ListControllerProfiles(ctx context.Context, req *params.ListControllerProfilesRequest) ([]params.ControllerProfileSummary, error) {
	var response params.ListControllerProfilesResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListControllerProfiles", req, &response)
	return response.Profiles, err
}

// RemoveControllerProfile removes a saved controller profile by name.
func (c *Client) RemoveControllerProfile(ctx context.Context, req *params.RemoveControllerProfileRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RemoveControllerProfile", req, nil)
}

// UpgradeController upgrades the agent of the named backing Juju controller.
func (c *Client) UpgradeController(ctx context.Context, req *params.UpgradeControllerRequest) (params.UpgradeControllerResponse, error) {
	var resp params.UpgradeControllerResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "UpgradeController", req, &resp)
	return resp, err
}

// UpgradeTo initiates a controller upgrade to the specified version.
func (c *Client) UpgradeTo(ctx context.Context, req *params.UpgradeToRequest) (params.UpgradeToResponse, error) {
	var resp params.UpgradeToResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "UpgradeTo", req, &resp)
	return resp, err
}

// FullModelStatus returns the full status of the juju model.
func (c *Client) FullModelStatus(ctx context.Context, req *params.FullModelStatusRequest) (jujuparams.FullStatus, error) {
	var status jujuparams.FullStatus
	err := c.caller.APICall(ctx, "JIMM", 4, "", "FullModelStatus", req, &status)
	return status, err
}

// ImportModel imports a model running on a controller.
func (c *Client) ImportModel(ctx context.Context, req *params.ImportModelRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "ImportModel", req, nil)
}

// RecoverModelCredential recovers lost cloud credentials by fetching their
// secret contents from a controller hosting a model that uses the credential
// and storing them back into JIMM's credential store.
func (c *Client) RecoverModelCredential(ctx context.Context, req *params.RecoverModelCredentialRequest) (params.RecoverModelCredentialResponse, error) {
	var resp params.RecoverModelCredentialResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "RecoverModelCredential", req, &resp)
	return resp, err
}

// UpdateMigratedModel updates which controller a model is running on
// following an external migration operation.
func (c *Client) UpdateMigratedModel(ctx context.Context, req *params.UpdateMigratedModelRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "UpdateMigratedModel", req, nil)
}

// Authorisation RPC commands

// User Groups
// AddGroup adds the group to JIMM.
func (c *Client) AddGroup(ctx context.Context, req *params.AddGroupRequest) (params.AddGroupResponse, error) {
	var resp params.AddGroupResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "AddGroup", req, &resp)
	return resp, err
}

// GetGroup returns the group with the given UUID or name. Only one should be provided.
func (c *Client) GetGroup(ctx context.Context, req *params.GetGroupRequest) (params.GetGroupResponse, error) {
	var resp params.GetGroupResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "GetGroup", req, &resp)
	return resp, err
}

// RenameGroup renames a group in JIMM.
func (c *Client) RenameGroup(ctx context.Context, req *params.RenameGroupRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RenameGroup", req, nil)
}

// RemoveGroup removes a group in JIMM.
func (c *Client) RemoveGroup(ctx context.Context, req *params.RemoveGroupRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RemoveGroup", req, nil)
}

// ListGroups lists the groups in JIMM.
func (c *Client) ListGroups(ctx context.Context, req *params.ListGroupsRequest) ([]params.Group, error) {
	var resp params.ListGroupResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListGroups", req, &resp)
	return resp.Groups, err
}

// User Roles

// AddRole adds the Role to JIMM.
func (c *Client) AddRole(ctx context.Context, req *params.AddRoleRequest) (params.AddRoleResponse, error) {
	var resp params.AddRoleResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "AddRole", req, &resp)
	return resp, err
}

// GetRole returns the Role with the given UUID or name. Only one should be provided.
func (c *Client) GetRole(ctx context.Context, req *params.GetRoleRequest) (params.GetRoleResponse, error) {
	var resp params.GetRoleResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "GetRole", req, &resp)
	return resp, err
}

// RenameRole renames a Role in JIMM.
func (c *Client) RenameRole(ctx context.Context, req *params.RenameRoleRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RenameRole", req, nil)
}

// RemoveRole removes a Role in JIMM.
func (c *Client) RemoveRole(ctx context.Context, req *params.RemoveRoleRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RemoveRole", req, nil)
}

// ListRoles lists the Roles in JIMM.
func (c *Client) ListRoles(ctx context.Context, req *params.ListRolesRequest) ([]params.Role, error) {
	var resp params.ListRoleResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListRoles", req, &resp)
	return resp.Roles, err
}

// Tuple management

// AddRelation adds a relational tuple in JIMM.
func (c *Client) AddRelation(ctx context.Context, req *params.AddRelationRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "AddRelation", req, nil)
}

// RemoveRelation removes a relational tuple in JIMM.
func (c *Client) RemoveRelation(ctx context.Context, req *params.RemoveRelationRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "RemoveRelation", req, nil)
}

// CheckRelation verifies that the object graph reaches the provided
// relation for a given user/group, relation and target object.
// This object could be another group, model, controller, etc.
// This command corresponds directly to:
// https://openfga.dev/api/service#/Relationship%20Queries/Check
func (c *Client) CheckRelation(ctx context.Context, req *params.CheckRelationRequest) (params.CheckRelationResponse, error) {
	var checkResp params.CheckRelationResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "CheckRelation", req, &checkResp)
	return checkResp, err
}

// CheckRelations performs an authorisation check for a list of tuples.
func (c *Client) CheckRelations(ctx context.Context, req *params.CheckRelationsRequest) (params.CheckRelationsResponse, error) {
	var checksResp params.CheckRelationsResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "CheckRelations", req, &checksResp)
	return checksResp, err
}

// ListRelationshipTuples returns a list of tuples matching the specified criteria.
func (c *Client) ListRelationshipTuples(ctx context.Context, req *params.ListRelationshipTuplesRequest) (*params.ListRelationshipTuplesResponse, error) {
	var response params.ListRelationshipTuplesResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListRelationshipTuples", req, &response)
	return &response, err
}

// CrossModelQuery enables users to query all of their available models and each entity within the model.
//
// The query will run against output exactly like "juju status --format json", but for each of their models.
func (c *Client) CrossModelQuery(ctx context.Context, req *params.CrossModelQueryRequest) (*params.CrossModelQueryResponse, error) {
	var response params.CrossModelQueryResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "CrossModelQuery", req, &response)
	return &response, err
}

// PurgeLogs purges logs from the database before the given date.
func (c *Client) PurgeLogs(ctx context.Context, req *params.PurgeLogsRequest) (*params.PurgeLogsResponse, error) {
	var response params.PurgeLogsResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "PurgeLogs", req, &response)
	return &response, err
}

// MigrateModel migrates a model between two controllers that are attached to JIMM.
func (c *Client) MigrateModel(ctx context.Context, req *params.MigrateModelRequest) (*jujuparams.InitiateMigrationResults, error) {
	var response jujuparams.InitiateMigrationResults
	err := c.caller.APICall(ctx, "JIMM", 4, "", "MigrateModel", req, &response)
	return &response, err
}

// Version returns version info of the controller.
func (c *Client) Version(ctx context.Context) (params.VersionResponse, error) {
	var response params.VersionResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "Version", nil, &response)
	return response, err
}

// PrepareModelMigration prepares JIMM for an incoming ModelMigration.
func (c *Client) PrepareModelMigration(ctx context.Context, req *params.PrepareModelMigrationRequest) (params.PrepareModelMigrationResponse, error) {
	var response params.PrepareModelMigrationResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "PrepareModelMigration", req, &response)
	return response, err
}

// ListMigrationTargets returns the list of juju controllers that the given
// model could be migrated to.
func (c *Client) ListMigrationTargets(ctx context.Context, req *params.ListMigrationTargetsRequest) ([]params.ControllerInfo, error) {
	var response params.ListControllersResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListMigrationTargets", req, &response)
	return response.Controllers, err
}

// BootstrapInfo retrieves the status and logs of a
// bootstrap or destroy-controller job.
func (c *Client) BootstrapInfo(ctx context.Context, req *params.GetBootstrapInfoRequest) (params.GetBootstrapInfoResponse, error) {
	var response params.GetBootstrapInfoResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "BootstrapInfo", req, &response)
	return response, err
}

// StopBootstrap stops a bootstrap job on the JIMM server.
func (c *Client) StopBootstrap(ctx context.Context, req *params.StopBootstrapRequest) error {
	return c.caller.APICall(ctx, "JIMM", 4, "", "StopBootstrap", req, nil)
}

// StartBootstrap starts a bootstrap operation on the JIMM server.
func (c *Client) StartBootstrap(ctx context.Context, req *params.BootstrapParams) (*params.StartBootstrapResponse, error) {
	var response params.StartBootstrapResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "StartBootstrap", req, &response)
	return &response, err
}

// StartDestroyController starts a destroy-controller operation on the JIMM server.
func (c *Client) StartDestroyController(ctx context.Context, req *params.DestroyControllerRequest) (*params.StartBootstrapResponse, error) {
	var response params.StartBootstrapResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "StartDestroyController", req, &response)
	return &response, err
}

// ListUserClouds lists the clouds available to the specified user.
func (c *Client) ListUserClouds(ctx context.Context, req *params.ListUserCloudsRequest) (map[names.CloudTag]jujucloud.Cloud, error) {
	var resp jujuparams.CloudsResult
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListUserClouds", req, &resp)

	clouds := make(map[names.CloudTag]jujucloud.Cloud)
	for tagString, cloud := range resp.Clouds {
		tag, err := names.ParseCloudTag(tagString)
		if err != nil {
			return nil, errors.Trace(err)
		}
		clouds[tag] = cloudFromParams(tag.Id(), cloud)
	}
	return clouds, err
}

// ModelControllerInfo returns information about a model and the controller hosting it.
// The model parameter can be:
//   - A model tag (e.g., "model-2cb433a6-04eb-4ec4-9567-90426d20a004")
//   - Owner and model name (e.g., "alice@canonical.com/my-model")
func (c *Client) ModelControllerInfo(ctx context.Context, modelQualifier string) (*params.ModelControllerInfo, error) {
	req := params.ModelControllerInfoRequest{ModelQualifier: modelQualifier}
	var resp params.ModelControllerInfo
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ModelControllerInfo", req, &resp)
	return &resp, err
}

// ListModels returns controller information for all models visible to the
// authenticated user, including a lightweight upgrade-to status when present.
func (c *Client) ListModels(ctx context.Context) ([]params.ModelControllerInfoListItem, error) {
	var resp params.ListModelsResponse
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ListModels", nil, &resp)
	return resp.Models, err
}

// ShowController returns information about a controller or a pending bootstrap reservation.
func (c *Client) ShowController(ctx context.Context, controllerName string) (*params.ControllerDetails, error) {
	req := params.ShowControllerRequest{ControllerName: controllerName}
	var resp params.ControllerDetails
	err := c.caller.APICall(ctx, "JIMM", 4, "", "ShowController", req, &resp)
	return &resp, err
}

func cloudFromParams(cloudName string, p jujuparams.Cloud) jujucloud.Cloud {
	authTypes := make([]jujucloud.AuthType, len(p.AuthTypes))
	for i, authType := range p.AuthTypes {
		authTypes[i] = jujucloud.AuthType(authType)
	}
	regions := make([]jujucloud.Region, len(p.Regions))
	for i, region := range p.Regions {
		regions[i] = jujucloud.Region{
			Name:             region.Name,
			Endpoint:         region.Endpoint,
			IdentityEndpoint: region.IdentityEndpoint,
			StorageEndpoint:  region.StorageEndpoint,
		}
	}
	var regionConfig map[string]jujucloud.Attrs
	for r, attr := range p.RegionConfig {
		if regionConfig == nil {
			regionConfig = make(map[string]jujucloud.Attrs)
		}
		regionConfig[r] = attr
	}
	return jujucloud.Cloud{
		Name:              cloudName,
		Type:              p.Type,
		AuthTypes:         authTypes,
		Endpoint:          p.Endpoint,
		IdentityEndpoint:  p.IdentityEndpoint,
		StorageEndpoint:   p.StorageEndpoint,
		Regions:           regions,
		CACertificates:    p.CACertificates,
		SkipTLSVerify:     p.SkipTLSVerify,
		Config:            p.Config,
		RegionConfig:      regionConfig,
		IsControllerCloud: p.IsControllerCloud,
	}
}
