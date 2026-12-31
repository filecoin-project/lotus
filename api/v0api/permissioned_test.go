package v0api

import "testing"

// PermissionedProxy panics on an API method without a perm tag, so constructing the
// proxy is the assertion.
func TestPermTags(t *testing.T) {
	_ = PermissionedFullAPI(&FullNodeStruct{})
}
