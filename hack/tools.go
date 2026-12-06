//go:build tools
// +build tools

// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0
// Package tools
package hack

import (
	// Use gogoproto for protobuf generation.
	_ "github.com/gogo/protobuf/gogoproto"
	_ "k8s.io/code-generator"
)
