package environment

import (
	"context"
	"testing"

	"github.com/ahmedkamalio/gcfg"
)

func TestManager_Name(t *testing.T) {
	manager := NewManager()

	if got := manager.Name(); got != ExtensionName {
		t.Errorf("Manager.Name() = %v, want %v", got, ExtensionName)
	}
}

func TestManager_PreLoad(t *testing.T) {
	tests := []struct {
		name           string
		envVarName     string
		envVarValue    string
		defaultEnv     Environment
		allowedEnvs    []Environment
		expectedEnv    Environment
		expectedCfgKey string
	}{
		{
			name:           "valid environment variable",
			envVarName:     "TEST_ENV",
			envVarValue:    "production",
			defaultEnv:     Development,
			allowedEnvs:    []Environment{Development, Testing, Staging, Production},
			expectedEnv:    Production,
			expectedCfgKey: "production",
		},
		{
			name:           "invalid environment variable falls back to default",
			envVarName:     "TEST_ENV",
			envVarValue:    "invalid",
			defaultEnv:     Development,
			allowedEnvs:    []Environment{Development, Testing, Staging, Production},
			expectedEnv:    Development,
			expectedCfgKey: "development",
		},
		{
			name:           "empty environment variable falls back to default",
			envVarName:     "TEST_ENV",
			envVarValue:    "",
			defaultEnv:     Production,
			allowedEnvs:    []Environment{Development, Testing, Staging, Production},
			expectedEnv:    Production,
			expectedCfgKey: "production",
		},
		{
			name:           "environment variable not in allowed list falls back to default",
			envVarName:     "TEST_ENV",
			envVarValue:    "testing",
			defaultEnv:     Development,
			allowedEnvs:    []Environment{Development, Production},
			expectedEnv:    Development,
			expectedCfgKey: "development",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up environment variable
			if tt.envVarValue != "" {
				t.Setenv(tt.envVarName, tt.envVarValue)
			}

			// Create manager with custom settings
			manager := NewManager(
				WithEnvVarName(tt.envVarName),
				WithDefault(tt.defaultEnv),
				WithAllowedEnvs(tt.allowedEnvs...),
			)

			// Create config
			cfg := gcfg.New()

			// Call PreLoad
			err := manager.PreLoad(context.Background(), cfg)

			// Verify no error
			if err != nil {
				t.Errorf("Manager.PreLoad() error = %v, want nil", err)
			}

			// Verify current environment was set correctly
			if manager.currentEnv != tt.expectedEnv {
				t.Errorf("Manager.PreLoad() currentEnv = %v, want %v", manager.currentEnv, tt.expectedEnv)
			}

			// Verify config default was set
			configValue := cfg.Get(manager.configKey)
			if configValue != tt.expectedCfgKey {
				t.Errorf("Manager.PreLoad() config value = %v, want %v", configValue, tt.expectedCfgKey)
			}
		})
	}
}

func TestManager_PostLoad(t *testing.T) {
	tests := []struct {
		name             string
		configKey        string
		configValue      any
		defaultEnv       Environment
		allowedEnvs      []Environment
		expectedEnv      Environment
		expectedCfgValue string
	}{
		{
			name:             "valid config value",
			configKey:        "GoEnv",
			configValue:      "production",
			defaultEnv:       Development,
			allowedEnvs:      []Environment{Development, Testing, Staging, Production},
			expectedEnv:      Production,
			expectedCfgValue: "production",
		},
		{
			name:             "invalid config value falls back to default",
			configKey:        "GoEnv",
			configValue:      "invalid",
			defaultEnv:       Development,
			allowedEnvs:      []Environment{Development, Testing, Staging, Production},
			expectedEnv:      Development,
			expectedCfgValue: "development",
		},
		{
			name:             "non-string config value falls back to default",
			configKey:        "GoEnv",
			configValue:      123,
			defaultEnv:       Production,
			allowedEnvs:      []Environment{Development, Testing, Staging, Production},
			expectedEnv:      Production,
			expectedCfgValue: "production",
		},
		{
			name:             "config value not in allowed list falls back to default",
			configKey:        "GoEnv",
			configValue:      "staging",
			defaultEnv:       Development,
			allowedEnvs:      []Environment{Development, Production},
			expectedEnv:      Development,
			expectedCfgValue: "development",
		},
		{
			name:             "config value overrides current environment",
			configKey:        "GoEnv",
			configValue:      "production",
			defaultEnv:       Development,
			allowedEnvs:      []Environment{Development, Testing, Staging, Production},
			expectedEnv:      Production,
			expectedCfgValue: "production",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create manager with custom settings
			manager := NewManager(
				WithConfigKey(tt.configKey),
				WithDefault(tt.defaultEnv),
				WithAllowedEnvs(tt.allowedEnvs...),
			)

			// Set initial current environment to something different
			manager.currentEnv = Development

			// Create config and set value
			cfg := gcfg.New()
			cfg.Set(tt.configKey, tt.configValue)

			// Call PostLoad
			err := manager.PostLoad(context.Background(), cfg)

			// Verify no error
			if err != nil {
				t.Errorf("Manager.PostLoad() error = %v, want nil", err)
			}

			// Verify current environment was updated
			if manager.currentEnv != tt.expectedEnv {
				t.Errorf("Manager.PostLoad() currentEnv = %v, want %v", manager.currentEnv, tt.expectedEnv)
			}

			// Verify config value was corrected if needed
			configValue := cfg.Get(tt.configKey)
			if configValue != tt.expectedCfgValue {
				t.Errorf("Manager.PostLoad() config value = %v, want %v", configValue, tt.expectedCfgValue)
			}
		})
	}
}

