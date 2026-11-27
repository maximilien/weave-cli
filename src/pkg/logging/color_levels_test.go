// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestTextLogLevelFormatting(t *testing.T) {
	for _, level := range []Level{LevelDebug, LevelInfo, LevelWarn, LevelError} {
		var out bytes.Buffer
		l := &Logger{writer: &out, noColor: false}
		l.logText(level, "fixture message")
		if !strings.Contains(out.String(), level.String()) || !strings.Contains(out.String(), "fixture message") {
			t.Fatalf("log=%q", out.String())
		}
	}
}
