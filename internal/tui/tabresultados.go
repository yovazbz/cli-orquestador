package tui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *model) updateResultadosLogic(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "f": // Buscar por nombre de archivo
			m.searchResInp.Focus()
			return textinput.Blink
		case "o": // Cambiar ordenamiento
			if m.sortMode == SortByFile {
				m.sortMode = SortByModule
			} else {
				m.sortMode = SortByFile
			}
			m.syncResultsTable()
		case "esc":
			if m.searchResInp.Focused() {
				m.searchResInp.Blur()
				m.searchResInp.SetValue("")
				m.syncResultsTable()
			}
		case "enter":
			if !m.searchResInp.Focused() {
				// Obtener la fila seleccionada visualmente (sin importar orden o filtro)
				row := m.resultTable.SelectedRow()
				if row != nil {
					archivoVisual := row[0]
					moduloVisual := row[1]
					hostVisual := row[2]

					// Buscar el resultado original exacto
					for _, res := range m.resultados {
						if filepath.Base(res.Archivo) == archivoVisual && res.ModuloNombre == moduloVisual && res.ModuloHost == hostVisual {
							mdStr := fmt.Sprintf(`
## Detalle de Validación Aduanera

**Archivo Procesado:**
`+"`\n%s\n`"+`

**Servicio (Módulo):**
`+"`\n%s\n`"+`

**Ruta de Enlace:**
`+"`\n%s%s\n`"+`

**Estado Final:** %s

---
### 📄 Respuesta Consolidada del Sistema
`+"```json\n%s\n```",
								res.Archivo, res.ModuloNombre, res.ModuloHost, res.ModuloMetodo, res.Status, res.Detalle)

							renderizado, _ := m.glamourRndr.Render(mdStr)
							m.showDetail = true
							m.copyFeedback = ""
							m.viewport.SetContent(renderizado)
							break
						}
					}
				}
			} else {
				// Si estaba escribiendo en el buscador y da enter, quitamos el foco
				m.searchResInp.Blur()
			}
		default:
			if m.searchResInp.Focused() {
				m.searchResInp, cmd = m.searchResInp.Update(msg)
				m.syncResultsTable()
			} else {
				m.resultTable, cmd = m.resultTable.Update(msg)
			}
		}
	}
	return cmd
}

func (m *model) syncResultsTable() {
	filter := strings.ToLower(m.searchResInp.Value())
	var filtered []ResultRow

	for _, r := range m.resultados {
		if filter == "" || strings.Contains(strings.ToLower(filepath.Base(r.Archivo)), filter) {
			filtered = append(filtered, r)
		}
	}

	// Ordenamiento dinámico
	sort.Slice(filtered, func(i, j int) bool {
		if m.sortMode == SortByModule {
			if filtered[i].ModuloNombre == filtered[j].ModuloNombre {
				return filepath.Base(filtered[i].Archivo) < filepath.Base(filtered[j].Archivo)
			}
			return filtered[i].ModuloNombre < filtered[j].ModuloNombre
		}
		return filepath.Base(filtered[i].Archivo) < filepath.Base(filtered[j].Archivo)
	})

	var rows []table.Row
	for _, r := range filtered {
		rows = append(rows, table.Row{
			filepath.Base(r.Archivo),
			r.ModuloNombre,
			r.ModuloHost,
			r.ModuloMetodo,
			r.Status,
		})
	}
	m.resultTable.SetRows(rows)
}

func (m *model) viewResultados() string {
	// Limpieza de ruta de la tabla
	sortText := "Por Archivo"
	if m.sortMode == SortByModule {
		sortText = "Por Módulo"
	}

	var encabezado string
	if m.isProcessing {
		// Mientras procesa, muestra qué archivo va y la barra dinámica, y DEBAJO la tabla actualizándose en vivo
		encabezado = lipgloss.JoinVertical(lipgloss.Left,
			stepStyle.Render(fmt.Sprintf("> Procesando Archivo %d de %d...", m.processedFiles+1, m.totalFiles)),
			"\n"+m.progressBar.View()+"\n",
		)
	} else {
		encabezado = lipgloss.JoinVertical(lipgloss.Left,
			stepStyle.Render("> 1. Registro Final:"), // Guinda y Negrita
			instructionStyle.Render("Resultados de las validaciones de los Módulos Configurados."),
		)
	}

	searchView := ""
	if m.searchResInp.Focused() || m.searchResInp.Value() != "" {
		searchView = "\n" + m.searchResInp.View() + "\n"
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		encabezado,
		searchView,
		tableContainerStyle.Render(m.resultTable.View()),
		helpStyle.Render(fmt.Sprintf("ENTER: Ver Detalle JSON • f: Buscar • o: Ordenar (%s)", sortText)),
	)
}
