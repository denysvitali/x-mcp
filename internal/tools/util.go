package tools

import (
	"net/url"
	"strconv"
)

// q builds query values from key/value pairs, skipping empty values.
func q(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] != "" {
			v.Set(kv[i], kv[i+1])
		}
	}
	return v
}

func merge(a, b url.Values) url.Values {
	for k, vs := range b {
		a[k] = vs
	}
	return a
}

func itoa(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func btoa(b bool) string {
	if b {
		return "1"
	}
	return ""
}


func ptr[T any](v T) *T { return &v }
