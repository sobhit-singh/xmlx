package extensions

import "fmt"

// Extension errors
var (
	ErrNilCommand          = fmt.Errorf("command cannot be nil")
	ErrCommandNotFound     = fmt.Errorf("command not found")
	ErrNilPlugin           = fmt.Errorf("plugin cannot be nil")
	ErrPluginNotFound      = fmt.Errorf("plugin not found")
	ErrPluginAlreadyLoaded = fmt.Errorf("plugin already loaded")
)
