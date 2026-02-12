package lsp

import (
	"strings"
)

type PublishDiagnosticsNotifications struct {
	Notification

	Params PublishDiagnosticsParams `json:"params"`
}

type PublishDiagnosticsParams struct {
	URI string `json:"uri"`

	Diagnostics []Diagnostic `json:"diagnostics"`
}

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

func ContainsDonkeys(content string) []Diagnostic {
	diagnostics := []Diagnostic{}
	lines := strings.Split(string(content), "\n")
	for lineNum, line := range lines {
		if idx := strings.Index(strings.ToLower(line), "donkey"); idx != -1 {
			diagnostics = append(diagnostics, Diagnostic{
				Range: Range{
					Start: Position{Line: lineNum, Character: idx},
					End:   Position{Line: lineNum, Character: idx + len("donkey")},
				},
				Severity: 1,
				Source:   "hey-listen",
				Message:  "HERE IS THE DONKEY",
			})
		}
	}

	return diagnostics

}
