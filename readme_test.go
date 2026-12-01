package telemetry_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var goBlock = regexp.MustCompile("(?s)```go\n(.*?)```")

// flatten drops indentation and blank lines, so that the README's blocks
// compare equal to the same lines inside an example function.
func flatten(s string) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

// Every Go block in the README must appear in example_test.go, which the
// gate compiles. A block that leads with an import list keeps it for the
// reader; the examples' own imports are not compared.
func TestReadmeBlocksMatchExamples(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	examples, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	want := flatten(string(examples))

	blocks := goBlock.FindAllStringSubmatch(string(readme), -1)
	if len(blocks) == 0 {
		t.Fatal("found no Go blocks in README.md")
	}
	for _, m := range blocks {
		block := m[1]
		// otelhttp is a third-party module that go.mod doesn't require, so
		// no example can compile this block.
		if strings.Contains(block, "otelhttp") {
			continue
		}
		if _, rest, found := strings.Cut(block, "\n)\n"); found && strings.HasPrefix(block, "import (") {
			block = rest
		}
		if !strings.Contains(want, flatten(block)) {
			t.Errorf("README block has no match in example_test.go:\n%s", block)
		}
	}
}
