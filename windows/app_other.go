//go:build !windows

package main

import (
	"fmt"
	"image/png"
	"os"
)

func main() {
	args := os.Args[1:]
	for i, a := range args {
		switch a {
		case "--logictest":
			if RunSelfTests() {
				os.Exit(0)
			}
			os.Exit(1)
		case "--sheet":
			if i+1 < len(args) {
				img := BuildShowcaseSheet(InitStorePaths())
				f, err := os.Create(args[i+1])
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				_ = png.Encode(f, img)
				f.Close()
				return
			}
		case "--ico":
			if i+1 < len(args) {
				store := InitStorePaths()
				b, err := EncodeICO(BuiltinStyles[0], store)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				if err := os.WriteFile(args[i+1], b, 0o644); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				return
			}
		}
	}
	fmt.Println("Moe AI Cursor (Windows engine) — run with --logictest, --sheet <out.png>, or cross-compile with GOOS=windows.")
}
