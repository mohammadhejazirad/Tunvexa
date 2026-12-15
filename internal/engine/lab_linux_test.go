package engine

import "os"

func openLab(path string) (*os.File, error) {
	return checkedFile(path, 40845472, "3ff581e904df6c36f2fa55669fb0fe48a8c8f19f3e88e926081bd6e944f8fa8e")
}
