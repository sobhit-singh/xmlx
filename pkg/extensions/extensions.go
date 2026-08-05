package extensions

import "github.com/spf13/cobra"

// CommandRegistry defines the interface for registering commands
type CommandRegistry interface {
	// Register adds a command to the registry
	Register(cmd *cobra.Command) error

	// Get retrieves a registered command
	Get(name string) (*cobra.Command, error)

	// List returns all registered commands
	List() []*cobra.Command
}

// Plugin defines the interface for plugins
type Plugin interface {
	// Name returns the plugin name
	Name() string

	// Version returns the plugin version
	Version() string

	// Description returns a short description
	Description() string

	// Register registers the plugin's commands
	Register(registry CommandRegistry) error
}

// DefaultCommandRegistry is a simple implementation of CommandRegistry
type DefaultCommandRegistry struct {
	commands map[string]*cobra.Command
}

// NewDefaultCommandRegistry creates a new command registry
func NewDefaultCommandRegistry() *DefaultCommandRegistry {
	return &DefaultCommandRegistry{
		commands: make(map[string]*cobra.Command),
	}
}

// Register adds a command to the registry
func (r *DefaultCommandRegistry) Register(cmd *cobra.Command) error {
	if cmd == nil {
		return ErrNilCommand
	}
	r.commands[cmd.Name()] = cmd
	return nil
}

// Get retrieves a registered command
func (r *DefaultCommandRegistry) Get(name string) (*cobra.Command, error) {
	cmd, ok := r.commands[name]
	if !ok {
		return nil, ErrCommandNotFound
	}
	return cmd, nil
}

// List returns all registered commands
func (r *DefaultCommandRegistry) List() []*cobra.Command {
	cmds := make([]*cobra.Command, 0, len(r.commands))
	for _, cmd := range r.commands {
		cmds = append(cmds, cmd)
	}
	return cmds
}

// PluginManager manages plugin lifecycle
type PluginManager struct {
	registry *DefaultCommandRegistry
	plugins  map[string]Plugin
}

// NewPluginManager creates a new plugin manager
func NewPluginManager() *PluginManager {
	return &PluginManager{
		registry: NewDefaultCommandRegistry(),
		plugins:  make(map[string]Plugin),
	}
}

// LoadPlugin loads and registers a plugin
func (pm *PluginManager) LoadPlugin(plugin Plugin) error {
	if plugin == nil {
		return ErrNilPlugin
	}

	name := plugin.Name()
	if _, exists := pm.plugins[name]; exists {
		return ErrPluginAlreadyLoaded
	}

	// Register plugin's commands
	if err := plugin.Register(pm.registry); err != nil {
		return err
	}

	pm.plugins[name] = plugin
	return nil
}

// GetPlugin retrieves a loaded plugin
func (pm *PluginManager) GetPlugin(name string) (Plugin, error) {
	plugin, ok := pm.plugins[name]
	if !ok {
		return nil, ErrPluginNotFound
	}
	return plugin, nil
}

// ListPlugins returns all loaded plugins
func (pm *PluginManager) ListPlugins() []Plugin {
	plugins := make([]Plugin, 0, len(pm.plugins))
	for _, plugin := range pm.plugins {
		plugins = append(plugins, plugin)
	}
	return plugins
}

// GetCommands returns all registered commands
func (pm *PluginManager) GetCommands() []*cobra.Command {
	return pm.registry.List()
}
