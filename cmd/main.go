package main

import (
	"fmt"
	"log"
	"os"

	"github.com/grahamgilbert/crypt/pkg/checkin"
	"github.com/grahamgilbert/crypt/pkg/pref"
	"github.com/grahamgilbert/crypt/pkg/utils"
)

var version = "development" // nolint:gochecknoglobals

func main() {
	if os.Geteuid() != 0 {
		fmt.Println("Crypt must be run as root!")
		os.Exit(1)
	}

	p := pref.New()
	r := utils.NewRunner()

	err := checkin.RunEscrow(r, p)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	os.Exit(0)
}
