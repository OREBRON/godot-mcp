package server

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type sceneTreeIn struct {
	NodePath string `json:"node_path,omitempty" jsonschema:"node to start from, relative to the scene root, e.g. \"Player\" (default \".\", the root); an unknown path fails and lists the children that exist"`
	MaxDepth int    `json:"max_depth,omitempty" jsonschema:"levels below node_path to include (default 4); deeper nodes report only child_count"`
	Offset   int    `json:"offset,omitempty" jsonschema:"skip this many nodes, counted in tree order (default 0); pass the next_offset of the previous answer to read the next page"`
	Limit    int    `json:"limit,omitempty" jsonschema:"most nodes in one answer, 1 to 500 (default 500)"`
}

type nodeGetIn struct {
	NodePath        string   `json:"node_path" jsonschema:"node relative to the scene root, e.g. \".\" or \"Player/Sprite2D\""`
	Properties      []string `json:"properties,omitempty" jsonschema:"property names to read, e.g. [\"position\", \"shape:size\"] (a colon path reads inside a resource); empty returns every stored property that differs from its default"`
	IncludeDefaults bool     `json:"include_defaults,omitempty" jsonschema:"with empty properties, also return properties that still have their default value (default false)"`
}

type sceneOpenIn struct {
	Path string `json:"path" jsonschema:"res:// path of a .tscn or .scn file, e.g. \"res://scenes/level.tscn\"; a uid:// also works"`
}

type sceneCreateIn struct {
	Path     string `json:"path" jsonschema:"res:// path for the new .tscn file, e.g. \"res://scenes/player_ship.tscn\"; it must not exist yet; missing folders are created"`
	RootType string `json:"root_type" jsonschema:"class of the root node: built-in such as Node2D, Node3D, Control or CharacterBody2D, or a class_name script class that extends Node; an unknown, abstract or non-Node class fails with INVALID_TYPE"`
	RootName string `json:"root_name,omitempty" jsonschema:"name of the root node (default: the file name in PascalCase, e.g. \"PlayerShip\" for player_ship.tscn)"`
}

type sceneSaveIn struct {
	Path string `json:"path,omitempty" jsonschema:"res:// path ending in .tscn or .scn to save the edited scene as, e.g. \"res://scenes/level_2.tscn\"; a file already there is overwritten; empty saves it in place"`
}

type nodeAddIn struct {
	ParentPath string         `json:"parent_path,omitempty" jsonschema:"parent node relative to the scene root, e.g. \"Player\" (default \".\", the root)"`
	Type       string         `json:"type,omitempty" jsonschema:"class to create: built-in, e.g. Sprite2D, CollisionShape2D, Label, or a class_name from your scripts. Give type or scene, not both."`
	Scene      string         `json:"scene,omitempty" jsonschema:"res:// path of a .tscn to instance as a child, instead of type"`
	Name       string         `json:"name,omitempty" jsonschema:"node name (default: the class or scene name); Godot appends a number if it is taken"`
	Properties map[string]any `json:"properties,omitempty" jsonschema:"properties to set, e.g. {\"position\": [100, 50]}; same value format as node_set_properties"`
}

type nodeSetPropertiesIn struct {
	NodePath   string         `json:"node_path" jsonschema:"node relative to the scene root, e.g. \".\" or \"Player/Sprite2D\""`
	Properties map[string]any `json:"properties" jsonschema:"property name to value. Numbers, strings and booleans as JSON; vectors as [x, y] or {\"x\":..,\"y\":..}; colours as \"#ff8800\" or [r, g, b, a]; resources and scripts as res:// paths; a new resource as {\"type\": \"RectangleShape2D\", \"size\": [16, 16]}; anything else in Godot's text form, e.g. \"Rect2(0, 0, 16, 16)\". Nested values use a colon path, e.g. \"shape:size\"."`
}

type nodeDeleteIn struct {
	NodePath string `json:"node_path" jsonschema:"node to delete with all of its children, relative to the scene root, e.g. \"Enemies/Slime\"; the root itself cannot be deleted"`
}

type nodeSignalIn struct {
	From       string `json:"from" jsonschema:"node that emits the signal, relative to the scene root, e.g. \"UI/StartButton\""`
	Signal     string `json:"signal" jsonschema:"signal name, e.g. \"pressed\" or \"body_entered\""`
	To         string `json:"to" jsonschema:"node whose method the signal calls, relative to the scene root, e.g. \".\""`
	Method     string `json:"method" jsonschema:"method name on the target, without parentheses, e.g. \"_on_start_button_pressed\"; it must already exist in its script or class"`
	Disconnect bool   `json:"disconnect,omitempty" jsonschema:"remove the connection instead of adding it (default false: connect)"`
}

