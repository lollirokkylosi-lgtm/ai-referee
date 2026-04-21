package flow

// Flow represents a named sequence of browser steps to execute against a web app.
type Flow struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	BaseURL     string `yaml:"baseUrl"`
	Timeout     int    `yaml:"timeout"`
	Steps       []Step `yaml:"steps"`
}

// Step is a single action within a flow.
type Step struct {
	Action   string `yaml:"action"`
	Selector string `yaml:"selector"`
	URL      string `yaml:"url"`
	Value    string `yaml:"value"`
	Contains string `yaml:"contains"`
	Label    string `yaml:"label"`
}
