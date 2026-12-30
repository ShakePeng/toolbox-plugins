package searchkit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func findVSCodeCLI(base string) (string, error) {
	insiders := base == "code-insiders"
	var candidates []string

	switch runtime.GOOS {
	case "windows":
		family := "Microsoft VS Code"
		cli := "code.cmd"
		exe := "Code.exe"
		if insiders {
			family = "Microsoft VS Code Insiders"
			cli = "code-insiders.cmd"
			exe = "Code - Insiders.exe"
		}
		for _, base := range []struct{ root, sub string }{
			{os.Getenv("LOCALAPPDATA"), "Programs"},
			{os.Getenv("ProgramFiles"), ""},
			{os.Getenv("ProgramFiles(x86)"), ""},
		} {
			if strings.TrimSpace(base.root) == "" {
				continue
			}
			dir := filepath.Join(base.root, base.sub, family)
			candidates = append(candidates, filepath.Join(dir, "bin", cli), filepath.Join(dir, exe))
		}
	case "darwin":
		app := "Visual Studio Code.app"
		if insiders {
			app = "Visual Studio Code - Insiders.app"
		}
		candidates = append(candidates,
			filepath.Join("/Applications", app, "Contents", "Resources", "app", "bin", base),
		)
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates,
				filepath.Join(home, "Applications", app, "Contents", "Resources", "app", "bin", base),
			)
		}
	default:
		candidates = append(candidates, "/usr/share/code/bin/"+base, "/usr/bin/"+base, "/snap/bin/"+base)
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates, filepath.Join(home, ".local", "bin", base))
		}
	}

	for _, path := range candidates {
		if path == "" {
			continue
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	if runtime.GOOS == "darwin" {
		return "", errors.New("未检测到 VSCode，请确认已安装 VSCode 应用")
	}
	return "", errors.New("未检测到 VSCode 安装，请先安装 VSCode，或把命令改成实际的 VSCode 可执行文件")
}
func findTraeCLI() (string, error) {
	var candidates []string

	switch runtime.GOOS {
	case "windows":
		for _, root := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
			if strings.TrimSpace(root) == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(root, "Programs", "Trae", "bin", "trae.cmd"),
				filepath.Join(root, "Trae", "bin", "trae.cmd"),
				filepath.Join(root, "Trae", "Trae.exe"),
			)
		}
	case "darwin":
		candidates = append(candidates,
			filepath.Join("/Applications", "Trae.app", "Contents", "Resources", "app", "bin", "trae"),
		)
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates,
				filepath.Join(home, "Applications", "Trae.app", "Contents", "Resources", "app", "bin", "trae"),
			)
		}
	}

	for _, path := range candidates {
		if path == "" {
			continue
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	if runtime.GOOS == "darwin" {
		return "", errors.New("未检测到 Trae，请确认已安装 Trae 应用")
	}
	return "", errors.New("未检测到 Trae 安装，请先安装 Trae，或把命令改成实际的 Trae 可执行文件")
}
func findForkApp() string {
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{"/Applications/Fork.app"}
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates, filepath.Join(home, "Applications", "Fork.app"))
		}
	case "windows":
		// Fork 2.x 改用 Velopack 安装，可执行文件在 current 子目录；
		// 直接查 Fork\Fork.exe 是早期 Squirrel 布局，保留兼容。
		local := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
		if local != "" {
			candidates = append(candidates,
				filepath.Join(local, "Fork", "current", "Fork.exe"),
				filepath.Join(local, "Fork", "Fork.exe"),
			)
		}
		for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
			if strings.TrimSpace(root) != "" {
				candidates = append(candidates, filepath.Join(root, "Fork", "Fork.exe"))
			}
		}
		// 兜底：Velopack 的版本目录名可能变化，扫一层子目录找 Fork.exe。
		if local != "" {
			if entries, err := os.ReadDir(filepath.Join(local, "Fork")); err == nil {
				for _, e := range entries {
					if e.IsDir() && e.Name() != "packages" {
						candidates = append(candidates, filepath.Join(local, "Fork", e.Name(), "Fork.exe"))
					}
				}
			}
		}
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func launch(id, path string) error {
	var cmd *exec.Cmd
	if id == "fork" {
		if app := findForkApp(); app != "" {
			if runtime.GOOS == "darwin" {
				cmd = exec.Command("open", "-a", app, path)
			} else {
				cmd = exec.Command(app, path)
			}
		} else {
			cmd = exec.Command("fork", path)
		}
	} else {
		name := "code"
		if id == "trae" {
			name = "trae"
		}
		bin, err := exec.LookPath(name)
		if err != nil {
			if id == "trae" {
				bin, err = findTraeCLI()
			} else {
				bin, err = findVSCodeCLI(name)
			}
		}
		if err != nil {
			return err
		}
		cmd = vscodeCommandLine(bin, path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
