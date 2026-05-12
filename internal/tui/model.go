package tui

import (
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/glamour"
)

type SortMode int

const (
	SortByFile SortMode = iota
	SortByModule
)

type model struct {
	width, height int
	state         sessionState

	// Tab 1: Archivos
	archPhase    int
	dirInput     textinput.Model
	filterInput  textinput.Model
	scannedFiles []FileItem
	filesTable   table.Model

	// Tab 2: Módulos
	modulosTable table.Model
	modulos      []ModuleConfig
	modInputs    []textinput.Model
	modFocusIdx  int
	isEditingMod bool
	editingIdx   int

	// Tab 3: Monitoreo y Progreso Real
	resultTable    table.Model
	resultados     []ResultRow
	searchResInp   textinput.Model
	sortMode       SortMode
	isProcessing   bool
	showDetail     bool
	filesToProcess []string // Cola real de archivos
	processedFiles int      // Archivos completados
	totalFiles     int      // Total a procesar

	// Utilidades
	viewport     viewport.Model
	progressBar  progress.Model
	glamourRndr  *glamour.TermRenderer
	copyFeedback string
}