type projectSettingsGetIn struct {
	Prefix      string   `json:"prefix,omitempty" jsonschema:"settings whose name starts with this, e.g. \"display/window/\", or \"input/\" for input actions; with names too, both sets are returned"`
	Names       []string `json:"names,omitempty" jsonschema:"exact setting names to read, e.g. [\"application/config/name\"]; names that do not exist are left out"`
	ChangedOnly bool     `json:"changed_only,omitempty" jsonschema:"only settings that differ from Godot's defaults (default false: every match)"`
}

type projectSettingsSetIn struct {
	Settings map[string]any `json:"settings" jsonschema:"setting name to value, e.g. {\"application/config/description\": \"A platformer\"}; same value format as node_set_properties"`
}

type inputActionSetIn struct {
	Action        string   `json:"action" jsonschema:"action name without \"/\", e.g. \"jump\"; stored as the setting input/jump"`
	Keys          []string `json:"keys,omitempty" jsonschema:"keys by Godot name, e.g. [\"Space\", \"W\", \"Left\", \"F1\", \"Ctrl+S\"], with Ctrl, Shift, Alt or Meta as modifiers; added as physical keys, as the Input Map editor does; an unknown name fails with INVALID_PARAMS"`
	MouseButtons  []string `json:"mouse_buttons,omitempty" jsonschema:"\"left\", \"right\", \"middle\", \"wheel_up\" or \"wheel_down\""`
	JoypadButtons []int    `json:"joypad_buttons,omitempty" jsonschema:"joypad button indices, e.g. 0 for the bottom face button; sticks (axes) cannot be set here"`
	Deadzone      *float64 `json:"deadzone,omitempty" jsonschema:"the action's deadzone, as in the Input Map editor (default 0.2)"`
	Remove        bool     `json:"remove,omitempty" jsonschema:"delete the action instead (default false); the other parameters are then ignored"`
}

type nodeMoveIn struct {
	NodePath         string `json:"node_path" jsonschema:"node to change, relative to the scene root"`
	NewName          string `json:"new_name,omitempty" jsonschema:"new name, e.g. \"Player\" (default: keep the name); Godot appends a number if a sibling has the name"`
	NewParent        string `json:"new_parent,omitempty" jsonschema:"move it under this node, relative to the scene root, e.g. \"World/Enemies\" (default: stay under the current parent); its global position is kept"`
	Index            *int   `json:"index,omitempty" jsonschema:"its position among its siblings, 0 first (default: unchanged; after a reparent it goes last)"`
	EditableChildren *bool  `json:"editable_children,omitempty" jsonschema:"true or false, on an instanced scene only (default: unchanged): let its inner nodes be changed here, like the editor's Editable Children"`
}

type nodeDuplicateIn struct {
	NodePath string `json:"node_path" jsonschema:"node to copy with its children, relative to the scene root"`
	Name     string `json:"name,omitempty" jsonschema:"name of the copy (default: Godot numbers it, e.g. Enemy2)"`
}

type resourceSaveIn struct {
	Path       string         `json:"path" jsonschema:"res:// path of the file to write, ending in .tres (text) or .res (binary), e.g. \"res://materials/red.tres\"; missing folders are created"`
	Type       string         `json:"type" jsonschema:"resource class: built-in such as StandardMaterial3D or RectangleShape2D, or a class_name from your scripts"`
	Properties map[string]any `json:"properties,omitempty" jsonschema:"property name to value, in node_set_properties' value format, e.g. {\"albedo_color\": \"#ff0000\"}; a nested resource inline as {\"type\": \"RectangleShape2D\", \"size\": [16, 16]}. Empty keeps the class defaults"`
	Overwrite  bool           `json:"overwrite,omitempty" jsonschema:"replace a file that already exists (default false: an existing file fails with FILE_EXISTS)"`
}

type screenshotIn struct {
	Viewport string `json:"viewport,omitempty" jsonschema:"\"2d\", \"3d\" or \"auto\" (default auto: 3d when the scene root is a Node3D, else 2d)"`
	MaxWidth int    `json:"max_width,omitempty" jsonschema:"scale the image down to at most this many pixels wide (default 1280)"`
}

