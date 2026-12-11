package main

import (
	"testing"

	helpers "github.com/home-operations/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("quay.io/nklmilojevic/spotify-mcp:rolling")
	helpers.RequireCommandSucceeds(t, image, nil, "python", "-c", "import spotify_mcp.fastmcp_server")
}
