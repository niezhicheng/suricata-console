package main

import (
	"fmt"
	"os"

	"github.com/niezhicheng/suricata-console/server/core"
)

// @title Suricata Console API
// @version 0.1.0
// @description gin-vue-admin 风格的 Suricata 可视化管控后端
func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Printf("suricata-console %s", Version)
		if Commit != "" && Commit != "unknown" {
			fmt.Printf(" (%s)", Commit)
		}
		fmt.Println()
		return
	}
	core.RunServer()
}
