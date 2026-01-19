package figma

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
	Meta                *VariablesMeta                 `json:"meta,omitempty"`
	VariableCollections map[string]*VariableCollection `json:"variableCollections,omitempty"`
	Variables           map[string]*Variable           `json:"variables,omitempty"`
	TempIDToRealID      map[string]string              `json:"tempIdToRealId,omitempty"`
}

// VariablesMeta represents metadata in variables response
type VariablesMeta struct {
	VariablesServerSchemaVersion int `json:"variablesServerSchemaVersion"`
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
