// Command client is a command-line tool for interacting with a gRPC EmbeddingsDB "service". Results are written as a JSON-encoded string to STDOUT.
package main

import (
	"context"
	"log"

	"github.com/sfomuseum/go-embeddingsdb/app/client"
)

func main() {

	ctx := context.Background()
	err := client.Run(ctx)

	if err != nil {
		log.Fatalf("Failed to run client, %v", err)
	}
}
