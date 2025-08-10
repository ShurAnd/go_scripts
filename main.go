package main

import "strings"

func main() {

}

func is_system(path string) bool {
	system_files := []string{
		".X11-unix",
		".XIM-unix",
		".ICE-unix",
		".Test-unix",
		"font-unix",
		"ksocket",
		"ssh-*",
		"pulse-*",
		"esd-*",
	}
	for _, file := range system_files {
		if strings.Contains(path, file) {
			return true
		}
	}
	return false
}

func remove_file(path string) error {
	return nil
}

func cleanup(path string, age float64) {
	if path == "" {
		path = "/tmp"
	}
}
