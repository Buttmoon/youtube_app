package systeminfo

import (
	"fmt"
	"github.com/shirou/gopsutil/v3/disk"
	"os"
	"os/exec"
	"runtime"
	"strings"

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

func GetOSVersion() string {
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("cmd", "/C", "ver").Output()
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
		out, err := exec.Command("sw_vers").Output()
		if err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return runtime.GOOS // fallback
}

func GetSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{OS: GetOSVersion()}

	if p, err := cpu.Percent(0, false); err == nil && len(p) > 0 {
		info.CPUUsage = p[0]
	}
	if m, err := mem.VirtualMemory(); err == nil {
		info.MemoryUsage = m.UsedPercent
	}

	usage, err := disk.Usage(`C:\`)
	if err == nil {
		// Свободно в гигабайтах
		info.DiskFreeGB = float64(usage.Free) / (1024 * 1024 * 1024)
	}

	if _, err := exec.LookPath("wsl"); err == nil {
		info.WSLInstalled = true
		cmd := exec.Command("wsl", "hostname", "-I")
		out, err := cmd.Output()
		if err == nil {
			ip := strings.Fields(string(out))
			if len(ip) > 0 {
				info.WSLIP = ip[0]
			}
		}
	}

	info.DockerExist = false
	cmd := exec.Command("wsl", "-e", "which", "docker")
	out, err := cmd.Output()
	if err == nil {
		if strings.Contains(string(out), "usr/bin/docker") {
			info.DockerExist = true
		}
	}
	info.IsBDUp = false
	cmd = exec.Command("wsl", "bash", "-c", "docker ps | grep YouTube")
	out, err = cmd.Output()
	if err == nil {
		status := strings.TrimSpace(string(out))
		if strings.Contains(status, "Up") {
			info.IsBDUp = true
		}
	}

	info.IsBackUp = false
	cmd = exec.Command("wsl", "-e", "bash", "-c", "docker ps | grep yss-backend")
	out, err = cmd.Output()
	if err == nil {
		status := strings.TrimSpace(string(out))
		if strings.Contains(status, "Up") {
			info.IsBackUp = true
		}
	}
	return info, nil
}

func InstallDocker() error {
	if runtime.GOOS == "windows" {
		psScript := `
$ProgressPreference = 'SilentlyContinue'
Invoke-WebRequest -UseBasicParsing "https://desktop.docker.com/win/main/amd64/Docker Desktop Installer.exe" -OutFile "$env:TEMP\DockerInstaller.exe"
Start-Process "$env:TEMP\DockerInstaller.exe" -ArgumentList "/quiet" -Wait
`
		cmd := exec.Command("powershell", "-Command", psScript)
		return cmd.Run()
	} else {
		cmd := exec.Command("sh", "-c", "curl -fsSL https://get.docker.com -o get-docker.sh && sh get-docker.sh")
		return cmd.Run()
	}
}

func GetServiceLog() (string, error) {
	cmd := exec.Command("wsl", "bash", "-c", "docker logs yss-backend")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ошибка получения лога: %w\n%s", err, string(out))
	}
	return string(out), nil
}

func StartDB() error {
	cmd := exec.Command("wsl", "bash", "-c", "docker start YouTube")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Ошибка при запуске команды: %v\n", err)
	}
	return nil
}

func StopDB() error {
	cmd := exec.Command("wsl", "bash", "-c", "docker stop YouTube")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Ошибка при запуске команды: %v\n", err)
	}
	return nil
}

func RestartDB() error {
	cmd := exec.Command("wsl", "bash", "-c", "docker restart YouTube")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Ошибка при запуске команды: %v\n", err)
	}
	return nil
}

func StartService() error {
	cmd := exec.Command("wsl", "bash", "-c", "docker start yss-backend")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Ошибка при запуске команды: %v\n", err)
	}
	return nil
}

func StopService() error {
	cmd := exec.Command("wsl", "bash", "-c", "docker stop yss-backend")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Ошибка при запуске команды: %v\n", err)
	}
	return nil
}

func RestartService() error {
	cmd := exec.Command("wsl", "bash", "-c", "docker restart yss-backend")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Ошибка при запуске команды: %v\n", err)
	}
	return nil
}

func UpdateService() error {
	testToken := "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"
	url := "github.com/Buttmoon/serverside_youtube.git"
	fullUrl := "https://" + testToken + "@" + url

	dir := "/home/user/serverside_youtube"
	checkCmd := exec.Command("wsl", "bash", "-c", fmt.Sprintf("test -d %s && echo exists", dir))
	out, err := checkCmd.Output()
	if err != nil || !strings.Contains(string(out), "exists") {
		gitRepo := fmt.Sprintf("git clone %s /home/user/serverside_youtube", fullUrl)
		cloneCmd := exec.Command("wsl", "bash", "-c", gitRepo)
		if err := cloneCmd.Run(); err != nil {
			return fmt.Errorf("ошибка при git clone: %w", err)
		}
		print("Tama")

		editCmd := exec.Command("wsl", "bash", "-c", "cat /home/user/serverside_youtube/.env.example")
		content, err := editCmd.Output()
		if err != nil {
			return fmt.Errorf("ошибка при чтении .env.example: %w", err)
		}

		return fmt.Errorf("__OPEN_MODAL__:%s", content)
	} else {

		pullCmd := exec.Command("wsl", "bash", "-c", "cd /home/user/serverside_youtube && git pull")
		if err := pullCmd.Run(); err != nil {
			return fmt.Errorf("ошибка при git pull: %w", err)
		}
	}

	return nil
}

func ReadEnv() (string, error) {
	cmd := exec.Command("wsl", "--exec", "bash", "-c", "cat /home/user/serverside_youtube/.env")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать .env: %w", err)
	}
	return string(out), nil
}

func InstallService() error {
	password := "Xz54%y9J5zkNcnE@XPy5ly"
	bashCommand := fmt.Sprintf(
		`docker run \
--name YouTube \
-p 5432:5432 \
-e POSTGRES_USER=youtube_user \
-e POSTGRES_PASSWORD='%s' \
-e POSTGRES_DB=youtube_db \
-d postgres:15.1`, password)

	cmd := exec.Command("wsl", "bash", "-c", bashCommand)
	_, err := cmd.Output()
	if err != nil {
		err = StartDB()
		if err != nil {
			return err
		}
	}
	dir := "/home/user/serverside_youtube"
	checkCmd := exec.Command("wsl", "bash", "-c", fmt.Sprintf("test -d %s && echo exists", dir))
	out, err := checkCmd.Output()
	if err != nil || !strings.Contains(string(out), "exists") {
		return fmt.Errorf("Сервис не загружен: %w", err)
	}
	chmodCmd := exec.Command("wsl", "bash", "-c", fmt.Sprintf("chmod +x %s/start.sh", dir))
	_, err = chmodCmd.Output()
	if err != nil {
		return err
	}
	command := fmt.Sprintf("source %s/start.sh", dir)
	startCmd := exec.Command("wsl", "bash", "-c", command)
	_, _ = startCmd.Output()
	return nil
}

func MigrateD() error {
	migrateCommand := `docker exec yss-backend bash -c "python manage.py migrate"`

	cmd := exec.Command("wsl", "bash", "-c", migrateCommand)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ошибка миграции: %v\n%s", err, output)
	}

	return nil
}

func runPowerShellAdminCommand(command string) error {
	cmd := exec.Command("powershell",
		"-Command",
		fmt.Sprintf(`Start-Process powershell -Verb RunAs -ArgumentList '-NoExit','-Command','%s'`, command))

	return cmd.Run()
}

func SetupShell() error {
	ipBytes, err := exec.Command("wsl", "bash", "-c", "hostname -I | awk '{print $1}'").Output()
	if err != nil {
		panic(fmt.Errorf("ошибка при получении IP из WSL: %w", err))
	}
	ip := strings.TrimSpace(string(ipBytes))
	fmt.Println("IP из WSL:", ip)

	cmd1 := `netsh interface portproxy add v4tov4 listenaddress=0.0.0.0 listenport=8000 connectaddress=127.0.0.1 connectport=8000 protocol=tcp`
	fmt.Println("Выполняем:", cmd1)
	if err := runPowerShellAdminCommand(cmd1); err != nil {
		panic(fmt.Errorf("ошибка выполнения команды 1: %w", err))
	}

	cmd2 := `New-NetFirewallRule -DisplayName "Allow Port 8000" -Direction Inbound -LocalPort 8000 -Protocol TCP -Action Allow`
	fmt.Println("Выполняем:", cmd2)
	if err := runPowerShellAdminCommand(cmd2); err != nil {
		panic(fmt.Errorf("ошибка выполнения команды 2: %w", err))
	}

	cmd3 := fmt.Sprintf(`netsh interface portproxy add v4tov4 listenport=8000 listenaddress=127.0.0.1 connectport=8000 connectaddress=%s protocol=tcp`, ip)
	fmt.Println("Выполняем:", cmd3)
	if err := runPowerShellAdminCommand(cmd3); err != nil {
		panic(fmt.Errorf("ошибка выполнения команды 3: %w", err))
	}
	return nil
}
