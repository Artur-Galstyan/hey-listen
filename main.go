package main

import (
	"bufio"
	"encoding/json"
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

	for scanner.Scan() {
		msg := scanner.Bytes()
		method, contents, err := rpc.DecodeMessage(msg)
		if err != nil {
			logger.Printf("Error while decoding occured: %s", err)
			continue
		}

		handleMessage(logger, method, contents)
	}
}

func handleMessage(logger *log.Logger, method string, contents []byte) {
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
		reply := rpc.EncodeMessage(msg)
		writer := os.Stdout
		writer.Write([]byte(reply))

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
	case "textDocument/hover":
		logger.Printf("textDocument/hover")
		// var request lsp.DidChangeTextDocumentNotification

	}

}

func getLogger(filename string) *log.Logger {
	logfile, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic("Invalid log file")
	}

	return log.New(logfile, "[hey-LISTEN]", log.Ldate|log.Ltime|log.Lshortfile)
}
