// Copyright 2026 Canonical.

package testing

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/juju/errors"
	"github.com/juju/juju/api"
	"github.com/juju/juju/api/client/action"
	"github.com/juju/juju/api/client/client"
	"github.com/juju/juju/core/logger"
	jujuparams "github.com/juju/juju/rpc/params"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/openfga"
	ofganames "github.com/canonical/jimm/v3/internal/openfga/names"
	"github.com/canonical/jimm/v3/internal/testutils/jimmtest"
)

func TestConnectToModel(t *testing.T) {
	c := qt.New(t)
	s := jimmtest.SetupJimmWithControllers(c)
	model := s.CreateModelForBob(c)

	conn := s.Open(c, &api.Info{
		ModelTag:  model.ResourceTag(),
		SkipLogin: true,
	}, "test@canonical.com", nil)
	defer conn.Close()
	var resp map[string]any
	err := conn.APICall(t.Context(), "Admin", 3, "", "TestMethod", nil, &resp)
	c.Assert(err, qt.ErrorMatches, `(?s).*\(not implemented\).*`)
}

// TestSessionTokenLoginProvider verifies that the session token login provider works as expected.
// We do this by using a mock authenticator that simulates polling an OIDC server and verifying that
// the user would be prompted with a login URL and fake the user login via the `EnableDeviceFlow` method.
func TestSessionTokenLoginProvider(t *testing.T) {
	c := qt.New(t)
	s := jimmtest.SetupJimmWithControllers(c)
	model := s.CreateModelForBob(c)

	ctx := context.Background()
	alice := names.NewUserTag("alice@canonical.com")
	aliceUser := openfga.NewUser(&dbmodel.Identity{Name: alice.Id()}, s.JIMM.OpenFGAClient)
	err := aliceUser.SetControllerAccess(ctx, model.Controller.ResourceTag(), ofganames.AdministratorRelation)
	c.Assert(err, qt.IsNil)
	var output bytes.Buffer
	s.EnableDeviceFlow(aliceUser.Name)
	conn, err := s.OpenCustomLoginProvider(c, &api.Info{
		ModelTag:  model.ResourceTag(),
		SkipLogin: false,
	}, "alice@canonical.com", api.NewSessionTokenLoginProvider("", &output, func(s string) {}))
	c.Assert(err, qt.IsNil)
	defer conn.Close()
	c.Check(err, qt.Equals, nil)
	outputNoNewLine := strings.ReplaceAll(output.String(), "\n", "")
	c.Check(outputNoNewLine, qt.Matches, `Please visit .* and enter code.*`)
}

// TestAgentLoginReturnsRedirect verifies that the agent login returns a redirect error
// when trying to connect to the model proxy. We don't use the helper methods
// for opening the connection because we want to test authenticating as an agent.
func TestAgentLoginReturnsRedirect(t *testing.T) {
	c := qt.New(t)
	s := jimmtest.SetupJimmWithControllers(c)
	model := s.CreateModelForBob(c)

	u, err := url.Parse(s.HTTP.URL)
	c.Assert(err, qt.Equals, nil)

	info := api.Info{
		Tag:      names.NewUnitTag("ubuntu/1"),
		ModelTag: model.ResourceTag(),
		Addrs:    []string{u.Host},
	}
	dialOpts := api.DialOpts{
		InsecureSkipVerify: true,
	}
	_, err = api.Open(t.Context(), &info, dialOpts)
	c.Assert(err, qt.Not(qt.IsNil))
	redirectErr, ok := errors.Cause(err).(*api.RedirectError)
	c.Check(ok, qt.Equals, true)
	c.Assert(redirectErr.Servers, qt.HasLen, 1)
	servers := redirectErr.Servers[0].HostPorts().Strings()
	c.Assert(servers, qt.Not(qt.HasLen), 0)
	c.Check(servers[0], qt.Not(qt.Equals), "")
	c.Check(len(redirectErr.CACert), qt.Not(qt.Equals), 0)
}

func TestAgentLoginModelDoesNotExist(t *testing.T) {
	c := qt.New(t)
	s := jimmtest.SetupJimmWithControllers(c)

	u, err := url.Parse(s.HTTP.URL)
	c.Assert(err, qt.Equals, nil)

	info := api.Info{
		Tag:      names.NewUnitTag("ubuntu/1"),
		ModelTag: names.NewModelTag("00000000-0000-0000-0000-000000000000"),
		Addrs:    []string{u.Host},
	}
	dialOpts := api.DialOpts{
		InsecureSkipVerify: true,
	}
	_, err = api.Open(t.Context(), &info, dialOpts)
	c.Assert(err, qt.Not(qt.IsNil))
	c.Check(err.Error(), qt.Matches, `failed to find model: model not found.*`)
}

