package environment

const (
	// ExtensionName is the identifier used for the environment manager extension
	// when integrating with the gcfg configuration system.
	ExtensionName = "EnvironmentManager"

	// DefaultConfigKey is the default key used to store and retrieve the environment
	// value in the configuration map. This can be customized using WithConfigKey option.
	//
	// Example: cfg.Get("GoEnv") will return the current environment string.
	DefaultConfigKey = "GoEnv"

	// DefaultEnvVarName is the default OS environment variable name that will be
	// checked for the application environment. This can be customized using
	// WithEnvVarName option.
	//
	// Example: export GO_ENV=production
	DefaultEnvVarName = "GO_ENV"

	// DefaultEnvironment is the fallback environment used when:
	//   - No environment variable is set
	//   - The environment variable contains an invalid value
	//   - Configuration providers don't specify a valid environment
	//
	// This ensures the application always has a valid environment to work with.
	DefaultEnvironment = Development
)
