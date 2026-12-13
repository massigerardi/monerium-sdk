package integration

import "testing"

func TestAuthContext(t *testing.T) {
	env := requireEnv(t, envClientID, envClientSecret)
	client := newSandboxClient(t, env)
	authContext, err := client.AuthContext(t.Context())
	if err != nil {
		t.Fatalf("AuthContext: %v", err)
	}
	if authContext.UserID == "" {
		t.Fatal("AuthContext UserID is empty")
	}
}
