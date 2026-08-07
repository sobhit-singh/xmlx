package extensions

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandRegistry_Register(t *testing.T) {
	registry := NewDefaultCommandRegistry()

	cmd := &cobra.Command{
		Use: "test",
		Run: func(_ *cobra.Command, _ []string) {},
	}

	err := registry.Register(cmd)
	require.NoError(t, err)

	retrieved, err := registry.Get("test")
	require.NoError(t, err)
	assert.Equal(t, cmd, retrieved)
}

func TestCommandRegistry_RegisterNil(t *testing.T) {
	registry := NewDefaultCommandRegistry()

	err := registry.Register(nil)
	assert.Equal(t, ErrNilCommand, err)
}

func TestCommandRegistry_GetNotFound(t *testing.T) {
	registry := NewDefaultCommandRegistry()

	_, err := registry.Get("nonexistent")
	assert.Equal(t, ErrCommandNotFound, err)
}

func TestCommandRegistry_List(t *testing.T) {
	registry := NewDefaultCommandRegistry()

	cmd1 := &cobra.Command{Use: "cmd1"}
	cmd2 := &cobra.Command{Use: "cmd2"}

	require.NoError(t, registry.Register(cmd1))
	require.NoError(t, registry.Register(cmd2))

	cmds := registry.List()
	assert.Len(t, cmds, 2)
}

type mockPlugin struct {
	name string
}

func (p *mockPlugin) Name() string {
	return p.name
}

func (p *mockPlugin) Version() string {
	return "1.0.0"
}

func (p *mockPlugin) Description() string {
	return "Mock plugin for testing"
}

func (p *mockPlugin) Register(registry CommandRegistry) error {
	cmd := &cobra.Command{
		Use: p.name,
		Run: func(_ *cobra.Command, _ []string) {},
	}
	return registry.Register(cmd)
}

func TestPluginManager_LoadPlugin(t *testing.T) {
	pm := NewPluginManager()
	plugin := &mockPlugin{name: "test"}

	err := pm.LoadPlugin(plugin)
	require.NoError(t, err)

	retrieved, err := pm.GetPlugin("test")
	require.NoError(t, err)
	assert.Equal(t, plugin, retrieved)
}

func TestPluginManager_LoadPluginNil(t *testing.T) {
	pm := NewPluginManager()

	err := pm.LoadPlugin(nil)
	assert.Equal(t, ErrNilPlugin, err)
}

func TestPluginManager_ListPlugins(t *testing.T) {
	pm := NewPluginManager()

	plugin1 := &mockPlugin{name: "plugin1"}
	plugin2 := &mockPlugin{name: "plugin2"}

	require.NoError(t, pm.LoadPlugin(plugin1))
	require.NoError(t, pm.LoadPlugin(plugin2))

	plugins := pm.ListPlugins()
	assert.Len(t, plugins, 2)
}
