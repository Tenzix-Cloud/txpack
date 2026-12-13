package providers

import (
	"strings"

	"github.com/Tenzix-Cloud/txpack/core/generate"
	"github.com/Tenzix-Cloud/txpack/core/plan"
	"github.com/Tenzix-Cloud/txpack/core/providers/cpp"
	"github.com/Tenzix-Cloud/txpack/core/providers/deno"
	"github.com/Tenzix-Cloud/txpack/core/providers/dotnet"
	"github.com/Tenzix-Cloud/txpack/core/providers/elixir"
	"github.com/Tenzix-Cloud/txpack/core/providers/gleam"
	"github.com/Tenzix-Cloud/txpack/core/providers/golang"
	"github.com/Tenzix-Cloud/txpack/core/providers/java"
	"github.com/Tenzix-Cloud/txpack/core/providers/node"
	"github.com/Tenzix-Cloud/txpack/core/providers/php"
	"github.com/Tenzix-Cloud/txpack/core/providers/python"
	"github.com/Tenzix-Cloud/txpack/core/providers/ruby"
	"github.com/Tenzix-Cloud/txpack/core/providers/rust"
	"github.com/Tenzix-Cloud/txpack/core/providers/shell"
	"github.com/Tenzix-Cloud/txpack/core/providers/staticfile"
	"github.com/Tenzix-Cloud/txpack/core/providers/zig"
)

type Provider interface {
	Name() string
	Detect(ctx *generate.GenerateContext) (bool, error)
	Initialize(ctx *generate.GenerateContext) error
	Plan(ctx *generate.GenerateContext) error
	CleansePlan(buildPlan *plan.BuildPlan)
	StartCommandHelp() string
}

func GetLanguageProviders() []Provider {
	// Order is important here. The first provider that returns true from Detect() will be used.
	return []Provider{
		&php.PhpProvider{},
		&golang.GoProvider{},
		&java.JavaProvider{},
		&rust.RustProvider{},
		&ruby.RubyProvider{},
		&elixir.ElixirProvider{},
		&python.PythonProvider{},
		&deno.DenoProvider{},
		&dotnet.DotnetProvider{},
		&node.NodeProvider{},
		&gleam.GleamProvider{},
		&cpp.CppProvider{},
		&zig.ZigProvider{},
		&staticfile.StaticfileProvider{},
		&shell.ShellProvider{},
	}
}

func GetProvider(name string) Provider {
	for _, provider := range GetLanguageProviders() {
		if strings.EqualFold(provider.Name(), name) {
			return provider
		}
	}

	return nil
}
