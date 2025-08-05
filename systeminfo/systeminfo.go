package systeminfo

import (
	"fmt"
	"github.com/shirou/gopsutil/v3/disk"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

type SystemInfo struct {
	OS           string  `json:"os"`
	CPUUsage     float64 `json:"cpuUsage"`
	MemoryUsage  float64 `json:"memoryUsage"`
	WSLInstalled bool    `json:"wslInstalled"`
	WSLIP        string  `json:"wslIp"`
	DiskFreeGB   float64 `json:"diskFreeGB"`
	DockerExist  bool    `json:"dockerExist"`
	IsBDUp       bool    `json:"isBDUp"`
	IsBackUp     bool    `json:"isBackUp"`
}

func runSilentCommand(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	//log.Printf("Start executing: command: %s: %s\n", name, strings.Join(args, " "))
	if runtime.GOOS == "windows" {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}
	out, err := cmd.CombinedOutput()
	//log.Printf("Output: %s", string(out))
	//log.Printf("Error: cmd.Run() failed with %s\n", err)
	return out, err
}

func GetOSVersion() string {
	switch runtime.GOOS {
	case "windows":
		out, err := runSilentCommand("cmd", "/C", "ver")
		if err == nil {
			return strings.TrimSpace(string(out))
		}
	case "linux":
		data, err := os.ReadFile("/etc/os-release")
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if strings.HasPrefix(line, "PRETTY_NAME=") {
					return strings.Trim(line[len("PRETTY_NAME="):], `"`)
				}
			}
		}
	case "darwin":
		out, err := runSilentCommand("sw_vers")
		if err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return runtime.GOOS
}

func GetSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{OS: GetOSVersion()}

	// CPU
	if p, err := cpu.Percent(0, false); err == nil && len(p) > 0 {
		info.CPUUsage = p[0]
	}

	// RAM
	if m, err := mem.VirtualMemory(); err == nil {
		info.MemoryUsage = m.UsedPercent
	}

	// Диск
	if usage, err := disk.Usage(`C:\`); err == nil {
		info.DiskFreeGB = float64(usage.Free) / (1024 * 1024 * 1024)
	}

	// WSL + IP
	if _, err := exec.LookPath("wsl"); err == nil {
		info.WSLInstalled = true
		out, err := runSilentCommand("wsl", "hostname", "-I")
		if err == nil {
			ip := strings.Fields(string(out))
			if len(ip) > 0 {
				info.WSLIP = ip[0]
			}
		}
	}

	// Docker в WSL
	info.DockerExist = false
	out, err := runSilentCommand("wsl", "-u", "root", "-e", "which", "docker")
	if err == nil && strings.Contains(string(out), "docker") {
		info.DockerExist = true
	}

	// Статус БД
	info.IsBDUp = false
	out, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker ps | grep YouTube")
	if err == nil && strings.Contains(string(out), "Up") {
		info.IsBDUp = true
	}

	// Статус backend
	info.IsBackUp = false
	out, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker ps | grep yss-backend")
	if err == nil && strings.Contains(string(out), "Up") {
		info.IsBackUp = true
	}

	return info, nil
}

func InstallDocker() error {
	if runtime.GOOS == "windows" {
		script := `$ProgressPreference='SilentlyContinue'; Invoke-WebRequest -UseBasicParsing \"https://desktop.docker.com/win/main/amd64/Docker Desktop Installer.exe\" -OutFile \"$env:TEMP\\DockerInstaller.exe\"; Start-Process \"$env:TEMP\\DockerInstaller.exe\" -ArgumentList \"/quiet\" -Wait`
		_, err := runSilentCommand("powershell", "-Command", script)
		return err
	} else {
		_, err := runSilentCommand("sh", "-c", "curl -fsSL https://get.docker.com -o get-docker.sh && sh get-docker.sh")
		return err
	}
}

func GetServiceLog() (string, error) {
	out, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker logs yss-backend")
	return string(out), err
}

func StartDB() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker start YouTube")
	return err
}

func StopDB() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker stop YouTube")
	return err
}

func RestartDB() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker restart YouTube")
	return err
}

func StartService() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker start yss-backend")
	return err
}

func StopService() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker stop yss-backend")
	return err
}

func RestartService() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "docker restart yss-backend")
	return err
}

