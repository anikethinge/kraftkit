// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package target

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"kraftkit.sh/initrd"
	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
)

func TestNewTargetFromOptions(t *testing.T) {
	a := arch.NewArchitectureFromOptions(arch.WithName("x86_64"))
	p := plat.NewPlatformFromOptions(plat.WithName("qemu"))
	kc := kconfig.KeyValueMap{
		"CONFIG_FOO": {Key: "CONFIG_FOO", Value: kconfig.Yes},
	}
	rd, err := initrd.NewFromDirectory(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("NewFromDirectory() error = %v", err)
	}

	tgt := NewTargetFromOptions(
		WithName("my-app"),
		WithArchitecture(a),
		WithPlatform(p),
		WithRoms([]string{"/tmp/rom1.img", "/tmp/rom2.img"}),
		WithKConfig(kc),
		WithKernel("/build/my-app_qemu-x86_64"),
		WithKernelDbg("/build/my-app_qemu-x86_64.dbg"),
		WithInitrd(rd),
		WithCommand([]string{"/bin/app", "--port", "8080"}),
	)

	if tgt.Name() != "my-app" {
		t.Errorf("Name() = %q, want %q", tgt.Name(), "my-app")
	}
	if tgt.(*TargetConfig).String() != "my-app (qemu/x86_64)" {
		t.Errorf("String() = %q, want %q", tgt.(*TargetConfig).String(), "my-app (qemu/x86_64)")
	}
	if tgt.Architecture().Name() != "x86_64" {
		t.Errorf("Architecture().Name() = %q, want %q", tgt.Architecture().Name(), "x86_64")
	}
	if tgt.Platform().Name() != "qemu" {
		t.Errorf("Platform().Name() = %q, want %q", tgt.Platform().Name(), "qemu")
	}
	if tgt.Kernel() != "/build/my-app_qemu-x86_64" {
		t.Errorf("Kernel() = %q, want %q", tgt.Kernel(), "/build/my-app_qemu-x86_64")
	}
	if tgt.KernelDbg() != "/build/my-app_qemu-x86_64.dbg" {
		t.Errorf("KernelDbg() = %q, want %q", tgt.KernelDbg(), "/build/my-app_qemu-x86_64.dbg")
	}
	if tgt.Initrd() != rd {
		t.Errorf("Initrd() = %v, want %v", tgt.Initrd(), rd)
	}
	if len(tgt.Roms()) != 2 || tgt.Roms()[0].Source.Path != "/tmp/rom1.img" || tgt.Roms()[1].Source.Path != "/tmp/rom2.img" {
		t.Errorf("Roms() = %+v, want 2 roms [/tmp/rom1.img, /tmp/rom2.img]", tgt.Roms())
	}
	if !reflect.DeepEqual(tgt.Command(), []string{"/bin/app", "--port", "8080"}) {
		t.Errorf("Command() = %v, want [/bin/app --port 8080]", tgt.Command())
	}
	if tgt.Type() != unikraft.ComponentTypeUnknown {
		t.Errorf("Type() = %v, want %v", tgt.Type(), unikraft.ComponentTypeUnknown)
	}

	wantKC := kconfig.KeyValueMap{
		"CONFIG_FOO":          {Key: "CONFIG_FOO", Value: kconfig.Yes},
		"CONFIG_ARCH_X86_64":  {Key: "CONFIG_ARCH_X86_64", Value: kconfig.Yes},
		"CONFIG_PLAT_KVM":     {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
		"CONFIG_KVM_VMM_QEMU": {Key: "CONFIG_KVM_VMM_QEMU", Value: kconfig.Yes},
	}
	if gotKC := tgt.KConfig(); !reflect.DeepEqual(gotKC, wantKC) {
		t.Errorf("KConfig() = %+v, want %+v", gotKC, wantKC)
	}

	tgt.SetKernelPath("/build/custom-kernel")
	if tgt.Kernel() != "/build/custom-kernel" {
		t.Errorf("after SetKernelPath, Kernel() = %q, want %q", tgt.Kernel(), "/build/custom-kernel")
	}

	partial := NewTargetFromOptions(WithName("partial"))
	if got := partial.KConfig(); !reflect.DeepEqual(got, kconfig.KeyValueMap{}) {
		t.Errorf("partial.KConfig() = %+v, want empty map", got)
	}
	if got := partial.(*TargetConfig).String(); got != "partial (/)" {
		t.Errorf("partial.String() = %q, want %q", got, "partial (/)")
	}

	var nilCfg *TargetConfig
	if got := nilCfg.String(); got != "" {
		t.Errorf("(*TargetConfig)(nil).String() = %q, want empty string", got)
	}
	if got := nilCfg.KConfig(); !reflect.DeepEqual(got, kconfig.KeyValueMap{}) {
		t.Errorf("(*TargetConfig)(nil).KConfig() = %+v, want empty map", got)
	}
	if got := nilCfg.ConfigFilename(); got != "" {
		t.Errorf("(*TargetConfig)(nil).ConfigFilename() = %q, want empty string", got)
	}

	if DefaultKraftCloudTarget == nil ||
		DefaultKraftCloudTarget.Architecture().Name() != "x86_64" ||
		DefaultKraftCloudTarget.Platform().Name() != "kraftcloud" {
		t.Errorf("unexpected DefaultKraftCloudTarget: %+v", DefaultKraftCloudTarget)
	}
}

func TestKernelNamesAndConfigFilename(t *testing.T) {
	tc := NewTargetFromOptions(
		WithName("hello"),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
	).(*TargetConfig)

	if got := TargetPlatArchName(tc); got != "qemu/x86_64" {
		t.Errorf("TargetPlatArchName() = %q, want %q", got, "qemu/x86_64")
	}
	if got := TargetPlatArchName(nil); got != "/" {
		t.Errorf("TargetPlatArchName(nil) = %q, want %q", got, "/")
	}

	name, err := KernelName(*tc)
	if err != nil {
		t.Fatalf("KernelName() error = %v", err)
	}
	if name != "hello_qemu-x86_64" {
		t.Errorf("KernelName() = %q, want %q", name, "hello_qemu-x86_64")
	}

	dbgName, err := KernelDbgName(*tc)
	if err != nil {
		t.Fatalf("KernelDbgName() error = %v", err)
	}
	if dbgName != "hello_qemu-x86_64.dbg" {
		t.Errorf("KernelDbgName() = %q, want %q", dbgName, "hello_qemu-x86_64.dbg")
	}

	if got := tc.ConfigFilename(); got != ".config.hello_qemu-x86_64" {
		t.Errorf("ConfigFilename() without kernel = %q, want %q", got, ".config.hello_qemu-x86_64")
	}

	tc.SetKernelPath("/some/dir/custom_kernel")
	if got := tc.ConfigFilename(); got != ".config.custom_kernel" {
		t.Errorf("ConfigFilename() with kernel = %q, want %q", got, ".config.custom_kernel")
	}

	normalized := NewTargetFromOptions(
		WithName("My App-01!"),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
	).(*TargetConfig)
	if got, err := KernelName(*normalized); err != nil || got != "myapp-01_qemu-x86_64" {
		t.Errorf("KernelName(normalized) = (%q, %v), want (%q, nil)", got, err, "myapp-01_qemu-x86_64")
	}

	fallback := NewTargetFromOptions(
		WithName("..."),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
	).(*TargetConfig)
	if got, err := KernelName(*fallback); err != nil || got != "..._qemu-x86_64" {
		t.Errorf("KernelName(fallback) = (%q, %v), want (%q, nil)", got, err, "..._qemu-x86_64")
	}

	errCases := []struct {
		name string
		cfg  TargetConfig
	}{
		{
			name: "empty target name",
			cfg: TargetConfig{
				platform:     plat.NewPlatformFromOptions(plat.WithName("qemu")),
				architecture: arch.NewArchitectureFromOptions(arch.WithName("x86_64")),
			},
		},
		{
			name: "nil platform",
			cfg: TargetConfig{
				name:         "hello",
				architecture: arch.NewArchitectureFromOptions(arch.WithName("x86_64")),
			},
		},
		{
			name: "empty platform name",
			cfg: TargetConfig{
				name:         "hello",
				platform:     plat.NewPlatformFromOptions(),
				architecture: arch.NewArchitectureFromOptions(arch.WithName("x86_64")),
			},
		},
		{
			name: "nil architecture",
			cfg: TargetConfig{
				name:     "hello",
				platform: plat.NewPlatformFromOptions(plat.WithName("qemu")),
			},
		},
		{
			name: "empty architecture name",
			cfg: TargetConfig{
				name:         "hello",
				platform:     plat.NewPlatformFromOptions(plat.WithName("qemu")),
				architecture: arch.NewArchitectureFromOptions(),
			},
		},
	}

	for _, ec := range errCases {
		t.Run(ec.name, func(t *testing.T) {
			if _, err := KernelName(ec.cfg); err == nil {
				t.Errorf("KernelName() expected error, got nil")
			}
			if _, err := KernelDbgName(ec.cfg); err == nil {
				t.Errorf("KernelDbgName() expected error, got nil")
			}
		})
	}
}

func TestTargetConfig_MarshalYAML(t *testing.T) {
	kc := kconfig.KeyValueMap{
		"CONFIG_FOO": {Key: "CONFIG_FOO", Value: kconfig.Yes},
	}

	tests := []struct {
		name        string
		cfg         *TargetConfig
		want        map[string]interface{}
		wantErrPart string
	}{
		{
			name: "full target includes optional fields",
			cfg: NewTargetFromOptions(
				WithName("demo"),
				WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
				WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("arm64"))),
				WithKConfig(kc),
				WithKernel("build/demo"),
			).(*TargetConfig),
			want: map[string]interface{}{
				"name":         "demo",
				"platform":     "qemu",
				"architecture": "arm64",
				"kconfig":      kc,
				"output":       "build/demo",
			},
		},
		{
			name: "minimal target omits empty optional fields",
			cfg: NewTargetFromOptions(
				WithPlatform(plat.NewPlatformFromOptions(plat.WithName("fc"))),
				WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
			).(*TargetConfig),
			want: map[string]interface{}{
				"platform":     "fc",
				"architecture": "x86_64",
			},
		},
		{
			name: "nil architecture returns error",
			cfg: NewTargetFromOptions(
				WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
			).(*TargetConfig),
			wantErrPart: "architecture must be specified",
		},
		{
			name: "empty architecture name returns error",
			cfg: NewTargetFromOptions(
				WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
				WithArchitecture(arch.NewArchitectureFromOptions()),
			).(*TargetConfig),
			wantErrPart: "architecture must be specified",
		},
		{
			name: "nil platform returns error",
			cfg: NewTargetFromOptions(
				WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
			).(*TargetConfig),
			wantErrPart: "platform must be specified",
		},
		{
			name: "empty platform name returns error",
			cfg: NewTargetFromOptions(
				WithPlatform(plat.NewPlatformFromOptions()),
				WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
			).(*TargetConfig),
			wantErrPart: "platform must be specified",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := tc.cfg.MarshalYAML()
			if tc.wantErrPart != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (val=%+v)", tc.wantErrPart, raw)
				}
				if raw != nil {
					t.Fatalf("expected nil value on error, got %+v", raw)
				}
				if !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErrPart)
				}
				return
			}
			if err != nil {
				t.Fatalf("MarshalYAML() error = %v", err)
			}
			if !reflect.DeepEqual(raw, tc.want) {
				t.Errorf("MarshalYAML() = %+v, want %+v", raw, tc.want)
			}
		})
	}
}
