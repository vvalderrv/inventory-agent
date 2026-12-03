// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The inventory-agent Authors

// Command inventory-server receives the reports the agents send. It
// only prints its name and version for now.
package main

import (
	"fmt"

	"github.com/vvalderrv/inventory-agent/internal/buildinfo"
)

func main() {
	fmt.Println(buildinfo.Banner("inventory-server"))
}
