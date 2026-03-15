package image

import "strings"

// NormalizeRef ensures the reference has a tag and docker.io prefix if needed.
func NormalizeRef(ref string) string {
	// If no domain, prepend docker.io/library/.
	if !strings.Contains(ref, "/") {
		ref = "docker.io/library/" + ref
	} else if strings.Count(ref, "/") == 1 && !strings.Contains(strings.Split(ref, "/")[0], ".") {
		ref = "docker.io/" + ref
	}
	// If no tag, append :latest.
	if !strings.Contains(ref, ":") && !strings.Contains(ref, "@") {
		ref = ref + ":latest"
	}
	return ref
}
