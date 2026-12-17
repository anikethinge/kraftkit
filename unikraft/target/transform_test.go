// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package target

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
)

func expectedKConfig(keys ...string) kconfig.KeyValueMap {
	m := make(kconfig.KeyValueMap, len(keys))
	for _, k := range keys {
		m[k] = &kconfig.KeyValue{Key: k, Value: kconfig.Yes}
	}
	return m
}

func TestTransformFromSchema(t *testing.T) {
	buildDir := t.TempDir()
	buildCtx := unikraft.WithContext(context.Background(), &unikraft.Context{
		UK_NAME:   "app",
		BUILD_DIR: buildDir,
	})

	qemuX86KC := expectedKConfig("CONFIG_ARCH_X86_64", "CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_QEMU")
	fcX86KC := expectedKConfig("CONFIG_ARCH_X86_64", "CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_FIRECRACKER")

	tests := []struct {
		name          string
		ctx           context.Context
		input         interface{}
		wantName      string
		wantPlat      string
		wantArch      string
		wantKernel    string
		wantKernelDbg string
		wantKConfig   kconfig.KeyValueMap
		wantErrPart   string
	}{
		{
			name:        "string shorthand plat/arch",
			input:       "qemu/x86_64",
			wantPlat:    "qemu",
			wantArch:    "x86_64",
			wantKConfig: qemuX86KC,
		},
		{
			name:        "string shorthand resolves platform alias",
			input:       "firecracker/x86_64",
			wantPlat:    "fc",
			wantArch:    "x86_64",
			wantKConfig: fcX86KC,
		},
		{
			name:        "string missing slash returns error",
			input:       "qemu",
			wantErrPart: "invalid target format",
		},
		{
			name:        "string with extra slash returns error",
			input:       "qemu/x86_64/extra",
			wantErrPart: "invalid target format",
		},
		{
			name:        "string with empty platform returns error",
			input:       "/x86_64",
			wantErrPart: "platform must be specified",
		},
		{
			name:        "string with empty architecture returns error",
			input:       "qemu/",
			wantErrPart: "architecture must be specified",
		},
		{
			name: "map with full fields",
			input: map[string]interface{}{
				"name":         "web",
				"platform":     "qemu",
				"architecture": "arm64",
				"output":       "build/web",
				"kconfig":      map[string]interface{}{"CONFIG_FOO": "y"},
			},
			wantName:    "web",
			wantPlat:    "qemu",
			wantArch:    "arm64",
			wantKernel:  "build/web",
			wantKConfig: expectedKConfig("CONFIG_FOO", "CONFIG_ARCH_ARM_64", "CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_QEMU"),
		},
		{
			name: "map with kconfig slice",
			input: map[string]interface{}{
				"platform":     "qemu",
				"architecture": "x86_64",
				"kconfig":      []interface{}{"CONFIG_FOO=y"},
			},
			wantPlat:    "qemu",
			wantArch:    "x86_64",
			wantKConfig: expectedKConfig("CONFIG_FOO", "CONFIG_ARCH_X86_64", "CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_QEMU"),
		},
		{
			name: "map with invalid kconfig slice returns error",
			input: map[string]interface{}{
				"platform":     "qemu",
				"architecture": "x86_64",
				"kconfig":      []interface{}{"CONFIG_INVALID"},
			},
			wantErrPart: "kconfig option must be a key-value pair",
		},
		{
			name: "map with nil kconfig value returns error",
			input: map[string]interface{}{
				"platform":     "qemu",
				"architecture": "x86_64",
				"kconfig":      map[string]interface{}{"CONFIG_FOO": nil},
			},
			wantErrPart: "kconfig option must have a value",
		},
		{
			name: "map with unsupported kconfig type returns error",
			input: map[string]interface{}{
				"platform":     "qemu",
				"architecture": "x86_64",
				"kconfig":      "CONFIG_FOO=y",
			},
			wantErrPart: "target 'kconfig' must be a map or list",
		},
		{
			name: "map with plat/arch combined in platform field",
			input: map[string]interface{}{
				"plat": "fc/x86_64",
			},
			wantPlat:    "fc",
			wantArch:    "x86_64",
			wantKConfig: fcX86KC,
		},
		{
			name: "map with plat/arch and explicit arch keeps explicit arch deterministically",
			input: map[string]interface{}{
				"plat": "fc/x86_64",
				"arch": "arm64",
			},
			wantPlat:    "fc",
			wantArch:    "arm64",
			wantKConfig: expectedKConfig("CONFIG_ARCH_ARM_64", "CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_FIRECRACKER"),
		},
		{
			name: "map with platform alias resolves via plat transform",
			input: map[string]interface{}{
				"plat": "kvm",
				"arch": "x86_64",
			},
			wantPlat:    "qemu",
			wantArch:    "x86_64",
			wantKConfig: qemuX86KC,
		},
		{
			name: "map with multi-slash platform field returns error",
			input: map[string]interface{}{
				"plat": "fc/x86_64/extra",
			},
			wantErrPart: "invalid platform format",
		},
		{
			name: "map missing architecture returns error without panic",
			input: map[string]interface{}{
				"platform": "qemu",
			},
			wantErrPart: "architecture must be specified",
		},
		{
			name: "map missing platform returns error without panic",
			input: map[string]interface{}{
				"architecture": "x86_64",
			},
			wantErrPart: "platform must be specified",
		},
		{
			name: "BUILD_DIR with missing architecture returns error without panic",
			ctx:  buildCtx,
			input: map[string]interface{}{
				"platform": "qemu",
			},
			wantErrPart: "architecture must be specified",
		},
		{
			name: "BUILD_DIR with missing platform returns error without panic",
			ctx:  buildCtx,
			input: map[string]interface{}{
				"architecture": "x86_64",
			},
			wantErrPart: "platform must be specified",
		},
		{
			name:          "BUILD_DIR sets Kernel and KernelDbg for qemu/x86_64",
			ctx:           buildCtx,
			input:         "qemu/x86_64",
			wantName:      "app",
			wantPlat:      "qemu",
			wantArch:      "x86_64",
			wantKernel:    filepath.Join(buildDir, "app_qemu-x86_64"),
			wantKernelDbg: filepath.Join(buildDir, "app_qemu-x86_64.dbg"),
			wantKConfig:   qemuX86KC,
		},
		{
			name: "BUILD_DIR preserves explicit output and sets KernelDbg",
			ctx:  buildCtx,
			input: map[string]interface{}{
				"plat":   "qemu",
				"arch":   "x86_64",
				"output": "custom/kernel",
			},
			wantName:      "app",
			wantPlat:      "qemu",
			wantArch:      "x86_64",
			wantKernel:    "custom/kernel",
			wantKernelDbg: filepath.Join(buildDir, "app_qemu-x86_64.dbg"),
			wantKConfig:   qemuX86KC,
		},
		{
			name: "BUILD_DIR normalizes UK_NAME",
			ctx: unikraft.WithContext(context.Background(), &unikraft.Context{
				UK_NAME:   "My App-01!",
				BUILD_DIR: buildDir,
			}),
			input:         "qemu/x86_64",
			wantName:      "My App-01!",
			wantPlat:      "qemu",
			wantArch:      "x86_64",
			wantKernel:    filepath.Join(buildDir, "myapp-01_qemu-x86_64"),
			wantKernelDbg: filepath.Join(buildDir, "myapp-01_qemu-x86_64.dbg"),
			wantKConfig:   qemuX86KC,
		},
		{
			name: "BUILD_DIR without target name returns error",
			ctx: unikraft.WithContext(context.Background(), &unikraft.Context{
				BUILD_DIR: buildDir,
			}),
			input:       "qemu/x86_64",
			wantErrPart: "target name not set",
		},
		{
			name: "map with non-string name returns error",
			input: map[string]interface{}{
				"name": 123,
			},
			wantErrPart: "target 'name' must be a string",
		},
		{
			name: "map with non-string platform returns error",
			input: map[string]interface{}{
				"platform": 123,
			},
			wantErrPart: "target 'platform' must be a string",
		},
		{
			name: "map with non-string output returns error",
			input: map[string]interface{}{
				"output": 123,
			},
			wantErrPart: "target 'output' must be a string",
		},
		{
			name: "map with non-string kernel returns error",
			input: map[string]interface{}{
				"kernel": 123,
			},
			wantErrPart: "target 'kernel' must be a string",
		},
		{
			name: "map with invalid architecture type returns error",
			input: map[string]interface{}{
				"architecture": 123,
			},
			wantErrPart: "invalid type int for architecture",
		},
		{
			name:        "unsupported input type returns error",
			input:       42,
			wantErrPart: "invalid type",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.ctx
			if ctx == nil {
				ctx = context.Background()
			}

			got, err := TransformFromSchema(ctx, tc.input)
			if tc.wantErrPart != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (val=%+v)", tc.wantErrPart, got)
				}
				if got != nil {
					t.Fatalf("expected nil value on error, got %+v", got)
				}
				if !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErrPart)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			cfg, ok := got.(TargetConfig)
			if !ok {
				t.Fatalf("got %T, want TargetConfig", got)
			}
			if cfg.Name() != tc.wantName {
				t.Errorf("Name() = %q, want %q", cfg.Name(), tc.wantName)
			}
			if cfg.Platform().Name() != tc.wantPlat {
				t.Errorf("Platform().Name() = %q, want %q", cfg.Platform().Name(), tc.wantPlat)
			}
			if cfg.Architecture().Name() != tc.wantArch {
				t.Errorf("Architecture().Name() = %q, want %q", cfg.Architecture().Name(), tc.wantArch)
			}
			if cfg.Kernel() != tc.wantKernel {
				t.Errorf("Kernel() = %q, want %q", cfg.Kernel(), tc.wantKernel)
			}
			if cfg.KernelDbg() != tc.wantKernelDbg {
				t.Errorf("KernelDbg() = %q, want %q", cfg.KernelDbg(), tc.wantKernelDbg)
			}
			if !reflect.DeepEqual(cfg.KConfig(), tc.wantKConfig) {
				t.Errorf("KConfig() = %+v, want %+v", cfg.KConfig(), tc.wantKConfig)
			}
		})
	}
}
