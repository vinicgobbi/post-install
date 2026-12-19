# Regras de desenvolvimento

Siga estas regras sempre que trabalhar neste repositório.

## 1. Antes de começar qualquer alteração

- Rode `git fetch` e compare a branch atual com a branch base do projeto (ex.: `main`/`develop`, a que estiver configurada como base).
- Se a branch estiver desatualizada em relação à base, **SEMPRE PERGUNTE** se deve atualizá-la antes de continuar. Informe quantos commits ela está atrás e se há risco de conflito.
- Nunca faça rebase, merge ou pull por conta própria.
- Se a resposta for "não", siga trabalhando na branch como está e não pergunte de novo na mesma sessão.

## 2. Durante a edição

- Sempre que mexer no projeto, revise as dependências fixadas por hash de commit (ex.: actions do GitHub/Gitea Actions com `uses: owner/repo@<sha>`, submódulos git, dependências apontando para um commit específico).
- Para cada uma, verifique se existe uma versão/commit mais recente no upstream.
- Se houver itens desatualizados, **PERGUNTE** se devem ser avaliados para atualização. Liste cada item com o hash atual, o hash/tag mais recente e, se possível, o link do changelog ou do diff.
- Nunca atualize um hash fixado sem confirmação.

## 3. Antes de cada commit

- Sempre que possível, rode os testes localmente (testes automatizados, lint e build) antes de commitar.
- Se algum teste falhar, não faça o commit: mostre a falha e pergunte como proceder.
- Se não for possível testar localmente (falta de ambiente, serviço externo etc.), avise o motivo antes de commitar.
- **SEMPRE** use o padrão Conventional Commits nas mensagens de commit, sem exceção:
  - Formato: `<tipo>(<escopo opcional>): <descrição curta no imperativo>`
  - Tipos: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`
  - Mudanças que quebram compatibilidade: use `!` após o tipo (ex.: `feat!:`) ou o rodapé `BREAKING CHANGE:`
  - Exemplos: `feat(auth): adiciona login via SSO`, `fix: corrige cálculo de faltas no relatório`
- Não adicione `Co-authored-by` nas mensagens de commit, a menos que seja pedido explicitamente.

## 4. Regra geral

- Em qualquer situação ambígua que envolva alterar o histórico do git, atualizar dependências ou pular testes, pergunte antes de agir.

## Agent skills

### Issue tracker

As issues ficam no GitHub Issues do repositório (`vinicgobbi/post-install`), acessadas via `gh`. Veja `docs/agents/issue-tracker.md`.

### Triage labels

Usa os cinco labels canônicos (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). Veja `docs/agents/triage-labels.md`.

### Domain docs

Contexto único: `GLOSSARY.md` e `docs/adr/` na raiz. Veja `docs/agents/domain.md`.
