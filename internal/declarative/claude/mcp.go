package claude

// resolveMCPServer fills in the API's defaults for a server's skills, because a
// plan compares only the keys that are present.
func resolveMCPServer(want, got map[string]any) map[string]any {
	if got["skills"] == nil {
		return want
	}
	defaults := map[string]any{"type": "disabled"}
	if skills, _ := want["skills"].(map[string]any); skills != nil && skills["type"] != "disabled" {
		defaults = map[string]any{
			"default_config": map[string]any{"permission_policy": map[string]any{"type": "ask_once"}},
		}
	}
	return overlay(map[string]any{"skills": defaults}, want)
}

func overlay(defaults, declared map[string]any) map[string]any {
	for key, value := range declared {
		nestedDefaults, hasDefaults := defaults[key].(map[string]any)
		if nested, ok := value.(map[string]any); ok && hasDefaults {
			overlay(nestedDefaults, nested)
		} else if value != nil || defaults[key] == nil {
			defaults[key] = value
		}
	}
	return defaults
}
