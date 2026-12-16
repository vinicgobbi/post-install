package usuario

import "github.com/vinicgobbi/post-install/internal/core"

// AdicionarAoGrupo adiciona o usuário alvo a um grupo, se o grupo existir
// (antes, roda o c.PrepararGrupo da distribuição, se houver).
func AdicionarAoGrupo(c *core.Ctx, grupo string) error {
	if !c.Probe("getent", "group", grupo) {
		return nil
	}
	if c.PrepararGrupo != nil {
		if err := c.PrepararGrupo(c, grupo); err != nil {
			return err
		}
	}
	return c.Run("usermod", "-aG", grupo, c.User)
}
