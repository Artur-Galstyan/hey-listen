package lsp

type DidChangeTextDocumentNotification struct {
	Notification

	Params DidChangeTextDocumentParams `json:"params"`
}

type DidChangeTextDocumentParams struct {
	TextDocument   VersionTextDocumentIdentifier    `json:"textDocument"`
	ContentChanges []TextDocumentContentChangeEvent `json:"contentChanges"`
}

type TextDocumentContentChangeEvent struct {

	// has other things like incremental changes

	Text string `json:"text"`
}
