// Command server wires the wallet dependencies together and serves the API.
package main

import (
	"log"
	"net/http"
	"time"

	httpadapter "github.com/HerreraCuadros/wallet/internal/adapter/http"
	"github.com/HerreraCuadros/wallet/internal/adapter/memory"
	"github.com/HerreraCuadros/wallet/internal/service"
)

const addr = ":8080"

func main() {
	wallet := service.NewWalletService(
		memory.NewAccountRepository(),
		memory.NewTransferRepository(),
	)

	server := &http.Server{
		Addr:              addr,
		Handler:           httpadapter.NewRouter(wallet),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("wallet service listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
