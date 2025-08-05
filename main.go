package main

import (
	"embed"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

//func runPowerShellAdminCommand(command string) error {
//	cmd := exec.Command("powershell", "-Command", command)
//	output, err := cmd.CombinedOutput()
//	if err != nil {
//		return fmt.Errorf("PowerShell command failed: %w, output: %s", err, string(output))
//	}
//	return nil
//}

func main() {
	//allowHTTPCMD := `New-NetFirewallRule -DisplayName 'Allow Port 8000' -Direction Inbound -LocalPort 8000 -Protocol TCP -Action Allow`
	//if err := runPowerShellAdminCommand(allowHTTPCMD); err != nil {
	//	fmt.Println("ошибка выполнения команды 3: %w", err)
	//}

	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "ys",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
