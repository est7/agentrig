package cli

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

const (
	listWord  = "list"
	listAlias = "ls"
)

func init() {
	cobra.AddTemplateFunc("helpAliases", helpAliases)
}

// aliasListCommands makes every command named "list" under root answer to "ls"
// too. It runs once on the finished tree, so a listing command never declares
// the alias itself. Where a sibling already answers to "ls", that word keeps
// its meaning.
func aliasListCommands(root *cobra.Command) {
	for _, child := range root.Commands() {
		if child.Name() == listWord && findDirectSubcommand(root, listAlias) == nil {
			child.Aliases = append(child.Aliases, listAlias)
		}
		aliasListCommands(child)
	}
}

// helpAliases returns the aliases that help shows for command. "list" is the
// one documented word, so its "ls" is left out.
func helpAliases(command *cobra.Command) string {
	shown := slices.Clone(command.Aliases)
	if command.Name() == listWord {
		shown = slices.DeleteFunc(shown, func(alias string) bool { return alias == listAlias })
	}
	return strings.Join(shown, ", ")
}