func TestManager_PostLoad_NoEnvironmentChange(t *testing.T) {
	// Test that PostLoad doesn't change environment unnecessarily
	manager := NewManager()
	manager.currentEnv = Production

	cfg := gcfg.New()
	cfg.Set(manager.configKey, "production")

	err := manager.PostLoad(context.Background(), cfg)

	if err != nil {
		t.Errorf("Manager.PostLoad() error = %v, want nil", err)
	}

	if manager.currentEnv != Production {
		t.Errorf("Manager.PostLoad() currentEnv = %v, want %v", manager.currentEnv, Production)
	}
}

func TestManager_IntegrationWithGcfg(t *testing.T) {
	// Integration test with actual gcfg usage
	t.Run("complete integration test", func(t *testing.T) {
		// Set up environment variable
		t.Setenv("INTEGRATION_TEST_ENV", "production")

		// Create manager
		manager := NewManager(
			WithEnvVarName("INTEGRATION_TEST_ENV"),
			WithConfigKey("GoEnv"),
		)

		// Create config with manager extension
		cfg := gcfg.New().WithExtensions(manager)

		// Load configuration
		err := cfg.Load()
		if err != nil {
			t.Errorf("Config.Load() error = %v, want nil", err)
		}

		// Verify manager has correct environment
		if !manager.IsProduction() {
			t.Errorf("Manager should be in production environment")
		}

		// Verify config has correct value
		configValue := cfg.Get("GoEnv")
		if configValue != "production" {
			t.Errorf("Config environment value = %v, want production", configValue)
		}
	})

	t.Run("config override test", func(t *testing.T) {
		// Set up environment variable
		t.Setenv("INTEGRATION_TEST_ENV", "development")

		// Create manager
		manager := NewManager(
			WithEnvVarName("INTEGRATION_TEST_ENV"),
			WithConfigKey("IntegrationTestEnv"))

		// Create config with manager extension
		cfg := gcfg.New().WithExtensions(manager)

		// Set a config default that should NOT override the env var
		cfg.SetDefault("IntegrationTestEnv", "production")

		// Load configuration
		err := cfg.Load()
		if err != nil {
			t.Errorf("Config.Load() error = %v, want nil", err)
		}

		// The environment from env var should be used initially (PreLoad)
		// But since we set a default in config, it should remain as development
		// because SetDefault doesn't override existing values
		if !manager.IsDevelopment() {
			t.Errorf("Manager should be in development environment, got %v", manager.Current())
		}
	})
}

func TestManager_ExtensionInterface(t *testing.T) {
	// Verify that Manager implements gcfg.Extension interface
	var _ gcfg.Extension = (*Manager)(nil)

	manager := NewManager()

	// Test Name method
	name := manager.Name()
	if name != ExtensionName {
		t.Errorf("Extension name = %v, want %v", name, ExtensionName)
	}

	// Test that PreLoad and PostLoad methods exist and can be called
	cfg := gcfg.New()
	ctx := context.Background()

	err := manager.PreLoad(ctx, cfg)
	if err != nil {
		t.Errorf("PreLoad() error = %v, want nil", err)
	}

	err = manager.PostLoad(ctx, cfg)
	if err != nil {
		t.Errorf("PostLoad() error = %v, want nil", err)
	}
}
