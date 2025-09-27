package environment

// WithEnvironment provides a convenient way to embed environment access directly
// into user configuration structs. When this struct is embedded, the configuration
// will automatically include the current environment value after binding.
//
// The GoEnv field will be populated with the resolved environment value
// during the gcfg binding process, allowing direct access to the environment
// from within the configuration struct.
//
// The embedded GoEnv field provides convenient methods for checking the
// environment without needing to access the manager instance:
//
//	type AppConfig struct {
//		environment.WithEnvironment // Embed environment access
//
//		Database DatabaseConfig
//		Server ServerConfig
//	}
//
//	// Setup and load configuration
//	envManager := environment.NewManager()
//	cfg := gcfg.New().WithExtensions(envManager)
//	cfg.Load()
//
//	var config AppConfig
//	cfg.Bind(&config)
//
//	// Use convenience methods directly on the embedded GoEnv
//	if config.GoEnv.IsDevelopment() {
//		config.Server.Debug = true
//	}
//
//	if config.GoEnv.IsProductionLike() {
//		setupProductionDatabase(&config.Database)
//		enforceSecurityPolicies()
//	}
//
// Available convenience methods:
//   - IsDevelopment() - true if environment is development
//   - IsTesting() - true if environment is testing
//   - IsStaging() - true if environment is staging
//   - IsProduction() - true if environment is production
//   - IsDevelopmentLike() - true if development or testing
//   - IsProductionLike() - true if production or staging
//
// The GoEnv field is automatically populated based on the same resolution
// rules as the Manager, ensuring consistency between the manager's Current()
// method and the embedded environment value.
type WithEnvironment struct {
	GoEnv Environment
}
