package config

// AppImage é um app distribuído como AppImage na última release de um
// repositório do GitHub (módulo "appimages").
type AppImage struct {
	// ID nomeia o arquivo (~/Applications/<ID>.AppImage), o ícone e o
	// atalho do menu; também é o começo do nome do asset na release.
	ID   string
	Nome string
	// Repo é o repositório do GitHub (dono/nome) com as releases.
	Repo string
	// Sufixo é o fim do nome do asset (ex.: "-linux-x86_64.AppImage").
	Sufixo string
}

// AppImages é a lista de apps instalados como AppImage.
var AppImages = []AppImage{
	{ID: "artcraft-launcher", Nome: "ArtCraft Launcher", Repo: "storytold/craft-launcher", Sufixo: "-linux-x86_64.AppImage"},
}