func (s *Server) addSceneTools() {
	addEditorTool[sceneTreeIn](s, &mcp.Tool{
		Name: "scene_tree",
		Description: "Show the node tree of the scene open in the editor: name, type, path, script and instanced scene of each node. " +
			"Call it before node_* edits to get the paths they take as node_path. Needs the editor plugin and an open scene (open one with scene_open). " +
			"Nodes inside instanced scenes are not listed. An answer shows at most 500 nodes; next_offset, when present, reads the rest.",
		Annotations: readOnly,
	}, "scene_tree", 15*time.Second)
	addEditorTool[sceneOpenIn](s, &mcp.Tool{
		Name: "scene_open",
		Description: "Open a .tscn or .scn scene in the editor and make it the edited scene; scene_tree and node_* tools then work on it. Needs the editor plugin. " +
			"Returns the scene path and its root's name and type. " +
			"Fails with FILE_NOT_FOUND when the file does not exist (create one with scene_create), and OPEN_FAILED when the editor cannot load it, for example because it does not parse.",
		Annotations: harmless,
	}, "scene_open", time.Minute, "path")
	addEditorTool[sceneCreateIn](s, &mcp.Tool{
		Name: "scene_create",
		Description: "Create a new .tscn scene with a single root node and open it as the edited scene, ready for node_add. Needs the editor plugin. " +
			"Returns the scene path and the root's name and type. An existing file fails with FILE_EXISTS; open it with scene_open instead.",
		Annotations: editorEdit,
	}, "scene_create", time.Minute, "path")
	addEditorTool[sceneSaveIn](s, &mcp.Tool{
		Name: "scene_save",
		Description: "Save the edited scene to disk. Node edits change nothing on disk until this is called, and game_run loads scenes from disk, so save before running. " +
			"Needs the editor plugin and an open scene. Returns the saved path. A scene that was never saved needs path.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: ptr(true), IdempotentHint: true, OpenWorldHint: ptr(false)},
	}, "scene_save", time.Minute, "path")
	addEditorTool[resourceSaveIn](s, &mcp.Tool{
		Name: "resource_save",
		Description: "Write a resource file (.tres or .res) of a built-in class or a class_name class with its properties: a material, a shape, an item's data. " +
			"Assign it to a node property by its res:// path with node_set_properties. Needs the editor plugin. Returns the saved path and type. " +
			"Writing a file is not undoable. " +
			"Fails with FILE_EXISTS unless overwrite is true, and INVALID_VALUE for a class that is not a resource or a property the class does not have.",
		Annotations: destructive,
	}, "resource_save", 30*time.Second, "path")
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name: "editor_screenshot",
		Description: "Capture the editor's 2D or 3D viewport as a PNG image, to check layout and visuals of the edited scene; for the running game use game_screenshot. " +
			"Needs the editor plugin and an editor with a window (it fails with NOT_AVAILABLE_HEADLESS when headless). " +
			"Returns the image plus width, height, viewport and stale: " +
			"true means the editor window drew nothing for 5 seconds (behind other windows or minimised), so the image is its last frame.",
		Annotations: readOnly,
	}, s.editorScreenshot)
}

