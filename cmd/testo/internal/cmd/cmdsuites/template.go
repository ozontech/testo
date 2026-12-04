package cmdsuites

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"unicode"
)

//go:embed template.go
var currentFile string

//types:start
type Data struct { // defaults to Package#Suite.Test
	Package Package // suite package
	Suite   Suite   // current suite
	Test    Test    // current test for this suite
	Tests   []Test  // all tests
}

type Package struct { // defaults to Path.Name
	Name string
	Path string
	Dir  string
}

type Suite struct { // defaults to Name
	Name string
	Pos  Pos
}

type Test struct { // defaults to Name
	Name         string
	Pos          Pos
	Parametrized bool
	Parameters   []Parameter
}

type Parameter struct { // defaults to Name
	Name string
}

type Pos struct { // defaults to Path:Line:Column
	Dir      string // file dir
	Filename string // base file name
	Path     string // absolute path
	Line     int    // 1-based line number
	Column   int    // 1-based column number
}

//types:end

func (d Data) String() string {
	return fmt.Sprintf("%s#%s.%s", d.Package, d.Suite, d.Test)
}

func (p Parameter) String() string {
	return p.Name
}

func (p Package) String() string {
	return fmt.Sprintf("%s.%s", p.Path, p.Name)
}

func (s Suite) String() string {
	return s.Name
}

func (t Test) String() string {
	return t.Name
}

func (p Pos) String() string {
	return fmt.Sprintf("%s:%d:%d", p.Path, p.Line, p.Column)
}

func templateTypes(indent string) string {
	const start = "//types:start"

	const end = "//types:end"

	var inTypes bool

	var buf bytes.Buffer

lines:
	for line := range strings.Lines(currentFile) {
		switch {
		case strings.HasPrefix(line, start):
			inTypes = true

		case strings.HasPrefix(line, end):
			break lines

		case inTypes:
			buf.WriteString(indent)
			buf.WriteString(strings.TrimRightFunc(line, unicode.IsSpace))
			buf.WriteString("\n")
		}
	}

	return strings.TrimRightFunc(buf.String(), unicode.IsSpace)
}
