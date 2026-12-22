# duna-security

Fonte única de **versões, regras e exceções** de segurança do Duna Cloud, mais a
**Action** que roda **Trivy** e **Semgrep** nos pipelines. É mantida pelo time de
DevSecOps; os times de produto só consomem (leitura). Os projetos não copiam jobs
de segurança: chamam esta Action, então uma mudança de regra chega a todos de uma vez.

> O modelo de governança (quem pode o quê, como uma regra muda, exceções, emergência)
> está em [docs/governanca.md](docs/governanca.md), escrito como numa empresa com vários
> times e um time de DevSecOps separado.
>
> **Visibilidade:** neste lab o repositório é **público**, por duas razões práticas: os
> projetos que o usam são públicos (um repositório público não consegue usar uma Action
> privada) e, no plano gratuito do GitHub, rulesets só funcionam em repositório público.
> Numa empresa ele seria **privado ou interno**, junto com os projetos que o consomem.
> Nada aqui é segredo: segredos nunca entram neste repositório.

## O que tem aqui
| Caminho | Para quê |
|---|---|
| `action.yml` | Action composta: Trivy (dependências, IaC, chart Helm e imagem) e Semgrep. Bloqueia em HIGH e CRITICAL. |
| `versions.env` | Versões do Trivy e do Semgrep (com digest). CI e agente local leem daqui. |
| `semgrep/rules/` | Regras próprias do Duna, cada uma com teste ao lado. |
| `trivy/.trivyignore` | Exceções centrais do Trivy (sempre com motivo e validade). |
| `.github/CODEOWNERS` | Quem aprova cada parte. |

## Como um projeto usa
No `ci.yml` do projeto, um job só (vira **um** check obrigatório por projeto).
Referencie sempre por **hash de commit**, como todas as Actions do Duna:

```yaml
  seguranca:
    name: Segurança (Trivy e Semgrep)
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@<hash> # versão
        with:
          persist-credentials: false
      - name: Construir a imagem          # só se o projeto tem Dockerfile
        run: docker build -t meu-servico:ci .
      - uses: ViniciusBrobowski/duna-security@<hash-do-commit> # tag vN
        with:
          semgrep-registry-rules: "p/golang p/security-audit"   # os da linguagem do projeto
          trivy-helm-values: deploy/helm/meu-servico/values-local.yaml # se houver chart
          image: meu-servico:ci                                  # se construiu imagem
```

Sendo público, nenhum token nem configuração extra é necessário. Se este repositório
for privado (caso corporativo), ligue em **Settings → Actions → General → Access** a opção
de acesso por repositórios do mesmo dono/organização, e só repositórios **privados ou
internos** poderão usá-lo.

## Como testar uma regra
Toda regra em `semgrep/rules/<arquivo>.yaml` tem um arquivo de teste com o mesmo
nome (`<arquivo>.go`), com `// ruleid:` nas linhas que DEVEM achar e `// ok:` nas que
NÃO devem. O CI roda o teste, e você pode rodar local:

```bash
docker run --rm -v "$PWD/semgrep/rules:/r" -w /r semgrep/semgrep@sha256:<digest do versions.env> semgrep --test --metrics=off .
```

Regra nova também precisa ser rodada contra os projetos reais antes do merge, para
medir falso positivo (ver "Rollout de regra nova" na governança).

## Como mudar uma versão
Edite `versions.env`, abra PR, passe pela revisão do CODEOWNERS. Para a imagem do
Semgrep e do Trivy, pegue o digest com `docker buildx imagetools inspect <imagem:tag>`.
A `trivy-action` (hash fixo no `action.yml`) e o Trivy (`TRIVY_VERSION`) são
atualizados juntos; confira a compatibilidade nas notas de release.

## Regras do repositório
- Todas as Actions fixadas por hash de commit (verificado no CI).
- Nenhum segredo aqui (gitleaks no CI).
- Mudanças entram por PR, com os checks verdes e a aprovação dos code owners.
