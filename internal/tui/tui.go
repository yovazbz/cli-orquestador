package tui

import (
	"os"
	"path/filepath"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

type sessionState int

const (
	TabArchivos sessionState = iota
	TabModulos
	TabResultados
)

const (
	ArchPhaseDirInput = iota
	ArchPhaseFileSelect
)

const (
	ModFocusTable = iota
	ModFocusName
	ModFocusHost
	ModFocusMethod
)

type FileItem struct {
	Name     string
	FullPath string
	Selected bool
}

// applyCustomTableStyles sobrescribe los colores por defecto de bubbletea/table
func applyCustomTableStyles(t *table.Model) {
	s := table.DefaultStyles()

	// Cabecera en Dorado
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(colorDorado).
		BorderBottom(true).
		Foreground(colorDorado).
		Bold(true)

	// Fila Seleccionada en Guinda
	s.Selected = s.Selected.
		Foreground(colorBlanco).
		Background(colorGuinda).
		Bold(false)

	t.SetStyles(s)
}

// applyCustomInputStyles estiliza los textinputs con la paleta de gobierno
func applyCustomInputStyles(ti *textinput.Model) {
	ti.PromptStyle = lipgloss.NewStyle().Foreground(colorDorado).Bold(true)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(colorGuinda)
	ti.TextStyle = lipgloss.NewStyle().Foreground(colorBlanco)
}

func InitialModel() model {
	// --- Tab 1: Archivos ---
	di := textinput.New()
	di.Placeholder = "C:\\ruta\\a\\mis\\pedimentos"
	di.Width = 80
	di.Prompt = "▶ Ruta: "
	applyCustomInputStyles(&di)
	di.Focus()

	fi := textinput.New()
	fi.Prompt = "🔍 Buscar Archivo: "
	applyCustomInputStyles(&fi)

	fCols := []table.Column{
		{Title: "[ ]", Width: 5},
		{Title: "Nombre del Archivo Escaneado", Width: 70},
	}
	fTable := table.New(table.WithColumns(fCols), table.WithFocused(true), table.WithHeight(6))
	applyCustomTableStyles(&fTable)

	// --- Tab 2: Módulos ---
	modulosBase := []ModuleConfig{
		{Name: "Permisos", Host: "localhost:50054", MethodName: "/permisos.PermisoService/Permisos"},
		{Name: "DTA", Host: "localhost:50055", MethodName: "/sivain.DTAService/DTA"},
	}
	modCols := []table.Column{
		{Title: "Nombre", Width: 15}, {Title: "Host", Width: 20}, {Title: "Método", Width: 35},
	}
	modTable := table.New(table.WithColumns(modCols), table.WithRows(buildModRows(modulosBase)), table.WithFocused(true), table.WithHeight(6))
	applyCustomTableStyles(&modTable)

	var inputs []textinput.Model = make([]textinput.Model, 3)
	for i := range inputs {
		inputs[i] = textinput.New()
		applyCustomInputStyles(&inputs[i])
	}
	inputs[0].Prompt = "Nombre: "
	inputs[0].Placeholder = "Ej: DTA Service"
	inputs[1].Prompt = "Host:   "
	inputs[1].Placeholder = "localhost:5005X"
	inputs[2].Prompt = "Método: "
	inputs[2].Placeholder = "/paquete.Servicio/Metodo"

	// --- Tab 3: Resultados ---
	resCols := []table.Column{
		{Title: "Archivo", Width: 20},
		{Title: "Nombre", Width: 15},
		{Title: "Host", Width: 15},
		{Title: "Método", Width: 20},
		{Title: "Estado", Width: 10},
	}
	resTable := table.New(table.WithColumns(resCols), table.WithFocused(true), table.WithHeight(6))
	applyCustomTableStyles(&resTable)

	sri := textinput.New()
	sri.Prompt = "🔍 Filtrar Resultado: "
	applyCustomInputStyles(&sri)

	// --- Componentes Gráficos Institucionales ---
	gr, _ := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"))

	// Barra de progreso institucional (Fondo dorado, llenado Verde)
	pb := progress.New(
		progress.WithSolidFill(string(colorVerde)),
		progress.WithoutPercentage(),
	)

	return model{
		state:        TabArchivos,
		archPhase:    ArchPhaseDirInput,
		dirInput:     di,
		filterInput:  fi,
		filesTable:   fTable,
		modulosTable: modTable,
		modulos:      modulosBase,
		modInputs:    inputs,
		modFocusIdx:  ModFocusTable,
		resultTable:  resTable,
		searchResInp: sri,
		viewport:     viewport.New(90, 15),
		progressBar:  pb,
		glamourRndr:  gr,
		//headerMD:     renderedHeader,
	}
}

func readDirFiles(dir string) []FileItem {
	var items []FileItem
	entries, err := os.ReadDir(dir)
	if err != nil {
		return items
	}
	for _, e := range entries {
		if !e.IsDir() {
			items = append(items, FileItem{
				Name:     e.Name(),
				FullPath: filepath.Join(dir, e.Name()),
				Selected: false,
			})
		}
	}
	return items
}

func buildFileRows(files []FileItem) []table.Row {
	var rows []table.Row
	for _, f := range files {
		check := "[ ]"
		if f.Selected {
			check = "[x]"
		}
		rows = append(rows, table.Row{check, f.Name})
	}
	return rows
}

func buildModRows(mods []ModuleConfig) []table.Row {
	var rows []table.Row
	for _, m := range mods {
		rows = append(rows, table.Row{m.Name, m.Host, m.MethodName})
	}
	return rows
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.width, m.height = msg.Width-h, msg.Height-v
		m.viewport.Width = m.width - 4
		m.viewport.Height = m.height - 12
		m.progressBar.Width = m.width - 10

	// Cuando termina un archivo, actualizamos tabla y progreso
	case fileProcessedMsg:
		m.processedFiles++
		m.resultados = append(m.resultados, msg.Rows...)
		m.syncResultsTable()

		// Cálculo real
		porcentaje := float64(m.processedFiles) / float64(m.totalFiles)
		cmdPB := m.progressBar.SetPercent(porcentaje)

		var cmdNext tea.Cmd
		if m.processedFiles < m.totalFiles {
			// Aún faltan archivos, procesar el siguiente en la cola
			cmdNext = processSingleFileCmd(m.filesToProcess[m.processedFiles], m.modulos)
			return m, tea.Batch(cmdPB, cmdNext)
		} else {
			// Terminamos todo
			m.isProcessing = false
			return m, cmdPB
		}

	case progress.FrameMsg:
		progressModel, cmdPB := m.progressBar.Update(msg)
		m.progressBar = progressModel.(progress.Model)
		return m, cmdPB

	case tea.KeyMsg:
		// Modal Global
		if m.showDetail {
			switch msg.String() {
			case "esc":
				m.showDetail = false
				m.copyFeedback = ""
				return m, nil
			case "c", "C":
				selectedRow := m.resultTable.Cursor()
				if selectedRow >= 0 && selectedRow < len(m.resultados) {
					if err := clipboard.WriteAll(m.resultados[selectedRow].Detalle); err == nil {
						m.copyFeedback = "¡JSON copiado al portapapeles! ✓"
					} else {
						m.copyFeedback = "Error al copiar :("
					}
				}
				return m, nil
			default:
				m.viewport, cmd = m.viewport.Update(msg)
				return m, cmd
			}
		}

		isTyping := (m.state == TabArchivos && (m.archPhase == ArchPhaseDirInput || m.filterInput.Focused())) ||
			(m.state == TabModulos && m.modFocusIdx != ModFocusTable) ||
			(m.state == TabResultados && m.searchResInp.Focused())

		if !isTyping {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "right":
				if m.state < TabResultados {
					m.state++
				}
			case "left":
				if m.state > TabArchivos {
					m.state--
				}
			case "1":
				m.state = TabArchivos
			case "2":
				m.state = TabModulos
			case "3":
				m.state = TabResultados
			case "p":
				var toProcess []string
				for _, f := range m.scannedFiles {
					if f.Selected {
						toProcess = append(toProcess, f.FullPath)
					}
				}
				if len(toProcess) > 0 && !m.isProcessing {
					// Inicializamos el progreso real
					m.filesToProcess = toProcess
					m.totalFiles = len(toProcess)
					m.processedFiles = 0
					m.resultados = []ResultRow{} // Limpiar previos
					m.syncResultsTable()

					m.isProcessing = true
					m.state = TabResultados
					m.progressBar.SetPercent(0)

					// Lanzamos SOLO el primer archivo
					return m, processSingleFileCmd(m.filesToProcess[0], m.modulos)
				}
			}
		} else {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		}
	}

	// Delegación de Tabs igual...
	switch m.state {
	case TabArchivos:
		cmd = m.updateArchivosLogic(msg)
	case TabModulos:
		cmd = m.updateModulosLogic(msg)
	case TabResultados:
		cmd = m.updateResultadosLogic(msg)
	}

	return m, cmd
}

