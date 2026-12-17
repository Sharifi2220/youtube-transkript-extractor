package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type approval struct {
	Path string `json:"path"`
	SHA  string `json:"sha256"`
}
type desktopConfig struct {
	Dir                  string              `json:"exchange"`
	Tools                map[string]approval `json:"tools"`
	App                  approval            `json:"app,omitempty"`
	AdminInstallRequests bool                `json:"admin_install_requests_v1,omitempty"`
	PathmapApproved      bool                `json:"pathmap_approved,omitempty"`
	PrintwerkLogApproved bool                `json:"printwerk_log_approved_v1,omitempty"`
	AppInventoryApproved bool                `json:"app_inventory_approved_v1,omitempty"`
	PSAutoUser           bool                `json:"ps_auto_user_v1,omitempty"`
	PSAutoAdmin          bool                `json:"ps_auto_admin_v1,omitempty"`
}

func configFile() (string, error) {
	c, _, e := stateDirs()
	if e != nil {
		return "", e
	}
	return filepath.Join(filepath.Dir(c), "desktop-v3.json"), nil
}
func loadDesktop() (desktopConfig, error) {
	var c desktopConfig
	p, e := configFile()
	if e != nil {
		return c, e
	}
	b, e := readRegular(p, 32768)
	if e != nil {
		return c, e
	}
	if json.Unmarshal(b, &c) != nil || c.Dir == "" {
		return c, errors.New("Gespeicherte Einstellungen ungültig")
	}
	if c.Tools == nil {
		c.Tools = map[string]approval{}
	}
	return c, nil
}
func saveDesktop(c desktopConfig) error {
	p, e := configFile()
	if e != nil {
		return e
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".settings-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(name, p)
}
func discoverDesktop() []string {
	var roots []string
	if home, e := os.UserHomeDir(); e == nil {
		roots = append(roots, filepath.Join(home, "Google Drive"))
	}
	return discover(append(roots, driveRoots()...))
}
func approvedTool(c desktopConfig, t toolSpec) (approval, bool) {
	a, ok := c.Tools[t.ID]
	if !ok || runtime.GOOS != "windows" || !filepath.IsAbs(a.Path) || !strings.EqualFold(filepath.Base(a.Path), t.Exe) || !nonceRE.MatchString(a.SHA) {
		return approval{}, false
	}
	h, e := fileDigest(a.Path)
	return a, e == nil && h == a.SHA
}
