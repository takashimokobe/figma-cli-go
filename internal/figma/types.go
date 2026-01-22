package figma

// NodeType constants
const (
	NodeTypeDocument       = "DOCUMENT"
	NodeTypeCanvas         = "CANVAS"
	NodeTypeFrame          = "FRAME"
	NodeTypeGroup          = "GROUP"
	NodeTypeVector         = "VECTOR"
	NodeTypeBoolean        = "BOOLEAN"
	NodeTypeStar           = "STAR"
	NodeTypeLine           = "LINE"
	NodeTypeEllipse        = "ELLIPSE"
	NodeTypeRegularPolygon = "REGULAR_POLYGON"
	NodeTypeRectangle      = "RECTANGLE"
	NodeTypeText           = "TEXT"
	NodeTypeSlice          = "SLICE"
	NodeTypeComponent      = "COMPONENT"
	NodeTypeInstance       = "INSTANCE"
)

// BlendMode constants
const (
	BlendModePassThrough = "PASS_THROUGH"
	BlendModeNormal      = "NORMAL"
	BlendModeDarken      = "DARKEN"
	BlendModeMultiply    = "MULTIPLY"
	BlendModeLinearBurn  = "LINEAR_BURN"
	BlendModeColorBurn   = "COLOR_BURN"
	BlendModeLighten     = "LIGHTEN"
	BlendModeScreen      = "SCREEN"
	BlendModeLinearDodge = "LINEAR_DODGE"
	BlendModeColorDodge  = "COLOR_DODGE"
	BlendModeOverlay     = "OVERLAY"
	BlendModeSoftLight   = "SOFT_LIGHT"
	BlendModeHardLight   = "HARD_LIGHT"
	BlendModeDifference  = "DIFFERENCE"
	BlendModeExclusion   = "EXCLUSION"
	BlendModeHue         = "HUE"
	BlendModeSaturation  = "SATURATION"
	BlendModeColor       = "COLOR"
	BlendModeLuminosity  = "LUMINOSITY"
)

// PaintType constants
const (
	PaintTypeSolid           = "SOLID"
	PaintTypeGradientLinear  = "GRADIENT_LINEAR"
	PaintTypeGradientRadial  = "GRADIENT_RADIAL"
	PaintTypeGradientAngular = "GRADIENT_ANGULAR"
	PaintTypeGradientDiamond = "GRADIENT_DIAMOND"
	PaintTypeImage           = "IMAGE"
	PaintTypeEmoji           = "EMOJI"
)

// EffectType constants
const (
	EffectTypeInnerShadow    = "INNER_SHADOW"
	EffectTypeDropShadow     = "DROP_SHADOW"
	EffectTypeLayerBlur      = "LAYER_BLUR"
	EffectTypeBackgroundBlur = "BACKGROUND_BLUR"
)

// FileResponse represents the full file content response
type FileResponse struct {
	Name          string                `json:"name"`
	Role          string                `json:"role"`
	LastModified  string                `json:"lastModified"`
	EditorType    string                `json:"editorType"`
	ThumbnailURL  string                `json:"thumbnailUrl"`
	Version       string                `json:"version"`
	Document      *Node                 `json:"document"`
	Components    map[string]*Component `json:"components"`
	ComponentSets map[string]*Component `json:"componentSets"`
	Styles        map[string]*Style     `json:"styles"`
	SchemaVersion int                   `json:"schemaVersion"`
	MainFileKey   string                `json:"mainFileKey,omitempty"`
	Branches      []*Branch             `json:"branches,omitempty"`
}

// AllNodes returns all nodes in the document tree (depth-first traversal)
func (f *FileResponse) AllNodes() []*Node {
	if f == nil || f.Document == nil {
		return nil
	}

	var nodes []*Node
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		nodes = append(nodes, n)
		if n.Children != nil {
			for _, child := range n.Children {
				walk(child)
			}
		}
	}
	walk(f.Document)
	return nodes
}

// FindNodesByType filters nodes by type and returns matching nodes
func (f *FileResponse) FindNodesByType(nodeType string) []*Node {
	allNodes := f.AllNodes()
	var filtered []*Node
	for _, node := range allNodes {
		if node.Type == nodeType {
			filtered = append(filtered, node)
		}
	}
	return filtered
}

// FileMetaResponse represents file metadata only (wrapper)
type FileMetaResponse struct {
	File *FileMeta `json:"file"`
}

// FileMeta represents the actual file metadata
type FileMeta struct {
	Name          string `json:"name"`
	FolderName    string `json:"folder_name"`
	Role          string `json:"role"`
	LastTouchedAt string `json:"last_touched_at"`
	EditorType    string `json:"editorType"`
	ThumbnailURL  string `json:"thumbnail_url"`
	Version       string `json:"version"`
	URL           string `json:"url"`
	LinkAccess    string `json:"link_access"`
	Creator       *User  `json:"creator"`
	LastTouchedBy *User  `json:"last_touched_by"`
}

