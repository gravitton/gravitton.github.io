package main

import (
	"errors"
	"fmt"
)

func plain() {
	var ErrAssetMissing = errors.New("asset missing")

	err := fmt.Errorf("load level %d: %w", 3, ErrAssetMissing)

	fmt.Println("the standard library, a sentinel wrapped with %w:")
	fmt.Println("  the message:", err)
	fmt.Println("  errors.Is(err, ErrAssetMissing):", errors.Is(err, ErrAssetMissing))
}
