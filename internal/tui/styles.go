package tui

import "github.com/charmbracelet/lipgloss"

// --- Paleta de Colores Oficial (Gobierno de México) ---
var (
	colorGuinda = lipgloss.Color("#9D2449") // Color principal Institucional
	colorDorado = lipgloss.Color("#D4C19C") // Color secundario / Acentos / Textos resaltados
	colorVerde  = lipgloss.Color("#285C4D") // Color de éxito / Aprobación
	colorGris   = lipgloss.Color("#B38E5D") // Dorado oscuro para textos inactivos/ayuda
	colorOscuro = lipgloss.Color("#121212") // Fondo de contraste
	colorBlanco = lipgloss.Color("#FFFFFF")

	docStyle = lipgloss.NewStyle().Margin(1, 2)

	// Estilos de Encabezados
	headerTopStyle    = lipgloss.NewStyle().Background(colorDorado).Foreground(colorDorado).Align(lipgloss.Center).Bold(true)
	headerBottomStyle = lipgloss.NewStyle().Background(colorGuinda).Foreground(colorBlanco).Align(lipgloss.Center)

	// Estilos de Pestañas
	activeTabStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder(), true).BorderForeground(colorGuinda).Background(colorGuinda).Foreground(colorBlanco).Padding(0, 2).Bold(true)
	inactiveTabStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder(), true).BorderForeground(colorGris).Foreground(colorGris).Padding(0, 2)

	// Estilos de Contenedores y Tablas
	tableContainerStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(colorDorado).Padding(0, 1)
	windowStyle         = lipgloss.NewStyle().Border(lipgloss.DoubleBorder()).BorderForeground(colorGuinda).Padding(1, 2)

	// Estilos de Texto de ayuda e instrucciones
	helpStyle        = lipgloss.NewStyle().Foreground(colorGris).MarginTop(1).Italic(true)
	successStyle     = lipgloss.NewStyle().Foreground(colorVerde).Bold(true)
	stepStyle        = lipgloss.NewStyle().Foreground(colorGuinda).Bold(true)
	instructionStyle = lipgloss.NewStyle().Foreground(colorDorado)
)
