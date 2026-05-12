package tui

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"sync"

	"orquestador_p/internal/grpcclient"

	tea "github.com/charmbracelet/bubbletea"
)

type ModuleConfig struct {
	Name       string
	Host       string
	MethodName string
}

type ResultRow struct {
	Archivo      string
	ModuloNombre string
	ModuloHost   string
	ModuloMetodo string
	Status       string
	Detalle      string
}

// Mensaje cuando termina UN solo archivo
type fileProcessedMsg struct {
	Rows []ResultRow
}

// processSingleFileCmd ejecuta validaciones para UN SOLO archivo
func processSingleFileCmd(archivo string, modulos []ModuleConfig) tea.Cmd {
	return func() tea.Msg {
		urlSintactico := "https://prevalidador.appsrvr.dev/validacion-sintactica"
		urlLegacy := "https://prevalidador-api.appsrvr.dev/nor-contribucion"

		var resultadosFinales []ResultRow

		nombreBase := filepath.Base(archivo)

		resultadoSintactica, err := grpcclient.ProcessRestSintactica(urlSintactico, archivo)
		if err != nil {
			resultadosFinales = append(resultadosFinales, ResultRow{
				Archivo: nombreBase, ModuloNombre: "Sintáctica", ModuloHost: "REST", ModuloMetodo: "POST",
				Status: "Error", Detalle: err.Error(),
			})
			return fileProcessedMsg{Rows: resultadosFinales}
		}

		dataNode, ok := resultadoSintactica["data"].(map[string]interface{})
		if !ok {
			dataNode = resultadoSintactica
		}

		resultadoArr, ok := dataNode["Resultado"].([]interface{})
		if !ok || len(resultadoArr) == 0 {
			return fileProcessedMsg{Rows: resultadosFinales}
		}

		catalogoTCambios, _ := grpcclient.ProcessLegacyTCambio(urlLegacy, archivo)

		for _, resItem := range resultadoArr {
			resMap := resItem.(map[string]interface{})
			documento, ok := resMap["Documento"].(map[string]interface{})
			if !ok {
				continue
			}

			inicioPed := documento["InicioPed"].(map[string]interface{})
			numeroPedStr := strconv.FormatFloat(inicioPed["NumeroPed"].(float64), 'f', 0, 64)

			if extras, existe := catalogoTCambios[numeroPedStr]; existe {
				if tcambio, ok := extras["TCambio"]; ok {
					documento["TCambio"] = tcambio
				}
				if dta, ok := extras["DtaPartidas"]; ok {
					documento["DtaPartidas"] = dta
				}
			}

			var wg sync.WaitGroup
			var mu sync.Mutex

			for _, mod := range modulos {
				wg.Add(1)
				go func(m ModuleConfig, doc map[string]interface{}) {
					defer wg.Done()
					res, errMod := grpcclient.ProcessDynamicModule(m.Host, m.MethodName, doc)

					mu.Lock()
					defer mu.Unlock()

					status := "Éxito"
					detalleStr := ""
					if errMod != nil {
						status = "Error"
						detalleStr = fmt.Sprintf("Error de conexión:\n%v", errMod)
					} else {
						jsonRes, _ := json.MarshalIndent(res, "", "  ")
						detalleStr = string(jsonRes)
					}

					resultadosFinales = append(resultadosFinales, ResultRow{
						Archivo:      nombreBase, // Asegura que solo vaya el nombre
						ModuloNombre: m.Name,
						ModuloHost:   m.Host,
						ModuloMetodo: m.MethodName,
						Status:       status,
						Detalle:      detalleStr,
					})
				}(mod, documento)
			}
			wg.Wait()
		}

		return fileProcessedMsg{Rows: resultadosFinales}
	}
}
