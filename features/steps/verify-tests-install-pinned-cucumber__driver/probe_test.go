package driver

import (
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/KogenAI/kogen-verification/prereq"
)

func TestAskCucumber(t *testing.T) {
	if os.Getenv("NPM_FIXTURE_RECORD") == "" {
		t.Skip("only used in the acceptance fixture")
	}
	fmt.Println("READY")
	// The parent releases all ready callers by closing their stdin pipes.
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("CUCUMBER=%s\n", prereq.Cucumber(t))
}

func TestDiagnosticControl(t *testing.T) {
	message := os.Getenv("CUCUMBER_FIXTURE_DIAGNOSTIC")
	if message == "" {
		t.Skip("only used by the observer controls")
	}
	t.Fatal(message)
}
