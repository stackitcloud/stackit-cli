package types

import (
	"io/fs"

	authorization "github.com/stackitcloud/stackit-sdk-go/services/authorization/v2api"
	resourcemanager "github.com/stackitcloud/stackit-sdk-go/services/resourcemanager/v0api"
	"golang.org/x/sync/errgroup"

	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

type CmdParams struct {
	Printer    *print.Printer
	CliVersion string
	Date       string
	Fs         fs.FS
	Args       []string

	Clients *ClientCollection
}

func InitClientCollection(clientFactory ClientFactory) (*ClientCollection, error) {
	var g errgroup.Group

	cc := &ClientCollection{}

	// initialize clients in parallel
	g.Go(func() (err error) {
		cc.ResourcemanagerV0Client, err = clientFactory.NewResourceManagerV0Client()
		return err
	})
	g.Go(func() (err error) {
		cc.AuthorizationV2Client, err = clientFactory.NewAuthorizationV2Client()
		return err
	})

	// wait for initialization of all clients, handle errors
	if err := g.Wait(); err != nil {
		return nil, err
	}

	return cc, nil
}

type ClientCollection struct {
	ResourcemanagerV0Client resourcemanager.DefaultAPI
	AuthorizationV2Client   authorization.DefaultAPI
}

type ClientFactory interface {
	// methods are having the API versions in them here so we can still mix & match API versions just as we need

	NewResourceManagerV0Client() (resourcemanager.DefaultAPI, error)
	NewAuthorizationV2Client() (authorization.DefaultAPI, error)
}
