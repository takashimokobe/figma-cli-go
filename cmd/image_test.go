package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
)

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantLen int // Maximum expected length
	}{
		{
			name:    "simple filename",
			input:   "MyComponent",
			want:    "MyComponent",
			wantLen: 11,
		},
		{
			name:    "filename with spaces",
			input:   "My Component Name",
			want:    "My_Component_Name",
			wantLen: 17,
		},
		{
			name:    "filename with invalid characters",
			input:   "My/Component:Name*",
			want:    "My_Component_Name_",
			wantLen: 18,
		},
		{
			name:    "filename with arrow prefix",
			input:   "↳-MyComponent",
			want:    "MyComponent",
			wantLen: 11,
		},
		{
			name:    "filename with multiple invalid chars",
			input:   "Component<>Name|Test",
			want:    "Component_Name_Test",
			wantLen: 19,
		},
		{
			name:    "filename with newlines",
			input:   "Component\nName\rTest",
			want:    "Component_Name_Test",
			wantLen: 19,
		},
		{
			name:    "filename with leading/trailing spaces",
			input:   "  Component Name  ",
			want:    "_Component_Name_", // Spaces become underscores, trim removes them but we have spaces in middle
			wantLen: 16,
		},
		{
			name:    "filename with leading/trailing dots",
			input:   "...Component Name...",
			want:    "Component_Name",
			wantLen: 14,
		},
		{
			name:    "empty string",
			input:   "",
			want:    "unnamed",
			wantLen: 7,
		},
		{
			name:    "very long filename",
			input:   string(make([]byte, 300)), // 300 characters
			want:    "",                        // Will be truncated
			wantLen: 200,
		},
		{
			name:    "filename with multiple spaces",
			input:   "Component    Name",
			want:    "Component_Name",
			wantLen: 14,
		},
		{
			name:    "filename with tabs",
			input:   "Component\tName",
			want:    "Component_Name",
			wantLen: 14,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeFilename(tt.input)

			if tt.want != "" && result != tt.want {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, result, tt.want)
			}

			if len(result) > tt.wantLen {
				t.Errorf("sanitizeFilename(%q) length = %d, want max %d", tt.input, len(result), tt.wantLen)
			}

			if result == "" && tt.input != "" {
				t.Errorf("sanitizeFilename(%q) returned empty string", tt.input)
			}
		})
	}
}

func TestFormatComponentPath(t *testing.T) {
	tests := []struct {
		name                string
		componentName       string
		format              string
		parentContainerPath string
		wantFolders         []string
		wantFilename        string
	}{
		{
			name:                "name with underscore",
			componentName:       "Core_Calendar",
			format:              "svg",
			parentContainerPath: "",
			wantFolders:         []string{"core"},
			wantFilename:        "calendar.svg",
		},
		{
			name:                "name without underscore",
			componentName:       "Calendar",
			format:              "svg",
			parentContainerPath: "",
			wantFolders:         []string{},
			wantFilename:        "calendar.svg",
		},
		{
			name:                "name with parent container",
			componentName:       "Button",
			format:              "png",
			parentContainerPath: "Icons/Button Set",
			wantFolders:         []string{"icons", "button-set"},
			wantFilename:        "button.png",
		},
		{
			name:                "name with underscore and parent container",
			componentName:       "Core_Calendar",
			format:              "svg",
			parentContainerPath: "Components",
			wantFolders:         []string{"components", "core"},
			wantFilename:        "calendar.svg",
		},
		{
			name:                "name with spaces",
			componentName:       "Editor_Merge Tag",
			format:              "svg",
			parentContainerPath: "",
			wantFolders:         []string{"editor"},
			wantFilename:        "merge-tag.svg",
		},
		{
			name:                "name with arrow prefix",
			componentName:       "↳-Core_Calendar",
			format:              "svg",
			parentContainerPath: "",
			wantFolders:         []string{"core"},
			wantFilename:        "calendar.svg",
		},
		{
			name:                "parent container with arrow prefix",
			componentName:       "Button",
			format:              "svg",
			parentContainerPath: "↳-Icons/Button Set",
			wantFolders:         []string{"icons", "button-set"},
			wantFilename:        "button.svg",
		},
		{
			name:                "duplicate folder prevention",
			componentName:       "Core_Calendar",
			format:              "svg",
			parentContainerPath: "Core",
			wantFolders:         []string{"core"},
			wantFilename:        "calendar.svg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folders, filename := formatComponentPath(tt.componentName, tt.format, tt.parentContainerPath)

			if len(folders) != len(tt.wantFolders) {
				t.Errorf("formatComponentPath() folders length = %d, want %d", len(folders), len(tt.wantFolders))
			}

			for i, folder := range folders {
				if i < len(tt.wantFolders) && folder != tt.wantFolders[i] {
					t.Errorf("formatComponentPath() folders[%d] = %q, want %q", i, folder, tt.wantFolders[i])
				}
			}

			if filename != tt.wantFilename {
				t.Errorf("formatComponentPath() filename = %q, want %q", filename, tt.wantFilename)
			}
		})
	}
}

