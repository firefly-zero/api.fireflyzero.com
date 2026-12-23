package installer

import (
	"os"
	"testing"

	"github.com/matryer/is"
)

func TestReadRom(t *testing.T) {
	is := is.New(t)
	file, err := os.Open("../../test_data/lux.gates.zip")
	if err != nil {
		t.Fatalf("open test file: %v", err)
	}
	rom, err := readROM(file)
	if err != nil {
		t.Fatalf("read rom: %v", err)
	}
	is.Equal(len(rom.files), 5)
	is.Equal(rom.meta.authorID, "lux")
	is.Equal(rom.meta.authorName, "Lux")
	is.Equal(rom.meta.appID, "gates")
}
