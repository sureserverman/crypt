package main

import (
	"flag"
	"log"
	"os"

	panicpkg "github.com/grahamgilbert/crypt/pkg/panic"
	"github.com/grahamgilbert/crypt/pkg/pref"
)

func main() {
	// Parse command line arguments
	username := flag.String("username", "", "Username that triggered the panic password")
	flag.Parse()

	if *username == "" {
		log.Println("Error: username is required")
		os.Exit(1)
	}

	// Create preference interface
	p := pref.New()

	// Send panic email
	err := panicpkg.SendPanicEmail(p, *username)
	if err != nil {
		log.Printf("Failed to send panic email: %v", err)
		os.Exit(1)
	}

	log.Println("Panic alert sent successfully")
	os.Exit(0)
}
