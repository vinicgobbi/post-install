package pacotes

import "github.com/vinicgobbi/post-install/internal/core"

// Garantir instala pkg se o comando bin ainda não existir (ex.: o curl, que
// não vem no Ubuntu Desktop e os instaladores oficiais usam).
func Garantir(c *core.Ctx, bin, pkg string) error {
	if c.Exists(bin) {
		return nil
	}
	return c.Pacotes.Instalar(c, nil, pkg)
}
