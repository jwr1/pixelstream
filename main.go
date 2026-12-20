package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"pixelstream/internal"

	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
)

func main() {
	input := flag.String("i", "", "input file or url stream (use '-' to read from stdin)")
	host := flag.String("host", "http://192.168.1.170", "the host of the awtrix clock to interface with")

	flag.Parse()

	if *input == "-" {
		inputBytes, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Println("Error reading stdin: ", err)
			return
		}
		*input = string(inputBytes)
	}

	var err error
	internal.Host, err = internal.NormalizeHost(*host)
	if err != nil {
		panic(err)
	}

	homeDirPath, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	zone.NewGlobal()
	defer zone.Close()

	menuItems := []internal.MenuItem{
		{Label: "Play Video", Mode: internal.NewOpenFileMode(homeDirPath)},
	}

	internal.MenuItems = menuItems

	var startModel tea.Model
	if *input == "" {
		startModel = internal.NewMenuMode()
	} else {
		startModel = internal.NewPlayMode(*input)
	}
	_, err = tea.NewProgram(startModel, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	if err != nil {
		panic(err.Error())
	}
}
