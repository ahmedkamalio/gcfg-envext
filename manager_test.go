package environment

import (
	"testing"
)

func TestNewManager(t *testing.T) {
	t.Run("creates manager with default settings", func(t *testing.T) {
		manager := NewManager()

		if manager.envVarName != DefaultEnvVarName {
			t.Errorf("NewManager() envVarName = %v, want %v", manager.envVarName, DefaultEnvVarName)
		}

		if manager.defaultEnv != DefaultEnvironment {
			t.Errorf("NewManager() defaultEnv = %v, want %v", manager.defaultEnv, DefaultEnvironment)
		}

		if manager.configKey != DefaultConfigKey {
			t.Errorf("NewManager() configKey = %v, want %v", manager.configKey, DefaultConfigKey)
		}

		expectedEnvs := []Environment{Development, Testing, Staging, Production}
		if len(manager.allowedEnvs) != len(expectedEnvs) {
			t.Errorf("NewManager() allowedEnvs length = %v, want %v", len(manager.allowedEnvs), len(expectedEnvs))
		}

		for i, env := range expectedEnvs {
			if manager.allowedEnvs[i] != env {
				t.Errorf("NewManager() allowedEnvs[%d] = %v, want %v", i, manager.allowedEnvs[i], env)
			}
		}
	})

	t.Run("applies custom options", func(t *testing.T) {
		customEnvVar := "CUSTOM_ENV"
		customDefault := Production
		customConfigKey := "CustomEnv"
		customAllowedEnvs := []Environment{Development, Production}

		manager := NewManager(
			WithEnvVarName(customEnvVar),
			WithDefault(customDefault),
			WithConfigKey(customConfigKey),
			WithAllowedEnvs(customAllowedEnvs...),
		)

		if manager.envVarName != customEnvVar {
			t.Errorf("NewManager() with options envVarName = %v, want %v", manager.envVarName, customEnvVar)
		}

		if manager.defaultEnv != customDefault {
			t.Errorf("NewManager() with options defaultEnv = %v, want %v", manager.defaultEnv, customDefault)
		}

		if manager.configKey != customConfigKey {
			t.Errorf("NewManager() with options configKey = %v, want %v", manager.configKey, customConfigKey)
		}

		if len(manager.allowedEnvs) != len(customAllowedEnvs) {
			t.Errorf("NewManager() with options allowedEnvs length = %v, want %v", len(manager.allowedEnvs), len(customAllowedEnvs))
		}

		for i, env := range customAllowedEnvs {
			if manager.allowedEnvs[i] != env {
				t.Errorf("NewManager() with options allowedEnvs[%d] = %v, want %v", i, manager.allowedEnvs[i], env)
			}
		}
	})
}

