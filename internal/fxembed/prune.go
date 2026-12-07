package fxembed

// noisyKeys are fields that bloat LLM context without adding much signal:
// `raw_*` carry facet offsets duplicating `text`, and banner images are rarely useful.
var noisyKeys = map[string]struct{}{
	"raw_text":           {},
	"raw_description":    {},
	"banner_url":         {},
	"display_text_range": {},
}

// Prune drops noisy keys and null values recursively, in place.
func Prune(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, noisy := noisyKeys[k]; noisy || val == nil {
				delete(t, k)
				continue
			}
			t[k] = Prune(val)
		}
	case []any:
		for i := range t {
			t[i] = Prune(t[i])
		}
	}
	return v
}
