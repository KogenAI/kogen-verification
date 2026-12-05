package sys

// Session is the slice of the loop's session interface consumed by identity.go.
// The acceptance fixture supplies data only; it does not run loop commands.
type Session struct {
	Env []string
}

func NewWith(env []string, _ string) *Session { return &Session{Env: env} }
