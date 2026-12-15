package splitwise

// AuthProvider knows how to provide authentication for calling the service APIs
type AuthProvider interface {
	// Auth Provides the auth token header used in calling the APIs
	Auth() (string, error)
}

// NewAPIKeyAuth returns a new AuthProvider that is working with API key
func NewAPIKeyAuth(apiKey string) AuthProvider {
	return &apiKeyAuthProvider{apiKey: apiKey}
}

type apiKeyAuthProvider struct {
	apiKey string
}

// Auth Provides the auth token header used in calling the APIs
func (a apiKeyAuthProvider) Auth() (string, error) {
	return a.apiKey, nil
}

// AuthFunc is an adapter to use a function as an AuthProvider. It is called for each request, so it can be used for tokens
// that expire, like the OAuth 2 ones.
type AuthFunc func() (string, error)

// Auth Provides the auth token header used in calling the APIs
func (f AuthFunc) Auth() (string, error) {
	return f()
}
