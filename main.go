package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	dataPath := flag.String("data", "aeropress-recipes.json", "path to the recipe data file")
	flag.Parse()

	if grinderConfigErr != nil {
		fmt.Fprintln(os.Stderr, "could not load grinders.json:", grinderConfigErr)
		os.Exit(1)
	}

	store, err := LoadStore(*dataPath)
	if err != nil {
		// Refuse to start: saving later would overwrite a file we could not read.
		fmt.Fprintln(os.Stderr, "could not load data:", err)
		os.Exit(1)
	}

	p := tea.NewProgram(newApp(store), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	if err := store.Save(); err != nil {
		fmt.Fprintln(os.Stderr, "could not save data:", err)
	}
}
