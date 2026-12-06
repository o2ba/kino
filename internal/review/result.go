package review

const (
	VerdictChangesRequested = "changes_requested"
	VerdictComment          = "comment"
)

type Result struct {
	Verdict  string    `json:"verdict"`
	Summary  string    `json:"summary"`
	Comments []Comment `json:"comments"`
}

type Comment struct {
	Subagent string `json:"subagent"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Body     string `json:"body"`
}

const resultSchema = `{
  "type": "object",
  "properties": {
    "verdict": {"type": "string", "enum": ["changes_requested", "comment"]},
    "summary": {"type": "string"},
    "comments": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "subagent": {"type": "string"},
          "path": {"type": "string"},
          "line": {"type": "integer", "minimum": 1},
          "body": {"type": "string"}
        },
        "required": ["subagent", "path", "line", "body"]
      }
    }
  },
  "required": ["verdict", "summary", "comments"]
}`

type Reply struct {
	Body string `json:"body"`
}

const replySchema = `{
  "type": "object",
  "properties": {
    "body": {"type": "string", "minLength": 1}
  },
  "required": ["body"]
}`
