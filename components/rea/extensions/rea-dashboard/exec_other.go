//go:build !unix

package readashboard

import "os/exec"

func configureProcessGroup(*exec.Cmd) {}
