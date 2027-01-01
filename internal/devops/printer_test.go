package devops

import (
	"bytes"
	"strings"
	"testing"
)

func TestLogIssuesEscapeMessageData(t *testing.T) {
	for _, kind := range []string{"error", "warning"} {
		for _, message := range []string{
			"ordinary text",
			"progress 50%; literal %s and %!; encoded %0A and %AZP25",
			"first\r\nsecond\nthird\rfourth",
		} {
			t.Run(kind+"/"+message, func(t *testing.T) {
				emit := LogError
				if kind == "warning" {
					emit = LogWarning
				}
				output := captureOutput(func() { emit(message) })
				data := strings.NewReplacer("%", "%AZP25", "\r", "%0D", "\n", "%0A").Replace(message)
				want := "##vso[task.logissue type=" + kind + "]" + data + "\n"
				if output != want {
					t.Fatalf("got %q, want %q", output, want)
				}
				if strings.Count(output, "\n") != 1 {
					t.Fatalf("issue must be one output record: %q", output)
				}
			})
		}
	}
}

func TestLogIssuesEscapeAfterFormatting(t *testing.T) {
	output := captureOutput(func() {
		LogError("progress %d%%: %s", 50, "first\r\nsecond;]")
		LogWarning("note: %s", "literal %s")
	})
	want := "##vso[task.logissue type=error]progress 50%AZP25: first%0D%0Asecond;]\n" +
		"##vso[task.logissue type=warning]note: literal %AZP25s\n"
	if output != want {
		t.Fatalf("got %q, want %q", output, want)
	}
}

func TestLogError(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogError("something went wrong")

	expected := "##vso[task.logissue type=error]something went wrong\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogError_WithFormatting(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogError("error code: %d, message: %s", 404, "not found")

	expected := "##vso[task.logissue type=error]error code: 404, message: not found\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogError_MultipleArgs(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogError("failed to process %s at line %d in file %s", "token", 42, "main.go")

	expected := "##vso[task.logissue type=error]failed to process token at line 42 in file main.go\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogWarning(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogWarning("this is a warning")

	expected := "##vso[task.logissue type=warning]this is a warning\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogWarning_WithFormatting(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogWarning("deprecated function %s, use %s instead", "OldFunc()", "NewFunc()")

	expected := "##vso[task.logissue type=warning]deprecated function OldFunc(), use NewFunc() instead\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogWarning_MultipleArgs(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogWarning("memory usage at %d%% for process %s (PID: %d)", 85, "myapp", 1234)

	expected := "##vso[task.logissue type=warning]memory usage at 85%AZP25 for process myapp (PID: 1234)\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogError_EmptyMessage(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogError("")

	expected := "##vso[task.logissue type=error]\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}

func TestLogWarning_EmptyMessage(t *testing.T) {
	// Save the original realStdOut
	original := realStdOut
	var buf bytes.Buffer
	realStdOut = &buf
	defer func() {
		realStdOut = original
	}()

	LogWarning("")

	expected := "##vso[task.logissue type=warning]\n"
	if buf.String() != expected {
		t.Errorf("expected output '%s', got '%s'", expected, buf.String())
	}
}
