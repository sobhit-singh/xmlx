package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTUICommand_DiffRequiresTwoFiles(t *testing.T) {
	_, errOut := execute(t, "tui", "--diff", "only-one.xml")
	assert.Contains(t, errOut, "requires exactly two files")
}

func TestTUICommand_DiffParseError(t *testing.T) {
	_, errOut := execute(t, "tui", "--diff", "nope1.xml", "nope2.xml")
	assert.Contains(t, errOut, "failed to parse")
}

func TestTUICommand_MaxOneFile(t *testing.T) {
	_, errOut := execute(t, "tui", "a.xml", "b.xml")
	assert.Contains(t, errOut, "at most 1 argument")
}
