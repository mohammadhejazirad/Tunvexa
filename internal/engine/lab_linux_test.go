package engine

import "os"

func openLab(path string) (*os.File, error) {
	if os.Getenv("TVX_STOCK_PEER") == "1" {
		return checkedFile(path, 40845472, "3ff581e904df6c36f2fa55669fb0fe48a8c8f19f3e88e926081bd6e944f8fa8e")
	}
	return checkedFile(path, 40849568, "916428eb40cb11f5eec2b04ae8e0922c8286a80fb8f6dc3590750e3f1073dc03")
}
