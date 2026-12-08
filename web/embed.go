package web

import (
	"embed"
	"io/fs"
	"log"
)

//go:generate npm run build
//go:embed all:build
var clientFs embed.FS

func GetSvelteFs() fs.FS {
	svelteEmbed, err := fs.Sub(clientFs, "build")
	if err != nil {
		log.Fatalf("Error getting svelte embed: %v", err)
	}

	return svelteEmbed
}
