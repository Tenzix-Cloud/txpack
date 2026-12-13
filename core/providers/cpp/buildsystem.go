package cpp

import "github.com/Tenzix-Cloud/txpack/core/generate"

type buildSystem interface {
	Install(ctx *generate.GenerateContext, pkgs *generate.MiseStepBuilder)
	Build(build *generate.CommandStepBuilder)
}
