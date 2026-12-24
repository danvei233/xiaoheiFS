package http

// NewInstallBootstrapServer starts HTTP routes required for first-time install
// without requiring a configured database connection.
func NewInstallBootstrapServer(jwtSecret string, onInstalled ...func()) *Server {
	handler := NewHandler(HandlerDeps{JWTSecret: jwtSecret})
	if len(onInstalled) > 0 {
		handler.installed = onInstalled[0]
	}
	middleware := NewMiddleware(jwtSecret, nil, nil, nil, nil, nil)
	return NewServer(handler, middleware)
}
