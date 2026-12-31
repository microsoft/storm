package suite

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/microsoft/storm/internal/devops"
	"github.com/sirupsen/logrus"
)

func TestReportExitStatusPreservesLiteralFormattingCharacters(t *testing.T) {
	var output bytes.Buffer
	restore := devops.SetStdout(&output)
	defer restore()
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	exitCode := 0
	logger.ExitFunc = func(code int) { exitCode = code }
	suite := StormSuite{name: "progress-50%", azureDevops: true, Log: logger}
	suite.reportExitStatus(errors.New("literal %s and %!; next\r\nline"))
	want := "##vso[task.logissue type=error]Suite 'progress-50%AZP25' run failed: literal %AZP25s and %AZP25!; next%0D%0Aline\n"
	if output.String() != want {
		t.Fatalf("got %q, want %q", output.String(), want)
	}
	if exitCode != 1 {
		t.Fatalf("failed suite exit code = %d, want 1", exitCode)
	}
}