type jujuLoggerShim struct {
}

func (j jujuLoggerShim) Errorf(ctx context.Context, msg string, in ...any) {
}

func (j jujuLoggerShim) Criticalf(ctx context.Context, msg string, args ...any) {
}

func (j jujuLoggerShim) Warningf(ctx context.Context, msg string, args ...any) {
}

func (j jujuLoggerShim) Infof(ctx context.Context, msg string, args ...any) {
}

func (j jujuLoggerShim) Debugf(ctx context.Context, msg string, args ...any) {
}

func (j jujuLoggerShim) Tracef(ctx context.Context, msg string, args ...any) {
}

func (j jujuLoggerShim) Logf(ctx context.Context, level logger.Level, labels logger.Labels, format string, args ...any) {
}

func (j jujuLoggerShim) IsLevelEnabled(level logger.Level) bool {
	return true
}

func (j jujuLoggerShim) GetChildByName(name string) logger.Logger {
	return jujuLoggerShim{}
}

func (j jujuLoggerShim) Helper() {
}

func (j jujuLoggerShim) Child(name string, tags ...string) logger.Logger {
	return jujuLoggerShim{}
}

func TestProxyModelStatus(t *testing.T) {
	c := qt.New(t)
	s := jimmtest.SetupJimmWithControllers(c)
	model := s.CreateModelForBob(c)

	conn := s.Open(c, &api.Info{
		ModelTag:  model.ResourceTag(),
		SkipLogin: false,
	}, "alice@canonical.com", nil)
	defer conn.Close()
	jujuClient := client.NewClient(conn, jujuLoggerShim{})
	status, err := jujuClient.Status(t.Context(), nil)
	c.Check(err, qt.IsNil)
	c.Check(status, qt.Not(qt.IsNil))
	c.Check(status.Model.Name, qt.Equals, model.Name)
}

func TestProxyActionsReaderPermissionDenied(t *testing.T) {
	c := qt.New(t)
	ctx := context.Background()
	s := jimmtest.SetupJimmWithControllers(c)
	model := s.CreateModelForBob(c)
	s.DeployApplication(c, s.AdminUser, model.ResourceTag(), jimmtest.DeployApplicationParams{
		App:   "hello-juju",
		Charm: "juju-qa-dummy-sink",
	})

	ownerConn := s.Open(c, &api.Info{ModelTag: model.ResourceTag()}, "bob@canonical.com", nil)
	defer ownerConn.Close()
	_, err := action.NewClient(ownerConn).ApplicationCharmActions(t.Context(), "hello-juju")
	c.Assert(err, qt.IsNil)

	reader := openfga.NewUser(&dbmodel.Identity{Name: "reader@canonical.com"}, s.JIMM.OpenFGAClient)
	c.Assert(reader.SetModelAccess(ctx, model.ResourceTag(), ofganames.ReaderRelation), qt.IsNil)
	c.Assert(reader.GetModelAccess(ctx, model.ResourceTag()), qt.Equals, ofganames.ReaderRelation)
	conn := s.Open(c, &api.Info{ModelTag: model.ResourceTag()}, reader.Name, nil)
	defer conn.Close()
	_, err = action.NewClient(conn).ApplicationCharmActions(t.Context(), "hello-juju")
	c.Assert(err, qt.ErrorMatches, `permission denied.*`)
	c.Assert(jujuparams.IsCodeUnauthorized(err), qt.IsTrue)
}

func TestProxyModelStatusWithoutPermission(t *testing.T) {
	c := qt.New(t)
	s := jimmtest.SetupJimmWithControllers(c)
	model := s.CreateModelForBob(c)

	fooUser := openfga.NewUser(&dbmodel.Identity{Name: "foo@canonical.com"}, s.JIMM.OpenFGAClient)
	var output bytes.Buffer
	s.EnableDeviceFlow(fooUser.Name)
	conn, err := s.OpenCustomLoginProvider(c, &api.Info{
		ModelTag:  model.ResourceTag(),
		SkipLogin: false,
	}, "foo@canonical.com", api.NewSessionTokenLoginProvider("", &output, func(s string) {}))
	c.Check(err, qt.ErrorMatches, "permission denied .*")
	if conn != nil {
		defer conn.Close()
	}
	outputNoNewLine := strings.ReplaceAll(output.String(), "\n", "")
	c.Check(outputNoNewLine, qt.Matches, `Please visit .* and enter code.*`)
}
