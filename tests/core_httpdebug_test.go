// This file is injected into the pinned core's experimental/httpdebug package by CI.
package httpdebug

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

type repositoryHTTPCase struct {
	ID             string              `json:"id"`
	Module         string              `json:"module"`
	URL            string              `json:"url"`
	RequestHeaders map[string][]string `json:"request_headers"`
	MatchedRules   []string            `json:"matched_rules"`
	Expected       struct {
		Status   int                 `json:"status"`
		Location string              `json:"location"`
		Headers  map[string][]string `json:"headers"`
	} `json:"expected"`
}

type repositoryMITMCase struct {
	ID         string `json:"id"`
	Module     string `json:"module"`
	Host       string `json:"host"`
	Port       uint16 `json:"port"`
	SniffedSNI bool   `json:"sniffed_sni"`
	Expected   bool   `json:"expected"`
}

func repositoryCases(t *testing.T) ([]repositoryHTTPCase, []repositoryMITMCase) {
	t.Helper()
	root := os.Getenv("BBOX_MODULE_REPO")
	if root == "" {
		t.Fatal("BBOX_MODULE_REPO is required")
	}
	data, err := os.ReadFile(filepath.Join(root, "tests", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		Cases     []repositoryHTTPCase `json:"cases"`
		MITMCases []repositoryMITMCase `json:"mitm_cases"`
	}
	if err = json.Unmarshal(data, &fixtures); err != nil || len(fixtures.Cases) == 0 {
		t.Fatal("read behavior fixtures", err)
	}
	return fixtures.Cases, fixtures.MITMCases
}

func repositoryExpanded(t *testing.T, module, mode, switches string) (RewriteConfig, MITMConfig) {
	t.Helper()
	directory := os.Getenv("BBOX_EXPANDED_DIR")
	if directory == "" {
		t.Fatal("BBOX_EXPANDED_DIR is required; run the libbox integration test first")
	}
	data, err := os.ReadFile(filepath.Join(directory, module+"."+mode+"."+switches+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		Experimental struct {
			Rewrite RewriteConfig `json:"http_rewrite"`
			MITM    MITMConfig    `json:"mitm"`
		} `json:"experimental"`
	}
	if err = json.Unmarshal(data, &profile); err != nil {
		t.Fatal("decode actual libbox-expanded profile", err)
	}
	return profile.Experimental.Rewrite, profile.Experimental.MITM
}

func repositoryHeaders(values map[string][]string) http.Header {
	result := make(http.Header)
	for key, items := range values {
		result[http.CanonicalHeaderKey(key)] = slices.Clone(items)
	}
	return result
}

func repositoryProcessingDirectory(t *testing.T) string {
	t.Helper()
	StopService()
	managerMu.Lock()
	previousStore, previousState := store, lastCaptureState
	store, lastCaptureState = nil, State{}
	managerMu.Unlock()
	t.Cleanup(func() {
		StopService()
		managerMu.Lock()
		store, lastCaptureState = previousStore, previousState
		managerMu.Unlock()
	})
	return t.TempDir()
}

func repositoryRequest(t *testing.T, fixture repositoryHTTPCase, mode, switches string) {
	t.Helper()
	rewrite, _ := repositoryExpanded(t, fixture.Module, mode, switches)
	// Use the production preparation path so a closed profile switch cannot
	// accidentally be bypassed by compiling and manually attaching a program.
	prepared, err := PrepareProcessing(repositoryProcessingDirectory(t), nil, &rewrite, nil, "", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodGet, fixture.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header = repositoryHeaders(fixture.RequestHeaders)
	originalURL, originalHost := request.URL.String(), request.Host
	var local *http.Response
	var matched []string
	if prepared != nil {
		engine := newProcessingEngine(prepared)
		t.Cleanup(engine.Close)
		port := uint16(443)
		if request.URL.Scheme == "http" {
			port = 80
		}
		if explicit := request.URL.Port(); explicit != "" {
			number, err := strconv.ParseUint(explicit, 10, 16)
			if err != nil {
				t.Fatal(err)
			}
			port = uint16(number)
		}
		program := engine.httpProgram(Metadata{Host: request.URL.Hostname(), Port: port})
		if program != nil {
			program.prepareMatcher(request, originalURL)
			for index, rule := range program.urls {
				found, err := program.match(rule.pattern, rule.match, originalURL)
				if err != nil {
					t.Fatal(err)
				}
				if found {
					matched = append(matched, fmt.Sprintf("url_rewrite:%d", index))
				}
			}
			for index, rule := range program.headers {
				found, err := program.match(rule.pattern, rule.match, originalURL)
				if err != nil {
					t.Fatal(err)
				}
				if found {
					matched = append(matched, fmt.Sprintf("header_rewrite:%d", index))
				}
			}
			local, err = program.request(request, fixture.ID, originalURL, func(note string) { t.Log(note) })
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	wantStatus, wantLocation, wantHeaders, wantMatched := fixture.Expected.Status, fixture.Expected.Location, repositoryHeaders(fixture.Expected.Headers), fixture.MatchedRules
	if mode != "enabled" || switches == "off" {
		wantStatus, wantLocation, wantHeaders, wantMatched = 0, "", repositoryHeaders(fixture.RequestHeaders), nil
	}
	status, location := 0, ""
	if local != nil {
		defer local.Body.Close()
		status, location = local.StatusCode, local.Header.Get("Location")
	}
	if status != wantStatus || location != wantLocation || !reflect.DeepEqual(request.Header, wantHeaders) || !slices.Equal(matched, wantMatched) {
		t.Fatalf("actual status=%d location=%q headers=%v matched=%v; want status=%d location=%q headers=%v matched=%v", status, location, request.Header, matched, wantStatus, wantLocation, wantHeaders, wantMatched)
	}
	if request.URL.String() != originalURL || request.Host != originalHost {
		t.Fatal("302/header-only rules changed the upstream request address")
	}
	if switches == "off" && prepared != nil {
		t.Fatal("closed profile rewrite switch prepared an executable program")
	}
}

func TestModuleRepositoryHTTPBehavior(t *testing.T) {
	cases, _ := repositoryCases(t)
	for _, fixture := range cases {
		t.Run(fixture.ID, func(t *testing.T) { repositoryRequest(t, fixture, "enabled", "on") })
	}
}

func TestModuleRepositoryHTTPDisableAndRemove(t *testing.T) {
	cases, _ := repositoryCases(t)
	for _, fixture := range cases {
		if len(fixture.MatchedRules) == 0 {
			continue
		}
		for _, mode := range []string{"disabled", "removed"} {
			t.Run(fixture.ID+"/"+mode, func(t *testing.T) { repositoryRequest(t, fixture, mode, "on") })
		}
		t.Run(fixture.ID+"/profile-off", func(t *testing.T) { repositoryRequest(t, fixture, "enabled", "off") })
	}
}

func TestModuleRepositoryMITMScope(t *testing.T) {
	_, cases := repositoryCases(t)
	for _, fixture := range cases {
		t.Run(fixture.ID, func(t *testing.T) {
			_, mitm := repositoryExpanded(t, fixture.Module, "enabled", "on")
			metadata := Metadata{Host: fixture.Host, Port: fixture.Port, Protocol: "tls", sniffedSNI: fixture.SniffedSNI}
			if got := mitm.matches(metadata); got != fixture.Expected {
				t.Fatalf("MITM %s:%d matched=%v, want %v", fixture.Host, fixture.Port, got, fixture.Expected)
			}
			for _, mode := range []string{"disabled", "removed"} {
				_, other := repositoryExpanded(t, fixture.Module, mode, "on")
				if other.matches(metadata) {
					t.Fatalf("%s module still contributed MITM scope", mode)
				}
			}
			_, closed := repositoryExpanded(t, fixture.Module, "enabled", "off")
			if closed.matches(metadata) {
				t.Fatal("module opened the profile MITM switch")
			}
		})
	}
}
