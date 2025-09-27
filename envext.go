package environment

// Manager manages the application environment state and provides integration
// with the gcfg configuration system through the Extension interface.
//
// The Manager handles environment detection from multiple sources with the
// following priority order:
//  1. Configuration providers (JSON, .env files, etc.)
//  2. OS environment variable
//  3. Default environment
//
// Invalid environments are automatically replaced with the default environment
// to ensure the application always has a valid environment state.
type Manager struct {
	currentEnv  Environment   // The currently active environment
	allowedEnvs []Environment // List of valid environments
	envVarName  string        // OS environment variable name to check
	defaultEnv  Environment   // Fallback environment for invalid values
	configKey   string        // Configuration key for storing the environment
}

// NewManager creates a new environment manager with the specified options.
// If no options are provided, it uses sensible defaults:
//   - Environment variable: GO_ENV
//   - Default environment: development
//   - Allowed environments: development, testing, staging, production
//   - Configuration key: GoEnv
//
// Example:
//
//	// Create with defaults
//	envManager := environment.NewManager()
//
//	// Create with custom configuration
//	envManager := environment.NewManager(
//		environment.WithEnvVarName("APP_ENV"),
//		environment.WithDefault(environment.Production),
//		environment.WithAllowedEnvs(environment.Development, environment.Production),
//	)
//
// The manager must be registered as an extension with gcfg:
//
//	cfg := gcfg.New().WithExtensions(envManager)
func NewManager(opts ...EnvOption) *Manager {
	em := &Manager{
		envVarName: DefaultEnvVarName,
		defaultEnv: DefaultEnvironment,
		allowedEnvs: []Environment{
			Development,
			Testing,
			Staging,
			Production,
		},
		configKey: DefaultConfigKey,
	}

	for _, opt := range opts {
		opt(em)
	}

	return em
}
