package handlers

import (
	"os/exec"
	"testing"
)

func TestGuaranteeListIsUpToDate(t *testing.T) {
	out, err := exec.Command("python3", "../../../.claude/scripts/guarantees.py", "list", "--check").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
