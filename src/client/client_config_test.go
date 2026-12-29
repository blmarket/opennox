package client

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClientSaveConfig(t *testing.T) {
	var nilCli *Client
	nilCli.SaveConfig("nox.cfg")

	c := &Client{}
	c.SaveConfig("nox.cfg")

	var got []string
	c.SetSaveConfig(func(name string) {
		got = append(got, name)
	})
	c.SaveConfig("nox.cfg")
	require.Equal(t, []string{"nox.cfg"}, got)
}
