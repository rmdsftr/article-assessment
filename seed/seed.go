package seed

import "embed"

//go:embed seed.sql rollback.sql
var files embed.FS

func Up() (string, error) {
	return read("seed.sql")
}

func Down() (string, error) {
	return read("rollback.sql")
}

func read(name string) (string, error) {
	b, err := files.ReadFile(name)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