func UpdateService() error {
	token := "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"
	repo := "github.com/Buttmoon/serverside_youtube.git"
	url := fmt.Sprintf("https://%s@%s", token, repo)
	dir := "/home/user/serverside_youtube"

	out, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("test -d %s && echo exists", dir))
	if err != nil || !strings.Contains(string(out), "exists") {
		_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("git clone %s %s", url, dir))
		if err != nil {
			return fmt.Errorf("ошибка при git clone: %w", err)
		}
		content, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("cat %s/.env.example", dir))
		if err != nil {
			return fmt.Errorf("ошибка при чтении .env.example: %w", err)
		}
		return fmt.Errorf("__OPEN_MODAL__:%s", content)
	} else {
		_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("cd %s && git pull", dir))
		if err != nil {
			return fmt.Errorf("ошибка при git pull: %w", err)
		}
	}
	return nil
}

func ReadEnv() (string, error) {
	out, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "cat /home/user/serverside_youtube/.env")
	return string(out), err
}

func InstallService() error {
	password := "Xz54%y9J5zkNcnE@XPy5ly"
	dbCommand := fmt.Sprintf(`docker run --name YouTube -p 5432:5432 -e POSTGRES_USER=youtube_user -e POSTGRES_PASSWORD='%s' -e POSTGRES_DB=youtube_db -d postgres:15.1`, password)
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", dbCommand)
	if err != nil {
		_ = StartDB()
	}

	dir := "/home/user/serverside_youtube"
	out, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("test -d %s && echo exists", dir))
	if err != nil || !strings.Contains(string(out), "exists") {
		return fmt.Errorf("Сервис не загружен: %w", err)
	}

	_, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("cd %s && chmod +x start.sh && ./start.sh", dir))
	if err != nil {
		return err
	}

	_, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", fmt.Sprintf("source %s/start.sh", dir))
	return err
}

func MigrateD() error {
	_, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", `docker exec yss-backend bash -c \"python manage.py migrate\"`)
	return err
}

func runPowerShellAdminCommand(command string) error {
	cmd := exec.Command("powershell", "-Command", command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("PowerShell command failed: %w, output: %s", err, string(output))
	}
	return nil
}

func SetupShell(info *SystemInfo) error {
	openForWSLCMD := "netsh interface portproxy add v4tov4 listenport=8000 listenaddress=127.0.0.1 connectport=8000 connectaddress=" + info.WSLIP
	if err := runPowerShellAdminCommand(openForWSLCMD); err != nil {
		return fmt.Errorf("ошибка выполнения команды 1: %w", err)
	}
	openPowerShellPortsCMD := "netsh interface portproxy add v4tov4 listenaddress=0.0.0.0 listenport=8000 connectaddress=127.0.0.1 connectport=8000"
	if err := runPowerShellAdminCommand(openPowerShellPortsCMD); err != nil {
		return fmt.Errorf("ошибка выполнения команды 2: %w", err)
	}
	allowHTTPCMD := `New-NetFirewallRule -DisplayName 'Allow Port 8000' -Direction Inbound -LocalPort 8000 -Protocol TCP -Action Allow`
	if err := runPowerShellAdminCommand(allowHTTPCMD); err != nil {
		return fmt.Errorf("ошибка выполнения команды 3: %w", err)
	}
	return nil
}

func SettingUpWsl() error {
	cmd := exec.Command("powershell", "-Command",
		`Start-Process "wsl.exe" -Verb RunAs -ArgumentList '--install',  -Wait`)

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", err)
	}

	out, err := runSilentCommand("wsl", "-u", "root", "bash", "-c", "for pkg in docker.io docker-doc docker-compose docker-compose-v2 podman-docker containerd runc; do sudo apt-get remove $pkg; done")
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", string(out))
	}
	out, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", `
		sudo apt-get update -y; 
		sudo apt-get install ca-certificates curl -y; 
		sudo install -m 0755 -d /etc/apt/keyrings; 
		sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc; 
		sudo chmod a+r /etc/apt/keyrings/docker.asc`)
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", string(out))
	}
	out, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", `echo \
	  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu \
	  $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}") stable" | \
	  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null`)
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", string(out))
	}
	out, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", "sudo apt-get update -y")
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", string(out))
	}
	out, err = runSilentCommand("wsl", "-u", "root", "bash", "-c", "sudo apt-get install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin -y")
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", string(out))
	}

	out, err = runSilentCommand("wsl", "--shutdown")
	if err != nil {
		return fmt.Errorf("Error in setting up WSL: %w", string(out))
	}
	return nil
}