// Node represents a Figma node
type Node struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Type     string                 `json:"type"`
	Children []*Node                `json:"children,omitempty"`
	Visible  *bool                  `json:"visible,omitempty"`
	Data     map[string]interface{} `json:"-"`
}

// NodesResponse represents the response for specific nodes
type NodesResponse struct {
	Nodes map[string]*NodeResponse `json:"nodes"`
}

// NodeResponse wraps a single node
type NodeResponse struct {
	Document *Node `json:"document"`
}

// Component represents a Figma component
type Component struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// ComponentSet represents a component set
type ComponentSet struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// Style represents a Figma style
type Style struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	StyleType   string `json:"styleType"`
	Description string `json:"description,omitempty"`
}

// Branch represents a branch
type Branch struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	LastModified string `json:"lastModified"`
}

// ImageResponse represents the response from the images endpoint
type ImageResponse struct {
	Images map[string]string `json:"images"`
	Error  bool              `json:"error"`
	Status int               `json:"status"`
}

// Comment represents a Figma comment
type Comment struct {
	ID         string      `json:"id"`
	Message    string      `json:"message"`
	ClientMeta *ClientMeta `json:"client_meta,omitempty"`
	CreatedAt  string      `json:"created_at"`
	User       *User       `json:"user"`
	Replies    []*Comment  `json:"replies,omitempty"`
}

// ClientMeta represents comment positioning metadata
type ClientMeta struct {
	X          float64     `json:"x,omitempty"`
	Y          float64     `json:"y,omitempty"`
	NodeID     string      `json:"node_id,omitempty"`
	NodeOffset *NodeOffset `json:"node_offset,omitempty"`
}

// NodeOffset represents offset within a node
type NodeOffset struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// CommentsResponse represents the response from listing comments
type CommentsResponse struct {
	Comments []*Comment `json:"comments"`
}

// CreateCommentRequest represents the request body for creating a comment
type CreateCommentRequest struct {
	Message    string      `json:"message"`
	ClientMeta *ClientMeta `json:"client_meta,omitempty"`
}

// CreateCommentResponse represents the response from creating a comment
type CreateCommentResponse struct {
	Comment *Comment `json:"comment"`
}

// Project represents a Figma project
type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ProjectsResponse represents the response from listing projects
type ProjectsResponse struct {
	Projects []*Project `json:"projects"`
}

// ProjectFile represents a file in a project
type ProjectFile struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	LastModified string `json:"last_modified,omitempty"`
}

// ProjectFilesResponse represents the response from listing project files
type ProjectFilesResponse struct {
	Files []*ProjectFile `json:"files"`
}

// User represents a Figma user
type User struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Handle string `json:"handle"`
	ImgURL string `json:"img_url"`
}

// ErrorResponse represents an API error
type ErrorResponse struct {
	Err    string `json:"err"`
	Status int    `json:"status"`
}

// VariableCollection represents a variable collection
type VariableCollection struct {
	ID                   string            `json:"id"`
	Name                 string            `json:"name"`
	Key                  string            `json:"key"`
	VariableIDs          []string          `json:"variableIds,omitempty"`
	Modes                []*VariableMode   `json:"modes,omitempty"`
	DefaultModeID        string            `json:"defaultModeId,omitempty"`
	HiddenFromPublishing bool              `json:"hiddenFromPublishing,omitempty"`
	ParentCollectionID   string            `json:"parentVariableCollectionId,omitempty"`
	InitialModeMapping   map[string]string `json:"initialModeIdToParentModeIdMapping,omitempty"`
}

// VariableMode represents a mode within a variable collection
type VariableMode struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Variable represents a Figma variable
type Variable struct {
	ID                   string                 `json:"id"`
	Name                 string                 `json:"name"`
	Key                  string                 `json:"key"`
	VariableCollectionID string                 `json:"variableCollectionId"`
	ResolvedType         string                 `json:"resolvedType"` // BOOLEAN, FLOAT, STRING, COLOR
	ValuesByMode         map[string]interface{} `json:"valuesByMode"`
	Scopes               []string               `json:"scopes,omitempty"`
	CodeSyntax           map[string]string      `json:"codeSyntax,omitempty"`
	HiddenFromPublishing bool                   `json:"hiddenFromPublishing,omitempty"`
}

// VariablesResponse represents the response from variables endpoints
type VariablesResponse struct {
	Status int            `json:"status,omitempty"`
	Error  bool           `json:"error,omitempty"`
	Meta   *VariablesMeta `json:"meta,omitempty"`
}

// VariablesMeta represents metadata in variables response (contains the actual data)
type VariablesMeta struct {
	VariableCollections map[string]*VariableCollection `json:"variableCollections,omitempty"`
	Variables           map[string]*Variable           `json:"variables,omitempty"`
}