func TestManager_Current(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   Environment
	}{
		{
			name:       "returns development environment",
			currentEnv: Development,
			expected:   Development,
		},
		{
			name:       "returns testing environment",
			currentEnv: Testing,
			expected:   Testing,
		},
		{
			name:       "returns staging environment",
			currentEnv: Staging,
			expected:   Staging,
		},
		{
			name:       "returns production environment",
			currentEnv: Production,
			expected:   Production,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.Current(); got != tt.expected {
				t.Errorf("Manager.Current() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_Is(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		checkEnv   Environment
		expected   bool
	}{
		{
			name:       "development matches development",
			currentEnv: Development,
			checkEnv:   Development,
			expected:   true,
		},
		{
			name:       "development does not match production",
			currentEnv: Development,
			checkEnv:   Production,
			expected:   false,
		},
		{
			name:       "production matches production",
			currentEnv: Production,
			checkEnv:   Production,
			expected:   true,
		},
		{
			name:       "production does not match testing",
			currentEnv: Production,
			checkEnv:   Testing,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.Is(tt.checkEnv); got != tt.expected {
				t.Errorf("Manager.Is(%v) = %v, want %v", tt.checkEnv, got, tt.expected)
			}
		})
	}
}

func TestManager_IsDevelopment(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   bool
	}{
		{
			name:       "development environment returns true",
			currentEnv: Development,
			expected:   true,
		},
		{
			name:       "testing environment returns false",
			currentEnv: Testing,
			expected:   false,
		},
		{
			name:       "staging environment returns false",
			currentEnv: Staging,
			expected:   false,
		},
		{
			name:       "production environment returns false",
			currentEnv: Production,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.IsDevelopment(); got != tt.expected {
				t.Errorf("Manager.IsDevelopment() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_IsTesting(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   bool
	}{
		{
			name:       "development environment returns false",
			currentEnv: Development,
			expected:   false,
		},
		{
			name:       "testing environment returns true",
			currentEnv: Testing,
			expected:   true,
		},
		{
			name:       "staging environment returns false",
			currentEnv: Staging,
			expected:   false,
		},
		{
			name:       "production environment returns false",
			currentEnv: Production,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.IsTesting(); got != tt.expected {
				t.Errorf("Manager.IsTesting() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_IsStaging(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   bool
	}{
		{
			name:       "development environment returns false",
			currentEnv: Development,
			expected:   false,
		},
		{
			name:       "testing environment returns false",
			currentEnv: Testing,
			expected:   false,
		},
		{
			name:       "staging environment returns true",
			currentEnv: Staging,
			expected:   true,
		},
		{
			name:       "production environment returns false",
			currentEnv: Production,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.IsStaging(); got != tt.expected {
				t.Errorf("Manager.IsStaging() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_IsProduction(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   bool
	}{
		{
			name:       "development environment returns false",
			currentEnv: Development,
			expected:   false,
		},
		{
			name:       "testing environment returns false",
			currentEnv: Testing,
			expected:   false,
		},
		{
			name:       "staging environment returns false",
			currentEnv: Staging,
			expected:   false,
		},
		{
			name:       "production environment returns true",
			currentEnv: Production,
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.IsProduction(); got != tt.expected {
				t.Errorf("Manager.IsProduction() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_IsDevelopmentLike(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   bool
	}{
		{
			name:       "development environment returns true",
			currentEnv: Development,
			expected:   true,
		},
		{
			name:       "testing environment returns true",
			currentEnv: Testing,
			expected:   true,
		},
		{
			name:       "staging environment returns false",
			currentEnv: Staging,
			expected:   false,
		},
		{
			name:       "production environment returns false",
			currentEnv: Production,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.IsDevelopmentLike(); got != tt.expected {
				t.Errorf("Manager.IsDevelopmentLike() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_IsProductionLike(t *testing.T) {
	tests := []struct {
		name       string
		currentEnv Environment
		expected   bool
	}{
		{
			name:       "development environment returns false",
			currentEnv: Development,
			expected:   false,
		},
		{
			name:       "testing environment returns false",
			currentEnv: Testing,
			expected:   false,
		},
		{
			name:       "staging environment returns true",
			currentEnv: Staging,
			expected:   true,
		},
		{
			name:       "production environment returns true",
			currentEnv: Production,
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.currentEnv = tt.currentEnv

			if got := manager.IsProductionLike(); got != tt.expected {
				t.Errorf("Manager.IsProductionLike() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestManager_isValidEnv(t *testing.T) {
	tests := []struct {
		name        string
		allowedEnvs []Environment
		testEnv     string
		expected    bool
	}{
		{
			name:        "valid development environment",
			allowedEnvs: []Environment{Development, Testing, Staging, Production},
			testEnv:     "development",
			expected:    true,
		},
		{
			name:        "valid production environment",
			allowedEnvs: []Environment{Development, Testing, Staging, Production},
			testEnv:     "production",
			expected:    true,
		},
		{
			name:        "invalid environment",
			allowedEnvs: []Environment{Development, Testing, Staging, Production},
			testEnv:     "invalid",
			expected:    false,
		},
		{
			name:        "empty environment",
			allowedEnvs: []Environment{Development, Testing, Staging, Production},
			testEnv:     "",
			expected:    false,
		},
		{
			name:        "case sensitive check",
			allowedEnvs: []Environment{Development, Testing, Staging, Production},
			testEnv:     "Development",
			expected:    false,
		},
		{
			name:        "restricted allowed environments - valid",
			allowedEnvs: []Environment{Development, Production},
			testEnv:     "development",
			expected:    true,
		},
		{
			name:        "restricted allowed environments - invalid",
			allowedEnvs: []Environment{Development, Production},
			testEnv:     "testing",
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			manager.allowedEnvs = tt.allowedEnvs

			if got := manager.isValidEnv(tt.testEnv); got != tt.expected {
				t.Errorf("Manager.isValidEnv(%v) = %v, want %v", tt.testEnv, got, tt.expected)
			}
		})
	}
}
