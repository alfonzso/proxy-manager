package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	// IsOff() bool
	TurnOn() (bool, error)
}

type ProxyManager struct {
	Cfg           Config
	FilePath      string
	ProxyTemplate string
}

func (pm ProxyManager) createProxyFile(FilePath, tmplt string) error {
	filePathDir := filepath.Dir(FilePath)
	if _, err := os.Stat(filePathDir); os.IsNotExist(err) {
		err := os.Mkdir(filePathDir, 755)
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

func (pm ProxyManager) runCommand(systemctlArg ...string) error {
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
	// FilePath string
	// ProxyTemplate string
}

func (m Apt) IsOn() bool {
	fmt.Println(m.FilePath)
	return true
}

func (m Apt) TurnOn() (bool, error) {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	err := m.createProxyFile(m.FilePath, tmplt)
	if err != nil {
		return false, err
	}

	return true, nil
}

//   cat << EOF > /etc/apt/apt.conf.d/95proxies
// Acquire::http::Proxy "$http_proxy";
// Acquire::https::Proxy "$http_proxy";
// EOF

type Docker struct {
	ProxyManager
}

func (m Docker) IsOn() bool {
	fmt.Println(m.FilePath)

	return true
}

func (m Docker) TurnOn() (bool, error) {
	proxyUrl := m.Cfg.proxy.Generate()
	tmplt := fmt.Sprintf(m.ProxyTemplate, proxyUrl, proxyUrl)

	err := m.createProxyFile(m.FilePath, tmplt)
	if err != nil {
		return false, err
	}

	m.runCommand("daemon-reload")
	m.runCommand("restart docker")

	return true, nil
}

type Git struct {
	ProxyManager
}

func (m Git) IsOn() bool {
	fmt.Println(m.FilePath)

	// git config --global $action http.proxy  $http_proxy
	// git config --global $action https.proxy $http_proxy

	return true
}

type Nix struct {
	ProxyManager
}

func (m Nix) IsOn() bool {
	fmt.Println(m.FilePath)

	// git config --global $action http.proxy  $http_proxy
	// git config --global $action https.proxy $http_proxy

	// if [[ ! -d /run/systemd/system/nix-daemon.service.d ]]; then
	//    mkdir /run/systemd/system/nix-daemon.service.d
	// fi
	//
	// echo "$proxy_cfg" >/run/systemd/system/nix-daemon.service.d/override.conf
	// # cat << EOF >/run/systemd/system/nix-daemon.service.d/override.conf
	// # [Service]
	// # Environment="https_proxy=http://10.158.100.1:8080"
	// # Environment="http_proxy=http://10.158.100.1:8080"
	// # EOF
	// systemctl daemon-reload
	// systemctl restart nix-daemon

	return true
}

func main() {
	cfg := Config{Proxy{Schema: "http", Host: "10.158.100.1", Port: 8080}}
	// apt := Apt{}
	// apt.Cfg = cfg
	// apt.FilePath
	apt := Apt{ProxyManager: ProxyManager{Cfg: cfg, FilePath: "/etc/apt/apt.conf.d/95proxies", ProxyTemplate: `
			Acquire::http::Proxy "%s";
			Acquire::https::Proxy "%s";
		`},
	}
	docker := Docker{ProxyManager: ProxyManager{Cfg: cfg, FilePath: "/etc/systemd/system/docker.service.d/00_http_proxy.conf", ProxyTemplate: `
			[Service]
			Environment="HTTP_PROXY=%s"
			Environment="HTTPS_PROXY=%s"
		`},
	}
	// docker := Docker{FilePath: "/etc/systemd/system/docker.service.d/00_http_proxy.conf" }
	git := Git{ProxyManager: ProxyManager{Cfg: cfg, FilePath: "", ProxyTemplate: ""}}
	// nix := Nix{FilePath: "/run/systemd/system/nix-daemon.service.d/override.conf"}
	nix := Nix{ProxyManager: ProxyManager{Cfg: cfg, FilePath: "/run/systemd/system/nix-daemon.service.d/override.conf", ProxyTemplate: `
			[Service]
			Environment="https_proxy=%s"
			Environment="http_proxy=%s"
		`},
	}
	fmt.Println(cfg, apt, docker, git, nix)

}

// #!/bin/bash
// DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" > /dev/null && pwd)"
//
// [[ -z "$1" ]] && http_proxy=$(grep 'http_proxy'   $DIR/nokia.proxies | sed -r "s/ip_of_proxy/$ip_of_proxy/g" | cut -d= -f2)
// # [[ -z "$1" ]] && http_proxy=$(grep 'http_proxy' $DIR/nokia.proxies | cut -d= -f2)
// if [[ -n "$http_proxy" ]]; then
//   cat << EOF > /etc/apt/apt.conf.d/95proxies
// Acquire::http::Proxy "$http_proxy";
// Acquire::https::Proxy "$http_proxy";
// EOF
// else
//   echo '' > /etc/apt/apt.conf.d/95proxies
// fi
// # Acquire::http::Proxy "http://plwroag-proxy001.emea.nsn-net.net:8080/";
// # Acquire::https::Proxy "http://plwroag-proxy001.emea.nsn-net.net:8080/";
// # /etc/apt/apt.conf.d/95proxies

// #!/bin/bash
// DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" > /dev/null && pwd)"
// ip_of_proxy="10.158.100.1"
//
// if [[ $EUID -ne 0 ]]; then
//    echo "This script must be run as root"
//    exit 1
// fi
//
// [[ -z "$1" ]] && http_proxy=$(grep 'http_proxy'   $DIR/nokia.proxies | sed -r "s/ip_of_proxy/$ip_of_proxy/g" | cut -d= -f2)
// if [[ -n "$http_proxy" ]]; then
//   mkdir -p /etc/systemd/system/docker.service.d || true
//   cat << EOF > /etc/systemd/system/docker.service.d/00_http_proxy.conf
// [Service]
// Environment="HTTP_PROXY=$http_proxy"
// Environment="HTTPS_PROXY=$http_proxy"
// EOF
// else
//   echo '' > /etc/systemd/system/docker.service.d/00_http_proxy.conf
// fi
//
// systemctl daemon-reload
// systemctl restart docker

//
// #!/bin/bash
// DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" > /dev/null && pwd)"
//
// [[ -z "$1" ]] && http_proxy=$(grep 'http_proxy' $DIR/nokia.proxies | cut -d= -f2) || action="--unset"
// git config --global $action http.proxy  $http_proxy
// git config --global $action https.proxy $http_proxy

// #!/bin/bash
//
// [[ -z "$1" ]] && proxy_cfg="
// [Service]
// Environment="https_proxy=http://10.158.100.1:8080"
// Environment="http_proxy=http://10.158.100.1:8080"
// " || proxy_cfg=""
//
// if [[ $EUID -ne 0 ]]; then
//    echo "This script must be run as root"
//    exit 1
// fi
//
// if [[ ! -d /run/systemd/system/nix-daemon.service.d ]]; then
//    mkdir /run/systemd/system/nix-daemon.service.d
// fi
//
// echo "$proxy_cfg" >/run/systemd/system/nix-daemon.service.d/override.conf
// # cat << EOF >/run/systemd/system/nix-daemon.service.d/override.conf
// # [Service]
// # Environment="https_proxy=http://10.158.100.1:8080"
// # Environment="http_proxy=http://10.158.100.1:8080"
// # EOF
// systemctl daemon-reload
// systemctl restart nix-daemon
