// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package embeddings

import "testing"

func TestProviderPrefixedModelAlias(t *testing.T) {
	info, err := GetModelInfo("provider/text-embedding-3-small")
	if err != nil || info.Dimensions != 1536 {
		t.Fatalf("model=%+v error=%v", info, err)
	}
	if _, err := GetModelInfo("provider/missing/model"); err == nil {
		t.Fatal("accepted unknown nested model")
	}
}
