// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The inventory-agent Authors

package buildinfo

import "testing"

func TestBanner(t *testing.T) {
	saved := Version
	t.Cleanup(func() { Version = saved })

	tests := []struct {
		name    string
		version string
		program string
		want    string
	}{
		{name: "default build", version: "dev", program: "inventory-agent", want: "inventory-agent dev"},
		{name: "release build", version: "1.2.3", program: "inventory-server", want: "inventory-server 1.2.3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Version = tt.version
			if got := Banner(tt.program); got != tt.want {
				t.Errorf("Banner(%q) = %q, want %q", tt.program, got, tt.want)
			}
		})
	}
}
