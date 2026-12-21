// Command zjmf358 runs a disposable, loopback-only finance API simulator.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
	"xiaoheiplay/plugin-demo/compat/zjmf358"
)

func main() {
	port := flag.Uint("port", 0, "local TCP port (0 selects an available port)")
	credit := flag.Int("credit-cents", 2100, "fictional opening balance in cents")
	flag.Parse()
	if *port > 65535 || *credit < 0 {
		log.Fatal("invalid port or credit")
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s\n", ln.Addr())
	srv := http.Server{Handler: zjmf358.New(*credit), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second}
	log.Fatal(srv.Serve(ln))
}
