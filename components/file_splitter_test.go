package components

import (
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scipipe/scipipe"
)

func TestFileSplitterFailsOnFinalizationError(t *testing.T) {
	const childEnv = "SCIPIPE_TEST_FILE_SPLITTER"
	if os.Getenv(childEnv) == "1" {
		wf := scipipe.NewWorkflow("split-finalization", 1)
		source := NewFileSource(wf, "source", "input.txt")
		splitter := NewFileSplitter(wf, "split", 2)
		splitter.InFile().From(source.Out())
		wf.Run()
		return
	}

	testBinary, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		input string
	}{
		{"full split", "one\ntwo\nthree\n"},
		{"last split", "one\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := ioutil.WriteFile(filepath.Join(dir, "input.txt"), []byte(tc.input), 0644); err != nil {
				t.Fatal(err)
			}
			taskDir := filepath.Join(dir, "_scipipe_tmp_split.input.txt")
			if err := os.Mkdir(taskDir, 0755); err != nil {
				t.Fatal(err)
			}
			// A directory at the destination prevents the remaining file from being moved.
			if err := ioutil.WriteFile(filepath.Join(taskDir, "remaining"), nil, 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(dir, "remaining"), 0755); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command(testBinary, "-test.run=^TestFileSplitterFailsOnFinalizationError$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), childEnv+"=1")
			output, err := cmd.CombinedOutput()
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != 1 {
				t.Fatalf("workflow exited with %v, want exit status 1\n%s", err, output)
			}
			if !strings.Contains(string(output), "[Process:split] Could not rename remaining file") {
				t.Fatalf("workflow did not report the splitter finalization error:\n%s", output)
			}
		})
	}
}