func TestBuildParentContainerMap(t *testing.T) {
	tests := []struct {
		name         string
		node         *figma.Node
		wantMap      map[string]string
		wantMapCount int
	}{
		{
			name: "CANVAS with COMPONENT",
			node: &figma.Node{
				ID:   "canvas1",
				Name: "Page 1",
				Type: "CANVAS",
				Children: []*figma.Node{
					{
						ID:   "comp1",
						Name: "Button",
						Type: "COMPONENT",
					},
				},
			},
			wantMap: map[string]string{
				"comp1": "Page 1",
			},
			wantMapCount: 1,
		},
		{
			name: "CANVAS -> FRAME -> COMPONENT",
			node: &figma.Node{
				ID:   "canvas1",
				Name: "Page 1",
				Type: "CANVAS",
				Children: []*figma.Node{
					{
						ID:   "frame1",
						Name: "Icons",
						Type: "FRAME",
						Children: []*figma.Node{
							{
								ID:   "comp1",
								Name: "Icon",
								Type: "COMPONENT",
							},
						},
					},
				},
			},
			wantMap: map[string]string{
				"comp1": "Page 1/Icons",
			},
			wantMapCount: 1,
		},
		{
			name: "multiple components",
			node: &figma.Node{
				ID:   "canvas1",
				Name: "Page 1",
				Type: "CANVAS",
				Children: []*figma.Node{
					{
						ID:   "comp1",
						Name: "Button",
						Type: "COMPONENT",
					},
					{
						ID:   "comp2",
						Name: "Input",
						Type: "COMPONENT",
					},
				},
			},
			wantMap: map[string]string{
				"comp1": "Page 1",
				"comp2": "Page 1",
			},
			wantMapCount: 2,
		},
		{
			name: "COMPONENT_SET",
			node: &figma.Node{
				ID:   "canvas1",
				Name: "Page 1",
				Type: "CANVAS",
				Children: []*figma.Node{
					{
						ID:   "compset1",
						Name: "Button Set",
						Type: "COMPONENT_SET",
					},
				},
			},
			wantMap: map[string]string{
				"compset1": "Page 1",
			},
			wantMapCount: 1,
		},
		{
			name: "no components",
			node: &figma.Node{
				ID:   "canvas1",
				Name: "Page 1",
				Type: "CANVAS",
				Children: []*figma.Node{
					{
						ID:   "frame1",
						Name: "Frame",
						Type: "FRAME",
					},
				},
			},
			wantMap:      map[string]string{},
			wantMapCount: 0,
		},
		{
			name: "SECTION nesting",
			node: &figma.Node{
				ID:   "canvas1",
				Name: "Page 1",
				Type: "CANVAS",
				Children: []*figma.Node{
					{
						ID:   "section1",
						Name: "Components",
						Type: "SECTION",
						Children: []*figma.Node{
							{
								ID:   "comp1",
								Name: "Button",
								Type: "COMPONENT",
							},
						},
					},
				},
			},
			wantMap: map[string]string{
				"comp1": "Page 1/Components",
			},
			wantMapCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			containerMap := make(map[string]string)
			buildParentContainerMap(tt.node, []string{}, containerMap)

			if len(containerMap) != tt.wantMapCount {
				t.Errorf("buildParentContainerMap() map count = %d, want %d", len(containerMap), tt.wantMapCount)
			}

			for nodeID, wantPath := range tt.wantMap {
				if gotPath, exists := containerMap[nodeID]; !exists {
					t.Errorf("buildParentContainerMap() missing entry for nodeID %q", nodeID)
				} else if gotPath != wantPath {
					t.Errorf("buildParentContainerMap() path for %q = %q, want %q", nodeID, gotPath, wantPath)
				}
			}
		})
	}
}