func (s *Server) addNodeTools() {
	addEditorTool[nodeGetIn](s, &mcp.Tool{
		Name: "node_get",
		Description: "Read properties of a node in the edited scene, to see its current values before changing them or to confirm a change. " +
			"By default returns only stored properties that differ from the class default, which keeps the answer short. " +
			"Returns path, type and properties, with values in the form node_set_properties accepts: " +
			"plain JSON, res:// paths, Godot text such as \"Vector2(1, 2)\", inline resources as {\"type\": ...}. Needs the editor plugin and an open scene. " +
			"A wrong path fails with NODE_NOT_FOUND listing the children that exist; an unknown property with PROPERTY_NOT_FOUND and similar names.",
		Annotations: readOnly,
	}, "node_get", 15*time.Second)
	addEditorTool[nodeAddIn](s, &mcp.Tool{
		Name: "node_add",
		Description: "Add a node (by class) or an instanced scene (by res:// path) under a parent in the edited scene, optionally setting properties. " +
			"The user can undo it with Ctrl+Z. Returns the new node's path, name and type; " +
			"Godot appends a number to the name if a sibling has it, so use the returned path. Needs the editor plugin and an open scene. " +
			"Fails with INVALID_TYPE for an unknown or non-Node class (shapes and materials go on a node property instead), and with FOREIGN_NODE under a node inside an instanced scene unless node_move turned on its Editable Children. " +
			"A bad property value adds nothing.",
		Annotations: editorEdit,
	}, "node_add", 15*time.Second, "scene")
	addEditorTool[nodeSetPropertiesIn](s, &mcp.Tool{
		Name: "node_set_properties",
		Description: "Set one or more properties of a node in the edited scene as a single undoable action. Attach a script with {\"script\": \"res://player.gd\"}. " +
			"Every value is checked first, so a bad one changes nothing: " +
			"an unknown name fails with PROPERTY_NOT_FOUND and similar names, a wrong value with INVALID_VALUE and an example. " +
			"Returns the new values as Godot stored them. Needs the editor plugin and an open scene; " +
			"nodes inside an instanced scene need Editable Children (node_move). Look up property names with node_get or class_info.",
		Annotations: harmless,
	}, "node_set_properties", 15*time.Second)
	addEditorTool[nodeDeleteIn](s, &mcp.Tool{
		Name: "node_delete",
		Description: "Delete a node and its children from the edited scene. The user can undo it with Ctrl+Z until the scene is closed. " +
			"Returns the deleted path and nodes_removed, the number of scene nodes removed. " +
			"To see which children go with it, call scene_tree with this node_path first. Needs the editor plugin and an open scene. " +
			"The scene root cannot be deleted. A node that comes from an instanced scene is refused with FOREIGN_NODE; delete the instance itself instead.",
		Annotations: destructive,
	}, "node_delete", 15*time.Second)
	addEditorTool[nodeMoveIn](s, &mcp.Tool{
		Name: "node_move",
		Description: "Rename, reparent or reorder a node in the edited scene as one action the user can undo with Ctrl+Z; combine new_name, new_parent and index as needed. " +
			"Properties and children move with it, unlike deleting and adding it again. " +
			"editable_children turns the editor's Editable Children on or off for an instanced scene, so node_set_properties can change its inner nodes. " +
			"Returns the node's new path and name. Needs the editor plugin and an open scene. " +
			"Fails with INVALID_PARAMS when no change is given or the root would move, and FOREIGN_NODE for a node inside an instanced scene.",
		Annotations: harmless,
	}, "node_move", 15*time.Second)
	addEditorTool[nodeDuplicateIn](s, &mcp.Tool{
		Name: "node_duplicate",
		Description: "Copy a node with its children and properties under the same parent, right after the original, as one action the user can undo with Ctrl+Z. " +
			"Without name the copy keeps the original's name plus a number, e.g. Enemy2; a taken name is numbered the same way. Returns the copy's path and name; " +
			"pass that path to node_set_properties or node_move to place it. Needs the editor plugin and an open scene. " +
			"The scene root and nodes that come from an instanced scene cannot be copied.",
		Annotations: editorEdit,
	}, "node_duplicate", 15*time.Second)
	addEditorTool[nodeSignalIn](s, &mcp.Tool{
		Name: "node_signal_connect",
		Description: "Connect a signal of one node in the edited scene to a method of another, or disconnect it, as the editor's Node dock does. " +
			"The connection is saved with the scene and the user can undo it with Ctrl+Z. Add the method to the target's script first and run script_check. " +
			"Calling it again changes nothing. Returns connected and the signal's connections in the scene (to, method). " +
			"Fails with SIGNAL_NOT_FOUND listing the node's signals, or METHOD_NOT_FOUND. Needs the editor plugin and an open scene.",
		Annotations: harmless,
	}, "node_signal_connect", 15*time.Second)
}

func (s *Server) addSettingsTools() {
	addEditorTool[projectSettingsGetIn](s, &mcp.Tool{
		Name: "project_settings_get",
		Description: "Read project settings (project.godot) through the editor, to find a setting's exact name and value before project_settings_set. " +
			"Give prefix, names or both; with neither it fails. Needs the editor plugin. Returns settings (name to value) and count; " +
			"at most 300, and limit_reached is true when the list stopped there.",
		Annotations: readOnly,
	}, "project_settings_get", 15*time.Second)
	addEditorTool[projectSettingsSetIn](s, &mcp.Tool{
		Name: "project_settings_set",
		Description: "Change existing project settings through the editor and save project.godot, as one action the user can undo with Ctrl+Z. " +
			"Find exact names with project_settings_get; for input actions use input_action_set. Needs the editor plugin. Returns the new values. " +
			"Nothing changes unless every name exists and every value converts; an unknown name fails with similar names suggested. " +
			"Some settings, such as the renderer, apply only after the editor or the game restarts.",
		Annotations: harmless,
	}, "project_settings_set", 30*time.Second)
	addEditorTool[inputActionSetIn](s, &mcp.Tool{
		Name: "input_action_set",
		Description: "Create an input action, or replace all of its events, from keys, mouse buttons and joypad buttons; remove: true deletes it. " +
			"Use it rather than project_settings_set to add or rebind controls: it builds the events from names. Give at least one key or button unless removing. " +
			"Saved to project.godot through the editor, undoable with Ctrl+Z. Needs the editor plugin. Returns the action, deadzone and events as text. " +
			"Games started afterwards with game_run have it, and game_input can press it.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: ptr(true), IdempotentHint: true, OpenWorldHint: ptr(false)},
	}, "input_action_set", 30*time.Second)
}

func (s *Server) editorScreenshot(ctx context.Context, _ *mcp.CallToolRequest, in screenshotIn) (*mcp.CallToolResult, any, error) {
	data, err := s.call(ctx, "editor_screenshot", in, 20*time.Second)
	if err != nil {
		return nil, nil, err
	}
	r, err := imageResult(data)
	return r, nil, err
}
