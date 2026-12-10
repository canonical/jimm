// Copyright 2025 Canonical.

package cmd

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	jujuparams "github.com/juju/juju/rpc/params"
	"go.uber.org/mock/gomock"
	"gopkg.in/yaml.v2"

	"github.com/canonical/jimm/v3/pkg/api/params"
)

func TestListControllersSuperuser(t *testing.T) {
	c := qt.New(t)
	cmdMocks := setupCmdMocks(c)

	expectedControllers := []params.ControllerInfo{
		{
			Name:          "controller-1",
			UUID:          "deadbeef-1bad-500d-9000-4b1d0d06f00d",
			PublicAddress: "",
			APIAddresses:  []string{"localhost:17070"},
			CACertificate: "-----BEGIN CERTIFICATE-----\ntest-cert\n-----END CERTIFICATE-----",
			CloudTag:      "cloud-test-cloud",
			CloudRegion:   "test-region",
			AgentVersion:  "3.0.0",
			Status: jujuparams.EntityStatus{
				Status: "available",
				Info:   "",
				Data:   map[string]any{},
			},
		},
		{
			Name:          "controller-2",
			UUID:          "deadbeef-1bad-500d-9000-4b1d0d06f00d",
			PublicAddress: "",
			APIAddresses:  []string{"localhost:46539"},
			CACertificate: "-----BEGIN CERTIFICATE-----\ntest-cert-2\n-----END CERTIFICATE-----",
			CloudTag:      "cloud-test-cloud",
			CloudRegion:   "test-region",
			AgentVersion:  "3.0.0",
			Status: jujuparams.EntityStatus{
				Status: "available",
				Info:   "",
				Data:   map[string]any{},
			},
		},
	}

	cmdMocks.client.EXPECT().ListControllers(gomock.Any()).Return(expectedControllers, nil)
	cmdMocks.client.EXPECT().Close().Return(nil)

	command := &listControllersCommand{}
	command.setJIMMAPI(cmdMocks.client)
	command.SetClientStore(cmdMocks.store)

	initCommand(c, command)

	ctx := newTestContext(c)

	err := command.Run(ctx)
	c.Assert(err, qt.IsNil)

	output := ctx.Stdout.(*bytes.Buffer).String()
	var actual []params.ControllerInfo
	err = yaml.Unmarshal([]byte(output), &actual)
	c.Assert(err, qt.IsNil)
	c.Assert(actual, qt.DeepEquals, expectedControllers)
}

func TestListControllersFilter(t *testing.T) {
	c := qt.New(t)

	created := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	controllers := []params.ControllerInfo{
		{Name: "controller-1", CreatedAt: created, Priority: 10},
		{Name: "controller-2", CreatedAt: created, Priority: 1},
	}

	tests := []struct {
		about    string
		args     []string
		expected params.ListControllersRequest
	}{{
		about: "cloud",
		args:  []string{"--cloud", "aws/eu-west-1"},
		expected: params.ListControllersRequest{
			CloudTag:    "cloud-aws",
			CloudRegion: "eu-west-1",
		},
	}, {
		about:    "version",
		args:     []string{"--version", "4.1"},
		expected: params.ListControllersRequest{Version: "4.1"},
	}, {
		about:    "status",
		args:     []string{"--status", "available"},
		expected: params.ListControllersRequest{Status: "available"},
	}, {
		about:    "order-by",
		args:     []string{"--order-by", "name:asc"},
		expected: params.ListControllersRequest{OrderBy: "name:asc"},
	}}

	for _, test := range tests {
		c.Run(test.about, func(c *qt.C) {
			cmdMocks := setupCmdMocks(c)
			cmdMocks.client.EXPECT().FilterControllers(gomock.Any(), &test.expected).Return(controllers, nil)
			cmdMocks.client.EXPECT().Close().Return(nil)

			command := &listControllersCommand{}
			command.setJIMMAPI(cmdMocks.client)
			command.SetClientStore(cmdMocks.store)
			initCommand(c, command, append(test.args, "--format", "json")...)

			ctx := newTestContext(c)
			err := command.Run(ctx)
			c.Assert(err, qt.IsNil)

			// The output is what `jq -r '.[0].name'` reads.
			var actual []map[string]any
			err = json.Unmarshal(ctx.Stdout.(*bytes.Buffer).Bytes(), &actual)
			c.Assert(err, qt.IsNil)
			c.Assert(actual, qt.HasLen, 2)
			c.Check(actual[0]["name"], qt.Equals, "controller-1")
			c.Check(actual[0]["created-at"], qt.Equals, "2026-09-01T00:00:00Z")
			c.Check(actual[0]["priority"], qt.Equals, float64(10))
		})
	}
}

