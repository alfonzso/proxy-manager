package main

import (
	"bytes"

	"fmt"
	"strings"

	"os"
	"os/exec"
	"path/filepath"
)

type Proxy struct {
	Schema string
	Host   string
	Port   int
	// Generate func() string
}

func (p Proxy) Generate() string {
	return fmt.Sprintf("%s://%s:%d", p.Schema, p.Host, p.Port)
}

type Config struct {
	proxy Proxy
}

type Checker interface {
	IsOn() bool
	TurnOn() error
	TurnOff() error
}

type ProxyManager struct {
	Cfg           Config
	FilePath      string
	ProxyTemplate string
}

func (pm ProxyManager) createProxyFile(FilePath, tmplt string) error {
	filePathDir := filepath.Dir(FilePath)
	if _, err := os.Stat(filePathDir); os.IsNotExist(err) {
		err := os.Mkdir(filePathDir, 0755)
		if err != nil {
			return fmt.Errorf("Cannot create folder to there: %s, err: %w", filePathDir, err)
		}
	}

	err := os.WriteFile(FilePath, []byte(tmplt), 0644)
	if err != nil {
		return fmt.Errorf("Cannot create file to there: %s, err: %w", FilePath, err)
	}

	return nil

}

func (pm ProxyManager) isProxyFileExists(FilePath, tmplt string) (bool, error) {

	if _, err := os.Stat(FilePath); os.IsNotExist(err) {
		// fmt.Println("File not exists")
		// TODO: write to debug
		return false, nil
	}

	fileContent, err := os.ReadFile(FilePath)
	if err != nil {
		return false, fmt.Errorf("Cannot read file: %s, err: %w", FilePath, err)
	}

	return bytes.Equal(fileContent, []byte(tmplt)), nil
}

func (pm ProxyManager) runCommand(command string, cArgs ...string) ([]byte, error) {
	cmd := exec.Command(command, cArgs...)
	out, err := cmd.Output()
	// out, err := cmd.CombinedOutput()

	if err != nil {
		return nil, fmt.Errorf("Command failed: '%s' %w", command+" "+strings.Join(cArgs, " "), err)
	}

	return out, nil
}

func (pm ProxyManager) runSystemCtlCommand(systemctlArg ...string) error {
	app := "systemctl"
	cmd := exec.Command(app, systemctlArg...)
	_, err := cmd.Output()

	if err != nil {
		return fmt.Errorf("Systemctl command failed: %s", strings.Join(systemctlArg, ""))
	}

	return nil
}

type Apt struct {
	ProxyManager
}

func (m Apt) IsOn() bool {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	isExists, err := m.isProxyFileExists(m.FilePath, tmplt)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return isExists
}

func (m Apt) TurnOn() error {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	return m.createProxyFile(m.FilePath, tmplt)
}

func (m Apt) TurnOff() error {
	// proxyUrl := m.Cfg.proxy.Generate()
	// tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	return m.createProxyFile(m.FilePath, "")
}

type Docker struct {
	ProxyManager
}

func (m Docker) IsOn() bool {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	isExists, err := m.isProxyFileExists(m.FilePath, tmplt)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return isExists

}

func (m Docker) TurnOn() error {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	err := m.createProxyFile(m.FilePath, tmplt)
	if err != nil {
		return err
	}

	err = m.runSystemCtlCommand("daemon-reload")
	if err != nil {
		return err
	}
	err = m.runSystemCtlCommand("restart", "docker")
	if err != nil {
		return err
	}

	return nil
}

func (m Docker) TurnOff() error {
	// proxyUrl := m.Cfg.proxy.Generate()
	// tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	err := m.createProxyFile(m.FilePath, "")
	if err != nil {
		return err
	}

	err = m.runSystemCtlCommand("daemon-reload")
	if err != nil {
		return err
	}
	err = m.runSystemCtlCommand("restart", "docker")
	if err != nil {
		return err
	}

	return nil
}

type Git struct {
	ProxyManager
}

func (m Git) IsOn() bool {
	out, err := m.runCommand("sh", "-c", "git config --list | grep -iq proxy && echo -n ok || echo -n nok")

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return string(out) == "ok"
}

func (m Git) TurnOn() error {
	proxyUrl := m.Cfg.proxy.Generate()
	_, err := m.runCommand("git", "config", "--global", "http.proxy", proxyUrl)
	if err != nil {
		return err
	}

	_, err = m.runCommand("git", "config", "--global", "https.proxy", proxyUrl)
	if err != nil {
		return err
	}

	return nil
}

func (m Git) TurnOff() error {
	_, err := m.runCommand("git", "config", "--global", "--unset", "http.proxy")
	if err != nil {
		return err
	}

	_, err = m.runCommand("git", "config", "--global", "--unset", "https.proxy")
	if err != nil {
		return err
	}
	return nil
}

type Nix struct {
	ProxyManager
}

func (m Nix) IsOn() bool {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	isExists, err := m.isProxyFileExists(m.FilePath, tmplt)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return isExists
}

func (m Nix) TurnOn() error {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	err := m.createProxyFile(m.FilePath, tmplt)
	if err != nil {
		return err
	}

	err = m.runSystemCtlCommand("daemon-reload")
	if err != nil {
		return err
	}

	err = m.runSystemCtlCommand("restart nix-daemon")
	if err != nil {
		return err
	}

	return nil
}

func (m Nix) TurnOff() error {
	// proxyUrl := m.Cfg.proxy.Generate()
	// tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	err := m.createProxyFile(m.FilePath, "")
	if err != nil {
		return err
	}

	err = m.runSystemCtlCommand("daemon-reload")
	if err != nil {
		return err
	}

	err = m.runSystemCtlCommand("restart nix-daemon")
	if err != nil {
		return err
	}

	return nil
}

var apt string = `
Acquire::http::Proxy "%s";
Acquire::https::Proxy "%s";
`

var docker string = `
[Service]
Environment="HTTP_PROXY=%s"
Environment="HTTPS_PROXY=%s"
`

var nix string = `
[Service]
Environment="https_proxy=%s"
Environment="http_proxy=%s"
`

func main() {
	cfg := Config{Proxy{Schema: "http", Host: "10.158.100.1", Port: 8080}}

	apt := Apt{ProxyManager: ProxyManager{
		Cfg:           cfg,
		FilePath:      "/etc/apt/apt.conf.d/95proxies",
		ProxyTemplate: apt,
	},
	}

	docker := Docker{ProxyManager: ProxyManager{
		Cfg:           cfg,
		FilePath:      "/etc/systemd/system/docker.service.d/00_http_proxy.conf",
		ProxyTemplate: docker,
	},
	}

	git := Git{ProxyManager: ProxyManager{Cfg: cfg, FilePath: "", ProxyTemplate: ""}}

	nix := Nix{ProxyManager: ProxyManager{Cfg: cfg,
		FilePath:      "/run/systemd/system/nix-daemon.service.d/override.conf",
		ProxyTemplate: nix,
	},
	}

	Command([]Checker{apt, docker, git, nix})

}
