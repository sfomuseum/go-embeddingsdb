// Command parquet-sign generates a corresponding Parquet "signature" file with detached signatures for embeddingsdb.Record records in one or more Parquet files.
package main

import (
	"context"
	"log"

	"github.com/sfomuseum/go-embeddingsdb/app/parquet/sign"
)

func main() {

	ctx := context.Background()
	err := sign.Run(ctx)

	if err != nil {
		log.Fatalf("Failed to run sign application, %v", err)
	}
}
