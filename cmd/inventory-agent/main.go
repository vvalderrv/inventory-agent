// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The inventory-agent Authors

// Command inventory-agent runs on a host and reports its inventory to
// the server. It only prints its name and version for now.
package main

import (
	"fmt"

	"github.com/vvalderrv/inventory-agent/internal/buildinfo"
)

func main() {
	fmt.Println(buildinfo.Banner("inventory-agent"))
}
