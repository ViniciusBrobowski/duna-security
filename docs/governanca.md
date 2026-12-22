# Governança das regras de segurança

Este documento descreve **como deveria funcionar numa empresa grande**, com vários
times de produto e um time de DevSecOps separado. O Duna Cloud é um laboratório de
estudo com uma pessoa só, então a seção [No lab × na empresa](#no-lab--na-empresa)
mostra o que muda. As regras foram pensadas para a corporação; o lab as aplica no
limite do que o GitHub pessoal permite.

Legenda: **[feito]** já existe neste repositório · **[planejado]** desenhado, ainda não
implementado · **[a conferir]** depende de confirmar na documentação oficial.

## 1. Princípios
1. **Fonte única.** Versões, regras e exceções vivem aqui. Nenhum projeto copia jobs de
   segurança nem mantém regras próprias escondidas. **[feito]**
2. **Quem escreve regra não é quem a recebe.** O time de DevSecOps escreve; os times de
   produto leem. Um time não consegue afrouxar a própria barreira.
3. **Tudo revisado, tudo rastreável.** Mudança de regra, versão ou exceção é PR com
   aprovação de outra pessoa do time dono. O histórico do Git é a trilha de auditoria.
4. **Mesmas regras no CI e na máquina do dev.** Senão "passou aqui e falhou no CI".
   Por isso as versões estão em `versions.env`, lido pela Action e pelo agente local. **[feito]** (Action) **[planejado]** (agente)
5. **Bloquear é a regra; ignorar é exceção com prazo.** Ninguém desliga um check; pede
   uma exceção com motivo e validade.
6. **O repositório de regras é um alvo valioso.** Quem o compromete desliga a segurança de
   todos os projetos. Ele recebe o controle mais rígido da empresa, não o mais frouxo.

## 2. Quem pode o quê
Numa organização do GitHub, com times:

| Papel | Time | `duna-security` | Repositórios de produto |
|---|---|---|---|
| Mantenedores de segurança | `devsecops` | Write (aprovam PRs; são os CODEOWNERS) | Read |
| Responsáveis pela plataforma | `platform-owners` | Admin (poucas pessoas; configuram rulesets) | Admin |
| Desenvolvedores | `dev-<produto>` | **Read** | Write no próprio produto |
| Auditoria | `auditoria` | Read | Read |

Pontos que fazem a separação valer de verdade:
- **Ruleset da organização**, não de cada repositório: o check de segurança é exigido em
  todos os repositórios por padrão de nome, e quem tem Write num produto **não** consegue
  removê-lo. Sem isso, um time desliga o check no próprio repositório. **[a conferir]**
  (rulesets de organização e "required workflows" dependem do plano do GitHub).
- **Sem bypass** no ruleset deste repositório, nem para admins (a emergência tem
  procedimento próprio, ver seção 7).
- **2 aprovações** de code owners neste repositório, e **a pessoa que abriu o PR não
  conta**.
- **2FA obrigatório** e commits/tags **assinados** para quem escreve aqui. **[planejado]**
- Acesso ao repositório de regras é por **time**, nunca por pessoa; sai da pessoa quando
  ela sai do time.

> No GitHub, repositório de **conta pessoal** só tem "dono" e "colaborador com escrita":
> não existe leitor. Leitura para devs e escrita só para o DevSecOps exige uma organização.
> **[a conferir]**

## 3. Como uma regra muda
```
PR no duna-security  →  testes das regras  →  2 aprovações (CODEOWNERS)  →  merge
   →  tag vN (assinada)  →  projetos sobem o hash  →  CI dos projetos usa a regra nova
```
1. **PR** neste repositório. Regra nova de Semgrep vem com teste anotado (`ruleid:` / `ok:`). **[feito]**
2. O **CI deste repositório** roda `semgrep --test` e valida o que mudou. **[feito]**
3. **Medir falso positivo** antes do merge: rodar a regra nova contra os repositórios
   reais e anexar o resultado ao PR (ver seção 5).
4. **Tag** `vN` no commit aprovado. Projetos referenciam o **hash do commit**, não a tag
   (a tag pode ser movida; o hash, não). **[feito]** (convenção)
5. **Distribuição:** cada projeto precisa subir o hash da Action. O Dependabot/Renovate
   abre esse PR sozinho em cada repositório (ecossistema `github-actions`). **[planejado]**
   - Mudança normal: entra em até 1 semana, na cadência do bot.
   - **Urgente** (zero-day, regra crítica): PR automático com label `seguranca-urgente`
     e prazo definido pelo DevSecOps; o time de produto não pode adiar sem exceção.

Se a empresa preferir distribuição imediata (os projetos seguem o `main` do repositório
de regras), a troca é cada projeto apontar para um ref móvel. **Não recomendado**: toda
mudança passa a valer sem revisão do time de produto e cria um ponto único de falha da
cadeia de suprimentos. A decisão entre "automático" e "com PR" é do time de segurança e
fica registrada num ADR.

## 4. Política de severidade e prazos
Os achados HIGH e CRITICAL **bloqueiam o merge**. Prazos para o que já está em produção,
como **exemplo** (alinhar aos valores da política formal da empresa, por exemplo o SGSIP):

| Severidade | Bloqueia merge | Prazo de correção (exemplo) |
|---|---|---|
| CRITICAL | sim | 7 dias |
| HIGH | sim | 30 dias |
| MEDIUM | não (alerta) | 90 dias |
| LOW | não | melhor esforço |

- O Trivy só bloqueia o que **tem correção disponível** (`ignore-unfixed`). Achado sem
  correção vira acompanhamento, não bloqueio: ninguém consegue agir sobre ele.
- **Alerta** (Slack/e-mail/painel) para quem tem achado em aberto: **[planejado]**.

## 5. Rollout de regra nova
Regra nova com falso positivo trava todos os times ao mesmo tempo. Por isso:
1. **Auditoria primeiro**: a regra roda sem bloquear (só reporta) por um período (ex.: 2
   semanas), e o DevSecOps mede o ruído. **[planejado]** (pasta `semgrep/rules-auditoria/`
   com passo não bloqueante na Action).
2. **Falso positivo acima de um limite** (ex.: mais de 10%) volta para ajuste.
3. Só então vira **bloqueante**, com aviso prévio aos times.
4. Toda regra tem `metadata.owner` e uma categoria, para saber quem chamar.

## 6. Exceções
Existem três formas, da mais estreita para a mais ampla. **Sempre com motivo escrito.**

| Forma | Escopo | Quem aprova | Exemplo |
|---|---|---|---|
| Comentário `nosemgrep: <id>` na linha | uma linha de um projeto | revisão do PR do projeto + DevSecOps como code owner do padrão | jitter de retry que usa `math/rand` |
| `trivy/.trivyignore` central | um CVE para todos | DevSecOps (CODEOWNERS) | CVE não alcançável |
| Exceção por projeto (arquivo no projeto) | um CVE em um projeto | DevSecOps | pacote de teste |

Regras das exceções:
- **Todas têm validade** (`exp:AAAA-MM-DD`), no máximo 90 dias. Vencida, o achado volta a
  bloquear. A renovação exige nova justificativa.
- **Chamado ou ADR** referenciado no comentário.
- **Revisão trimestral** de todas as exceções ativas e relatório da quantidade (exceção
  que só cresce é sinal de regra mal calibrada ou de time sem apoio).
- O processo "regra de segurança vira ADR" vale aqui: decisões que afrouxam um controle
  ficam registradas e datadas.

## 7. Emergência (break-glass)
Quando um check bloqueia uma correção urgente em produção e o achado é comprovadamente
falso ou aceitável por ora:
1. Quem está de plantão no DevSecOps (não o autor do PR) **abre uma exceção com
   validade curta** (24 a 72 horas) neste repositório, e o PR do produto passa.
2. **Nunca** desligar o check no ruleset nem fazer merge com bypass.
3. Registro obrigatório: quem pediu, quem aprovou, motivo, quando expira. Revisão no dia
   útil seguinte; o que sobrar vira ADR ou regra ajustada.
4. Se ainda assim for preciso um bypass, ele é de um papel específico (`platform-owners`),
   fica no log de auditoria da organização e gera incidente de segurança para revisão.

## 8. Segurança do próprio repositório de regras
- Todas as Actions fixadas por **hash de commit** (verificador no CI). **[feito]**
- gitleaks no CI e push protection. **[feito]** (CI)
- Ruleset: PR obrigatório, **sem push direto**, sem force-push, sem apagar branch/tag,
  checks obrigatórios, CODEOWNERS obrigatório. **[planejado]** (depende da liberação do ruleset)
- Tags de release **imutáveis** e assinadas. **[planejado]**
- Dependências do próprio repositório monitoradas (Dependabot).

## 9. Auditoria e métricas
O que o time de segurança acompanha (alimentado pelo CI, nunca pelo código local do dev,
para o código não sair da máquina): achados abertos por severidade e por projeto, tempo
médio de correção, exceções ativas e vencendo, projetos que ainda não atualizaram o hash
da Action, falsos positivos por regra. Uma ferramenta de gestão de vulnerabilidades
(como o DefectDojo) é o destino natural. **[planejado]**

## No lab × na empresa
| Tema | No lab (hoje) | Na empresa |
|---|---|---|
| Donos das regras | uma pessoa (CODEOWNERS com um nome) | time `devsecops`, 2 aprovações |
| Leitura para devs | não há devs; conta pessoal | time `dev-*` com **Read**, em organização |
| Obrigatoriedade do check | ruleset de cada repositório | **ruleset da organização**, sem bypass |
| Quem desliga um check | o dono do repositório | ninguém no produto; só `platform-owners`, com auditoria |
| Distribuição de regra | PR com o hash novo (Dependabot depois) | Dependabot/Renovate em todos os repositórios, com prazo por urgência |
| Prazos de correção | exemplo da seção 4 | valores da política formal (SGSIP) |
| Alerta | ainda não | integrado a Slack/e-mail e ao painel de vulnerabilidades |
| Exceção | `.trivyignore` e `nosemgrep` com motivo | igual, mais chamado e revisão trimestral |
| Visibilidade do repositório de regras | **público** (projetos públicos só usam Action pública; rulesets no plano gratuito só em público) | **privado ou interno**, junto com todos os projetos que o consomem |
| Acesso à Action | nenhum (público) | opção de acesso por organização/enterprise, só para repositórios privados ou internos **[a conferir]** |
| Ruleset (PR e checks obrigatórios) | possível porque o repositório é público | exige plano pago ou enterprise para repositório privado **[a conferir]** |