func (m model) View() string {
	mainStyle := docStyle.MaxWidth(m.width).MaxHeight(m.height)

	// Construcción del Banner Dinámico con Lipgloss
	bannerTop := headerTopStyle.Width(m.width).Render("🏛️     O R Q U E S T A D O R	 D E	 P E D I M E N T O S    🏛️")
	bannerBottom := headerBottomStyle.Width(m.width).Render(" | Sistema de Validación de Información Aduanero (SIVAIN) | ")
	institucionalBanner := lipgloss.JoinVertical(lipgloss.Left, bannerTop, bannerBottom, "")

	if m.showDetail {
		footer := helpStyle.Render("↑/↓: Navegar • c: Copiar JSON • ESC: Cerrar Detalle")

		if m.copyFeedback != "" {
			feedbackMsg := lipgloss.NewStyle().Foreground(colorVerde).Bold(true).Render(m.copyFeedback)
			footer = lipgloss.JoinHorizontal(lipgloss.Left, feedbackMsg, "  ", footer)
		}

		return mainStyle.Render(lipgloss.JoinVertical(lipgloss.Left,
			institucionalBanner,
			windowStyle.Render(m.viewport.View()),
			footer,
		))
	}

	// Renderizado de TABS
	tabs := []string{"1. Archivos (Directorio)", "2. Módulos (SIVAIN)", "3. Monitoreo"}
	var renderedTabs []string
	for i, t := range tabs {
		if sessionState(i) == m.state {
			renderedTabs = append(renderedTabs, activeTabStyle.Render(t))
		} else {
			renderedTabs = append(renderedTabs, inactiveTabStyle.Render(t))
		}
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)

	var content string
	switch m.state {
	case TabArchivos:
		content = m.viewArchivos()
	case TabModulos:
		content = m.viewModulos()
	case TabResultados:
		content = m.viewResultados()
	}

	return mainStyle.Render(lipgloss.JoinVertical(lipgloss.Left, institucionalBanner, row, "\n", content))
}
