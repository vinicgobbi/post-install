# Configuração do Claude Code

Coloque aqui dentro a sua configuração do Claude Code: o `CLAUDE.md` com as
instruções gerais e, se quiser, o resto do que vai em `~/.claude`
(`settings.json`, `agents/`, `commands/`, `skills/`...).

O módulo `claude_code` (`internal/comum/dev/claude.go`) instala o Claude Code e
copia todo o conteúdo desta pasta, mantendo as subpastas, para o
`~/.claude` do usuário configurado (no Fedora Silverblue, o da distrobox de
desenvolvimento). Só este README não é copiado. Se um arquivo de lá já
existir e for diferente, o atual é guardado antes como
`<arquivo>.bak-AAAAMMDD-HHMMSS`.

Os arquivos desta pasta não são versionados — só este README fica no
repositório (veja `.gitignore`).
