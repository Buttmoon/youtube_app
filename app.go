package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"ys/systeminfo"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) GetInfo() (*systeminfo.SystemInfo, error) {
	return systeminfo.GetSystemInfo()
}

func (a *App) InstallDocker() error {
	return systeminfo.InstallDocker()
}

func (a *App) GetServiceLog() string {
	log, err := systeminfo.GetServiceLog()
	if err != nil {
		return fmt.Sprintf("Ошибка: %v", err)
	}
	return log
}

func (a *App) StartDB() error {
	return systeminfo.StartDB()
}

func (a *App) StopDB() error {
	return systeminfo.StopDB()
}

func (a *App) RestartDB() error {
	return systeminfo.RestartDB()
}

func (a *App) StartService() error {
	return systeminfo.StartService()
}

func (a *App) StopService() error {
	return systeminfo.StopService()
}

func (a *App) RestartService() error {
	return systeminfo.RestartService()
}

func (a *App) UpdateService() error {
	return systeminfo.UpdateService()
}

func (a *App) SaveEnv(content string) error {
	escaped := strings.ReplaceAll(content, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, "`", "\\`")
	escaped = strings.ReplaceAll(escaped, "$", "\\$")

	// Создаем команду, которая сохранит файл в WSL
	cmdStr := fmt.Sprintf("echo \"%s\" > /home/user/serverside_youtube/.env", escaped)

	cmd := exec.Command("wsl", "-u", "root", "bash", "-c", cmdStr)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ошибка при сохранении .env: %v\n%s", err, string(out))
	}

	return nil
}

func (a *App) GetEnvContent() (string, error) {
	return systeminfo.ReadEnv()
}

func (a *App) InstallService() error {
	return systeminfo.InstallService()
}

func (a *App) MigrateData() error {
	return systeminfo.MigrateD()
}

func (a *App) SetupPowershell(content systeminfo.SystemInfo) error {
	return systeminfo.SetupShell(&content)
}

func (a *App) SettingUpWsl() error {
	return systeminfo.SettingUpWsl()
}

func (a *App) CheckForUpdate() error {
	return systeminfo.CheckForUpdate()
}
