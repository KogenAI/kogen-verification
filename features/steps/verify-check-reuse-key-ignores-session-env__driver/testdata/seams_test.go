package verify

// The fixture supplies no installed tools. identity.go still resolves and records
// tools and lockfiles, using the session's synthetic PATH and scratch directory.
type Tools struct{}

func (Tools) env() map[string]string { return nil }

type Logger interface{ Log(event map[string]any) }
