// Command mofangcloud serves the disposable contract fixture on loopback only.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
	"xiaoheiplay/plugin-demo/compat/mofangcloud"
)

func main() {
	mode := flag.String("mode", "dcims", "dcims or legacy")
	port := flag.Uint("port", 0, "loopback TCP port, 0 selects an available port")
	flag.Parse()
	if *mode != "dcims" && *mode != "legacy" {
		log.Fatal("invalid mode")
	}
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s\n", listener.Addr())
	server := http.Server{Handler: mofangcloud.New(*mode), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	log.Fatal(server.Serve(listener))
}
