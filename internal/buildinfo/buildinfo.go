// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The inventory-agent Authors

// Package buildinfo holds what a program knows about its own build.
package buildinfo

// Version is the release the program was built from. A release build
// sets it with:
//
//	go build -ldflags "-X github.com/vvalderrv/inventory-agent/internal/buildinfo.Version=1.2.3"
var Version = "dev"

// Banner returns the line a program prints to say what it is.
func Banner(program string) string {
	return program + " " + Version
}
