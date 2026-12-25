package cmd

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Commands get moved and renamed; hints, help texts and docs that name them do
// not follow by themselves. These tests fail when one names a command or a
// flag that does not exist.

// namedInDocs are old or planned names that the docs give on purpose, to say
// where a command went or what may come. Messages have no such exceptions.
var namedInDocs = map[string]bool{
	"abc accounting forecast": true, "abc accounting close": true, "abc accounting export": true,
	"abc accounting reconcile": true, "abc accounting alerts": true, "abc accounting report": true,
	"abc accounting requires": true, "abc context": true, "abc investigation": true, "abc emissions": true,
	"abc water": true, "abc cache": true, "abc submit": true, "abc compliance": true,
}

var (
	// An example on its own line, or a command in quotes or backticks.
	// The Go pattern also needs an indent, to leave out prose that starts with "abc".
	goCommand  = regexp.MustCompile("(?m)(?:^[ \t]+(?:Run: +)?|[`'])abc ([^`'\n]*)")
	docCommand = regexp.MustCompile("(?m)(?:^ *(?:\\$ )?|`)abc ([^`\n]*)")
	docFence   = regexp.MustCompile("(?ms)^```(?:bash|sh|console)?\n.*?^```")
	word       = regexp.MustCompile(`^[a-z][a-z0-9-]+$`)
	longFlag   = regexp.MustCompile(`^--([a-z][a-z0-9-]*)`)
	lineJoin   = regexp.MustCompile(`\\\n\s*`)
)

const notACommand = " is not a command"

// checkCommand returns what is wrong with "abc <rest>", or "".
func checkCommand(rest string) string {
	rest = strings.NewReplacer(`"`, " ", ";", " ; ", "|", " | ", ")", " ) ").Replace(rest)
	fields := strings.Fields(rest)
	for i, f := range fields {
		if f == "|" || f == ";" || f == ")" || f == "--" || f == "&&" || strings.HasPrefix(f, "#") {
			fields = fields[:i]
			break
		}
	}
	c, words := rootCmd, fields
	for len(words) > 0 && strings.HasPrefix(words[0], "-") {
		words = words[1:]
	}
	for len(words) > 0 {
		var next *cobra.Command
		for _, sub := range c.Commands() {
			if sub.Name() == strings.TrimRight(words[0], ".,:") || sub.HasAlias(words[0]) {
				next = sub
			}
		}
		if next == nil {
			break
		}
		c, words = next, words[1:]
	}
	if len(words) > 0 && c.HasSubCommands() && word.MatchString(words[0]) &&
		words[0] != "help" && words[0] != "completion" {
		return c.CommandPath() + " " + words[0] + notACommand
	}
	if c == rootCmd || c.DisableFlagParsing || c.FParseErrWhitelist.UnknownFlags {
		return ""
	}
	for _, f := range fields {
		m := longFlag.FindStringSubmatch(f)
		if m == nil || m[1] == "help" || m[1] == "advanced" {
			continue
		}
		if c.Flag(m[1]) == nil && c.InheritedFlags().Lookup(m[1]) == nil {
			return c.CommandPath() + " has no flag --" + m[1]
		}
	}
	return ""
}

func TestMessagesNameRealCommands(t *testing.T) {
	for _, root := range []string{".", "../internal"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				e, ok := n.(ast.Expr)
				if !ok {
					return true
				}
				text, ok := stringOf(e)
				if !ok {
					return true
				}
				for _, m := range goCommand.FindAllStringSubmatch(lineJoin.ReplaceAllString(text, " "), -1) {
					if problem := checkCommand(m[1]); problem != "" {
						t.Errorf("%s: %s (in %q)", fset.Position(e.Pos()), problem, "abc "+m[1])
					}
				}
				return false
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// stringOf joins the string literals of an expression such as "a" + x + "b".
func stringOf(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, err := strconv.Unquote(x.Value)
			return s, err == nil
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			a, okA := stringOf(x.X)
			b, okB := stringOf(x.Y)
			return a + b, okA || okB
		}
	}
	return "", false
}

func TestDocsNameRealCommands(t *testing.T) {
	files := []string{"../README.md", "../USAGE.md"}
	err := filepath.WalkDir("../docs", func(path string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(raw), `\|`, "/")
		blocks := docFence.FindAllString(text, -1)
		// Outside code blocks only a command in backticks counts.
		for _, line := range strings.Split(docFence.ReplaceAllString(text, ""), "\n") {
			for i, part := range strings.Split(line, "`") {
				if i%2 == 1 && strings.HasPrefix(part, "abc ") {
					blocks = append(blocks, part)
				}
			}
		}
		for _, block := range blocks {
			for _, m := range docCommand.FindAllStringSubmatch(lineJoin.ReplaceAllString(block, " "), -1) {
				problem := checkCommand(m[1])
				if problem != "" && !namedInDocs[strings.TrimSuffix(problem, notACommand)] {
					t.Errorf("%s: %s (in %q)", path, problem, "abc "+m[1])
				}
			}
		}
	}
}

// pflag prints the first text in backticks as the name of the flag's value, so
// a command in backticks shows up as "--dev-plugins abc admin tools push".
func TestFlagHelpHasNoCommandAsValueName(t *testing.T) {
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if name, _ := pflag.UnquoteUsage(f); strings.Contains(name, " ") {
				t.Errorf("%s --%s: help shows %q as the value name", c.CommandPath(), f.Name, name)
			}
		})
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(rootCmd)
}

func TestCheckCommand(t *testing.T) {
	for rest, want := range map[string]string{
		"auth context use lab":                      "",
		"pipeline run nf-core/rnaseq --estimate":    "",
		"--debug=2 infra compute add --remote host": "",
		"admin services nomad cli -- job status -x": "",
		"data upload $(pwd)/reads; abc nosuchthing": "",
		"context use lab":                           "abc context is not a command",
		"admin minio setup-bucket --group g":        "abc admin minio is not a command",
		"pipeline run nf-core/rnaseq --input a.csv": "abc pipeline run has no flag --input",
		"data sync s3://a/ s3://b/ --size-only":     "abc data sync has no flag --size-only",
	} {
		if got := checkCommand(rest); got != want {
			t.Errorf("checkCommand(%q) = %q, want %q", rest, got, want)
		}
	}
}