// VariablesRequest represents a request to create/update/delete variables
type VariablesRequest struct {
	VariableCollections []*VariableCollectionAction `json:"variableCollections,omitempty"`
	VariableModes       []*VariableModeAction       `json:"variableModes,omitempty"`
	Variables           []*VariableAction           `json:"variables,omitempty"`
	VariableModeValues  []*VariableModeValueAction  `json:"variableModeValues,omitempty"`
}

// VariableCollectionAction represents an action on a variable collection
type VariableCollectionAction struct {
	Action string              `json:"action"` // CREATE, UPDATE, DELETE
	ID     string              `json:"id,omitempty"`
	Data   *VariableCollection `json:"data,omitempty"`
}

// VariableModeAction represents an action on a variable mode
type VariableModeAction struct {
	Action string        `json:"action"`
	ID     string        `json:"id,omitempty"`
	Data   *VariableMode `json:"data,omitempty"`
}

// VariableAction represents an action on a variable
type VariableAction struct {
	Action string    `json:"action"`
	ID     string    `json:"id,omitempty"`
	Data   *Variable `json:"data,omitempty"`
}

// VariableModeValueAction represents setting a variable value for a mode
type VariableModeValueAction struct {
	Action     string      `json:"action"` // SET, REMOVE_OVERRIDE
	VariableID string      `json:"variableId"`
	ModeID     string      `json:"modeId"`
	Value      interface{} `json:"value,omitempty"`
}

// LibraryAnalyticsActionsResponse represents actions analytics response
type LibraryAnalyticsActionsResponse struct {
	Rows     []map[string]interface{} `json:"rows"`
	NextPage bool                     `json:"next_page"`
	Cursor   string                   `json:"cursor,omitempty"`
}

// LibraryAnalyticsUsagesResponse represents usages analytics response
type LibraryAnalyticsUsagesResponse struct {
	Rows     []map[string]interface{} `json:"rows"`
	NextPage bool                     `json:"next_page"`
	Cursor   string                   `json:"cursor,omitempty"`
}

// Version represents a file version
type Version struct {
	ID          string `json:"id"`
	CreatedAt   string `json:"created_at"`
	Label       string `json:"label,omitempty"`
	Description string `json:"description,omitempty"`
	User        *User  `json:"user,omitempty"`
}

// VersionsResponse represents the response from file versions endpoint
type VersionsResponse struct {
	Versions []*Version `json:"versions"`
}

// Color represents an RGBA color
type Color struct {
	R float64 `json:"r"`
	G float64 `json:"g"`
	B float64 `json:"b"`
	A float64 `json:"a"`
}

// ColorStop represents a color stop in a gradient
type ColorStop struct {
	Position float64 `json:"position"`
	Color    *Color  `json:"color"`
}

// Paint represents a paint/fill style
type Paint struct {
	Type           string       `json:"type"`
	Visible        bool         `json:"visible,omitempty"`
	Opacity        float64      `json:"opacity,omitempty"`
	Color          *Color       `json:"color,omitempty"`
	GradientStops  []*ColorStop `json:"gradientStops,omitempty"`
	ImageTransform [][]float64  `json:"imageTransform,omitempty"`
	ScaleMode      string       `json:"scaleMode,omitempty"`
	ImageHash      string       `json:"imageHash,omitempty"`
}

// Effect represents a visual effect (shadow, blur, etc.)
type Effect struct {
	Type                 string  `json:"type"`
	Visible              bool    `json:"visible,omitempty"`
	Radius               float64 `json:"radius,omitempty"`
	Color                *Color  `json:"color,omitempty"`
	Offset               *Vector `json:"offset,omitempty"`
	Spread               float64 `json:"spread,omitempty"`
	ShowShadowBehindNode bool    `json:"showShadowBehindNode,omitempty"`
}

// Vector represents a 2D vector
type Vector struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// TypeStyle represents text style properties
type TypeStyle struct {
	FontFamily          string  `json:"fontFamily,omitempty"`
	FontPostScriptName  string  `json:"fontPostScriptName,omitempty"`
	FontSize            float64 `json:"fontSize,omitempty"`
	FontWeight          float64 `json:"fontWeight,omitempty"`
	LineHeightPx        float64 `json:"lineHeightPx,omitempty"`
	LineHeightPercent   float64 `json:"lineHeightPercent,omitempty"`
	LetterSpacing       float64 `json:"letterSpacing,omitempty"`
	TextAlignHorizontal string  `json:"textAlignHorizontal,omitempty"`
	TextAlignVertical   string  `json:"textAlignVertical,omitempty"`
	TextCase            string  `json:"textCase,omitempty"`
	TextDecoration      string  `json:"textDecoration,omitempty"`
}