func TestInjectSVGDescription(t *testing.T) {
	tests := []struct {
		name         string
		svgContent   string
		description  string
		wantContains string
		wantNoChange bool // If true, content should not change
	}{
		{
			name:         "valid SVG with description",
			svgContent:   "<svg><rect/></svg>",
			description:  "Test description",
			wantContains: "<desc>Test description</desc>",
			wantNoChange: false,
		},
		{
			name:         "SVG already has description",
			svgContent:   "<svg><desc>Existing</desc><rect/></svg>",
			description:  "New description",
			wantContains: "Existing",
			wantNoChange: true,
		},
		{
			name:         "SVG with attributes",
			svgContent:   "<svg width=\"100\" height=\"100\"><rect/></svg>",
			description:  "Test",
			wantContains: "<desc>Test</desc>",
			wantNoChange: false,
		},
		{
			name:         "description with XML special chars",
			svgContent:   "<svg><rect/></svg>",
			description:  "Test & <description>",
			wantContains: "&amp;",
			wantNoChange: false,
		},
		{
			name:         "malformed SVG (no closing >)",
			svgContent:   "<svg",
			description:  "Test",
			wantContains: "",
			wantNoChange: true,
		},
		{
			name:         "empty description",
			svgContent:   "<svg><rect/></svg>",
			description:  "",
			wantContains: "<desc></desc>",
			wantNoChange: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := injectSVGDescription([]byte(tt.svgContent), tt.description)

			if tt.wantNoChange {
				if string(result) != tt.svgContent {
					t.Errorf("injectSVGDescription() changed content when it shouldn't have")
				}
			} else {
				resultStr := string(result)
				if tt.wantContains != "" && !strings.Contains(resultStr, tt.wantContains) {
					t.Errorf("injectSVGDescription() result should contain %q, got: %q", tt.wantContains, resultStr)
				}
				// Verify it's still valid SVG structure
				if !strings.Contains(resultStr, "<svg") {
					t.Errorf("injectSVGDescription() result should contain <svg tag")
				}
			}
		})
	}
}

func TestDownloadImages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte(`<svg></svg>`))
	}))
	defer server.Close()

	dir := t.TempDir()
	images := map[string]string{
		"2:1": server.URL + "/a",
		"1:1": server.URL + "/b",
	}
	results, err := downloadImages(context.Background(), images, dir, "svg", map[string]string{"1:1": "Icon"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].NodeID != "1:1" || results[1].NodeID != "2:1" {
		t.Fatalf("results not sorted by node id: %+v", results)
	}
	if results[0].Error != "" || results[1].Error != "" {
		t.Fatalf("unexpected errors: %+v", results)
	}
	if _, err := os.Stat(results[0].Path); err != nil {
		t.Fatalf("missing file %s: %v", results[0].Path, err)
	}
	if !strings.HasSuffix(results[0].Path, ".svg") {
		t.Errorf("first file = %s, want .svg", results[0].Path)
	}
}
