// This file is injected into the pinned core's experimental/libbox package by CI.
package libbox

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/sagernet/sing-box/option"
)

type repositoryModuleEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

func repositoryJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func repositoryModules(t *testing.T) []option.ModuleOptions {
	t.Helper()
	root := os.Getenv("BBOX_MODULE_REPO")
	if root == "" {
		t.Fatal("BBOX_MODULE_REPO must name the module repository checkout")
	}
	data, err := os.ReadFile(filepath.Join(root, "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Modules []repositoryModuleEntry `json:"modules"`
	}
	if err = json.Unmarshal(data, &catalog); err != nil || len(catalog.Modules) == 0 {
		t.Fatal("read catalog", err)
	}
	var result []option.ModuleOptions
	for _, entry := range catalog.Modules {
		content, err := os.ReadFile(filepath.Join(root, entry.Path))
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, option.ModuleOptions{ID: entry.ID, Name: entry.Name, Enabled: true, Content: string(content)})
	}
	return result
}

func repositoryProfile(t *testing.T, modules []option.ModuleOptions, switches bool) string {
	t.Helper()
	return repositoryJSON(t, map[string]any{
		"outbounds": []any{map[string]any{"type": "direct", "tag": "direct"}},
		"route": map[string]any{
			"final": "direct",
			"rules": []any{map[string]any{"domain": "base.invalid", "action": "reject"}},
		},
		"experimental": map[string]any{
			"modules": modules,
			"mitm":    map[string]any{"enabled": switches, "hosts": []string{"base.invalid"}, "h2": false, "block_quic": false},
			"scripts": map[string]any{"enabled": false},
			"http_rewrite": map[string]any{
				"enabled": switches, "ports": []int{80, 443}, "max_body_bytes": int64(9007199254740993),
				"header_rewrite": []any{map[string]any{
					"name": "Base header", "pattern": "^https?://base\\.invalid/", "phase": "request",
					"operation": "add", "header": "X-Base", "value": "base",
				}},
				"url_rewrite": []any{map[string]any{
					"name": "Base URL", "pattern": "^https?://base\\.invalid/", "action": "reject",
				}},
			},
		},
	})
}

