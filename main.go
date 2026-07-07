package main

import (
	"context"
	"fmt"
	"wfdata/repo/warframe"
)

func main() {
	var err error

	ctx := context.Background()
	index, err := warframe.GetIndex(ctx)
	if err != nil {
		panic(err)
	}

	var (
		manifest warframe.Manifest
	)

	manifest, err = warframe.GetExport(index, "Manifest")
	if err != nil {
		panic(err)
	}

	fmt.Printf("Manifest: %+v\n", manifest)
}
