// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package target

import (
	"testing"

	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
)

func makeTestTarget(name, platName, archName string) Target {
	return NewTargetFromOptions(
		WithName(name),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName(platName))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName(archName))),
	)
}

func TestSelect(t *testing.T) {
	t.Run("empty slice returns error", func(t *testing.T) {
		got, err := Select(nil)
		if err == nil {
			t.Fatalf("expected error for empty targets, got target %v", got)
		}
		if got != nil {
			t.Fatalf("expected nil target on error, got %v", got)
		}
	})

	t.Run("slice with only nil targets returns error", func(t *testing.T) {
		got, err := Select([]Target{nil})
		if err == nil {
			t.Fatalf("expected error for nil-only targets, got target %v", got)
		}
		if got != nil {
			t.Fatalf("expected nil target on error, got %v", got)
		}
	})

	t.Run("single target returns without prompting", func(t *testing.T) {
		only := makeTestTarget("app", "qemu", "x86_64")
		got, err := Select([]Target{only})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != only {
			t.Fatalf("got %v, want %v", got, only)
		}
	})

	t.Run("single non-nil target with nil entries returns without prompting", func(t *testing.T) {
		only := makeTestTarget("app", "qemu", "x86_64")
		got, err := Select([]Target{nil, only})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != only {
			t.Fatalf("got %v, want %v", got, only)
		}
	})
}

func TestFilter(t *testing.T) {
	type wantTarget struct {
		name string
		plat string
		arch string
	}

	targets := []Target{
		makeTestTarget("app-qemu-x86", "qemu", "x86_64"),
		makeTestTarget("app-qemu-arm", "qemu", "arm64"),
		makeTestTarget("app-fc-x86", "fc", "x86_64"),
		makeTestTarget("shared", "qemu", "x86_64"),
		makeTestTarget("shared", "fc", "arm64"),
	}

	partialTarget := NewTargetFromOptions(WithName("partial"))

	tests := []struct {
		name           string
		useCustomInput bool
		input          []Target
		arch           string
		plat           string
		targ           string
		want           []wantTarget
	}{
		{
			name: "no filters returns all",
			want: []wantTarget{
				{name: "app-qemu-x86", plat: "qemu", arch: "x86_64"},
				{name: "app-qemu-arm", plat: "qemu", arch: "arm64"},
				{name: "app-fc-x86", plat: "fc", arch: "x86_64"},
				{name: "shared", plat: "qemu", arch: "x86_64"},
				{name: "shared", plat: "fc", arch: "arm64"},
			},
		},
		{
			name:           "nil targets returns empty",
			useCustomInput: true,
			input:          nil,
			arch:           "x86_64",
			want:           nil,
		},
		{
			name:           "empty targets returns empty",
			useCustomInput: true,
			input:          []Target{},
			plat:           "qemu",
			want:           nil,
		},
		{
			name:           "targets with nil elements or missing plat/arch do not panic",
			useCustomInput: true,
			input:          []Target{nil, partialTarget, makeTestTarget("ok", "qemu", "x86_64")},
			arch:           "x86_64",
			want: []wantTarget{
				{name: "ok", plat: "qemu", arch: "x86_64"},
			},
		},
		{
			name:           "incomplete shorthand does not match partial target with nil platform",
			useCustomInput: true,
			input:          []Target{partialTarget},
			targ:           "/x86_64",
			want:           nil,
		},
		{
			name: "target name only",
			targ: "app-fc-x86",
			want: []wantTarget{
				{name: "app-fc-x86", plat: "fc", arch: "x86_64"},
			},
		},
		{
			name: "target plat/arch shorthand",
			targ: "qemu/arm64",
			want: []wantTarget{
				{name: "app-qemu-arm", plat: "qemu", arch: "arm64"},
			},
		},
		{
			name: "target plat/arch shorthand matches multiple targets",
			targ: "qemu/x86_64",
			want: []wantTarget{
				{name: "app-qemu-x86", plat: "qemu", arch: "x86_64"},
				{name: "shared", plat: "qemu", arch: "x86_64"},
			},
		},
		{
			name: "incomplete shorthand with trailing slash returns none",
			targ: "qemu/",
			want: nil,
		},
		{
			name: "incomplete shorthand with leading slash returns none",
			targ: "/arm64",
			want: nil,
		},
		{
			name: "invalid shorthand with extra slash returns none",
			targ: "qemu/arm64/extra",
			want: nil,
		},
		{
			name: "shorthand combined with arch flag does not match plat/arch",
			arch: "arm64",
			targ: "qemu/arm64",
			want: nil,
		},
		{
			name: "arch only",
			arch: "arm64",
			want: []wantTarget{
				{name: "app-qemu-arm", plat: "qemu", arch: "arm64"},
				{name: "shared", plat: "fc", arch: "arm64"},
			},
		},
		{
			name: "plat only",
			plat: "fc",
			want: []wantTarget{
				{name: "app-fc-x86", plat: "fc", arch: "x86_64"},
				{name: "shared", plat: "fc", arch: "arm64"},
			},
		},
		{
			name: "arch and plat",
			arch: "x86_64",
			plat: "fc",
			want: []wantTarget{
				{name: "app-fc-x86", plat: "fc", arch: "x86_64"},
			},
		},
		{
			name: "arch and target name",
			arch: "arm64",
			targ: "shared",
			want: []wantTarget{
				{name: "shared", plat: "fc", arch: "arm64"},
			},
		},
		{
			name: "plat and target name",
			plat: "qemu",
			targ: "shared",
			want: []wantTarget{
				{name: "shared", plat: "qemu", arch: "x86_64"},
			},
		},
		{
			name: "all three match",
			arch: "x86_64",
			plat: "qemu",
			targ: "shared",
			want: []wantTarget{
				{name: "shared", plat: "qemu", arch: "x86_64"},
			},
		},
		{
			name: "no match returns empty",
			arch: "riscv64",
			plat: "qemu",
			targ: "shared",
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := targets
			if tc.useCustomInput {
				in = tc.input
			}

			got := Filter(in, tc.arch, tc.plat, tc.targ)
			if len(got) != len(tc.want) {
				t.Fatalf("Filter(%q, %q, %q) returned %d targets, want %d", tc.arch, tc.plat, tc.targ, len(got), len(tc.want))
			}
			for i, want := range tc.want {
				gotPlat := targetPlatName(got[i])
				gotArch := targetArchName(got[i])
				if got[i].Name() != want.name || gotPlat != want.plat || gotArch != want.arch {
					t.Errorf("got[%d] = (%q, %q, %q), want (%q, %q, %q)",
						i, got[i].Name(), gotPlat, gotArch, want.name, want.plat, want.arch)
				}
			}
		})
	}
}
