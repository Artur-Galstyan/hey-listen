package lsp

import (
	"os"
	"strings"
)

type CodeActionRequest struct {
	Request

	Params TextDocumentCodeActionParams `json:"params"`
}

type TextDocumentCodeActionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`

	Range   Range             `json:"range"`
	Context CodeActionContext `json:"context"`
}

type TextDocumentActionResponse struct {
	Response

	Result []CodeAction `json:"result"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type CodeActionContext struct{}

type CodeAction struct {
	Title   string         `json:"title"`
	Kind    string         `json:"kind,omitempty"`
	Edit    *WorkspaceEdit `json:"edit,omitempty"`
	Command *Command       `json:"command,omitempty"`
}

type Command struct {
	Title   string `json:"title"`
	Command string `json:"command"`
}

func ToUppercaseCodeAction(requestID *int, codeActionRequest CodeActionRequest) TextDocumentActionResponse {
	uri := codeActionRequest.Params.TextDocument.URI

	path := strings.TrimPrefix(uri, "file://")
	content, err := os.ReadFile(path)
	if err != nil {
		return TextDocumentActionResponse{}
	}

	lines := strings.Split(string(content), "\n")
	r := codeActionRequest.Params.Range

	startLine := r.Start.Line
	startChar := r.Start.Character
	endLine := r.End.Line
	endChar := r.End.Character

	var selected string
	if startLine == endLine {
		selected = lines[startLine][startChar:endChar]
	} else {
		parts := []string{lines[startLine][startChar:]}
		for i := startLine + 1; i < endLine; i++ {
			parts = append(parts, lines[i])
		}
		parts = append(parts, lines[endLine][:endChar])
		selected = strings.Join(parts, "\n")
	}
	uppercased := strings.ToUpper(selected)

	replaceChange := map[string][]TextEdit{}
	replaceChange[uri] = []TextEdit{
		{
			Range:   r,
			NewText: uppercased,
		},
	}

	response := TextDocumentActionResponse{
		Response: Response{
			RPC: "2.0",
			ID:  requestID,
		},
		Result: []CodeAction{
			{
				Title: "To Uppercase",
				Kind:  "refactor",
				Edit: &WorkspaceEdit{
					replaceChange,
				},
			},
		},
	}

	return response
}

func LineRange(line, start, end int) Range {
	return Range{
		Start: Position{
			Line:      line,
			Character: start,
		},
		End: Position{
			Line:      line,
			Character: end,
		},
	}
}
