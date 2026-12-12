// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Command sfs-telegraf-tracker runs the sop_tracker processor as a Telegraf
// external plugin:
//
//	[[processors.execd]]
//	  command = ["/usr/local/bin/sfs-telegraf-tracker", "-config", "/etc/telegraf/sop_tracker.conf"]
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/influxdata/telegraf/plugins/common/shim"

	"github.com/ConsortiumGARR/sop-fiber-sensing/telegraf/soptracker"
)

var version = "dev"

func main() {
	configFile := flag.String("config", "", "path to the processor configuration (sample.conf format)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	soptracker.Implementation = "sop-fiber-sensing telegraf processor " + version

	s := shim.New()
	if err := s.LoadConfig(configFile); err != nil {
		fmt.Fprintf(os.Stderr, "loading config: %v\n", err)
		os.Exit(1)
	}
	if err := s.Run(time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "running: %v\n", err)
		os.Exit(1)
	}
}
