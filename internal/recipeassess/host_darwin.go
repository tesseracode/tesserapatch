//go:build darwin && !ios

package recipeassess

// hostPathMax is the host's PATH_MAX, which counts the terminating NUL.
const hostPathMax = 1024
