package cmd

import (
	"testing"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
)

func TestBuildNodeTree(t *testing.T) {
	tests := []struct {
		name      string
		node      *figma.Node
		maxDepth  int
		wantID    string
		wantName  string
		wantType  string
		wantDepth int
	}{
		{
			name: "single node",
			node: &figma.Node{
				ID:   "1:2",
				Name: "Test Node",
				Type: "FRAME",
			},
			maxDepth:  0,
			wantID:    "1:2",
			wantName:  "Test Node",
			wantType:  "FRAME",
			wantDepth: 0,
		},
		{
			name: "node with children",
			node: &figma.Node{
				ID:   "1:2",
				Name: "Parent",
				Type: "FRAME",
				Children: []*figma.Node{
					{
						ID:   "1:3",
						Name: "Child",
						Type: "TEXT",
					},
				},
			},
			maxDepth:  0,
			wantID:    "1:2",
			wantName:  "Parent",
			wantType:  "FRAME",
			wantDepth: 1,
		},
		{
			name: "node with maxDepth limit",
			node: &figma.Node{
				ID:   "1:2",
				Name: "Parent",
				Type: "FRAME",
				Children: []*figma.Node{
					{
						ID:   "1:3",
						Name: "Child",
						Type: "TEXT",
						Children: []*figma.Node{
							{
								ID:   "1:4",
								Name: "Grandchild",
								Type: "RECTANGLE",
							},
						},
					},
				},
			},
			maxDepth:  1,
			wantID:    "1:2",
			wantName:  "Parent",
			wantType:  "FRAME",
			wantDepth: 1, // Should only include direct children
		},
		{
			name: "node with unlimited depth",
			node: &figma.Node{
				ID:   "1:2",
				Name: "Parent",
				Type: "FRAME",
				Children: []*figma.Node{
					{
						ID:   "1:3",
						Name: "Child",
						Type: "TEXT",
						Children: []*figma.Node{
							{
								ID:   "1:4",
								Name: "Grandchild",
								Type: "RECTANGLE",
							},
						},
					},
				},
			},
			maxDepth:  0,
			wantID:    "1:2",
			wantName:  "Parent",
			wantType:  "FRAME",
			wantDepth: 2, // Should include all nested children
		},
		{
			name: "empty children",
			node: &figma.Node{
				ID:       "1:2",
				Name:     "Test Node",
				Type:     "FRAME",
				Children: []*figma.Node{},
			},
			maxDepth:  0,
			wantID:    "1:2",
			wantName:  "Test Node",
			wantType:  "FRAME",
			wantDepth: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildNodeTree(tt.node, tt.maxDepth, 0)

			if result.ID != tt.wantID {
				t.Errorf("buildNodeTree() ID = %q, want %q", result.ID, tt.wantID)
			}
			if result.Name != tt.wantName {
				t.Errorf("buildNodeTree() Name = %q, want %q", result.Name, tt.wantName)
			}
			if result.Type != tt.wantType {
				t.Errorf("buildNodeTree() Type = %q, want %q", result.Type, tt.wantType)
			}

			// Check depth
			actualDepth := countDepth(result)
			if actualDepth != tt.wantDepth {
				t.Errorf("buildNodeTree() depth = %d, want %d", actualDepth, tt.wantDepth)
			}
		})
	}
}

// countDepth counts the maximum depth of a NodeInfo tree
func countDepth(node NodeInfo) int {
	if len(node.Children) == 0 {
		return 0
	}
	maxChildDepth := 0
	for _, child := range node.Children {
		childDepth := countDepth(child)
		if childDepth > maxChildDepth {
			maxChildDepth = childDepth
		}
	}
	return maxChildDepth + 1
}

func TestBuildNodeTreeNilNode(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
		}
	}()

	result := buildNodeTree(nil, 0, 0)
	if result.ID != "" {
		t.Error("buildNodeTree(nil) should return empty NodeInfo")
	}
}

func TestDisplayVersions(t *testing.T) {
	tests := []struct {
		name     string
		versions *figma.VersionsResponse
	}{
		{
			name: "empty versions",
			versions: &figma.VersionsResponse{
				Versions: []*figma.Version{},
			},
		},
		{
			name: "versions with users",
			versions: &figma.VersionsResponse{
				Versions: []*figma.Version{
					{
						ID:        "v1",
						Label:     "Version 1",
						CreatedAt: "2024-01-15T10:00:00Z",
						User: &figma.User{
							Handle: "testuser",
							Email:  "test@example.com",
						},
						Description: "Test description",
					},
					{
						ID:          "v2",
						Label:       "",
						CreatedAt:   "2024-01-16T10:00:00Z",
						User:        nil,
						Description: "",
					},
					{
						ID:        "v3",
						Label:     "Version 3",
						CreatedAt: "2024-01-17T10:00:00Z",
						User: &figma.User{
							Email: "email@example.com",
						},
						Description: "Another description",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// displayVersions writes to output, so we just verify it doesn't panic
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("displayVersions() panicked: %v", r)
				}
			}()

			displayVersions(tt.versions)
		})
	}
}
