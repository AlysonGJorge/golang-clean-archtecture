package main

import (
	"log"
	"os"
)

func main() {
	config := config{
		addr: "8080",
		db: dbCOnfig{},
	}

	api := application{
		config: config,
	}

	if err := api.run(api.mount()); err != nil {
		log.Println("Server falhou para incializar, erro: %s", err)
		os.Exit(1)

	}
}