func TestListControllersFilterYAML(t *testing.T) {
	c := qt.New(t)
	cmdMocks := setupCmdMocks(c)

	created := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	cmdMocks.client.EXPECT().FilterControllers(gomock.Any(), gomock.Any()).Return([]params.ControllerInfo{
		{Name: "controller-1", CreatedAt: created, Priority: 10},
	}, nil)
	cmdMocks.client.EXPECT().Close().Return(nil)

	command := &listControllersCommand{}
	command.setJIMMAPI(cmdMocks.client)
	command.SetClientStore(cmdMocks.store)
	initCommand(c, command, "--cloud", "aws/eu-west-1")

	ctx := newTestContext(c)
	err := command.Run(ctx)
	c.Assert(err, qt.IsNil)

	var actual []map[string]any
	err = yaml.Unmarshal(ctx.Stdout.(*bytes.Buffer).Bytes(), &actual)
	c.Assert(err, qt.IsNil)
	c.Assert(actual, qt.HasLen, 1)
	c.Check(actual[0]["name"], qt.Equals, "controller-1")
	c.Check(actual[0]["createdat"], qt.Equals, "2026-09-01T00:00:00Z")
	c.Check(actual[0]["priority"], qt.Equals, 10)
}

func TestListControllersInvalidCloud(t *testing.T) {
	c := qt.New(t)

	for _, cloud := range []string{"aws", "aws/", "/eu-west-1"} {
		err := initCommandWithError(&listControllersCommand{}, "--cloud", cloud)
		c.Check(err, qt.ErrorMatches, `invalid --cloud ".*": must be cloud/region`, qt.Commentf("cloud %q", cloud))
	}
}

func TestListControllersFilterNotSupported(t *testing.T) {
	c := qt.New(t)
	cmdMocks := setupCmdMocks(c)

	cmdMocks.client.EXPECT().FilterControllers(gomock.Any(), gomock.Any()).Return(nil, &jujuparams.Error{
		Message: `unknown method "ListControllers" at version 5 for facade type "JIMM"`,
		Code:    jujuparams.CodeNotImplemented,
	})
	cmdMocks.client.EXPECT().Close().Return(nil)

	command := &listControllersCommand{}
	command.setJIMMAPI(cmdMocks.client)
	command.SetClientStore(cmdMocks.store)
	initCommand(c, command, "--status", "available")

	err := command.Run(newTestContext(c))
	c.Check(err, qt.ErrorMatches, "JIMM does not support controller filtering, upgrade JIMM")
}

func TestListControllersEmpty(t *testing.T) {
	c := qt.New(t)
	cmdMocks := setupCmdMocks(c)

	cmdMocks.client.EXPECT().ListControllers(gomock.Any()).Return([]params.ControllerInfo{}, nil)
	cmdMocks.client.EXPECT().Close().Return(nil)

	command := &listControllersCommand{}
	command.setJIMMAPI(cmdMocks.client)
	command.SetClientStore(cmdMocks.store)

	initCommand(c, command)

	ctx := newTestContext(c)

	err := command.Run(ctx)
	c.Assert(err, qt.IsNil)

	output := ctx.Stdout.(*bytes.Buffer).String()
	var actual []params.ControllerInfo
	err = yaml.Unmarshal([]byte(output), &actual)
	c.Assert(err, qt.IsNil)
	c.Assert(actual, qt.DeepEquals, []params.ControllerInfo{})
}
