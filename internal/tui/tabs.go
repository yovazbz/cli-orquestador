package tui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *model) updateModulosLogic(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.modFocusIdx == ModFocusTable {
			switch msg.String() {
			case "n":
				m.isEditingMod = false
				m.modFocusIdx = ModFocusName
				for i := range m.modInputs {
					m.modInputs[i].SetValue("")
				}
				m.modInputs[0].Focus()
				return textinput.Blink
			case "e":
				if len(m.modulos) > 0 {
					m.isEditingMod = true
					m.editingIdx = m.modulosTable.Cursor()
					m.modFocusIdx = ModFocusName
					mod := m.modulos[m.editingIdx]
					m.modInputs[0].SetValue(mod.Name)
					m.modInputs[1].SetValue(mod.Host)
					m.modInputs[2].SetValue(mod.MethodName)
					m.modInputs[0].Focus()
					return textinput.Blink
				}
			case "d", "delete":
				if len(m.modulos) > 0 {
					idx := m.modulosTable.Cursor()
					m.modulos = append(m.modulos[:idx], m.modulos[idx+1:]...)
					m.syncModulosTable()
				}
			default:
				m.modulosTable, cmd = m.modulosTable.Update(msg)
				cmds = append(cmds, cmd)
			}
		} else {
			switch msg.String() {
			case "esc":
				m.modFocusIdx = ModFocusTable
				for i := range m.modInputs {
					m.modInputs[i].Blur()
				}
			case "tab", "enter":
				if msg.String() == "enter" && m.modFocusIdx == ModFocusMethod {
					newMod := ModuleConfig{
						Name:       m.modInputs[0].Value(),
						Host:       m.modInputs[1].Value(),
						MethodName: m.modInputs[2].Value(),
					}
					if m.isEditingMod {
						m.modulos[m.editingIdx] = newMod
					} else {
						m.modulos = append(m.modulos, newMod)
					}
					m.syncModulosTable()
					m.modFocusIdx = ModFocusTable
					for i := range m.modInputs {
						m.modInputs[i].Blur()
					}
				} else if msg.String() == "tab" || msg.String() == "enter" {
					m.modInputs[m.modFocusIdx-1].Blur()
					m.modFocusIdx++
					if m.modFocusIdx > ModFocusMethod {
						m.modFocusIdx = ModFocusName
					}
					m.modInputs[m.modFocusIdx-1].Focus()
					return textinput.Blink
				}
			default:
				m.modInputs[m.modFocusIdx-1], cmd = m.modInputs[m.modFocusIdx-1].Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	}
	return tea.Batch(cmds...)
}

func (m *model) syncModulosTable() {
	var rows []table.Row
	for _, mod := range m.modulos {
		rows = append(rows, table.Row{mod.Name, mod.Host, mod.MethodName})
	}
	m.modulosTable.SetRows(rows)
}

func (m *model) viewModulos() string {
	if m.modFocusIdx == ModFocusTable {
		instruccion := lipgloss.JoinVertical(lipgloss.Left,
			stepStyle.Render("> 1. Gestor de Conexiones gRPC:"), // Guinda y Negrita
			instructionStyle.Render("Administre los módulos y endpoints a procesar."),
		)
		return lipgloss.JoinVertical(lipgloss.Left, instruccion, "", tableContainerStyle.Render(m.modulosTable.View()), helpStyle.Render("n: Nuevo Módulo • e: Editar • d: Eliminar • p: Procesar Lote"))
	}

	formTitle := "--- REGISTRO DE MÓDULO ---"
	if m.isEditingMod {
		formTitle = "--- ACTUALIZACIÓN DE MÓDULO ---"
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(colorDorado).Bold(true).Render(formTitle),
		"\n"+m.modInputs[0].View(),
		m.modInputs[1].View(),
		m.modInputs[2].View(),
		helpStyle.Render("\nTAB/ENTER: Siguiente/Guardar • ESC: Cancelar"),
	)
}
