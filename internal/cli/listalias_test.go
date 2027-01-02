package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// listCommandPaths returns the words after "rig" of every command named "list".
func listCommandPaths(root *cobra.Command) [][]string {
	var paths [][]string
	var walk func(*cobra.Command)
	walk = func(command *cobra.Command) {
		if command.Name() == "list" {
			paths = append(paths, strings.Fields(commandContractKey(command)))
		}
		for _, child := range command.Commands() {
			walk(child)
		}
	}
	walk(root)
	return paths
}

func withLS(path []string) []string {
	return append(slices.Clone(path[:len(path)-1]), "ls")
}

func TestEveryListCommandAnswersToLS(t *testing.T) {
	_, _, base := mutationFixture(t)
	t.Setenv("HOME", t.TempDir())
	paths := listCommandPaths(NewRootCommand("test"))
	if len(paths) == 0 {
		t.Fatal("the command tree has no list command")
	}
	for _, path := range paths {
		t.Run(strings.Join(path, " "), func(t *testing.T) {
			for _, tail := range [][]string{
				{"--json"},
				{"--pretty"},
				{"--json", "--limit", "1"},
				{"--json", "--limit", "-1"},
				{"--json", "--no-such-flag"},
				{"--json", "stray"},
				{"--json", "--help"},
				{"--pretty", "--help"},
				{"--lang", "zh", "--pretty", "--help"},
			} {
				wantOut, wantErrOut, wantErr := runSplit(t, slices.Concat(base, path, tail)...)
				out, errOut, err := runSplit(t, slices.Concat(base, withLS(path), tail)...)
				if out != wantOut || errOut != wantErrOut || ExitCode(err) != ExitCode(wantErr) {
					t.Errorf("ls %v: exit %d\n%s%s\nlist %v: exit %d\n%s%s",
						tail, ExitCode(err), out, errOut, tail, ExitCode(wantErr), wantOut, wantErrOut)
				}
			}

			help, _, err := runSplit(t, slices.Concat(path, []string{"--lang", "en", "--pretty", "--help"})...)
			if err != nil {
				t.Fatal(err)
			}
			if slices.Contains(strings.FieldsFunc(help, func(r rune) bool { return r == ' ' || r == ',' || r == '\n' }), "ls") {
				t.Errorf("help shows ls:\n%s", help)
			}

			want, _, err := runSplit(t, "schema", strings.Join(path, "."), "--json")
			if err != nil {
				t.Fatal(err)
			}
			if got, _, err := runSplit(t, "schema", strings.Join(withLS(path), "."), "--json"); err != nil || got != want {
				t.Errorf("schema of the ls path: err=%v\n%s\nwant\n%s", err, got, want)
			}

			root := NewRootCommand("test")
			args := append(withLS(path), "--limit", "1", "secret")
			wantArgs := append(slices.Clone(path), "--limit", "<redacted>", "<redacted>")
			if got := redactCrashArgs(root, args); !slices.Equal(got, wantArgs) {
				t.Errorf("crash args = %q, want %q", got, wantArgs)
			}
		})
	}
}

func TestHelpKeepsTheOtherAliases(t *testing.T) {
	for command, want := range map[string]string{
		"sources list":  "Aliases:\n  list, query\n",
		"skills delete": "Aliases:\n  delete, remove, rm, del\n",
	} {
		help, _, err := runSplit(t, append(strings.Fields(command), "--lang", "en", "--pretty", "--help")...)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(help, want) {
			t.Errorf("%s help lacks %q:\n%s", command, want, help)
		}
	}
}

func TestListAliasLeavesATakenWordAlone(t *testing.T) {
	group := func(name string, children ...*cobra.Command) *cobra.Command {
		command := &cobra.Command{Use: name}
		command.AddCommand(children...)
		return command
	}
	root := group("root",
		group("free", &cobra.Command{Use: "list"}),
		group("named", &cobra.Command{Use: "list"}, &cobra.Command{Use: "ls"}),
		group("aliased", &cobra.Command{Use: "list"}, &cobra.Command{Use: "scan", Aliases: []string{"ls"}}),
		group("unlisted", &cobra.Command{Use: "show"}),
	)
	aliasListCommands(root)
	for parent, want := range map[string]string{"free": "list", "named": "ls", "aliased": "scan", "unlisted": "unlisted"} {
		got, _, _ := root.Find([]string{parent, "ls"})
		if got == nil || got.Name() != want {
			t.Errorf("%s ls resolves to %v, want %s", parent, got, want)
		}
	}
}
