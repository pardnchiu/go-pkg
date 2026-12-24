//go:build !darwin

package filesystem

func realName(path string) string {
	return path
}
