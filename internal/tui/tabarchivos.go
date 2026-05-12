package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *model) updateArchivosLogic(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.archPhase == ArchPhaseDirInput {
			if msg.String() == "enter" {
				m.scannedFiles = readDirFiles(m.dirInput.Value())
				m.syncFilesTable()
				m.archPhase = ArchPhaseFileSelect
			}
			m.dirInput, cmd = m.dirInput.Update(msg)
		} else {
			switch msg.String() {
			case "/": // Activar búsqueda
				m.filterInput.Focus()
				return textinput.Blink
			case "enter":
				if m.filterInput.Focused() {
					filter := strings.ToLower(m.filterInput.Value())
					if filter != "" {
						for i, f := range m.scannedFiles {
							if strings.Contains(strings.ToLower(f.Name), filter) {
								m.scannedFiles[i].Selected = true
							}
						}
						m.filterInput.SetValue("")
						m.filterInput.Blur()
						m.syncFilesTable()
					}
				}
			case "esc":
				if m.filterInput.Focused() {
					m.filterInput.Blur()
					m.filterInput.SetValue("")
					m.syncFilesTable()
				} else {
					m.archPhase = ArchPhaseDirInput
				}
			case "a": // Seleccionar todos
				if !m.filterInput.Focused() {
					for i := range m.scannedFiles {
						m.scannedFiles[i].Selected = true
					}
					m.syncFilesTable()
				}
			case "x": // Desmarcar todos
				if !m.filterInput.Focused() {
					for i := range m.scannedFiles {
						m.scannedFiles[i].Selected = false
					}
					m.syncFilesTable()
				}
			case " ": // Toggle individual manual
				if !m.filterInput.Focused() {
					idx := m.filesTable.Cursor()
					m.toggleSelectedFile(idx)
				}
			default:
				if m.filterInput.Focused() {
					m.filterInput, cmd = m.filterInput.Update(msg)
					m.syncFilesTable()
				} else {
					m.filesTable, cmd = m.filesTable.Update(msg)
				}
			}
		}
	}
	return cmd
}

func (m *model) syncFilesTable() {
	var rows []table.Row
	filter := strings.ToLower(m.filterInput.Value())
	for _, f := range m.scannedFiles {
		if filter == "" || strings.Contains(strings.ToLower(f.Name), filter) {
			check := "[ ]"
			if f.Selected {
				check = "[x]"
			}
			rows = append(rows, table.Row{check, f.Name})
		}
	}
	m.filesTable.SetRows(rows)
}

func (m *model) toggleSelectedFile(visualIdx int) {
	filter := strings.ToLower(m.filterInput.Value())
	visualCount := 0

	for i, f := range m.scannedFiles {
		if filter == "" || strings.Contains(strings.ToLower(f.Name), filter) {
			if visualCount == visualIdx {
				m.scannedFiles[i].Selected = !m.scannedFiles[i].Selected
				m.syncFilesTable()
				return
			}
			visualCount++
		}
	}
}

func (m *model) viewArchivos() string {
	if m.archPhase == ArchPhaseDirInput {
		instruccion := lipgloss.JoinVertical(lipgloss.Left,
			stepStyle.Render("> 1. Directorio Raíz:"), // Instrucción con color Guinda y Negrita
			instructionStyle.Render("Ingrese la ruta absoluta del directorio que contiene los archivos (M)."),
		)
		return lipgloss.JoinVertical(lipgloss.Left, instruccion, "", tableContainerStyle.Render(m.dirInput.View()), helpStyle.Render("\nENTER: Escanear Directorio"))
	}

	count := 0
	for _, f := range m.scannedFiles {
		if f.Selected {
			count++
		}
	}

	instruccion := lipgloss.JoinVertical(lipgloss.Left,
		stepStyle.Render(fmt.Sprintf("> 2. Selección de Archivos (%d Archivo(s) Seleccionado(s)):", count)),
		instructionStyle.Render("Busque o seleccione manualmente los archivos a validar."),
	)

	filterView := ""
	helpText := "ESPACIO: Marcar • a: Todos • x: Ninguno • /: Buscar\nESC: Cambiar Directorio • p: Procesar Lote"

	if m.filterInput.Focused() || m.filterInput.Value() != "" {
		filterView = "\n" + m.filterInput.View() + "\n"
	}
	if m.filterInput.Focused() {
		helpText = "ENTER: Seleccionar coincidentes (Conserva anteriores) • ESC: Cancelar búsqueda"
	}

	return lipgloss.JoinVertical(lipgloss.Left, instruccion, filterView, tableContainerStyle.Render(m.filesTable.View()), helpStyle.Render(helpText))
}
