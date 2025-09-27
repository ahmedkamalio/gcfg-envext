// Package environment provides an extension for the gcfg configuration library
// that manages application environments (development, testing, staging, production).
//
// This package offers automatic environment detection from OS environment variables
// and configuration providers, with robust validation and fallback mechanisms.
// It integrates seamlessly with the gcfg configuration system through the Extension interface.
//
// # Basic Usage
//
//	import (
//		"github.com/ahmedkamalio/gcfg"
//		"github.com/ahmedkamalio/gcfg-envext"
//	)
//
//	// Create environment manager with default settings
//	envManager := environment.NewManager()
//
//	// Create gcfg config with the environment extension
//	cfg := gcfg.New().WithExtensions(envManager)
//
//	// Load configuration
//	if err := cfg.Load(); err != nil {
//		log.Fatal(err)
//	}
//
//	// Check current environment
//	if envManager.IsProduction() {
//		// Production-specific logic
//	}
//
// # Custom Configuration
//
//	// Customize environment variable name and allowed environments
//	envManager := environment.NewManager(
//		environment.WithEnvVarName("MY_APP_ENV"),
//		environment.WithAllowedEnvs(environment.Development, environment.Production),
//		environment.WithDefault(environment.Development),
//	)
//
// # GoEnv Detection Priority
//
// The environment is determined in the following order:
//  1. Value from configuration providers (JSON, .env files, etc.)
//  2. OS environment variable (default: GO_ENV)
//  3. Default environment (default: development)
//
// Invalid environments are automatically replaced with the default environment.
//
// # Integration with User Configuration
//
//	type AppConfig struct {
//		environment.WithEnvironment // Embeds environment access
//		Database DatabaseConfig
//		Server   ServerConfig
//	}
//
//	var config AppConfig
//	if err := cfg.Bind(&config); err != nil {
//		log.Fatal(err)
//	}
//
//	// Access environment through embedded struct
//	if config.GoEnv == environment.Production {
//		// Production configuration
//	}
package environment
