// Valida o action.yml: o GitHub só descobre um YAML quebrado quando um projeto tenta
// usar a Action, e aí quebra o CI de todos. Este teste pega isso antes do merge.
package validaraction

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

type passo struct {
	Name  string `yaml:"name"`
	Uses  string `yaml:"uses"`
	Run   string `yaml:"run"`
	Shell string `yaml:"shell"`
}

type action struct {
	Name   string `yaml:"name"`
	Inputs map[string]struct {
		Description string `yaml:"description"`
	} `yaml:"inputs"`
	Runs struct {
		Using string  `yaml:"using"`
		Steps []passo `yaml:"steps"`
	} `yaml:"runs"`
}

func carregar(t *testing.T) action {
	t.Helper()
	bruto, err := os.ReadFile("../../action.yml")
	if err != nil {
		t.Fatal(err)
	}
	var a action
	if err := yaml.Unmarshal(bruto, &a); err != nil {
		t.Fatalf("action.yml não é um YAML válido: %v", err)
	}
	return a
}

func TestActionYml(t *testing.T) {
	a := carregar(t)
	if a.Name == "" {
		t.Error("action.yml sem name")
	}
	if a.Runs.Using != "composite" {
		t.Errorf("runs.using = %q; esperava composite", a.Runs.Using)
	}
	if len(a.Runs.Steps) == 0 {
		t.Fatal("action.yml sem passos")
	}
	for nome, in := range a.Inputs {
		if in.Description == "" {
			t.Errorf("input %q sem description", nome)
		}
	}
	for i, p := range a.Runs.Steps {
		// Em Action composta, todo passo "run" exige "shell" (senão o GitHub recusa).
		if p.Run != "" && p.Shell == "" {
			t.Errorf("passo %d (%q) tem run sem shell", i+1, p.Name)
		}
	}
}
