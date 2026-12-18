package main

import (
	"github.com/aldesgroup/goald/v2"
	// we're having a "server" here only for code-generation in the following packages:
	_ "github.com/aldesgroup/goald/v2/_include/accessmgt"
	_ "github.com/aldesgroup/goald/v2/_include/i18n"
	_ "github.com/aldesgroup/goald/v2/_include/iot"
)

func main() {
	goald.NewServer().Start()
}
