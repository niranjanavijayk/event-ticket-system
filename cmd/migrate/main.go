// Command migrate applies the Ent schema to the database.
// Use -print to show the SQL without running it.
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"event-ticket-system/internal/config"
	"event-ticket-system/internal/database"
)

func main() {
	printOnly := flag.Bool("print", false, "print migration SQL instead of applying it")
	flag.Parse()
	ctx := context.Background()
	client, _, err := database.Open(ctx, config.Load().DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	if *printOnly {
		err = client.Schema.WriteTo(ctx, os.Stdout)
	} else {
		err = client.Schema.Create(ctx)
	}
	if err != nil {
		log.Fatal(err)
	}
	log.Println("migration complete")
}
