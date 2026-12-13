// ai-generated: myteam spike repro - fixture sanitizer (masks credentials before saving).
package main

import (
	"encoding/json"
	"regexp"
)

// secretKeys are JSON keys whose values are credentials and must never reach git.
var secretKeys = map[string]bool{
	"token": true, "session_key": true, "sessionKey": true,
	"credential": true, "anonymToken": true, "aimsid": true,
	"username": true, "password": true, "auth_token": true,
}

var tokenQueryRe = regexp.MustCompile(`(token|credential|anonymToken)=[^&"\s]+`)

// sanitizeJSON masks secret values in a raw JSON response, keeping structure.
func sanitizeJSON(raw string) string {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return maskString(raw)
	}
	masked := maskValue(v)
	b, _ := json.MarshalIndent(masked, "", "  ")
	return string(b)
}

func maskValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			switch {
			case secretKeys[k]:
				out[k] = "<REDACTED>"
			case k == "endpoint" || k == "wt_endpoint" || k == "fetchBaseURL" || k == "api_server" || k == "apiServer":
				out[k] = maskString(toString(val))
			default:
				out[k] = maskValue(val)
			}
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = maskValue(val)
		}
		return out
	case string:
		return maskString(t)
	default:
		return v
	}
}

func toString(v any) string {
	s, _ := v.(string)
	return s
}

func maskString(s string) string {
	s = tokenQueryRe.ReplaceAllString(s, "$1=<REDACTED>")
	// mask long base64/hex blobs that are not field names
	s = regexp.MustCompile(`[A-Za-z0-9+/=_-]{40,}`).ReplaceAllString(s, "<REDACTED>")
	return s
}