// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package target

import (
	"fmt"
	"sort"
	"strings"

	"github.com/erikgeiser/promptkit/selection"
	"kraftkit.sh/tui"
)

// Select is a utility method used in a CLI context to prompt the user
// for a specific application's
func Select(targets []Target) (Target, error) {
	nonNil := make([]Target, 0, len(targets))
	for _, t := range targets {
		if t != nil {
			nonNil = append(nonNil, t)
		}
	}

	if len(nonNil) == 0 {
		return nil, fmt.Errorf("no targets to select from")
	}

	if len(nonNil) == 1 {
		return nonNil[0], nil
	}

	names := make([]string, 0, len(nonNil))
	for _, t := range nonNil {
		names = append(names, fmt.Sprintf(
			"%s (%s)",
			t.Name(),
			TargetPlatArchName(t),
		))
	}

	sort.Strings(names)

	sp := selection.New(tui.TextWhiteBgBlue("[?]")+" select target:", names)
	sp.Filter = nil

	result, err := sp.RunPrompt()
	if err != nil {
		return nil, err
	}

	for _, t := range nonNil {
		if fmt.Sprintf("%s (%s)", t.Name(), TargetPlatArchName(t)) == result {
			return t, nil
		}
	}

	return nil, fmt.Errorf("could not select target")
}

// Filter returns a subset of `targets` based in input strings `arch`,
// `plat` and/or `targ`
func Filter(targets []Target, arch, plat, targ string) []Target {
	var selected []Target

	type condition func(Target, string, string, string) bool

	conditions := []condition{
		// If no arguments are supplied
		func(t Target, arch, plat, targ string) bool {
			return len(targ) == 0 && len(arch) == 0 && len(plat) == 0
		},

		// If only `targ` is supplied and the target name match
		func(t Target, arch, plat, targ string) bool {
			return len(targ) > 0 && len(plat) == 0 && len(arch) == 0 && t.Name() == targ
		},

		// If only `targ` and it represents a split between plat/arch
		func(t Target, arch, plat, targ string) bool {
			if !strings.Contains(targ, "/") {
				return false
			}
			split := strings.Split(targ, "/")
			if len(split) != 2 || split[0] == "" || split[1] == "" {
				return false
			}
			return len(targ) > 0 && len(plat) == 0 && len(arch) == 0 && targetPlatName(t) == split[0] && split[1] == targetArchName(t)
		},

		// If only `arch` is supplied and the target's arch matches
		func(t Target, arch, plat, targ string) bool {
			return len(targ) == 0 && len(plat) == 0 && len(arch) > 0 && targetArchName(t) == arch
		},

		// If only `plat` is supplied and the target's platform matches
		func(t Target, arch, plat, targ string) bool {
			return len(targ) == 0 && len(plat) > 0 && len(arch) == 0 && targetPlatName(t) == plat
		},

		// If both `arch` and `plat` are supplied and match the target
		func(t Target, arch, plat, targ string) bool {
			return len(targ) == 0 && len(plat) > 0 && len(arch) > 0 && targetPlatName(t) == plat && targetArchName(t) == arch
		},

		// If both `arch` and `targ` are supplied and match the target
		func(t Target, arch, plat, targ string) bool {
			return len(plat) == 0 && len(targ) > 0 && len(arch) > 0 && t.Name() == targ && targetArchName(t) == arch
		},

		// If both `plat` and `targ` are supplied and match the target
		func(t Target, arch, plat, targ string) bool {
			return len(targ) > 0 && len(plat) > 0 && len(arch) == 0 && t.Name() == targ && targetPlatName(t) == plat
		},

		// If all arguments are supplied and match the target
		func(t Target, arch, plat, targ string) bool {
			return len(targ) > 0 && len(plat) > 0 && len(arch) > 0 && t.Name() == targ && targetPlatName(t) == plat && targetArchName(t) == arch
		},
	}

	// Filter `targets` by input arguments `arch`, `plat` and/or `targ`
	for _, t := range targets {
		if t == nil {
			continue
		}
		for _, c := range conditions {
			if !c(t, arch, plat, targ) {
				continue
			}

			selected = append(selected, t)
			break
		}
	}

	return selected
}
