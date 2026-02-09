package tools

// Tool represents a tool that an agent can call
type Tool struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Handler     func(args map[string]interface{}) (interface{}, error) `json:"-"`
}

// Registry manages available tools
type Registry struct {
	tools map[string]*Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]*Tool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(tool *Tool) {
	r.tools[tool.Name] = tool
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) (*Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// GetAll returns all registered tools
func (r *Registry) GetAll() map[string]*Tool {
	return r.tools
}

// This will be populated in Phase 5 with:
// - http_get tool
// - place_search tool (stubbed)
// - weather tool (stubbed)
