// Copyright 2025 Canonical.

package cmd

import (
	"strings"

	"github.com/juju/errors"
	"github.com/juju/gnuflag"
	"github.com/juju/juju/api/jujuclient"
	jujucmd "github.com/juju/juju/cmd"
	"github.com/juju/juju/cmd/cmd"
	"github.com/juju/juju/cmd/modelcmd"
	jujuparams "github.com/juju/juju/rpc/params"
	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/pkg/api/params"
)

const (
	listControllersCommandDoc = `
Displays controller information for the controllers known to JIMM that you
can add models to. JAAS admins can add models to every controller.

For JAAS admins, this will also display controllers that are in the process of being bootstrapped.
`
	listControllersCommandExample = `
    juju controllers
    juju controllers --format json
    juju jaas controllers --cloud aws/eu-west-1 --version 4 --status available
    juju jaas controllers --order-by created_at:desc,name:asc
    juju jaas add-model mymodel aws/eu-west-1 --target-controller "$(juju jaas controllers --cloud aws/eu-west-1 --status available --format json | jq -r '.[0].name')"
`
)

// NewListControllersCommand returns a command to list controller information.
func NewListControllersCommand() cmd.Command {
	cmd := &listControllersCommand{}
	cmd.SetClientStore(jujuclient.NewFileClientStore())

	return modelcmd.WrapBase(cmd)
}

// listControllersCommand shows controller information
// for all controllers known to JIMM.
type listControllersCommand struct {
	jaasCommandBase
	out cmd.Output

	cloud   string
	version string
	status  string
	orderBy string

	// req is the filter request, built in Init. It is nil when no
	// filter or order flag is set.
	req *params.ListControllersRequest
}

func (c *listControllersCommand) Info() *cmd.Info {
	return jujucmd.Info(&cmd.Info{
		Name:     "controllers",
		Purpose:  "Lists all controllers known to JIMM.",
		Doc:      listControllersCommandDoc,
		Examples: listControllersCommandExample,
		Aliases:  []string{"list-controllers"},
	})
}

// SetFlags implements Command.SetFlags.
func (c *listControllersCommand) SetFlags(f *gnuflag.FlagSet) {
	c.CommandBase.SetFlags(f)
	c.out.AddFlags(f, "yaml", map[string]cmd.Formatter{
		"yaml": cmd.FormatYaml,
		"json": cmd.FormatJson,
	})
	f.StringVar(&c.cloud, "cloud", "", "only list controllers serving this cloud region, given as cloud/region, and show each controller's priority for it")
	f.StringVar(&c.version, "version", "", `only list controllers with this major ("4") or major.minor ("4.1") agent version`)
	f.StringVar(&c.status, "status", "", "only list controllers with this status: available, deprecated, unavailable or bootstrapping (JAAS admins only)")
	f.StringVar(&c.orderBy, "order-by", "", "order the controllers by comma-separated key:direction pairs. Keys are version, priority (needs --cloud), created_at and name, and directions are asc and desc. When another flag is set, defaults to version:desc,priority:desc,created_at:desc,name:asc, without priority when --cloud is not set")
}

// Init implements Command.Init.
func (c *listControllersCommand) Init(args []string) error {
	if c.cloud == "" && c.version == "" && c.status == "" && c.orderBy == "" {
		return cmd.CheckEmpty(args)
	}

	c.req = &params.ListControllersRequest{
		Version: c.version,
		Status:  c.status,
		OrderBy: c.orderBy,
	}
	if c.cloud != "" {
		cloud, region, _ := strings.Cut(c.cloud, "/")
		if !names.IsValidCloud(cloud) || region == "" {
			return errors.Errorf("invalid --cloud %q: must be cloud/region", c.cloud)
		}
		c.req.CloudTag = names.NewCloudTag(cloud).String()
		c.req.CloudRegion = region
	}
	return cmd.CheckEmpty(args)
}

// Run implements Command.Run.
func (c *listControllersCommand) Run(ctxt *cmd.Context) error {
	client, err := c.getJIMMAPI(ctxt)
	if err != nil {
		return err
	}
	defer client.Close()

	var controllers []params.ControllerInfo
	if c.req == nil {
		controllers, err = client.ListControllers(ctxt)
	} else {
		controllers, err = client.FilterControllers(ctxt, c.req)
		if jujuparams.IsCodeNotImplemented(err) {
			return errors.New("JIMM does not support controller filtering, upgrade JIMM")
		}
	}
	if err != nil {
		return err
	}

	err = c.out.Write(ctxt, controllers)
	if err != nil {
		return err
	}
	return nil
}