func TestModuleRepositoryDescribeAndLifecycle(t *testing.T) {
	modules := repositoryModules(t)
	exportDirectory := os.Getenv("BBOX_EXPANDED_DIR")
	if exportDirectory == "" {
		t.Fatal("BBOX_EXPANDED_DIR must name the CI integration fixture output directory")
	}
	if err := os.MkdirAll(exportDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, source := range modules {
		t.Run(source.ID, func(t *testing.T) {
			details, err := DescribeModule(repositoryJSON(t, source))
			var description moduleDescription
			if err != nil || json.Unmarshal([]byte(details), &description) != nil || !description.Supported || description.Error != "" || description.Name != source.Name {
				t.Fatalf("DescribeModule failed: %s: %v", details, err)
			}
			t.Logf("DescribeModule accepted %s: %s", source.ID, details)
			for _, switches := range []bool{false, true} {
				switchName := "off"
				if switches {
					switchName = "on"
				}
				for _, mode := range []string{"enabled", "disabled", "removed"} {
					t.Run(mode+"/"+switchName, func(t *testing.T) {
						storedModule := source
						storedModule.Enabled = mode == "enabled"
						storedModules := []option.ModuleOptions{storedModule}
						if mode == "removed" {
							storedModules = nil
						}
						profile := repositoryProfile(t, storedModules, switches)
						if err := CheckConfig(profile); err != nil {
							t.Fatalf("CheckConfig: %v", err)
						}
						formatted, err := FormatConfig(profile)
						if err != nil {
							t.Fatal(err)
						}
						stored, err := parseConfig(baseContext(nil), formatted.Value)
						if err != nil || !reflect.DeepEqual(stored.Experimental.Modules, storedModules) {
							t.Fatalf("formatting changed module storage: %v", err)
						}
						if len(stored.Experimental.HTTPRewrite.URLRewrite) != 1 || len(stored.Experimental.HTTPRewrite.HeaderRewrite) != 1 || !slices.Equal(stored.Experimental.MITM.Hosts, []string{"base.invalid"}) {
							t.Fatal("formatting wrote module contributions into the stored base profile")
						}
						expanded, err := effectiveModuleConfig(baseContext(nil), profile)
						if err != nil {
							t.Fatal(err)
						}
						options, err := parseConfig(baseContext(nil), expanded)
						if err != nil {
							t.Fatal(err)
						}
						if len(options.Experimental.Modules) != 0 || options.Experimental.HTTPRewrite.Enabled != switches || options.Experimental.MITM.Enabled != switches || options.Experimental.Scripts.Enabled {
							t.Fatal("module expansion changed profile switches or retained module storage")
						}
						if options.Experimental.HTTPRewrite.MaxBodyBytes != 9007199254740993 || !slices.Equal(options.Experimental.HTTPRewrite.Ports, []uint16{80, 443}) || options.Experimental.MITM.H2 || options.Experimental.MITM.BlockQUIC || len(options.Outbounds) != 1 || len(options.Route.Rules) != 1 || options.Route.Final != "direct" {
							t.Fatal("module expansion changed the base routing, protocol settings or numeric limits")
						}
						urlCount, headerCount, hostCount := 1, 1, 1
						if mode == "enabled" {
							urlCount += len(description.Lines["url rewrite"])
							headerCount += len(description.Lines["header rewrite"])
							hostCount += len(description.Lines["mitm"])
						}
						if len(options.Experimental.HTTPRewrite.URLRewrite) != urlCount || len(options.Experimental.HTTPRewrite.HeaderRewrite) != headerCount || len(options.Experimental.MITM.Hosts) != hostCount {
							t.Fatalf("wrong contribution counts in %s", expanded)
						}
						if options.Experimental.HTTPRewrite.URLRewrite[urlCount-1].Name != "Base URL" || options.Experimental.HTTPRewrite.HeaderRewrite[headerCount-1].Name != "Base header" || options.Experimental.MITM.Hosts[0] != "base.invalid" {
							t.Fatal("module merge changed base rule order")
						}
						again, err := effectiveModuleConfig(baseContext(nil), expanded)
						if err != nil || expanded != again {
							t.Fatal("module expansion was not idempotent", err)
						}
						name := source.ID + "." + mode + "." + switchName + ".json"
						if err := os.WriteFile(filepath.Join(exportDirectory, name), []byte(expanded), 0o600); err != nil {
							t.Fatal(err)
						}
					})
				}
			}
		})
	}
}

func TestModuleRepositoryCombinedProfile(t *testing.T) {
	modules := repositoryModules(t)
	profile := repositoryProfile(t, modules, false)
	if err := CheckConfig(profile); err != nil {
		t.Fatal(err)
	}
	expanded, err := effectiveModuleConfig(baseContext(nil), profile)
	if err != nil {
		t.Fatal(err)
	}
	options, err := parseConfig(baseContext(nil), expanded)
	if err != nil {
		t.Fatal(err)
	}
	var wantHeaders, wantURLs []string
	wantHosts := []string{"base.invalid"}
	for _, source := range modules {
		parsed := readModule(source)
		for _, line := range parsed.Lines["header rewrite"] {
			var rule struct{ Name string }
			if err := json.Unmarshal([]byte(line.Text), &rule); err != nil {
				t.Fatal(err)
			}
			wantHeaders = append(wantHeaders, rule.Name)
		}
		for _, line := range parsed.Lines["url rewrite"] {
			var rule struct{ Name string }
			if err := json.Unmarshal([]byte(line.Text), &rule); err != nil {
				t.Fatal(err)
			}
			wantURLs = append(wantURLs, rule.Name)
		}
		wantHosts = append(wantHosts, parsed.hosts...)
	}
	wantHeaders, wantURLs = append(wantHeaders, "Base header"), append(wantURLs, "Base URL")
	var gotHeaders, gotURLs []string
	for _, rule := range options.Experimental.HTTPRewrite.HeaderRewrite {
		gotHeaders = append(gotHeaders, rule.Name)
	}
	for _, rule := range options.Experimental.HTTPRewrite.URLRewrite {
		gotURLs = append(gotURLs, rule.Name)
	}
	if !slices.Equal(wantHeaders, gotHeaders) || !slices.Equal(wantURLs, gotURLs) || !slices.Equal(wantHosts, options.Experimental.MITM.Hosts) {
		t.Fatal("combined module order differs from catalog order")
	}
	if options.Experimental.HTTPRewrite.Enabled || options.Experimental.MITM.Enabled || options.Experimental.Scripts.Enabled {
		t.Fatal("combined modules opened a profile switch")
	}
}
