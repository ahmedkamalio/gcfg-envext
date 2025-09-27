package environment

// Current returns the currently active environment.
// This value is determined during the configuration loading process
// and reflects the final resolved environment after checking all sources.
//
// Example:
//
//	envManager := environment.NewManager()
//	cfg := gcfg.New().WithExtensions(envManager)
//	cfg.Load()
//
//	switch envManager.Current() {
//	case environment.Development:
//		setupDevelopmentLogging()
//	case environment.Production:
//		setupProductionMonitoring()
//	}
func (em *Manager) Current() Environment {
	return em.currentEnv
}

// Is checks if the current environment matches the specified environment.
// This is useful for conditional logic based on the environment.
//
// Example:
//
//	if envManager.Is(environment.Development) {
//		enableDebugMode()
//	}
//
//	if envManager.Is(environment.Production) {
//		enableMetrics()
//	}
func (em *Manager) Is(env Environment) bool {
	return em.currentEnv == env
}

// IsDevelopment returns true if the current environment is development.
// This is a convenience method equivalent to Is(Development).
//
// Example:
//
//	if envManager.IsDevelopment() {
//		loadDevelopmentConfig()
//		enableHotReload()
//	}
func (em *Manager) IsDevelopment() bool {
	return em.Is(Development)
}

// IsTesting returns true if the current environment is testing.
// This is a convenience method equivalent to Is(Testing).
//
// Example:
//
//	if envManager.IsTesting() {
//		setupTestDatabase()
//		disableExternalAPIs()
//	}
func (em *Manager) IsTesting() bool {
	return em.Is(Testing)
}

// IsStaging returns true if the current environment is staging.
// This is a convenience method equivalent to Is(Staging).
//
// Example:
//
//	if envManager.IsStaging() {
//		useStageAPIs()
//		enablePerformanceProfiling()
//	}
func (em *Manager) IsStaging() bool {
	return em.Is(Staging)
}

// IsProduction returns true if the current environment is production.
// This is a convenience method equivalent to Is(Production).
//
// Example:
//
//	if envManager.IsProduction() {
//		enableMetrics()
//		disableDebugEndpoints()
//		setupAlerts()
//	}
func (em *Manager) IsProduction() bool {
	return em.Is(Production)
}

// IsDevelopmentLike returns true if the current environment is development or testing.
// This is useful for enabling development features across both local development
// and testing environments.
//
// Example:
//
//	if envManager.IsDevelopmentLike() {
//		enableDebugLogging()
//		allowUnsafeOperations()
//		setupDevelopmentMiddleware()
//	}
func (em *Manager) IsDevelopmentLike() bool {
	return em.IsDevelopment() || em.IsTesting()
}

// IsProductionLike returns true if the current environment is production or staging.
// This is useful for enabling production-like features and security measures
// in both staging and production environments.
//
// Example:
//
//	if envManager.IsProductionLike() {
//		enforceSecurityPolicies()
//		enableRateLimiting()
//		useProductionDatabases()
//	}
func (em *Manager) IsProductionLike() bool {
	return em.IsProduction() || em.IsStaging()
}
