package settings

import (
	"os"
	"path/filepath"

	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/framework/env"
)

var General = initGeneral()

func initGeneral() *general {
	osuBaseDir := getOsuInstallation()

	return &general{
		OsuSongsDir:       filepath.Join(osuBaseDir, "Songs"),
		OsuSkinsDir:       filepath.Join(osuBaseDir, "Skins"),
		OsuReplaysDir:     filepath.Join(osuBaseDir, "Replays"),
		DiscordPresenceOn: true,
		UnpackOszFiles:    true,
		VerboseImportLogs: false,
	}
}

type general struct {
	// Directory that contains osu! songs
	OsuSongsDir string `long:"true" label:"osu!stable Songs directory" path:"Select osu!stable Songs directory"`

	// Directory that contains osu! skins
	OsuSkinsDir string `long:"true" label:"osu!stable Skins directory" path:"Select osu!stable Skins directory"`

	LazerInstallDir string `skip:"true"`
	LazerDataDir    string `long:"true" label:"osu!lazer folder" path:"Select the osu!lazer data folder (contains client.realm)" tooltip:"Leave blank to use the detected osu!lazer library. Includes beatmaps, skins, and local replays."`

	// Directory that contains osu! replays
	OsuReplaysDir string `long:"true" label:"osu! Replays directory" path:"Select osu! Replays directory" tooltip:"Don't use replays directory inside danser's directory!"`

	// Whether discord should show that danser is on
	DiscordPresenceOn bool `label:"Discord Rich Presence"`

	// Whether danser should unpack .osz files in Songs folder, osu! may complain about it
	UnpackOszFiles bool

	// Whether import details should be shown. If false, only failures will be logged.
	VerboseImportLogs bool
}

func (g *general) GetSongsDir() string {
	return generalPath(g.OsuSongsDir)
}

func (g *general) GetSkinsDir() string {
	return generalPath(g.OsuSkinsDir)
}

func (g *general) GetReplaysDir() string {
	return generalPath(g.OsuReplaysDir)
}

func generalPath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(env.DataDir(), path)
}

func (g *general) HasStableSongs() bool {
	if g.OsuSongsDir == "" {
		return false
	}
	info, err := os.Stat(g.GetSongsDir())
	return err == nil && info.IsDir()
}

func (g *general) GetLazerDataDir() (string, error) {
	return lazer.DataDir(generalPath(g.LazerDataDir), "")
}

func (g *general) GetLazerInstallDir() string {
	data, _ := g.GetLazerDataDir()
	return lazer.InstallDir(generalPath(g.LazerDataDir), generalPath(g.LazerInstallDir), data, "")
}

func (g *general) LazerLibrary() (*lazer.Library, error) {
	data, err := g.GetLazerDataDir()
	if err != nil {
		return nil, err
	}
	return lazer.Open(data, g.GetLazerInstallDir())
}
