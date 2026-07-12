package i18n

import (
	"os"
	"path"
	"runtime"
	"testing"
)

var (
	FileDir  = path.Join(path.Dir(getCurrentFilePath()), "examples")
	FileName = "data.json"
	FilePath = path.Join(FileDir, FileName)
)

func getCurrentFilePath() string {
	_, filePath, _, _ := runtime.Caller(1) // nolint
	return filePath
}

func TestReadFromFile(_ *testing.T) {
	os.Setenv("LANGUAGE_PATH", FilePath)
	Print()
}
