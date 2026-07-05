package util

import "net/url"

func MatchUrlEncoded(s1, s2 string, matchExact bool) (bool, error) {
	v1, err := url.ParseQuery(s1)
	if err != nil {
		return false, err
	}
	v2, err := url.ParseQuery(s2)
	if err != nil {
		return false, err
	}
	// url.Values are maps with []string values
	return mapsEqual(v1, v2, matchExact), nil
}

func mapsEqual(v1, v2 url.Values, matchExact bool) bool {
	if matchExact && len(v1) != len(v2) {
		return false
	}
	for k, vals1 := range v1 {
		vals2, ok := v2[k]
		if !ok || !stringSlicesEqual(vals1, vals2) {
			return false
		}
	}
	return true
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func IsValidURLEncoded(value string) bool {
	_, err := url.ParseQuery(value)
	return err == nil
}
