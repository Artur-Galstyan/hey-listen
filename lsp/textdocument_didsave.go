package lsp

type DidSaveTextDocumentNotification struct {
	Notification

	Params DidSaveTextDocumentParams `json:"params"`
}

type DidSaveTextDocumentParams struct {
	TextDocument VersionTextDocumentIdentifier `json:"textDocument"`
	Text         string                        `json:"text"`
}
