package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/Artur-Galstyan/hey-listen/lsp"
	"github.com/Artur-Galstyan/hey-listen/rpc"
)

func main() {

	logger := getLogger("log.txt")
	logger.Println("Hey LISTEN")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(rpc.Split)

	writer := os.Stdout

	for scanner.Scan() {
		msg := scanner.Bytes()
		method, contents, err := rpc.DecodeMessage(msg)
		if err != nil {
			logger.Printf("Error while decoding occured: %s", err)
			continue
		}

		handleMessage(logger, writer, method, contents)
	}
}

func handleMessage(logger *log.Logger, writer io.Writer, method string, contents []byte) {
	logger.Printf("Received method: %s", method)
	switch method {
	case "initialize":
		var request lsp.InitializeRequest
		err := json.Unmarshal(contents, &request)

		if err != nil {
			logger.Printf("Couldn't parse contents: %s", err)
		}

		logger.Printf("Client Name: %s, Client Version: %s", request.Params.ClientInfo.Name, request.Params.ClientInfo.Version)
		msg := lsp.NewInitializeResponse(request.ID)
		writeResponse(writer, msg)

		logger.Print("Sent the reply!")
	case "textDocument/didOpen":
		var request lsp.DidOpenTextDocumentNotification
		err := json.Unmarshal(contents, &request)
		if err != nil {
			logger.Printf("textDocument/didOpen: Couldn't parse contents: %s", err)
		}
		logger.Printf("textDocument/didOpen: %s", request.Params.TextDocument.URI)

	case "textDocument/didChange":
		var request lsp.DidChangeTextDocumentNotification
		err := json.Unmarshal(contents, &request)
		if err != nil {
			logger.Printf("textDocument/didChange: Couldn't parse contents: %s", err)
		}
		for _, change := range request.Params.ContentChanges {
			logger.Printf("textDocument/didChange: %s %s", request.Params.TextDocument.URI, change.Text)
		}
	case "textDocument/didSave":
		var request lsp.DidSaveTextDocumentNotification
		err := json.Unmarshal(contents, &request)

		if err != nil {
			logger.Printf("Couldn't parse contents: %s", err)
		}

		diagnostics := lsp.ContainsDonkeys(request.Params.Text)

		notification := lsp.PublishDiagnosticsNotifications{
			Notification: lsp.Notification{
				RPC:    "2.0",
				Method: "textDocument/publishDiagnostics",
			},
			Params: lsp.PublishDiagnosticsParams{
				URI:         request.Params.TextDocument.URI,
				Diagnostics: diagnostics,
			},
		}
		writeResponse(writer, notification)

	case "textDocument/hover":
		var request lsp.HoverRequest
		err := json.Unmarshal(contents, &request)

		if err != nil {
			logger.Printf("Couldn't parse contents: %s", err)
		}
		response := lsp.HoverResponse{
			Response: lsp.Response{
				RPC: "2.0",
				ID:  &request.ID,
			},
			Result: lsp.HoverResult{
				Contents: fmt.Sprintf("Character %d; Line %d", request.Params.Position.Character, request.Params.Position.Line),
			},
		}
		writeResponse(writer, response)
	case "textDocument/codeAction":
		var request lsp.CodeActionRequest
		err := json.Unmarshal(contents, &request)

		if err != nil {
			logger.Printf("Couldn't parse contents: %s", err)
		}

		logger.Printf("textDocument/codeAction ->  Start %d %d, End %d %d", request.Params.Range.Start.Character, request.Params.Range.Start.Line, request.Params.Range.End.Character, request.Params.Range.End.Line)

		response := lsp.ToUppercaseCodeAction(&request.ID, request)

		writeResponse(writer, response)
	}

}

func getLogger(filename string) *log.Logger {
	logfile, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic("Invalid log file")
	}

	return log.New(logfile, "[hey-LISTEN]", log.Ldate|log.Ltime|log.Lshortfile)
}

func writeResponse(writer io.Writer, msg any) {
	reply := rpc.EncodeMessage(msg)
	writer.Write([]byte(reply))
}
