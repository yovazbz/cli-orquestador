package main

import (
	"fmt"
	"os"

	"orquestador_p/internal/tui" // Ajusta este path a tu módulo real

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "orquestador",
	Short: "Orquestador de pruebas interactivo para servicios gRPC",
	Long:  `Un orquestador CLI interactivo que permite validar archivos de pedimentos contra validadores sintácticos REST y módulos dinámicos gRPC.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Iniciar la aplicación Bubble Tea
		p := tea.NewProgram(tui.InitialModel(), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error iniciando TUI: %v\n", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
