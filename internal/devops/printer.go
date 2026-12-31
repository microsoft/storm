package devops

import (
	"fmt"
)

func LogError(msg string, a ...any) {
	logIssue("error", msg, a)
}

func LogWarning(msg string, a ...any) {
	logIssue("warning", msg, a)
}

func logIssue(kind, msg string, args []any) {
	// With no arguments, the message is already data rather than a format string.
	if len(args) != 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	fmt.Fprintf(realStdOut, "##vso[task.logissue type=%s]%s\n", kind, escapeData(msg))
}
