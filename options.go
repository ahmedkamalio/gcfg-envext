package environment

// EnvOption is a functional option type for configuring the Manager.
// Use these options with NewManager to customize the environment manager's behavior.
type EnvOption func(*Manager)

// WithEnvVarName sets the OS environment variable name to check for the environment value.
// This overrides the default "GO_ENV" variable name.
//
// Example:
//
//	// Use "APP_ENV" instead of "GO_ENV"
//	envManager := environment.NewManager(
//		environment.WithEnvVarName("APP_ENV"),
//	)
//
//	// Now the manager will check: export APP_ENV=production
func WithEnvVarName(name string) EnvOption {
	return func(em *Manager) {
		em.envVarName = name
	}
}

// WithAllowedEnvs restricts the valid environments to the specified list.
// Any environment value not in this list will be considered invalid and
// replaced with the default environment.
//
// This is useful for applications that only operate in specific environments
// or want to prevent typos in environment names.
//
// Example:
//
//	// Only allow development and production
//	envManager := environment.NewManager(
//		environment.WithAllowedEnvs(
//			environment.Development,
//			environment.Production,
//		),
//	)
//
// Note: The default environment must be included in the allowed environments list.
func WithAllowedEnvs(envs ...Environment) EnvOption {
	return func(em *Manager) {
		em.allowedEnvs = envs
	}
}

// WithDefault sets the fallback environment used when no valid environment
// is found from OS variables or configuration providers.
//
// Example:
//
//	// Default to production instead of development
//	envManager := environment.NewManager(
//		environment.WithDefault(environment.Production),
//	)
//
// Important: The default environment must be included in the allowed environments list.
func WithDefault(env Environment) EnvOption {
	return func(em *Manager) {
		em.defaultEnv = env
	}
}

// WithConfigKey sets the key used to store and retrieve the environment value
// in the configuration map. This overrides the default "GoEnv" key.
//
// Example:
//
//	// Use "GoEnv" as the config key
//	envManager := environment.NewManager(
//		environment.WithConfigKey("GoEnv"),
//	)
//
//	// Later access with: cfg.Get("GoEnv")
func WithConfigKey(key string) EnvOption {
	return func(em *Manager) {
		em.configKey = key
	}
}
