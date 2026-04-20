package main

import (
	"fmt"
	"github.com/openpc/system/src/gateway"
)

func main() {
	fmt.Println("🚀 Starting OpenPC Gateway Service...")
	
	// Start Gateway on port 8080
	gw := gateway.NewOpcGateway(8080)
	gw.Serve(8080)
}
